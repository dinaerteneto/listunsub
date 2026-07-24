package usecases

import (
	"context"
	"fmt"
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

func TestListUseCase_Execute_MultipleSenders(t *testing.T) {
	src := &mockMailSource{
		headers: []adapters.RawHeaders{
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
		},
	}

	uc := NewListUseCase(src, nil)
	summaries, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(summaries) != 2 {
		t.Fatalf("expected 2 senders, got %d", len(summaries))
	}

	// Find Substack
	var substack *SubscriberSummary
	for i := range summaries {
		if summaries[i].Sender == "news@substack.com" {
			substack = &summaries[i]
			break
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
}

func TestListUseCase_Execute_EmptyInbox(t *testing.T) {
	src := &mockMailSource{headers: []adapters.RawHeaders{}}

	uc := NewListUseCase(src, nil)
	summaries, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(summaries) != 0 {
		t.Errorf("expected 0 summaries for empty inbox, got %d", len(summaries))
	}
}

func TestListUseCase_Execute_NoUnsubscribeHeaders(t *testing.T) {
	src := &mockMailSource{
		headers: []adapters.RawHeaders{
			{
				Sender:              "Regular Sender <regular@example.com>",
				ListUnsubscribe:     "",
				ListUnsubscribePost: "",
			},
		},
	}

	uc := NewListUseCase(src, nil)
	summaries, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(summaries) != 0 {
		t.Errorf("expected 0 summaries when no unsubscribe headers, got %d", len(summaries))
	}
}

func TestListUseCase_Execute_MalformedHeaders(t *testing.T) {
	src := &mockMailSource{
		headers: []adapters.RawHeaders{
			{
				Sender:              "Bad Sender <bad@example.com>",
				ListUnsubscribe:     "not-a-valid-header",
				ListUnsubscribePost: "",
			},
		},
	}

	uc := NewListUseCase(src, nil)
	summaries, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Malformed headers should be skipped
	if len(summaries) != 0 {
		t.Errorf("expected 0 summaries for malformed headers, got %d", len(summaries))
	}
}

func TestListUseCase_Execute_UnknownSender(t *testing.T) {
	src := &mockMailSource{
		headers: []adapters.RawHeaders{
			{
				Sender:              "",
				ListUnsubscribe:     "<mailto:unsub@example.com>",
				ListUnsubscribePost: "",
			},
		},
	}

	uc := NewListUseCase(src, nil)
	summaries, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(summaries) != 1 {
		t.Fatalf("expected 1 summary, got %d", len(summaries))
	}
	if summaries[0].Sender != "(unknown sender)" {
		t.Errorf("Sender = %q, want %q", summaries[0].Sender, "(unknown sender)")
	}
}

func TestListUseCase_Execute_FetchError(t *testing.T) {
	src := &mockMailSource{err: fmt.Errorf("fetch failed")}

	uc := NewListUseCase(src, nil)
	_, err := uc.Execute(context.Background())
	if err == nil {
		t.Fatal("expected error when Fetch fails, got nil")
	}
}
