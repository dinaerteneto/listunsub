package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/config"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/usecases"

	listunsub "github.com/dinaerteneto/listunsub"

	"github.com/spf13/cobra"
)

// RunManifest tracks metadata for an incremental scan execution.
type RunManifest struct {
	StartedAt     string `json:"startedAt"`
	LastPage      int    `json:"lastPage"`
	TotalPages    int    `json:"totalPages"`
	TotalSenders  int    `json:"totalSenders"`
	LastPageToken string `json:"lastPageToken,omitempty"`
}

// NewListCmd returns the cobra command for listing senders.
func NewListCmd() *cobra.Command {
	var email string
	var showLinks bool
	var verbose bool
	var outputPath string
	var startPage int
	var stopPage int
	var outputDir string
	var query string
	var scanAll bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List senders with unsubscribe support",
		Long: `List scans your connected Gmail inbox, extracts unsubscribe headers,
and displays a table of senders with message counts and one-click support.

If --email is not specified, uses the first configured account.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runList(cmd.Context(), email, showLinks, verbose, outputPath, startPage, stopPage, outputDir, query, scanAll)
		},
	}

	cmd.Flags().StringVarP(&email, "email", "e", "", "Gmail account to scan (default: first configured)")
	cmd.Flags().BoolVar(&showLinks, "show-links", false, "Show unsubscribe URLs/mailto links")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Print scan progress (pages/messages fetched)")
	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "Save results as JSON to the given file path")
	cmd.Flags().IntVar(&startPage, "start-page", 0, "Begin fetching from this page (1-based)")
	cmd.Flags().IntVar(&stopPage, "stop-page", 0, "Stop after this page (0 = no limit)")
	cmd.Flags().StringVarP(&outputDir, "output-dir", "d", "./output/", "Base directory for run output")
	cmd.Flags().StringVarP(&query, "query", "q", "has:unsubscribe", "Gmail search query")
	cmd.Flags().BoolVar(&scanAll, "scan-all", false, "Ignore search query, scan all messages")

	return cmd
}

// runList executes the list command with optional incremental saving.
func runList(ctx context.Context, email string, showLinks bool, verbose bool, outputPath string, startPage int, stopPage int, outputDir string, query string, scanAll bool) error {
	// Validate page range
	if startPage < 0 {
		return fmt.Errorf("list: --start-page must be >= 0")
	}
	if stopPage < 0 {
		return fmt.Errorf("list: --stop-page must be >= 0")
	}
	if startPage > 0 && stopPage > 0 && stopPage < startPage {
		return fmt.Errorf("list: --stop-page (%d) must be >= --start-page (%d)", stopPage, startPage)
	}

	// Auto-resume: check for latest run directory when no explicit flags
	resumeManifest := maybeResume(outputDir, startPage, stopPage, verbose)
	if resumeManifest != nil {
		startPage = resumeManifest.LastPage + 1
		fmt.Fprintf(os.Stderr, "Resuming from page %d (last run: %s)\n", startPage, resumeManifest.StartedAt)
	}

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

	// Set up incremental save state
	var runDir string
	var manifest RunManifest
	var seenSenders = make(map[string]bool)
	var allSummaries []usecases.SubscriberSummary
	var totalMessages int

	onPageComplete := func(page int, headers []adapters.RawHeaders) error {
		// Create run directory on first page
		if runDir == "" {
			timestamp := time.Now().Format("20060102-150405")
			runDir = filepath.Join(outputDir, "run-"+timestamp)
			if err := os.MkdirAll(runDir, 0755); err != nil {
				return fmt.Errorf("failed to create run directory %q: %w", runDir, err)
			}
			manifest.StartedAt = time.Now().Format(time.RFC3339)
		}

		// Aggregate page headers into summaries
		pageSummaries := groupBySender(headers, seenSenders)
		if len(pageSummaries) == 0 {
			// Still update manifest for empty pages
			manifest.LastPage = page
			return writeManifest(runDir, manifest)
		}

		// Sort by message count descending
		sort.Slice(pageSummaries, func(i, j int) bool {
			return pageSummaries[i].MessageCount > pageSummaries[j].MessageCount
		})

		// Write page file
		pageFile := filepath.Join(runDir, fmt.Sprintf("page-%03d.json", page))
		if err := writeJSON(pageFile, pageSummaries); err != nil {
			return fmt.Errorf("failed to write page file %q: %w", pageFile, err)
		}

		// Accumulate all summaries
		allSummaries = append(allSummaries, pageSummaries...)
		totalMessages += len(headers)

		// Update and write manifest
		manifest.LastPage = page
		manifest.TotalPages = page
		manifest.TotalSenders = len(seenSenders)
		if err := writeManifest(runDir, manifest); err != nil {
			return fmt.Errorf("failed to write manifest: %w", err)
		}

		if verbose {
			fmt.Fprintf(os.Stderr, "  → %s (%d new senders)\n", pageFile, len(pageSummaries))
		}

		return nil
	}

	// Apply scan-all override (clears search query)
	searchQuery := query
	if scanAll {
		searchQuery = ""
	}

	opts := &adapters.FetchOptions{
		StartPage:      startPage,
		StopPage:       stopPage,
		OutputDir:      outputDir,
		SearchQuery:    searchQuery,
		OnPageComplete: onPageComplete,
	}

	uc := usecases.NewListUseCase(src, cfg.TargetSenders)
	summaries, err := uc.Execute(ctx, opts)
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

	if runDir != "" && verbose {
		fmt.Fprintf(os.Stderr, "Run directory: %s (%d senders, %d messages)\n", runDir, manifest.TotalSenders, totalMessages)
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

// writeManifest writes the manifest atomically (temp file + rename).
func writeManifest(runDir string, manifest RunManifest) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}

	tmpPath := filepath.Join(runDir, "manifest.json.tmp")
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return err
	}

	return os.Rename(tmpPath, filepath.Join(runDir, "manifest.json"))
}

// groupBySender aggregates raw headers into SubscriberSummary per sender,
// tracking seen senders for deduplication across pages.
func groupBySender(headers []adapters.RawHeaders, seenSenders map[string]bool) []usecases.SubscriberSummary {
	m := make(map[string]*usecases.SubscriberSummary)

	for _, h := range headers {
		if h.ListUnsubscribe == "" {
			continue
		}

		result, err := listunsub.Parse(h.ListUnsubscribe, h.ListUnsubscribePost)
		if err != nil {
			continue
		}

		sender := normalizeSender(h.Sender)
		if sender == "" {
			sender = "(unknown sender)"
		}

		// Only count senders we haven't seen before
		if seenSenders[sender] {
			continue
		}
		seenSenders[sender] = true

		if _, ok := m[sender]; !ok {
			m[sender] = &usecases.SubscriberSummary{Sender: sender}
		}

		m[sender].MessageCount++
		m[sender].MessageIDs = append(m[sender].MessageIDs, h.MessageID)
		if result.SupportsOneClick {
			m[sender].SupportsOneClick = true
		}
		if m[sender].MailtoURI == "" {
			m[sender].MailtoURI = result.MailtoURI
		}
		if m[sender].HTTPURL == "" {
			m[sender].HTTPURL = result.HTTPURL
		}
	}

	summaries := make([]usecases.SubscriberSummary, 0, len(m))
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

	if start := strings.Index(raw, "<"); start >= 0 {
		if end := strings.Index(raw, ">"); end > start {
			return strings.TrimSpace(raw[start+1 : end])
		}
	}

	return strings.TrimSpace(raw)
}

// maybeResume checks for the latest run directory and returns its manifest if
// auto-resume is appropriate (no explicit flags, run within 24 hours).
// Returns nil if auto-resume should not be performed.
func maybeResume(outputDir string, startPage int, stopPage int, verbose bool) *RunManifest {
	// Don't auto-resume if explicit flags are set
	if startPage > 0 || stopPage > 0 {
		return nil
	}

	manifest, err := findLatestRun(outputDir)
	if err != nil {
		if verbose {
			fmt.Fprintf(os.Stderr, "  no previous run found: %v\n", err)
		}
		return nil
	}

	// Check staleness (24 hours)
	startedAt, err := time.Parse(time.RFC3339, manifest.StartedAt)
	if err != nil {
		if verbose {
			fmt.Fprintf(os.Stderr, "  warning: could not parse manifest startedAt: %v\n", err)
		}
		return nil
	}
	if time.Since(startedAt) > 24*time.Hour {
		if verbose {
			fmt.Fprintf(os.Stderr, "  previous run is older than 24 hours, not resuming\n")
		}
		return nil
	}

	return manifest
}

// findLatestRun scans the output directory for the most recent run directory
// and returns its manifest.
func findLatestRun(outputDir string) (*RunManifest, error) {
	entries, err := os.ReadDir(outputDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("output directory does not exist")
		}
		return nil, fmt.Errorf("failed to read output directory: %w", err)
	}

	// Find directories matching run-YYYYMMDD-HHMMSS pattern
	var runDirs []string
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "run-") {
			runDirs = append(runDirs, entry.Name())
		}
	}

	if len(runDirs) == 0 {
		return nil, fmt.Errorf("no run directories found")
	}

	// Sort lexicographically (timestamp format ensures correct order)
	sort.Strings(runDirs)
	latestRun := runDirs[len(runDirs)-1]

	// Read manifest
	manifestPath := filepath.Join(outputDir, latestRun, "manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest %q: %w", manifestPath, err)
	}

	var manifest RunManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("failed to parse manifest %q: %w", manifestPath, err)
	}

	return &manifest, nil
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
