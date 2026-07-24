package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/usecases"
)

func TestWriteJSON_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.json")

	summaries := []usecases.SubscriberSummary{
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

	var got []usecases.SubscriberSummary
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
	err := writeJSON("/nonexistent-dir/out.json", []usecases.SubscriberSummary{})
	if err == nil {
		t.Fatal("expected error writing to nonexistent directory, got nil")
	}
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

func TestListCmd_NewFlags(t *testing.T) {
	cmd := NewListCmd()

	flags := []struct {
		name      string
		shorthand string
	}{
		{"start-page", ""},
		{"stop-page", ""},
		{"output-dir", "d"},
		{"query", "q"},
		{"scan-all", ""},
	}

	for _, f := range flags {
		if cmd.Flags().Lookup(f.name) == nil {
			t.Errorf("expected --%s flag to be registered", f.name)
		}
		if f.shorthand != "" && cmd.Flags().ShorthandLookup(f.shorthand) == nil {
			t.Errorf("expected -%s shorthand to be registered", f.shorthand)
		}
	}
}
