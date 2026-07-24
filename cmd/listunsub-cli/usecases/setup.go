package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/config"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"

	"golang.org/x/oauth2"
)

// SetupDeps holds the dependencies for SetupUseCase.
type SetupDeps struct {
	OAuthConfig   *oauth2.Config
	KeychainStore keychain.Store
	BrowserOpener func(url string) error
	HTTPClient    *http.Client
}

// SetupUseCase orchestrates the account setup flow.
type SetupUseCase struct {
	deps SetupDeps
}

// NewSetupUseCase creates a new SetupUseCase with the given dependencies.
func NewSetupUseCase(deps SetupDeps) *SetupUseCase {
	return &SetupUseCase{deps: deps}
}

// Execute runs the full setup flow: OAuth → test connection → save credentials → save config.
func (s *SetupUseCase) Execute(ctx context.Context, email string, token *oauth2.Token) error {
	// Test connection
	if err := s.testConnection(ctx, token); err != nil {
		return fmt.Errorf("setup: connection test failed: %w", err)
	}

	// Store token in keychain
	if err := s.deps.KeychainStore.Set(email, serializeToken(token)); err != nil {
		return fmt.Errorf("setup: failed to store credential: %w", err)
	}

	// Save config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("setup: failed to load config: %w", err)
	}

	// Check if account already exists
	for _, acc := range cfg.Accounts {
		if acc.Email == email {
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

	return nil
}

// testConnection makes a minimal API call to verify the OAuth token works.
func (s *SetupUseCase) testConnection(ctx context.Context, token *oauth2.Token) error {
	client := s.deps.OAuthConfig.Client(ctx, token)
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
	data, err := jsonMarshal(token)
	if err != nil {
		return token.AccessToken
	}
	return string(data)
}

// jsonMarshal is overridable for testing.
var jsonMarshal = json.Marshal
