package commands

import (
	"testing"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/usecases"
)

func TestUnsubscribeCmd_Help(t *testing.T) {
	cmd := NewUnsubscribeCmd()
	if cmd.Use != "unsubscribe [sender]" {
		t.Errorf("Use = %q, want %q", cmd.Use, "unsubscribe [sender]")
	}
	if cmd.Short == "" {
		t.Error("Short description is empty")
	}
	if cmd.Args == nil {
		t.Error("Args validator is nil")
	}
}

func TestUnsubscribeCmd_Flags(t *testing.T) {
	cmd := NewUnsubscribeCmd()

	// Check --email flag
	emailFlag := cmd.Flags().Lookup("email")
	if emailFlag == nil {
		t.Error("expected --email flag to be registered")
	}
	if emailFlag.DefValue != "" {
		t.Errorf("expected --email default to be empty, got %q", emailFlag.DefValue)
	}

	// Check --execute flag
	executeFlag := cmd.Flags().Lookup("execute")
	if executeFlag == nil {
		t.Error("expected --execute flag to be registered")
	}
	if executeFlag.DefValue != "false" {
		t.Errorf("expected --execute default to be false, got %q", executeFlag.DefValue)
	}

	// Check --method flag
	methodFlag := cmd.Flags().Lookup("method")
	if methodFlag == nil {
		t.Error("expected --method flag to be registered")
	}
	if methodFlag.DefValue != "auto" {
		t.Errorf("expected --method default to be 'auto', got %q", methodFlag.DefValue)
	}

	// Check --from-json flag
	fromJSONFlag := cmd.Flags().Lookup("from-json")
	if fromJSONFlag == nil {
		t.Error("expected --from-json flag to be registered")
	}

	// Check --from-latest-run flag
	fromLatestRunFlag := cmd.Flags().Lookup("from-latest-run")
	if fromLatestRunFlag == nil {
		t.Error("expected --from-latest-run flag to be registered")
	}

	// Check --yes flag
	yesFlag := cmd.Flags().Lookup("yes")
	if yesFlag == nil {
		t.Error("expected --yes flag to be registered")
	}
}

func TestTruncateSender(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		maxLen int
		want   string
	}{
		{"short sender", "news@example.com", 20, "news@example.com"},
		{"long sender", "newsletter@very-long-domain-name.com", 20, "newsletter@very-l..."},
		{"exact length", "12345678901234567890", 20, "12345678901234567890"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncateSender(tt.input, tt.maxLen)
			if got != tt.want {
				t.Errorf("truncateSender(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.want)
			}
		})
	}
}

func TestDetermineMethod(t *testing.T) {
	tests := []struct {
		name   string
		sender usecases.SubscriberSummary
		method string
		want   string
	}{
		{
			name:   "auto with HTTP URL",
			sender: usecases.SubscriberSummary{HTTPURL: "https://example.com/unsub"},
			method: "auto",
			want:   "http",
		},
		{
			name:   "auto with mailto only",
			sender: usecases.SubscriberSummary{MailtoURI: "mailto:unsub@example.com"},
			method: "auto",
			want:   "mailto",
		},
		{
			name:   "explicit http override",
			sender: usecases.SubscriberSummary{HTTPURL: "https://example.com/unsub", MailtoURI: "mailto:unsub@example.com"},
			method: "http",
			want:   "http",
		},
		{
			name:   "no URLs",
			sender: usecases.SubscriberSummary{},
			method: "auto",
			want:   "none",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := determineMethod(tt.sender, tt.method)
			if got != tt.want {
				t.Errorf("determineMethod(%v, %q) = %q, want %q", tt.sender, tt.method, got, tt.want)
			}
		})
	}
}
