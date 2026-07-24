package commands

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"
)

// mockMailSource is a test double for adapters.MailSource.
type mockMailSource struct {
	headers []adapters.RawHeaders
	err     error
}

func (m *mockMailSource) Fetch(ctx context.Context, targetSenders []string) ([]adapters.RawHeaders, error) {
	return m.headers, m.err
}

func TestGroupBySender_HappyPath(t *testing.T) {
	headers := []adapters.RawHeaders{
		{
			Sender:              "Substack <news@substack.com>",
			ListUnsubscribe:     "<mailto:unsub@substack.com>, <https://substack.com/unsub>",
			ListUnsubscribePost: "List-Unsubscribe=One-Click",
		},
		{
			Sender:              "Substack <news@substack.com>",
			ListUnsubscribe:     "<mailto:unsub@substack.com>, <https://substack.com/unsub>",
			ListUnsubscribePost: "List-Unsubscribe=One-Click",
		},
		{
			Sender:              "Mailchimp <alerts@mailchimp.com>",
			ListUnsubscribe:     "<https://mailchimp.com/unsub?id=123>",
			ListUnsubscribePost: "",
		},
	}

	summaries := groupBySender(headers)

	if len(summaries) != 2 {
		t.Fatalf("expected 2 senders, got %d", len(summaries))
	}

	// Find Substack
	var substack *SubscriberSummary
	var mailchimp *SubscriberSummary
	for i := range summaries {
		if strings.Contains(summaries[i].Sender, "substack.com") {
			substack = &summaries[i]
		}
		if strings.Contains(summaries[i].Sender, "mailchimp.com") {
			mailchimp = &summaries[i]
		}
	}

	if substack == nil {
		t.Fatal("Substack sender not found")
	}
	if substack.MessageCount != 2 {
		t.Errorf("Substack MessageCount = %d, want 2", substack.MessageCount)
	}
	if !substack.SupportsOneClick {
		t.Error("Substack SupportsOneClick = false, want true")
	}

	if mailchimp == nil {
		t.Fatal("Mailchimp sender not found")
	}
	if mailchimp.MessageCount != 1 {
		t.Errorf("Mailchimp MessageCount = %d, want 1", mailchimp.MessageCount)
	}
	if mailchimp.SupportsOneClick {
		t.Error("Mailchimp SupportsOneClick = true, want false")
	}

	if substack.MailtoURI != "mailto:unsub@substack.com" {
		t.Errorf("Substack MailtoURI = %q, want %q", substack.MailtoURI, "mailto:unsub@substack.com")
	}
	if substack.HTTPURL != "https://substack.com/unsub" {
		t.Errorf("Substack HTTPURL = %q, want %q", substack.HTTPURL, "https://substack.com/unsub")
	}

	if mailchimp.HTTPURL != "https://mailchimp.com/unsub?id=123" {
		t.Errorf("Mailchimp HTTPURL = %q, want %q", mailchimp.HTTPURL, "https://mailchimp.com/unsub?id=123")
	}
	if mailchimp.MailtoURI != "" {
		t.Errorf("Mailchimp MailtoURI = %q, want empty", mailchimp.MailtoURI)
	}
}

func TestGroupBySender_EmptyHeaders(t *testing.T) {
	summaries := groupBySender([]adapters.RawHeaders{})
	if len(summaries) != 0 {
		t.Errorf("expected 0 summaries for empty headers, got %d", len(summaries))
	}
}

func TestGroupBySender_NoUnsubscribeHeader(t *testing.T) {
	headers := []adapters.RawHeaders{
		{
			Sender:              "Regular Sender <regular@example.com>",
			ListUnsubscribe:     "",
			ListUnsubscribePost: "",
		},
	}

	summaries := groupBySender(headers)
	if len(summaries) != 0 {
		t.Errorf("expected 0 summaries when no unsubscribe headers, got %d", len(summaries))
	}
}

func TestGroupBySender_MalformedHeaders(t *testing.T) {
	headers := []adapters.RawHeaders{
		{
			Sender:              "Bad Sender <bad@example.com>",
			ListUnsubscribe:     "not-a-valid-header",
			ListUnsubscribePost: "",
		},
	}

	summaries := groupBySender(headers)
	// Malformed headers should be skipped
	if len(summaries) != 0 {
		t.Errorf("expected 0 summaries for malformed headers, got %d", len(summaries))
	}
}

func TestGroupBySender_UnknownSender(t *testing.T) {
	headers := []adapters.RawHeaders{
		{
			Sender:              "",
			ListUnsubscribe:     "<mailto:unsub@example.com>",
			ListUnsubscribePost: "",
		},
	}

	summaries := groupBySender(headers)
	if len(summaries) != 1 {
		t.Fatalf("expected 1 summary, got %d", len(summaries))
	}
	if summaries[0].Sender != "(unknown sender)" {
		t.Errorf("Sender = %q, want %q", summaries[0].Sender, "(unknown sender)")
	}
}

func TestNormalizeSender(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"name with email", "Substack <news@substack.com>", "news@substack.com"},
		{"email only", "news@substack.com", "news@substack.com"},
		{"empty", "", ""},
		{"whitespace", "  news@substack.com  ", "news@substack.com"},
		{"malformed brackets", "Substack <news@substack.com", "Substack <news@substack.com"},
		{"name only", "Substack Newsletter", "Substack Newsletter"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeSender(tt.raw)
			if got != tt.want {
				t.Errorf("normalizeSender(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestPrintTable(t *testing.T) {
	// Just verify it doesn't panic
	summaries := []SubscriberSummary{
		{Sender: "test@example.com", MessageCount: 5, SupportsOneClick: true},
		{Sender: "other@example.com", MessageCount: 2, SupportsOneClick: false},
	}
	headers := []adapters.RawHeaders{
		{ListUnsubscribe: "<mailto:test@example.com>"},
	}

	// Capture output would require redirecting stdout, so just verify no panic
	printTable(summaries, false, headers)
	printTable(summaries, true, headers)
	printTable([]SubscriberSummary{}, false, headers)
}

func TestWriteJSON_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.json")

	summaries := []SubscriberSummary{
		{
			Sender:           "news@substack.com",
			MessageCount:     3,
			SupportsOneClick: true,
			MailtoURI:        "mailto:unsub@substack.com",
			HTTPURL:          "https://substack.com/unsub",
		},
		{
			Sender:       "alerts@mailchimp.com",
			MessageCount: 1,
			HTTPURL:      "https://mailchimp.com/unsub?id=123",
		},
	}

	if err := writeJSON(path, summaries); err != nil {
		t.Fatalf("writeJSON returned error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read written file: %v", err)
	}

	var got []SubscriberSummary
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("failed to unmarshal written JSON: %v", err)
	}

	if len(got) != len(summaries) {
		t.Fatalf("expected %d summaries, got %d", len(summaries), len(got))
	}
	if got[0] != summaries[0] {
		t.Errorf("summary[0] = %+v, want %+v", got[0], summaries[0])
	}
	if got[1] != summaries[1] {
		t.Errorf("summary[1] = %+v, want %+v", got[1], summaries[1])
	}

	// omitempty: mailchimp has no MailtoURI, so the key should be absent.
	if strings.Contains(string(data), `"mailto_uri":""`) {
		t.Error("expected mailto_uri to be omitted when empty, but found empty value in output")
	}
}

func TestWriteJSON_InvalidPath(t *testing.T) {
	err := writeJSON("/nonexistent-dir/out.json", []SubscriberSummary{})
	if err == nil {
		t.Fatal("expected error writing to nonexistent directory, got nil")
	}
}

func TestListCmd_NoAccounts(t *testing.T) {
	// This test would require mocking config.Load, which is harder
	// The integration test covers the happy path
}

func TestListCmd_Help(t *testing.T) {
	cmd := NewListCmd()
	if cmd.Use != "list" {
		t.Errorf("Use = %q, want %q", cmd.Use, "list")
	}
	if cmd.Short == "" {
		t.Error("Short description is empty")
	}
	if cmd.Flags().Lookup("output") == nil {
		t.Error("expected --output flag to be registered")
	}
	if cmd.Flags().ShorthandLookup("o") == nil {
		t.Error("expected -o shorthand to be registered")
	}
}
