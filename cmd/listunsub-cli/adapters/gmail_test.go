package adapters

import (
	"context"
	"strings"
	"testing"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"

	"golang.org/x/oauth2"
	"google.golang.org/api/gmail/v1"
)

func TestGmailAdapter_Fetch_NoToken(t *testing.T) {
	store := &mockStore{tokens: make(map[string]string)}
	adapter := NewGmailAdapter("test@gmail.com", store, false)

	_, err := adapter.Fetch(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("expected error when no token stored, got nil")
	}
	if !strings.Contains(err.Error(), "failed to retrieve OAuth token") {
		t.Errorf("expected 'failed to retrieve OAuth token' error, got %v", err)
	}
}

func TestGmailAdapter_Fetch_MissingEnvVars(t *testing.T) {
	store := &mockStore{tokens: map[string]string{
		"test@gmail.com": `{"access_token":"fake-token"}`,
	}}
	adapter := NewGmailAdapter("test@gmail.com", store, false)

	// Ensure env vars are not set
	EnvLookup = func(key string) (string, bool) { return "", false }

	_, err := adapter.Fetch(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("expected error when env vars missing, got nil")
	}
	if !strings.Contains(err.Error(), "LISTUNSUB_GMAIL_CLIENT_ID") {
		t.Errorf("expected missing env var error, got %v", err)
	}
}

func TestGmailAdapter_Fetch_WithMockedAPI(t *testing.T) {
	store := &mockStore{tokens: map[string]string{
		"test@gmail.com": `{"access_token":"fake-token"}`,
	}}
	adapter := NewGmailAdapter("test@gmail.com", store, false)

	// Override env lookup to provide fake credentials
	EnvLookup = func(key string) (string, bool) {
		switch key {
		case "LISTUNSUB_GMAIL_CLIENT_ID":
			return "fake-client-id", true
		case "LISTUNSUB_GMAIL_CLIENT_SECRET":
			return "fake-client-secret", true
		}
		return "", false
	}

	// The actual API call will fail since we don't have a real token,
	// but we verify the flow reaches the API layer without panicking.
	_, err := adapter.Fetch(context.Background(), nil, nil)
	// We expect an API error, not a setup error
	if err == nil {
		t.Fatal("expected error from fake token, got nil")
	}
	// Should be an API-level error, not a config error
	if strings.Contains(err.Error(), "LISTUNSUB_GMAIL") {
		t.Errorf("should have passed config validation, got config error: %v", err)
	}
}

func TestSenderMatches(t *testing.T) {
	tests := []struct {
		name    string
		sender  string
		targets []string
		want    bool
	}{
		{
			name:    "exact match",
			sender:  "newsletter@example.com",
			targets: []string{"newsletter@example.com"},
			want:    true,
		},
		{
			name:    "partial match",
			sender:  "Substack <news@substack.com>",
			targets: []string{"substack"},
			want:    true,
		},
		{
			name:    "case insensitive",
			sender:  "Newsletter <news@EXAMPLE.COM>",
			targets: []string{"example.com"},
			want:    true,
		},
		{
			name:    "no match",
			sender:  "newsletter@example.com",
			targets: []string{"other.com"},
			want:    false,
		},
		{
			name:    "empty targets matches nothing",
			sender:  "newsletter@example.com",
			targets: []string{},
			want:    false,
		},
		{
			name:    "multiple targets, second matches",
			sender:  "news@second.com",
			targets: []string{"first.com", "second.com"},
			want:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := senderMatches(tt.sender, tt.targets)
			if got != tt.want {
				t.Errorf("senderMatches(%q, %v) = %v, want %v", tt.sender, tt.targets, got, tt.want)
			}
		})
	}
}

func TestSafeUnmarshalToken(t *testing.T) {
	tests := []struct {
		name          string
		raw           string
		wantAccessTok string
	}{
		{
			name:          "raw access token string",
			raw:           "plain-token-string",
			wantAccessTok: "plain-token-string",
		},
		{
			name:          "JSON token with access_token",
			raw:           `{"access_token":"json-token","token_type":"Bearer"}`,
			wantAccessTok: "json-token",
		},
		{
			name:          "JSON token with extra fields",
			raw:           `{"access_token":"full-token","token_type":"Bearer","expiry":"2026-01-01T00:00:00Z"}`,
			wantAccessTok: "full-token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := &oauth2.Token{}
			err := safeUnmarshalToken(tt.raw, token)
			if err != nil {
				t.Fatalf("safeUnmarshalToken returned error: %v", err)
			}
			if token.AccessToken != tt.wantAccessTok {
				t.Errorf("got access_token %q, want %q", token.AccessToken, tt.wantAccessTok)
			}
		})
	}
}

func TestOAuthConfig_MissingVars(t *testing.T) {
	EnvLookup = func(key string) (string, bool) { return "", false }

	_, err := OAuthConfig()
	if err == nil {
		t.Fatal("expected error when env vars missing, got nil")
	}
	if !strings.Contains(err.Error(), "LISTUNSUB_GMAIL_CLIENT_ID") {
		t.Errorf("expected missing CLIENT_ID error, got %v", err)
	}
}

func TestOAuthConfig_ValidVars(t *testing.T) {
	EnvLookup = func(key string) (string, bool) {
		switch key {
		case "LISTUNSUB_GMAIL_CLIENT_ID":
			return "test-id", true
		case "LISTUNSUB_GMAIL_CLIENT_SECRET":
			return "test-secret", true
		}
		return "", false
	}

	conf, err := OAuthConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if conf.ClientID != "test-id" {
		t.Errorf("ClientID = %q, want %q", conf.ClientID, "test-id")
	}
	if conf.ClientSecret != "test-secret" {
		t.Errorf("ClientSecret = %q, want %q", conf.ClientSecret, "test-secret")
	}
	if len(conf.Scopes) != 3 {
		t.Fatalf("expected 3 scopes, got %d: %v", len(conf.Scopes), conf.Scopes)
	}
	if conf.Scopes[0] != GmailScope {
		t.Errorf("Scopes[0] = %q, want %q", conf.Scopes[0], GmailScope)
	}
	if conf.Scopes[1] != GmailSendScope {
		t.Errorf("Scopes[1] = %q, want %q", conf.Scopes[1], GmailSendScope)
	}
	if conf.Scopes[2] != GmailModifyScope {
		t.Errorf("Scopes[2] = %q, want %q", conf.Scopes[2], GmailModifyScope)
	}
}

// Ensure GmailAdapter satisfies MailSource and Store interfaces.
var _ MailSource = (*GmailAdapter)(nil)
var _ keychain.Store = (*mockStore)(nil)

func TestGmailAdapter_Fetch_APIError(t *testing.T) {
	store := &mockStore{tokens: map[string]string{
		"test@gmail.com": `{"access_token":"fake-token"}`,
	}}
	adapter := NewGmailAdapter("test@gmail.com", store, false)

	EnvLookup = func(key string) (string, bool) {
		switch key {
		case "LISTUNSUB_GMAIL_CLIENT_ID":
			return "test-id", true
		case "LISTUNSUB_GMAIL_CLIENT_SECRET":
			return "test-secret", true
		}
		return "", false
	}

	// We can't easily mock the full HTTP transport through the oauth2 + google api stack,
	// but we verify the adapter reaches the API call layer without panicking.
	_, err := adapter.Fetch(context.Background(), nil, nil)
	// Should fail at the API level (invalid token), not at config level
	if err == nil {
		t.Fatal("expected API error with fake token, got nil")
	}
	if strings.Contains(err.Error(), "LISTUNSUB_GMAIL") {
		t.Errorf("should have passed config, got config error: %v", err)
	}
}

func TestGmailAdapter_Fetch_EmptyTargetSenders(t *testing.T) {
	store := &mockStore{tokens: map[string]string{
		"test@gmail.com": `{"access_token":"fake-token"}`,
	}}
	adapter := NewGmailAdapter("test@gmail.com", store, false)

	EnvLookup = func(key string) (string, bool) {
		switch key {
		case "LISTUNSUB_GMAIL_CLIENT_ID":
			return "test-id", true
		case "LISTUNSUB_GMAIL_CLIENT_SECRET":
			return "test-secret", true
		}
		return "", false
	}

	// Empty targetSenders should fetch all — still fails at API layer with fake token
	_, err := adapter.Fetch(context.Background(), []string{}, nil)
	if err == nil {
		t.Fatal("expected API error, got nil")
	}
}

func TestGmailAdapter_Fetch_WithTargetSenders(t *testing.T) {
	store := &mockStore{tokens: map[string]string{
		"test@gmail.com": `{"access_token":"fake-token"}`,
	}}
	adapter := NewGmailAdapter("test@gmail.com", store, false)

	EnvLookup = func(key string) (string, bool) {
		switch key {
		case "LISTUNSUB_GMAIL_CLIENT_ID":
			return "test-id", true
		case "LISTUNSUB_GMAIL_CLIENT_SECRET":
			return "test-secret", true
		}
		return "", false
	}

	// With target senders — still fails at API layer
	_, err := adapter.Fetch(context.Background(), []string{"newsletter@example.com"}, nil)
	if err == nil {
		t.Fatal("expected API error, got nil")
	}
}

func TestGmailAdapter_Fetch_InvalidToken(t *testing.T) {
	store := &mockStore{tokens: map[string]string{
		"test@gmail.com": `not-valid-json`,
	}}
	adapter := NewGmailAdapter("test@gmail.com", store, false)

	EnvLookup = func(key string) (string, bool) {
		switch key {
		case "LISTUNSUB_GMAIL_CLIENT_ID":
			return "test-id", true
		case "LISTUNSUB_GMAIL_CLIENT_SECRET":
			return "test-secret", true
		}
		return "", false
	}

	// Invalid JSON token should still be accepted as raw access token
	_, err := adapter.Fetch(context.Background(), nil, nil)
	// Should reach API layer (invalid token error from Google), not config error
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if strings.Contains(err.Error(), "LISTUNSUB_GMAIL") {
		t.Errorf("should have passed config, got config error: %v", err)
	}
}

func TestGetEnv(t *testing.T) {
	EnvLookup = func(key string) (string, bool) {
		if key == "TEST_KEY" {
			return "test-value", true
		}
		return "", false
	}

	got := getEnv("TEST_KEY", "default")
	if got != "test-value" {
		t.Errorf("getEnv(TEST_KEY) = %q, want %q", got, "test-value")
	}

	got = getEnv("MISSING_KEY", "default")
	if got != "default" {
		t.Errorf("getEnv(MISSING_KEY) = %q, want %q", got, "default")
	}
}

func TestFetchOptions_ZeroValue(t *testing.T) {
	// Zero-value FetchOptions should be usable and equivalent to nil behavior
	opts := &FetchOptions{}
	if opts.StartPage != 0 {
		t.Errorf("StartPage = %d, want 0", opts.StartPage)
	}
	if opts.StopPage != 0 {
		t.Errorf("StopPage = %d, want 0", opts.StopPage)
	}
	if opts.OutputDir != "" {
		t.Errorf("OutputDir = %q, want empty", opts.OutputDir)
	}
	if opts.SearchQuery != "" {
		t.Errorf("SearchQuery = %q, want empty", opts.SearchQuery)
	}
	if opts.OnPageComplete != nil {
		t.Error("OnPageComplete should be nil for zero value")
	}
}

func TestFetchOptions_NilSafe(t *testing.T) {
	// nil FetchOptions should not cause panics when checked
	var opts *FetchOptions
	if opts != nil {
		t.Error("nil opts should be nil")
	}
}

func TestMockStore(t *testing.T) {
	store := &mockStore{tokens: make(map[string]string)}

	// Set and Get
	err := store.Set("user@gmail.com", "token123")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := store.Get("user@gmail.com")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got != "token123" {
		t.Errorf("Get = %q, want %q", got, "token123")
	}

	// Remove
	err = store.Remove("user@gmail.com")
	if err != nil {
		t.Fatalf("Remove failed: %v", err)
	}

	// Get after Remove should fail
	_, err = store.Get("user@gmail.com")
	if err == nil {
		t.Fatal("expected error after Remove, got nil")
	}

	// Remove non-existent should fail
	err = store.Remove("nonexistent@gmail.com")
	if err == nil {
		t.Fatal("expected error removing non-existent, got nil")
	}
}

func TestExtractHeadersFromMessage_CapturesMessageID(t *testing.T) {
	msg := &gmail.Message{
		Id: "18abc123def456",
		Payload: &gmail.MessagePart{
			Headers: []*gmail.MessagePartHeader{
				{Name: "From", Value: "Substack <news@substack.com>"},
				{Name: "List-Unsubscribe", Value: "<mailto:unsub@substack.com>"},
			},
		},
	}

	headers := extractHeadersFromMessage(msg)

	if headers.MessageID != "18abc123def456" {
		t.Errorf("MessageID = %q, want %q", headers.MessageID, "18abc123def456")
	}
	if headers.Sender != "Substack <news@substack.com>" {
		t.Errorf("Sender = %q, want %q", headers.Sender, "Substack <news@substack.com>")
	}
}

func TestExtractHeadersFromMessage_NilPayload_NoMessageID(t *testing.T) {
	msg := &gmail.Message{Id: "18abc123def456", Payload: nil}

	headers := extractHeadersFromMessage(msg)

	if headers != (RawHeaders{}) {
		t.Errorf("expected zero-value RawHeaders for nil payload, got %+v", headers)
	}
}
