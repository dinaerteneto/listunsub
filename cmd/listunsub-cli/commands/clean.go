package commands

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/config"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"
	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/usecases"

	"github.com/spf13/cobra"
)

// NewCleanCmd returns the cobra command for cleaning emails from senders.
func NewCleanCmd() *cobra.Command {
	var email string
	var execute bool
	var fromJSON string
	var fromLatestRun bool
	var yes bool

	cmd := &cobra.Command{
		Use:   "clean",
		Short: "Move emails from specified senders to trash",
		Long: `Clean scans your inbox for messages from specified senders and moves them to trash.

By default, runs in dry-run mode showing what would be trashed.
Use --execute to actually perform the cleanup.

Batch mode: use --from-json or --from-latest-run to clean messages from
multiple senders saved by the 'list' command.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBatchClean(cmd.Context(), email, execute, fromJSON, fromLatestRun, yes)
		},
	}

	cmd.Flags().StringVarP(&email, "email", "e", "", "Gmail account to use (default: first configured)")
	cmd.Flags().BoolVar(&execute, "execute", false, "Actually move messages to trash (default: dry-run)")
	cmd.Flags().StringVar(&fromJSON, "from-json", "", "Read senders from a JSON file (page-NNN.json)")
	cmd.Flags().BoolVar(&fromLatestRun, "from-latest-run", false, "Read all senders from the latest run directory")
	cmd.Flags().BoolVar(&yes, "yes", false, "Skip confirmation prompts (batch mode)")

	return cmd
}

// runBatchClean handles batch cleanup from JSON files.
func runBatchClean(ctx context.Context, email string, execute bool, fromJSON string, fromLatestRun bool, yes bool) error {
	// Load senders from JSON
	summaries, err := loadSendersFromJSON(fromJSON, fromLatestRun)
	if err != nil {
		return err
	}

	if len(summaries) == 0 {
		return fmt.Errorf("clean: no senders found in JSON files")
	}

	fmt.Printf("Cleaning emails from %d senders...\n\n", len(summaries))

	// Setup adapter and usecase
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("clean: failed to load config: %w", err)
	}

	if len(cfg.Accounts) == 0 {
		return fmt.Errorf("clean: no accounts configured. Run 'listunsub-cli setup' first")
	}

	if email == "" {
		email = cfg.Accounts[0].Email
	}

	store := &keychain.OSKeychain{}
	src, err := adapters.New(email, store, false)
	if err != nil {
		return fmt.Errorf("clean: %w", err)
	}

	// Check if adapter supports modification
	modifier, ok := src.(adapters.MessageModifier)
	if !ok {
		return fmt.Errorf("clean: adapter for %s does not support message modification", email)
	}

	uc := usecases.NewCleanUseCase(src, modifier)

	// Rate limiting
	sem := make(chan struct{}, 5)
	delay := 200 * time.Millisecond

	var mu sync.Mutex
	var succeeded, failed, skipped int
	var wg sync.WaitGroup

	for i, s := range summaries {
		wg.Add(1)
		sem <- struct{}{}

		go func(idx int, sender string) {
			defer wg.Done()
			defer func() { <-sem }()
			time.Sleep(delay)

			if !yes {
				prompter := usecases.NewStdinPrompter()
				confirmed, err := prompter.Confirm(fmt.Sprintf("Clean all emails from %s? [y/N]: ", sender))
				if err != nil {
					fmt.Printf("  [%d/%d] %-20s ✗ confirmation failed\n", idx+1, len(summaries), truncateSender(sender, 20))
					mu.Lock()
					failed++
					mu.Unlock()
					return
				}
				if !confirmed {
					fmt.Printf("  [%d/%d] %-20s ⊘ skipped\n", idx+1, len(summaries), truncateSender(sender, 20))
					mu.Lock()
					skipped++
					mu.Unlock()
					return
				}
			}

			results, err := uc.Execute(ctx, sender, execute)
			if err != nil {
				fmt.Printf("  [%d/%d] %-20s ✗ %v\n", idx+1, len(summaries), truncateSender(sender, 20), err)
				mu.Lock()
				failed++
				mu.Unlock()
				return
			}

			if results == nil {
				fmt.Printf("  [%d/%d] %-20s ⊘ no messages found\n", idx+1, len(summaries), truncateSender(sender, 20))
				mu.Lock()
				skipped++
				mu.Unlock()
				return
			}

			count := len(results)
			if execute {
				successCount := 0
				for _, r := range results {
					if r.Success {
						successCount++
					}
				}
				fmt.Printf("  [%d/%d] %-20s ✓ %d/%d trashed\n", idx+1, len(summaries), truncateSender(sender, 20), successCount, count)
				mu.Lock()
				succeeded++
				mu.Unlock()
			} else {
				fmt.Printf("  [%d/%d] %-20s ~ %d messages would be trashed\n", idx+1, len(summaries), truncateSender(sender, 20), count)
				mu.Lock()
				succeeded++
				mu.Unlock()
			}
		}(i, s.Sender)
	}

	wg.Wait()

	fmt.Printf("\nDone: %d succeeded, %d failed, %d skipped\n", succeeded, failed, skipped)
	return nil
}
