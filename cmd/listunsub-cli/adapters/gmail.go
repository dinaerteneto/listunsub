package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

const (
	// GmailScope is the OAuth scope needed to read message headers and search.
	// Note: GmailMetadataScope does not support the 'q' parameter.
	// Users who previously authorized with GmailMetadataScope must re-authorize.
	GmailScope = gmail.GmailReadonlyScope

	// GmailSendScope is the OAuth scope needed to send emails via Gmail API.
	GmailSendScope = "https://www.googleapis.com/auth/gmail.send"

	// GmailModifyScope is the OAuth scope needed to modify messages (e.g., move to trash).
	GmailModifyScope = "https://www.googleapis.com/auth/gmail.modify"

	// gmailMaxResults is the maximum number of messages per page request.
	gmailMaxResults = 100

	// gmailMaxConcurrentGets caps concurrent Messages.Get calls per page to
	// avoid bursting past Gmail's per-user rate limit (250 quota units/sec;
	// each Get costs 5 units, so 100 concurrent requests blow through it).
	gmailMaxConcurrentGets = 10
)

// isRateLimitError checks if an error is a retryable rate limit error.
func isRateLimitError(err error) bool {
	if err == nil {
		return false
	}
	var gErr *googleapi.Error
	if ok := errors.As(err, &gErr); ok {
		if gErr.Code == 429 {
			return true
		}
		if gErr.Code == 403 {
			for _, e := range gErr.Errors {
				if e.Reason == "rateLimitExceeded" {
					return true
				}
			}
			if strings.Contains(gErr.Message, "Quota exceeded") {
				return true
			}
		}
	}
	return false
}

// doWithRetry executes an operation with exponential backoff on rate limit errors.
func doWithRetry[T any](op func() (T, error), maxRetries int, verbose bool) (T, error) {
	var result T
	var err error
	for i := 0; i <= maxRetries; i++ {
		result, err = op()
		if err == nil {
			return result, nil
		}
		if !isRateLimitError(err) {
			return result, err
		}
		wait := time.Duration(1<<uint(i)) * 2 * time.Second // 2s, 4s, 8s...
		if verbose {
			fmt.Fprintf(os.Stderr, "  ⚠ rate limit exceeded, waiting %v before retry (attempt %d/%d)...\n", wait, i+1, maxRetries)
		}
		time.Sleep(wait)
	}
	return result, err
}

// GmailAdapter implements MailSource using the Gmail REST API with OAuth2.
type GmailAdapter struct {
	email   string
	store   keychain.Store
	verbose bool
}

// NewGmailAdapter creates a new GmailAdapter with the given email and keychain store.
func NewGmailAdapter(email string, store keychain.Store, verbose bool) *GmailAdapter {
	return &GmailAdapter{email: email, store: store, verbose: verbose}
}

// Ensure GmailAdapter implements MailSource and MessageModifier at compile time.
var _ MailSource = (*GmailAdapter)(nil)
var _ MessageModifier = (*GmailAdapter)(nil)

// Fetch retrieves raw unsubscribe-related headers for messages matching the
// given target senders. An empty targetSenders slice fetches all messages.
// Passing nil or an empty FetchOptions preserves backward-compatible behavior.
func (g *GmailAdapter) Fetch(ctx context.Context, targetSenders []string, opts *FetchOptions) ([]RawHeaders, error) {
	if opts == nil {
		opts = &FetchOptions{}
	}

	svc, err := g.gmailService(ctx)
	if err != nil {
		return nil, err
	}

	var allHeaders []RawHeaders
	var pageToken string
	var pageNum int
	var msgsSeen int

	startPage := 1
	if opts.StartPage > 1 {
		startPage = opts.StartPage
	}
	pageNum = startPage - 1 // will increment to startPage on first iteration

	for {
		pageNum++

		// Stop if we've passed the stop page
		if opts.StopPage > 0 && pageNum > opts.StopPage {
			break
		}

		// List message IDs for this page
		call := svc.Users.Messages.List("me").
			MaxResults(gmailMaxResults).
			Fields("messages(id)", "nextPageToken")

		if opts.SearchQuery != "" {
			call = call.Q(opts.SearchQuery)
		}
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		resp, err := doWithRetry(func() (*gmail.ListMessagesResponse, error) {
			return call.Do()
		}, 3, g.verbose)
		if err != nil {
			return nil, fmt.Errorf("adapters: Gmail API list failed: %w", err)
		}

		// Skip pages before StartPage (don't process, don't callback)
		if pageNum < startPage {
			pageToken = resp.NextPageToken
			if pageToken == "" {
				break
			}
			continue
		}

		if g.verbose {
			fmt.Fprintf(os.Stderr, "  page %d: %d messages\n", pageNum, len(resp.Messages))
		}

		// Skip empty pages
		if len(resp.Messages) == 0 {
			pageToken = resp.NextPageToken
			if pageToken == "" {
				break
			}
			continue
		}

		// Fetch headers concurrently for all messages on this page
		pageHeaders := g.fetchHeadersConcurrent(ctx, svc, resp.Messages, targetSenders)
		msgsSeen += len(resp.Messages)

		allHeaders = append(allHeaders, pageHeaders...)

		// Callback with page data
		if opts.OnPageComplete != nil {
			if err := opts.OnPageComplete(pageNum, pageHeaders); err != nil {
				fmt.Fprintf(os.Stderr, "  warning: OnPageComplete callback failed for page %d: %v\n", pageNum, err)
			}
		}

		pageToken = resp.NextPageToken
		if pageToken == "" {
			break
		}
	}

	if g.verbose {
		fmt.Fprintf(os.Stderr, "  done: %d messages processed, %d matched\n", msgsSeen, len(allHeaders))
	}

	return allHeaders, nil
}

// FetchMessageIDs retrieves message IDs matching the given query.
func (g *GmailAdapter) FetchMessageIDs(ctx context.Context, query string) ([]string, error) {
	svc, err := g.gmailService(ctx)
	if err != nil {
		return nil, err
	}

	var ids []string
	var pageToken string

	for {
		call := svc.Users.Messages.List("me").MaxResults(gmailMaxResults).Fields("messages(id)", "nextPageToken")
		if query != "" {
			call = call.Q(query)
		}
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		resp, err := doWithRetry(func() (*gmail.ListMessagesResponse, error) {
			return call.Do()
		}, 3, g.verbose)
		if err != nil {
			return nil, fmt.Errorf("adapters: failed to list messages: %w", err)
		}

		for _, msg := range resp.Messages {
			ids = append(ids, msg.Id)
		}

		pageToken = resp.NextPageToken
		if pageToken == "" {
			break
		}
	}

	return ids, nil
}

// TrashMessages moves the specified message IDs to the trash.
func (g *GmailAdapter) TrashMessages(ctx context.Context, messageIDs []string) error {
	svc, err := g.gmailService(ctx)
	if err != nil {
		return err
	}

	for _, id := range messageIDs {
		call := svc.Users.Messages.Trash("me", id)
		if _, err := doWithRetry(func() (*gmail.Message, error) {
			return call.Do()
		}, 3, g.verbose); err != nil {
			return fmt.Errorf("adapters: failed to trash message %q: %w", id, err)
		}
	}
	return nil
}

// gmailService creates an authenticated Gmail API client using the OAuth token from keychain.
func (g *GmailAdapter) gmailService(ctx context.Context) (*gmail.Service, error) {
	tokenStr, err := g.store.Get(g.email)
	if err != nil {
		return nil, fmt.Errorf("adapters: failed to retrieve OAuth token for %q: %w", g.email, err)
	}

	token := &oauth2.Token{}
	if err := safeUnmarshalToken(tokenStr, token); err != nil {
		return nil, fmt.Errorf("adapters: invalid OAuth token for %q: %w", g.email, err)
	}

	conf, err := OAuthConfig()
	if err != nil {
		return nil, err
	}

	client := conf.Client(ctx, token)
	svc, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("adapters: failed to create Gmail service: %w", err)
	}

	return svc, nil
}

// extractHeadersFromMessage extracts RawHeaders from a Gmail Message.
func extractHeadersFromMessage(msg *gmail.Message) RawHeaders {
	var headers RawHeaders
	if msg.Payload == nil {
		return headers
	}
	headers.MessageID = msg.Id
	for _, h := range msg.Payload.Headers {
		switch h.Name {
		case "From":
			headers.Sender = h.Value
		case "List-Unsubscribe":
			headers.ListUnsubscribe = h.Value
		case "List-Unsubscribe-Post":
			headers.ListUnsubscribePost = h.Value
		}
	}
	return headers
}

// fetchHeadersConcurrent fetches headers for multiple messages concurrently,
// bounded by gmailMaxConcurrentGets to stay under Gmail's burst rate limit.
func (g *GmailAdapter) fetchHeadersConcurrent(ctx context.Context, svc *gmail.Service, messages []*gmail.Message, targetSenders []string) []RawHeaders {
	var (
		mu      sync.Mutex
		results []RawHeaders
		wg      sync.WaitGroup
		sem     = make(chan struct{}, gmailMaxConcurrentGets)
	)

	for _, msg := range messages {
		wg.Add(1)
		go func(msgID string) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			call := svc.Users.Messages.Get("me", msgID).
				Format("metadata").
				Fields("id,payload/headers")

			m, err := doWithRetry(func() (*gmail.Message, error) {
				return call.Do()
			}, 3, g.verbose)
			if err != nil {
				// Log and skip individual message failures
				return
			}

			headers := extractHeadersFromMessage(m)
			if len(targetSenders) > 0 && !senderMatches(headers.Sender, targetSenders) {
				return
			}

			mu.Lock()
			results = append(results, headers)
			mu.Unlock()
		}(msg.Id)
	}

	wg.Wait()
	return results
}

// OAuthConfig returns the OAuth2 config from environment variables.
func OAuthConfig() (*oauth2.Config, error) {
	clientID := getEnv("LISTUNSUB_GMAIL_CLIENT_ID", "")
	clientSecret := getEnv("LISTUNSUB_GMAIL_CLIENT_SECRET", "")

	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("adapters: LISTUNSUB_GMAIL_CLIENT_ID and LISTUNSUB_GMAIL_CLIENT_SECRET must be set")
	}

	return NewOAuthConfig(clientID, clientSecret), nil
}

// NewOAuthConfig creates an OAuth2 config with explicit credentials.
func NewOAuthConfig(clientID, clientSecret string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		Scopes:       []string{GmailScope, GmailSendScope, GmailModifyScope},
		RedirectURL:  "http://localhost:8080/oauth2callback",
	}
}

// safeUnmarshalToken parses a stored token string into an oauth2.Token.
// It handles both JSON-encoded tokens and raw access_token strings.
func safeUnmarshalToken(raw string, token *oauth2.Token) error {
	// Try JSON first
	if strings.HasPrefix(raw, "{") {
		if err := jsonUnmarshal([]byte(raw), token); err == nil {
			return nil
		}
	}

	// Fallback: treat as raw access token
	token.AccessToken = raw
	return nil
}

// senderMatches checks if the sender string matches any of the target senders.
func senderMatches(sender string, targets []string) bool {
	senderLower := strings.ToLower(sender)
	for _, t := range targets {
		if strings.Contains(senderLower, strings.ToLower(t)) {
			return true
		}
	}
	return false
}

// getEnv returns the environment variable value or the default if not set.
// This is a thin wrapper to avoid importing os in the main adapter logic.
func getEnv(key, defaultVal string) string {
	return envGetter(key, defaultVal)
}

// envGetter is a variable so tests can override environment lookups.
var envGetter = func(key, defaultVal string) string {
	v, ok := EnvLookup(key)
	if !ok {
		return defaultVal
	}
	return v
}

// EnvLookup is exported so tests can override environment lookups.
var EnvLookup = os.LookupEnv

// jsonUnmarshal is a variable so tests can override JSON parsing.
var jsonUnmarshal = json.Unmarshal

// httpDo is a variable so tests can override HTTP calls.
var httpDo = func(client *http.Client, req *http.Request) (*http.Response, error) {
	return client.Do(req)
}
