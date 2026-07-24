package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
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
	if !reflect.DeepEqual(got[0], summaries[0]) {
		t.Errorf("summary[0] = %+v, want %+v", got[0], summaries[0])
	}
	if !reflect.DeepEqual(got[1], summaries[1]) {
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

func TestFindLatestRun_NoDirectory(t *testing.T) {
	dir := t.TempDir()
	// No run directories
	_, err := findLatestRun(dir)
	if err == nil {
		t.Fatal("expected error when no run directories exist, got nil")
	}
}

func TestFindLatestRun_FindsLatest(t *testing.T) {
	dir := t.TempDir()

	// Create two run directories
	run1 := filepath.Join(dir, "run-20260723-140000")
	run2 := filepath.Join(dir, "run-20260723-150000")
	os.MkdirAll(run1, 0755)
	os.MkdirAll(run2, 0755)

	// Write manifests
	m1 := RunManifest{StartedAt: "2026-07-23T14:00:00Z", LastPage: 10}
	m2 := RunManifest{StartedAt: "2026-07-23T15:00:00Z", LastPage: 20}
	writeManifest(run1, m1)
	writeManifest(run2, m2)

	manifest, err := findLatestRun(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if manifest.LastPage != 20 {
		t.Errorf("LastPage = %d, want 20", manifest.LastPage)
	}
}

func TestMaybeResume_ExplicitFlags(t *testing.T) {
	dir := t.TempDir()
	// With explicit flags, should not resume
	result := maybeResume(dir, 5, 0, false)
	if result != nil {
		t.Error("expected nil when startPage is set")
	}
}

func TestMaybeResume_NoRuns(t *testing.T) {
	dir := t.TempDir()
	result := maybeResume(dir, 0, 0, false)
	if result != nil {
		t.Error("expected nil when no runs exist")
	}
}
