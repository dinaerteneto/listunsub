package commands

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/config"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"

	"github.com/spf13/cobra"
)

// keychainStore is the keychain.Store used for credential management.
// Overridable for testing.
var keychainStore keychain.Store = &keychain.OSKeychain{}

// NewConfigCmd returns the cobra parent command for account management.
func NewConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage connected accounts",
		Long:  `Manage connected email accounts: list configured accounts or remove them.`,
	}

	cmd.AddCommand(newConfigListCmd())
	cmd.AddCommand(newConfigRemoveCmd())

	return cmd
}

func newConfigListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List connected accounts",
		Long:  `Show all email accounts currently connected to listunsub-cli.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runConfigList()
		},
	}
}

func newConfigRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <email>",
		Short: "Remove a connected account",
		Long:  `Remove an account's configuration and stored credentials.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runConfigRemove(args[0])
		},
	}
}

func runConfigList() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: failed to load config: %w", err)
	}

	if len(cfg.Accounts) == 0 {
		fmt.Println("No accounts configured. Run 'listunsub-cli setup' to connect an account.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Email\tProvider")
	fmt.Fprintln(w, "-----\t--------")

	for _, acc := range cfg.Accounts {
		fmt.Fprintf(w, "%s\t%s\n", acc.Email, acc.Provider)
	}

	w.Flush()
	fmt.Printf("\n%d account(s) configured.\n", len(cfg.Accounts))

	return nil
}

func runConfigRemove(email string) error {
	if !strings.Contains(email, "@") {
		return fmt.Errorf("config: invalid email format: %q", email)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: failed to load config: %w", err)
	}

	// Find and remove the account
	found := false
	var remaining []config.Account
	for _, acc := range cfg.Accounts {
		if strings.EqualFold(acc.Email, email) {
			found = true
			continue
		}
		remaining = append(remaining, acc)
	}

	if !found {
		return fmt.Errorf("config: account %q not found. Run 'listunsub-cli config list' to see configured accounts", email)
	}

	// Remove credential from keychain
	if err := keychainStore.Remove(email); err != nil {
		// Log warning but continue — config should still be cleaned up
		fmt.Fprintf(os.Stderr, "Warning: failed to remove credential from keychain: %v\n", err)
	}

	// Save updated config
	cfg.Accounts = remaining
	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("config: failed to save config: %w", err)
	}

	fmt.Printf("Account %s removed successfully.\n", email)
	return nil
}
