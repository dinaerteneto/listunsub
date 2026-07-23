package commands

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/config"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"

	listunsub "github.com/dinaerteneto/listunsub"

	"github.com/spf13/cobra"
)

// SubscriberSummary holds aggregated unsubscribe info for a single sender.
type SubscriberSummary struct {
	Sender           string
	MessageCount     int
	SupportsOneClick bool
}

// NewListCmd returns the cobra command for listing senders.
func NewListCmd() *cobra.Command {
	var email string
	var showLinks bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List senders with unsubscribe support",
		Long: `List scans your connected Gmail inbox, extracts unsubscribe headers,
and displays a table of senders with message counts and one-click support.

If --email is not specified, uses the first configured account.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runList(cmd.Context(), email, showLinks)
		},
	}

	cmd.Flags().StringVarP(&email, "email", "e", "", "Gmail account to scan (default: first configured)")
	cmd.Flags().BoolVar(&showLinks, "show-links", false, "Show unsubscribe URLs/mailto links")

	return cmd
}

func runList(ctx context.Context, email string, showLinks bool) error {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("list: failed to load config: %w", err)
	}

	if len(cfg.Accounts) == 0 {
		return fmt.Errorf("list: no accounts configured. Run 'listunsub-cli setup' first")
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
		return fmt.Errorf("list: account %q not found. Run 'listunsub-cli config' to see configured accounts", email)
	}

	// Create adapter
	store := &keychain.OSKeychain{}
	src, err := adapters.New(email, store)
	if err != nil {
		return fmt.Errorf("list: %w", err)
	}

	// Fetch headers
	fmt.Fprintf(os.Stderr, "Scanning inbox for %s...\n", email)
	rawHeaders, err := src.Fetch(ctx, cfg.TargetSenders)
	if err != nil {
		return fmt.Errorf("list: failed to fetch headers: %w", err)
	}

	if len(rawHeaders) == 0 {
		fmt.Println("No messages found in inbox.")
		return nil
	}

	// Parse and group by sender
	summaries := groupBySender(rawHeaders)

	if len(summaries) == 0 {
		fmt.Println("No unsubscribe-capable senders found.")
		return nil
	}

	// Sort by message count descending
	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].MessageCount > summaries[j].MessageCount
	})

	// Print table
	printTable(summaries, showLinks, rawHeaders)

	return nil
}

// groupBySender aggregates raw headers into SubscriberSummary per sender.
func groupBySender(headers []adapters.RawHeaders) []SubscriberSummary {
	// Map sender -> summary
	m := make(map[string]*SubscriberSummary)
	// Map sender -> list of raw headers (for --show-links)
	linksMap := make(map[string][]adapters.RawHeaders)

	for _, h := range headers {
		if h.ListUnsubscribe == "" {
			continue
		}

		result, err := listunsub.Parse(h.ListUnsubscribe, h.ListUnsubscribePost)
		if err != nil {
			// Skip messages with unparseable headers
			continue
		}

		sender := normalizeSender(h.Sender)
		if sender == "" {
			sender = "(unknown sender)"
		}

		if _, ok := m[sender]; !ok {
			m[sender] = &SubscriberSummary{Sender: sender}
		}

		m[sender].MessageCount++
		if result.SupportsOneClick {
			m[sender].SupportsOneClick = true
		}

		linksMap[sender] = append(linksMap[sender], h)
	}

	summaries := make([]SubscriberSummary, 0, len(m))
	for _, s := range m {
		summaries = append(summaries, *s)
	}

	return summaries
}

// normalizeSender extracts a clean sender name from the raw "From" header.
func normalizeSender(raw string) string {
	if raw == "" {
		return ""
	}

	// Try to extract email from "Name <email@domain.com>" format
	if start := strings.Index(raw, "<"); start >= 0 {
		if end := strings.Index(raw, ">"); end > start {
			return strings.TrimSpace(raw[start+1 : end])
		}
	}

	return strings.TrimSpace(raw)
}

// printTable outputs the summaries as a formatted table.
func printTable(summaries []SubscriberSummary, showLinks bool, allHeaders []adapters.RawHeaders) {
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
		seen := make(map[string]bool)
		for _, h := range allHeaders {
			if h.ListUnsubscribe == "" {
				continue
			}
			if seen[h.ListUnsubscribe] {
				continue
			}
			seen[h.ListUnsubscribe] = true
			fmt.Fprintf(w, "%s\n", h.ListUnsubscribe)
		}
	}

	w.Flush()
}
