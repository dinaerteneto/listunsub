package usecases

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"
)

// mockMailSourceForUnsub is a test double for adapters.MailSource.
type mockMailSourceForUnsub struct {
	headers []adapters.RawHeaders
	err     error
	ids     []string
}

func (m *mockMailSourceForUnsub) Fetch(ctx context.Context, targetSenders []string, opts *adapters.FetchOptions) ([]adapters.RawHeaders, error) {
	return m.headers, m.err
}

func (m *mockMailSourceForUnsub) FetchMessageIDs(ctx context.Context, query string) ([]string, error) {
	return m.ids, m.err
}

// mockPrompter is a test double for Prompter.
type mockPrompter struct {
	confirm bool
	err     error
}

func (m *mockPrompter) Confirm(message string) (bool, error) {
	return m.confirm, m.err
}

func TestUnsubscribeUseCase_Execute_DryRun(t *testing.T) {
	src := &mockMailSourceForUnsub{
		headers: []adapters.RawHeaders{
			{
				Sender:              "Substack <news@substack.com>",
				ListUnsubscribe:     "<mailto:unsub@substack.com>, <https://substack.com/unsub>",
				ListUnsubscribePost: "List-Unsubscribe=One-Click",
			},
		},
	}

	uc := NewUnsubscribeUseCase(src, &http.Client{}, &mockPrompter{})
	result, err := uc.Execute(context.Background(), "news@substack.com", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Method != "http" {
		t.Errorf("Method = %q, want %q", result.Method, "http")
	}
	if result.URL != "https://substack.com/unsub" {
		t.Errorf("URL = %q, want %q", result.URL, "https://substack.com/unsub")
	}
	if result.Success {
		t.Error("dry-run should not have Success = true")
	}
}

func TestUnsubscribeUseCase_Execute_NoHeaders(t *testing.T) {
	src := &mockMailSourceForUnsub{headers: []adapters.RawHeaders{}}

	uc := NewUnsubscribeUseCase(src, &http.Client{}, &mockPrompter{})
	_, err := uc.Execute(context.Background(), "news@substack.com", false)
	if err == nil {
		t.Fatal("expected error when no messages found, got nil")
	}
	if !strings.Contains(err.Error(), "no messages found") {
		t.Errorf("expected 'no messages found' error, got %v", err)
	}
}

func TestUnsubscribeUseCase_Execute_NoUnsubscribeHeader(t *testing.T) {
	src := &mockMailSourceForUnsub{
		headers: []adapters.RawHeaders{
			{
				Sender:              "Regular Sender <regular@example.com>",
				ListUnsubscribe:     "",
				ListUnsubscribePost: "",
			},
		},
	}

	uc := NewUnsubscribeUseCase(src, &http.Client{}, &mockPrompter{})
	_, err := uc.Execute(context.Background(), "regular@example.com", false)
	if err == nil {
		t.Fatal("expected error when no List-Unsubscribe header, got nil")
	}
	if !strings.Contains(err.Error(), "no List-Unsubscribe header") {
		t.Errorf("expected 'no List-Unsubscribe header' error, got %v", err)
	}
}

func TestUnsubscribeUseCase_Execute_ConfirmationAborted(t *testing.T) {
	src := &mockMailSourceForUnsub{
		headers: []adapters.RawHeaders{
			{
				Sender:              "Substack <news@substack.com>",
				ListUnsubscribe:     "<https://substack.com/unsub>",
				ListUnsubscribePost: "List-Unsubscribe=One-Click",
			},
		},
	}

	uc := NewUnsubscribeUseCase(src, &http.Client{}, &mockPrompter{confirm: false})
	_, err := uc.Execute(context.Background(), "news@substack.com", true)
	if err == nil {
		t.Fatal("expected error when user cancels, got nil")
	}
	if !strings.Contains(err.Error(), "cancelled by user") {
		t.Errorf("expected 'cancelled by user' error, got %v", err)
	}
}

func TestUnsubscribeUseCase_Execute_HTTPSuccess(t *testing.T) {
	// Create a test server that returns 200
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST request, got %s", r.Method)
		}
		if r.Header.Get("List-Unsubscribe") != "One-Click" {
			t.Errorf("expected List-Unsubscribe: One-Click header, got %q", r.Header.Get("List-Unsubscribe"))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	src := &mockMailSourceForUnsub{
		headers: []adapters.RawHeaders{
			{
				Sender:              "Substack <news@substack.com>",
				ListUnsubscribe:     fmt.Sprintf("<%s>", server.URL),
				ListUnsubscribePost: "List-Unsubscribe=One-Click",
			},
		},
	}

	uc := NewUnsubscribeUseCase(src, server.Client(), &mockPrompter{confirm: true})
	result, err := uc.Execute(context.Background(), "news@substack.com", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Success {
		t.Error("expected Success = true for 200 response")
	}
	if result.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", result.StatusCode)
	}
	if result.Method != "http" {
		t.Errorf("Method = %q, want %q", result.Method, "http")
	}
}

func TestUnsubscribeUseCase_Execute_HTTPFailure(t *testing.T) {
	// Create a test server that returns 500
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	src := &mockMailSourceForUnsub{
		headers: []adapters.RawHeaders{
			{
				Sender:              "Substack <news@substack.com>",
				ListUnsubscribe:     fmt.Sprintf("<%s>", server.URL),
				ListUnsubscribePost: "",
			},
		},
	}

	uc := NewUnsubscribeUseCase(src, server.Client(), &mockPrompter{confirm: true})
	result, err := uc.Execute(context.Background(), "news@substack.com", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Success {
		t.Error("expected Success = false for 500 response")
	}
	if result.StatusCode != 500 {
		t.Errorf("StatusCode = %d, want 500", result.StatusCode)
	}
}

func TestUnsubscribeUseCase_Execute_MailtoFallback(t *testing.T) {
	src := &mockMailSourceForUnsub{
		headers: []adapters.RawHeaders{
			{
				Sender:              "Substack <news@substack.com>",
				ListUnsubscribe:     "<mailto:unsub@substack.com>",
				ListUnsubscribePost: "",
			},
		},
	}

	uc := NewUnsubscribeUseCase(src, &http.Client{}, &mockPrompter{confirm: true})
	result, err := uc.Execute(context.Background(), "news@substack.com", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Method != "mailto" {
		t.Errorf("Method = %q, want %q", result.Method, "mailto")
	}
	if result.URL != "mailto:unsub@substack.com" {
		t.Errorf("URL = %q, want %q", result.URL, "mailto:unsub@substack.com")
	}
}

func TestUnsubscribeUseCase_Execute_FetchError(t *testing.T) {
	src := &mockMailSourceForUnsub{err: fmt.Errorf("fetch failed")}

	uc := NewUnsubscribeUseCase(src, &http.Client{}, &mockPrompter{})
	_, err := uc.Execute(context.Background(), "news@substack.com", false)
	if err == nil {
		t.Fatal("expected error when Fetch fails, got nil")
	}
	if !strings.Contains(err.Error(), "failed to fetch headers") {
		t.Errorf("expected 'failed to fetch headers' error, got %v", err)
	}
}
