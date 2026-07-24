package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/config"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/usecases"

	"github.com/spf13/cobra"
)

// NewListCmd returns the cobra command for listing senders.
func NewListCmd() *cobra.Command {
	var email string
	var showLinks bool
	var verbose bool
	var outputPath string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List senders with unsubscribe support",
		Long: `List scans your connected Gmail inbox, extracts unsubscribe headers,
and displays a table of senders with message counts and one-click support.

If --email is not specified, uses the first configured account.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runList(cmd.Context(), email, showLinks, verbose, outputPath)
		},
	}

	cmd.Flags().StringVarP(&email, "email", "e", "", "Gmail account to scan (default: first configured)")
	cmd.Flags().BoolVar(&showLinks, "show-links", false, "Show unsubscribe URLs/mailto links")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Print scan progress (pages/messages fetched)")
	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "Save results as JSON to the given file path")

	return cmd
}

func runList(ctx context.Context, email string, showLinks bool, verbose bool, outputPath string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("list: failed to load config: %w", err)
	}

	if len(cfg.Accounts) == 0 {
		return fmt.Errorf("list: no accounts configured. Run 'listunsub-cli setup' first")
	}

	if email == "" {
		email = cfg.Accounts[0].Email
	}

	var found bool
	for _, acc := range cfg.Accounts {
		if strings.EqualFold(acc.Email, email) {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("list: account %q not found. Run 'listunsub-cli config' to see configured accounts", email)
	}

	store := &keychain.OSKeychain{}
	src, err := adapters.New(email, store, verbose)
	if err != nil {
		return fmt.Errorf("list: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Scanning inbox for %s...\n", email)

	uc := usecases.NewListUseCase(src, cfg.TargetSenders)
	summaries, err := uc.Execute(ctx, nil)
	if err != nil {
		return fmt.Errorf("list: failed to process inbox: %w", err)
	}

	if len(summaries) == 0 {
		fmt.Println("No unsubscribe-capable senders found.")
		return nil
	}

	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].MessageCount > summaries[j].MessageCount
	})

	printTable(summaries, showLinks)

	if outputPath != "" {
		if err := writeJSON(outputPath, summaries); err != nil {
			return fmt.Errorf("list: failed to write output file: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Saved %d senders to %s\n", len(summaries), outputPath)
	}

	return nil
}

// writeJSON marshals the summaries as indented JSON and writes them to path.
func writeJSON(path string, summaries []usecases.SubscriberSummary) error {
	data, err := json.MarshalIndent(summaries, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// printTable outputs the summaries as a formatted table.
func printTable(summaries []usecases.SubscriberSummary, showLinks bool) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Sender\tMessages\tOne-Click")
	fmt.Fprintln(w, "------\t--------\t---------")

	for _, s := range summaries {
		oneClick := "No"
		if s.SupportsOneClick {
			oneClick = "Yes"
		}
		fmt.Fprintf(w, "%s\t%d\t%s\n", s.Sender, s.MessageCount, oneClick)
	}

	if showLinks {
		fmt.Fprintln(w, "\nUnsubscribe Links:")
		fmt.Fprintln(w, "--------------------")
		// Note: showLinks now requires re-fetching headers for URLs
		// This is a limitation of the current refactoring
		fmt.Fprintln(w, "(Use --verbose to see full headers during scan)")
	}

	w.Flush()
}
