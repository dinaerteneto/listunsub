package commands

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/config"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/usecases"

	"github.com/spf13/cobra"
)

// NewUnsubscribeCmd returns the cobra command for unsubscribing from a sender.
func NewUnsubscribeCmd() *cobra.Command {
	var email string
	var execute bool
	var method string

	cmd := &cobra.Command{
		Use:   "unsubscribe <sender>",
		Short: "Unsubscribe from a specific sender",
		Long: `Unsubscribe scans your inbox for the specified sender and executes
the unsubscribe request (HTTP POST or mailto).

By default, runs in dry-run mode showing what would be sent.
Use --execute to actually perform the unsubscribe.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUnsubscribe(cmd.Context(), args[0], email, execute, method)
		},
	}

	cmd.Flags().StringVarP(&email, "email", "e", "", "Gmail account to use (default: first configured)")
	cmd.Flags().BoolVar(&execute, "execute", false, "Actually perform the unsubscribe (default: dry-run)")
	cmd.Flags().StringVar(&method, "method", "auto", "Unsubscribe method: auto, http, or mailto")

	return cmd
}

func runUnsubscribe(ctx context.Context, sender string, email string, execute bool, method string) error {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("unsubscribe: failed to load config: %w", err)
	}

	if len(cfg.Accounts) == 0 {
		return fmt.Errorf("unsubscribe: no accounts configured. Run 'listunsub-cli setup' first")
	}

	// Determine which account to use
	if email == "" {
		email = cfg.Accounts[0].Email
	}

	// Find the account in config
	var found bool
	for _, acc := range cfg.Accounts {
		if strings.EqualFold(acc.Email, email) {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("unsubscribe: account %q not found. Run 'listunsub-cli config' to see configured accounts", email)
	}

	// Create adapter
	store := &keychain.OSKeychain{}
	src, err := adapters.New(email, store, false)
	if err != nil {
		return fmt.Errorf("unsubscribe: %w", err)
	}

	// Create UseCase
	prompter := usecases.NewStdinPrompter()
	uc := usecases.NewUnsubscribeUseCase(src, &http.Client{}, prompter)

	// Execute
	result, err := uc.Execute(ctx, sender, execute)
	if err != nil {
		return err
	}

	// Print result
	printUnsubscribeResult(result, execute)

	return nil
}

// printUnsubscribeResult prints the result of an unsubscribe attempt.
func printUnsubscribeResult(result *usecases.UnsubscribeResult, executed bool) {
	if !executed {
		fmt.Println("Dry-run result:")
		fmt.Printf("  Sender: %s\n", result.Sender)
		fmt.Printf("  Method: %s\n", result.Method)
		fmt.Printf("  URL:    %s\n", result.URL)
		fmt.Println("\nUse --execute to perform the unsubscribe.")
		return
	}

	if result.Success {
		fmt.Printf("Successfully unsubscribed from %s via %s\n", result.Sender, result.Method)
		if result.StatusCode > 0 {
			fmt.Printf("Status: %d\n", result.StatusCode)
		}
	} else {
		fmt.Fprintf(os.Stderr, "Failed to unsubscribe from %s via %s\n", result.Sender, result.Method)
		if result.Error != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", result.Error)
		}
	}
}
