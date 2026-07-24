package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

const (
	// GmailScope is the minimum OAuth scope needed to read message headers.
	GmailScope = gmail.GmailMetadataScope

	// GmailSendScope is the OAuth scope needed to send emails via Gmail API.
	GmailSendScope = "https://www.googleapis.com/auth/gmail.send"

	// gmailMaxResults is the maximum number of messages per page request.
	gmailMaxResults = 100
)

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

// Ensure GmailAdapter implements MailSource at compile time.
var _ MailSource = (*GmailAdapter)(nil)

// Fetch retrieves raw unsubscribe-related headers for messages matching the
// given target senders. An empty targetSenders slice fetches all messages.
// Passing nil or an empty FetchOptions preserves backward-compatible behavior.
func (g *GmailAdapter) Fetch(ctx context.Context, targetSenders []string, opts *FetchOptions) ([]RawHeaders, error) {
	svc, err := g.gmailService(ctx)
	if err != nil {
		return nil, err
	}

	var allHeaders []RawHeaders
	var pageToken string
	var pageNum, msgsSeen int

	for {
		pageNum++
		call := svc.Users.Messages.List("me").
			MaxResults(gmailMaxResults).
			Fields("messages(id)", "nextPageToken")

		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, fmt.Errorf("adapters: Gmail API list failed: %w", err)
		}

		if g.verbose {
			fmt.Fprintf(os.Stderr, "  page %d: %d messages\n", pageNum, len(resp.Messages))
		}

		for _, msg := range resp.Messages {
			msgsSeen++
			if g.verbose && msgsSeen%25 == 0 {
				fmt.Fprintf(os.Stderr, "  ...%d messages processed, %d matched so far\n", msgsSeen, len(allHeaders))
			}

			headers, err := g.fetchMessageHeaders(ctx, svc, msg.Id)
			if err != nil {
				// Log and skip individual message failures — don't abort the whole scan
				continue
			}

			if len(targetSenders) > 0 && !senderMatches(headers.Sender, targetSenders) {
				continue
			}

			allHeaders = append(allHeaders, headers)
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

// fetchMessageHeaders retrieves the List-Unsubscribe and List-Unsubscribe-Post
// headers for a single message by ID.
func (g *GmailAdapter) fetchMessageHeaders(ctx context.Context, svc *gmail.Service, msgID string) (RawHeaders, error) {
	msg, err := svc.Users.Messages.Get("me", msgID).
		Format("metadata").
		Fields("payload/headers").
		Do()
	if err != nil {
		return RawHeaders{}, fmt.Errorf("adapters: Gmail API get message %q failed: %w", msgID, err)
	}

	var headers RawHeaders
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

	return headers, nil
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
		Scopes:       []string{GmailScope, GmailSendScope},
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
