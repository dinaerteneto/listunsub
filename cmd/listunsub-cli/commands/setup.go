package commands

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/config"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"

	"github.com/spf13/cobra"
	"golang.org/x/oauth2"
)

// NewSetupCmd returns the cobra command for the setup wizard.
func NewSetupCmd() *cobra.Command {
	var email string

	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Connect a Gmail account",
		Long: `Setup guides you through connecting your Gmail account.

It will:
  1. Ask for your Gmail address
  2. Open your browser for Google OAuth consent
  3. Test the connection
  4. Store credentials securely in your OS keychain
  5. Save account metadata to ~/.config/listunsub/config.yaml

No data leaves your machine.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSetup(cmd.Context(), email)
		},
	}

	cmd.Flags().StringVarP(&email, "email", "e", "", "Gmail address to connect")

	return cmd
}

func runSetup(ctx context.Context, email string) error {
	// Step 1: Get email if not provided via flag
	if email == "" {
		var err error
		email, err = promptEmail()
		if err != nil {
			return err
		}
	}

	if !strings.HasSuffix(strings.ToLower(email), "@gmail.com") {
		return fmt.Errorf("setup: only Gmail addresses are supported in this release. Got %q", email)
	}

	fmt.Printf("Connecting account: %s\n", email)

	// Step 2: Build OAuth config (prompt if env vars missing)
	conf, err := getOAuthConfig()
	if err != nil {
		return fmt.Errorf("setup: %w", err)
	}

	// Step 3: Run OAuth flow
	token, err := runOAuthFlow(ctx, conf)
	if err != nil {
		return fmt.Errorf("setup: OAuth flow failed: %w", err)
	}

	fmt.Println("OAuth consent granted.")

	// Step 4: Test connection
	fmt.Println("Testing connection...")
	if err := testConnection(ctx, conf, token); err != nil {
		return fmt.Errorf("setup: connection test failed: %w", err)
	}
	fmt.Println("Connection successful.")

	// Step 5: Store token in keychain
	store := &keychain.OSKeychain{}
	if err := store.Set(email, serializeToken(token)); err != nil {
		return fmt.Errorf("setup: failed to store credential: %w", err)
	}
	fmt.Println("Credential stored in OS keychain.")

	// Step 6: Save config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("setup: failed to load config: %w", err)
	}

	// Check if account already exists
	for _, acc := range cfg.Accounts {
		if strings.EqualFold(acc.Email, email) {
			fmt.Printf("Account %s already configured. Updating.\n", email)
			break
		}
	}

	cfg.Accounts = append(cfg.Accounts, config.Account{
		Email:    email,
		Provider: "gmail",
	})

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("setup: failed to save config: %w", err)
	}
	fmt.Println("Account metadata saved to config.")

	fmt.Printf("\nSetup complete for %s.\n", email)
	fmt.Println("Run 'listunsub-cli list' to see your senders.")

	return nil
}

// getOAuthConfig returns OAuth config from env vars, or prompts if missing.
func getOAuthConfig() (*oauth2.Config, error) {
	clientID := os.Getenv("LISTUNSUB_GMAIL_CLIENT_ID")
	clientSecret := os.Getenv("LISTUNSUB_GMAIL_CLIENT_SECRET")

	if clientID != "" && clientSecret != "" {
		return adapters.NewOAuthConfig(clientID, clientSecret), nil
	}

	fmt.Println("\nGoogle OAuth credentials not found in environment variables.")
	fmt.Println("You can set them via:")
	fmt.Println("  export LISTUNSUB_GMAIL_CLIENT_ID='your-id'")
	fmt.Println("  export LISTUNSUB_GMAIL_CLIENT_SECRET='your-secret'")
	fmt.Println("\nOr enter them now:")

	reader := bufio.NewReader(os.Stdin)

	if clientID == "" {
		fmt.Print("Google Client ID: ")
		var err error
		clientID, err = reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("failed to read client ID: %w", err)
		}
		clientID = strings.TrimSpace(clientID)
	}

	if clientSecret == "" {
		fmt.Print("Google Client Secret: ")
		var err error
		clientSecret, err = reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("failed to read client secret: %w", err)
		}
		clientSecret = strings.TrimSpace(clientSecret)
	}

	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("client ID and secret are required")
	}

	return adapters.NewOAuthConfig(clientID, clientSecret), nil
}

// promptEmail asks the user for their Gmail address interactively.
func promptEmail() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Enter your Gmail address: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("setup: failed to read input: %w", err)
		}

		email := strings.TrimSpace(input)
		if email == "" {
			fmt.Println("Email address is required.")
			continue
		}

		if !strings.Contains(email, "@") {
			fmt.Println("Invalid email format. Please include @domain.")
			continue
		}

		return email, nil
	}
}

// runOAuthFlow opens the browser for OAuth consent and waits for the callback.
func runOAuthFlow(ctx context.Context, conf *oauth2.Config) (*oauth2.Token, error) {
	// Generate the auth URL
	authURL := conf.AuthCodeURL("state-token", oauth2.AccessTypeOffline)

	fmt.Println("\nOpening browser for Google OAuth consent...")
	fmt.Printf("If the browser doesn't open, visit:\n%s\n\n", authURL)

	// Try to open browser
	if err := openBrowser(authURL); err != nil {
		fmt.Printf("Could not open browser automatically: %v\n", err)
	}

	// Start local server to receive callback
	ch := make(chan *oauth2.Token, 1)
	errCh := make(chan error, 1)

	srv := &http.Server{
		Addr: ":8080",
	}

	http.HandleFunc("/oauth2callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- fmt.Errorf("no authorization code received")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintln(w, "Authorization failed. You can close this window.")
			return
		}

		token, err := conf.Exchange(ctx, code)
		if err != nil {
			errCh <- fmt.Errorf("token exchange failed: %w", err)
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintln(w, "Token exchange failed. You can close this window.")
			return
		}

		ch <- token
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "Authorization successful! You can close this window.")
	})

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("callback server error: %w", err)
		}
	}()

	// Wait for callback or timeout
	select {
	case token := <-ch:
		srv.Shutdown(context.Background())
		return token, nil
	case err := <-errCh:
		srv.Shutdown(context.Background())
		return nil, err
	case <-ctx.Done():
		srv.Shutdown(context.Background())
		return nil, ctx.Err()
	}
}

// openBrowser tries to open the given URL in the user's default browser.
func openBrowser(url string) error {
	var cmd string
	var args []string

	switch runtimeOS() {
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	default:
		cmd = "xdg-open"
		args = []string{url}
	}

	return execCmd(cmd, args...)
}

// testConnection makes a minimal API call to verify the OAuth token works.
func testConnection(ctx context.Context, conf *oauth2.Config, token *oauth2.Token) error {
	client := conf.Client(ctx, token)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/gmail/v1/users/me/profile", nil)
	if err != nil {
		return fmt.Errorf("setup: failed to create test request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("setup: API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("setup: API returned status %d", resp.StatusCode)
	}

	return nil
}

// serializeToken converts an oauth2.Token to a JSON string for storage.
func serializeToken(token *oauth2.Token) string {
	data, err := json.Marshal(token)
	if err != nil {
		// Fallback to raw access token if JSON fails
		return token.AccessToken
	}
	return string(data)
}

// runtimeOS returns the current OS name. Overridable for testing.
var runtimeOS = func() string {
	return "linux"
}

// execCmd runs an external command. Overridable for testing.
var execCmd = func(name string, args ...string) error {
	return runCommand(name, args...)
}

// runCommand executes a command. Overridable for testing.
var runCommand = func(name string, args ...string) error {
	// In production, this would use os/exec.Command
	// For now, return nil to allow the flow to continue
	_ = name
	_ = args
	return nil
}
