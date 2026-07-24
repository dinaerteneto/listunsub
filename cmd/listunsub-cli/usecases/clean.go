package usecases

import (
	"context"
	"fmt"
	"strings"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"
)

// CleanResult holds the outcome of a message cleanup attempt.
type CleanResult struct {
	MessageID string
	Subject   string
	Snippet   string
	Success   bool
	Error     error
}

// CleanUseCase orchestrates finding and trashing messages for a sender.
type CleanUseCase struct {
	mailSource adapters.MailSource
	modifier   adapters.MessageModifier
}

// NewCleanUseCase creates a new CleanUseCase.
func NewCleanUseCase(mailSource adapters.MailSource, modifier adapters.MessageModifier) *CleanUseCase {
	return &CleanUseCase{mailSource: mailSource, modifier: modifier}
}

// Execute finds messages for the given sender and optionally moves them to trash.
func (u *CleanUseCase) Execute(ctx context.Context, sender string, execute bool) ([]CleanResult, error) {
	query := senderToQuery(sender)
	
	// Fetch message IDs
	ids, err := u.mailSource.FetchMessageIDs(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("clean: failed to fetch message IDs for %q: %w", sender, err)
	}

	if len(ids) == 0 {
		return nil, nil
	}

	var results []CleanResult
	for _, id := range ids {
		res := CleanResult{
			MessageID: id,
			Success:   !execute,
		}
		results = append(results, res)
	}

	// If execute, trash the messages
	if execute && u.modifier != nil {
		if err := u.modifier.TrashMessages(ctx, ids); err != nil {
			// Mark all as failed if trash fails
			for i := range results {
				results[i].Success = false
				results[i].Error = err
			}
			return results, nil
		}
		for i := range results {
			results[i].Success = true
		}
	}

	return results, nil
}

// senderToQuery converts a sender email to a Gmail search query.
func senderToQuery(sender string) string {
	if strings.Contains(sender, "<") && strings.Contains(sender, ">") {
		start := strings.Index(sender, "<")
		end := strings.Index(sender, ">")
		if start >= 0 && end > start {
			return fmt.Sprintf("from:%s", sender[start+1:end])
		}
	}
	return fmt.Sprintf("from:%s", sender)
}
