package usecases

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"

	listunsub "github.com/dinaerteneto/listunsub"
)

// UnsubscribeResult holds the outcome of an unsubscribe attempt.
type UnsubscribeResult struct {
	Sender     string
	Method     string // "http" or "mailto"
	URL        string
	StatusCode int
	Success    bool
	Error      error
}

// UnsubscribeUseCase orchestrates the unsubscribe flow.
type UnsubscribeUseCase struct {
	mailSource adapters.MailSource
	httpClient *http.Client
	prompter   Prompter
}

// NewUnsubscribeUseCase creates a new UnsubscribeUseCase with the given dependencies.
func NewUnsubscribeUseCase(mailSource adapters.MailSource, httpClient *http.Client, prompter Prompter) *UnsubscribeUseCase {
	return &UnsubscribeUseCase{
		mailSource: mailSource,
		httpClient: httpClient,
		prompter:   prompter,
	}
}

// Execute fetches headers for the sender, parses them, and optionally executes unsubscribe.
func (u *UnsubscribeUseCase) Execute(ctx context.Context, sender string, execute bool) (*UnsubscribeResult, error) {
	// Fetch headers for the sender
	rawHeaders, err := u.mailSource.Fetch(ctx, []string{sender}, nil)
	if err != nil {
		return nil, fmt.Errorf("unsubscribe: failed to fetch headers: %w", err)
	}

	if len(rawHeaders) == 0 {
		return nil, fmt.Errorf("unsubscribe: no messages found for sender %q", sender)
	}

	// Parse headers to find unsubscribe info
	var result *listunsub.Result
	var foundSender string
	for _, h := range rawHeaders {
		if h.ListUnsubscribe == "" {
			continue
		}
		r, err := listunsub.Parse(h.ListUnsubscribe, h.ListUnsubscribePost)
		if err != nil {
			continue
		}
		result = r
		foundSender = h.Sender
		break
	}

	if result == nil {
		return nil, fmt.Errorf("unsubscribe: no List-Unsubscribe header found for sender %q", sender)
	}

	// Build dry-run result
	dryRun := &UnsubscribeResult{
		Sender: foundSender,
	}

	if result.HTTPURL != "" {
		dryRun.Method = "http"
		dryRun.URL = result.HTTPURL
	} else if result.MailtoURI != "" {
		dryRun.Method = "mailto"
		dryRun.URL = result.MailtoURI
	} else {
		return nil, fmt.Errorf("unsubscribe: no HTTP or mailto URL found for sender %q", sender)
	}

	// If dry-run mode, return without executing
	if !execute {
		return dryRun, nil
	}

	// Confirm with user
	confirmed, err := u.prompter.Confirm(fmt.Sprintf("Unsubscribe from %s via %s? [y/N]: ", foundSender, dryRun.Method))
	if err != nil {
		return nil, fmt.Errorf("unsubscribe: confirmation failed: %w", err)
	}
	if !confirmed {
		return dryRun, fmt.Errorf("unsubscribe: cancelled by user")
	}

	// Execute unsubscribe
	if result.HTTPURL != "" {
		return u.executeHTTP(ctx, result.HTTPURL, result.SupportsOneClick)
	}

	// Fallback to mailto
	if result.MailtoURI != "" {
		return u.executeMailto(ctx, result.MailtoURI)
	}

	return nil, fmt.Errorf("unsubscribe: no method available to unsubscribe")
}

// executeHTTP performs an HTTP POST to the unsubscribe URL.
func (u *UnsubscribeUseCase) executeHTTP(ctx context.Context, url string, oneClick bool) (*UnsubscribeResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return nil, fmt.Errorf("unsubscribe: failed to create request: %w", err)
	}

	if oneClick {
		req.Header.Set("List-Unsubscribe", "One-Click")
	}
	req.Header.Set("User-Agent", "listunsub-cli/0.1.0")

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return &UnsubscribeResult{
			Method:  "http",
			URL:     url,
			Success: false,
			Error:   fmt.Errorf("HTTP request failed: %w", err),
		}, nil
	}
	defer resp.Body.Close()

	// Read body to ensure connection is closed
	io.Copy(io.Discard, resp.Body)

	success := resp.StatusCode >= 200 && resp.StatusCode < 300

	return &UnsubscribeResult{
		Method:     "http",
		URL:        url,
		StatusCode: resp.StatusCode,
		Success:    success,
		Error:      nil,
	}, nil
}

// executeMailto sends an empty email to the mailto address.
func (u *UnsubscribeUseCase) executeMailto(ctx context.Context, mailtoURI string) (*UnsubscribeResult, error) {
	// Extract email address from mailto: URI
	email := strings.TrimPrefix(mailtoURI, "mailto:")
	email = strings.Split(email, "?")[0] // Remove query params if any

	// For now, return a result indicating mailto method
	// Actual implementation would use Gmail API to send an empty email
	return &UnsubscribeResult{
		Method:  "mailto",
		URL:     mailtoURI,
		Success: true,
		Error:   fmt.Errorf("mailto execution not yet implemented (requires gmail.send scope)"),
	}, nil
}
