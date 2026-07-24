package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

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
	var fromJSON string
	var fromLatestRun bool
	var yes bool

	cmd := &cobra.Command{
		Use:   "unsubscribe [sender]",
		Short: "Unsubscribe from a specific sender or batch unsubscribe from JSON files",
		Long: `Unsubscribe scans your inbox for the specified sender and executes
the unsubscribe request (HTTP POST or mailto).

By default, runs in dry-run mode showing what would be sent.
Use --execute to actually perform the unsubscribe.

Batch mode: use --from-json or --from-latest-run to unsubscribe from
multiple senders saved by the 'list' command.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Determine mode: batch or single
			if fromJSON != "" || fromLatestRun {
				return runBatchUnsubscribe(cmd.Context(), email, execute, method, fromJSON, fromLatestRun, yes)
			}
			if len(args) == 0 {
				return fmt.Errorf("unsubscribe: requires a sender argument, or use --from-json/--from-latest-run for batch mode")
			}
			return runUnsubscribe(cmd.Context(), args[0], email, execute, method)
		},
	}

	cmd.Flags().StringVarP(&email, "email", "e", "", "Gmail account to use (default: first configured)")
	cmd.Flags().BoolVar(&execute, "execute", false, "Actually perform the unsubscribe (default: dry-run)")
	cmd.Flags().StringVar(&method, "method", "auto", "Unsubscribe method: auto, http, or mailto")
	cmd.Flags().StringVar(&fromJSON, "from-json", "", "Read senders from a JSON file (page-NNN.json)")
	cmd.Flags().BoolVar(&fromLatestRun, "from-latest-run", false, "Read all senders from the latest run directory")
	cmd.Flags().BoolVar(&yes, "yes", false, "Skip confirmation prompts (batch mode)")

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

// runBatchUnsubscribe handles batch unsubscribe from JSON files.
func runBatchUnsubscribe(ctx context.Context, email string, execute bool, method string, fromJSON string, fromLatestRun bool, yes bool) error {
	// Load senders from JSON
	summaries, err := loadSendersFromJSON(fromJSON, fromLatestRun)
	if err != nil {
		return err
	}

	if len(summaries) == 0 {
		return fmt.Errorf("unsubscribe: no senders found in JSON files")
	}

	fmt.Printf("Unsubscribing from %d senders...\n\n", len(summaries))

	// Rate limiting: semaphore for concurrent requests
	sem := make(chan struct{}, 5) // max 5 concurrent
	delay := 200 * time.Millisecond // delay between requests

	var mu sync.Mutex
	var succeeded, failed, skipped int
	var wg sync.WaitGroup

	for i, s := range summaries {
		wg.Add(1)
		sem <- struct{}{} // acquire semaphore

		go func(idx int, sender usecases.SubscriberSummary) {
			defer wg.Done()
			defer func() { <-sem }() // release semaphore
			time.Sleep(delay)

			result, err := executeUnsubscribe(ctx, sender, execute, method, yes)
			if err != nil {
				fmt.Printf("  [%d/%d] %-20s ✗ %v\n", idx+1, len(summaries), truncateSender(sender.Sender, 20), err)
				mu.Lock()
				failed++
				mu.Unlock()
				return
			}

			if result == nil {
				mu.Lock()
				skipped++
				mu.Unlock()
				return
			}

			if result.Success {
				fmt.Printf("  [%d/%d] %-20s ✓ %s (%d)\n", idx+1, len(summaries), truncateSender(sender.Sender, 20), result.Method, result.StatusCode)
				mu.Lock()
				succeeded++
				mu.Unlock()
			} else {
				fmt.Printf("  [%d/%d] %-20s ✗ %s: %v\n", idx+1, len(summaries), truncateSender(sender.Sender, 20), result.Method, result.Error)
				mu.Lock()
				failed++
				mu.Unlock()
			}
		}(i, s)
	}

	// Wait for all goroutines to finish
	wg.Wait()

	fmt.Printf("\nDone: %d succeeded, %d failed, %d skipped\n", succeeded, failed, skipped)
	return nil
}

// loadSendersFromJSON loads senders from a JSON file or the latest run directory.
func loadSendersFromJSON(fromJSON string, fromLatestRun bool) ([]usecases.SubscriberSummary, error) {
	var files []string

	if fromJSON != "" {
		if _, err := os.Stat(fromJSON); os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s. Run './listunsub-cli list' first to generate JSON files", fromJSON)
		}
		files = append(files, fromJSON)
	}

	if fromLatestRun {
		// Find latest run directory
		entries, err := os.ReadDir("./output")
		if err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("output directory not found. Run './listunsub-cli list' first to scan your inbox")
			}
			return nil, fmt.Errorf("failed to read output directory: %w", err)
		}

		var runDirs []string
		for _, entry := range entries {
			if entry.IsDir() && strings.HasPrefix(entry.Name(), "run-") {
				runDirs = append(runDirs, entry.Name())
			}
		}

		if len(runDirs) == 0 {
			return nil, fmt.Errorf("no run directories found in ./output/. Run './listunsub-cli list' first to scan your inbox")
		}

		// Sort lexicographically (timestamp format ensures correct order)
		// Simple bubble sort for small arrays
		for i := 0; i < len(runDirs); i++ {
			for j := i + 1; j < len(runDirs); j++ {
				if runDirs[i] > runDirs[j] {
					runDirs[i], runDirs[j] = runDirs[j], runDirs[i]
				}
			}
		}
		latestRun := runDirs[len(runDirs)-1]
		runDir := filepath.Join("./output", latestRun)

		// Find all page-*.json files
		pageEntries, err := os.ReadDir(runDir)
		if err != nil {
			return nil, fmt.Errorf("failed to read run directory %s: %w", runDir, err)
		}
		for _, entry := range pageEntries {
			if strings.HasPrefix(entry.Name(), "page-") && strings.HasSuffix(entry.Name(), ".json") {
				files = append(files, filepath.Join(runDir, entry.Name()))
			}
		}
	}

	// Load and deduplicate senders
	seen := make(map[string]bool)
	var summaries []usecases.SubscriberSummary

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", file, err)
		}

		var page []usecases.SubscriberSummary
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", file, err)
		}

		for _, s := range page {
			if !seen[s.Sender] {
				seen[s.Sender] = true
				summaries = append(summaries, s)
			}
		}
	}

	return summaries, nil
}

// executeUnsubscribe performs unsubscribe for a single sender from summary data.
func executeUnsubscribe(ctx context.Context, sender usecases.SubscriberSummary, execute bool, method string, yes bool) (*usecases.UnsubscribeResult, error) {
	if !execute {
		return &usecases.UnsubscribeResult{
			Sender: sender.Sender,
			Method: determineMethod(sender, method),
			URL:    sender.HTTPURL,
		}, nil
	}

	if !yes {
		prompter := usecases.NewStdinPrompter()
		confirmed, err := prompter.Confirm(fmt.Sprintf("Unsubscribe from %s via %s? [y/N]: ", sender.Sender, determineMethod(sender, method)))
		if err != nil {
			return nil, fmt.Errorf("confirmation failed: %w", err)
		}
		if !confirmed {
			return nil, nil // skipped
		}
	}

	// Execute HTTP unsubscribe
	if sender.HTTPURL != "" {
		return executeHTTPUnsubscribe(ctx, sender.HTTPURL, sender.SupportsOneClick)
	}

	// Mailto not yet implemented
	if sender.MailtoURI != "" {
		return &usecases.UnsubscribeResult{
			Sender:  sender.Sender,
			Method:  "mailto",
			URL:     sender.MailtoURI,
			Success: false,
			Error:   fmt.Errorf("mailto execution not yet implemented (requires gmail.send scope)"),
		}, nil
	}

	return nil, fmt.Errorf("no unsubscribe URL available")
}

// executeHTTPUnsubscribe performs an HTTP POST to the unsubscribe URL with rate limiting.
func executeHTTPUnsubscribe(ctx context.Context, url string, oneClick bool) (*usecases.UnsubscribeResult, error) {
	maxRetries := 3
	baseDelay := 2 * time.Second

	for attempt := 0; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
		if err != nil {
			return &usecases.UnsubscribeResult{
				Method:  "http",
				URL:     url,
				Success: false,
				Error:   fmt.Errorf("failed to create request: %w", err),
			}, nil
		}

		if oneClick {
			req.Header.Set("List-Unsubscribe", "One-Click")
		}
		req.Header.Set("User-Agent", "listunsub-cli/0.5.0")

		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return &usecases.UnsubscribeResult{
				Method:  "http",
				URL:     url,
				Success: false,
				Error:   fmt.Errorf("HTTP request failed: %w", err),
			}, nil
		}
		defer resp.Body.Close()

		// Read body for verification
		body := make([]byte, 4096)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Check for rate limit
		if resp.StatusCode == 429 {
			if attempt < maxRetries {
				delay := baseDelay * (1 << attempt) // exponential backoff
				time.Sleep(delay)
				continue
			}
			return &usecases.UnsubscribeResult{
				Method:     "http",
				URL:        url,
				StatusCode: resp.StatusCode,
				Success:    false,
				Error:      fmt.Errorf("rate limited after %d retries", maxRetries),
			}, nil
		}

		// Check for success (2xx)
		success := resp.StatusCode >= 200 && resp.StatusCode < 300

		// Additional body verification
		if success {
			lowerBody := strings.ToLower(bodyStr)
			if strings.Contains(lowerBody, "error") || strings.Contains(lowerBody, "invalid") || strings.Contains(lowerBody, "not found") {
				success = false
			}
		}

		return &usecases.UnsubscribeResult{
			Method:     "http",
			URL:        url,
			StatusCode: resp.StatusCode,
			Success:    success,
			Error:      nil,
		}, nil
	}

	return &usecases.UnsubscribeResult{
		Method:  "http",
		URL:     url,
		Success: false,
		Error:   fmt.Errorf("max retries exceeded"),
	}, nil
}

// determineMethod returns the unsubscribe method based on sender data and user preference.
func determineMethod(sender usecases.SubscriberSummary, method string) string {
	if method != "auto" {
		return method
	}
	if sender.HTTPURL != "" {
		return "http"
	}
	if sender.MailtoURI != "" {
		return "mailto"
	}
	return "none"
}

// truncateSender truncates a sender string to maxLen characters.
func truncateSender(sender string, maxLen int) string {
	if len(sender) <= maxLen {
		return sender
	}
	return sender[:maxLen-3] + "..."
}
