package commands

import (
	"context"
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
}
