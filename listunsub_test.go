package listunsub

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name           string
		listUnsub      string
		listUnsubPost  string
		wantMailto     string
		wantHTTP       string
		wantOneClick   bool
		wantErr        error
	}{
		{
			name:        "empty header returns ErrEmptyHeader",
			listUnsub:   "",
			wantErr:     ErrEmptyHeader,
		},
		{
			name:        "whitespace-only header returns ErrEmptyHeader",
			listUnsub:   "   ",
			wantErr:     ErrEmptyHeader,
		},
		{
			name:        "malformed entry returns ErrMalformedHeader",
			listUnsub:   "not-a-valid-header",
			wantErr:     ErrMalformedHeader,
		},
		{
			name:       "mailto only",
			listUnsub:  "<mailto:unsub@example.com>",
			wantMailto: "mailto:unsub@example.com",
		},
		{
			name:      "https only",
			listUnsub: "<https://example.com/unsub?id=123>",
			wantHTTP:  "https://example.com/unsub?id=123",
		},
		{
			name:       "both mailto and https",
			listUnsub:  "<mailto:unsub@example.com>, <https://example.com/unsub?id=123>",
			wantMailto: "mailto:unsub@example.com",
			wantHTTP:   "https://example.com/unsub?id=123",
		},
		{
			name:          "one-click support detected",
			listUnsub:     "<mailto:unsub@example.com>, <https://example.com/unsub>",
			listUnsubPost: "List-Unsubscribe=One-Click",
			wantMailto:    "mailto:unsub@example.com",
			wantHTTP:      "https://example.com/unsub",
			wantOneClick:  true,
		},
		{
			name:          "one-click absent when header missing",
			listUnsub:     "<mailto:unsub@example.com>",
			listUnsubPost: "",
			wantMailto:    "mailto:unsub@example.com",
			wantOneClick:  false,
		},
		{
			name:          "one-click absent when header different value",
			listUnsub:     "<mailto:unsub@example.com>",
			listUnsubPost: "something-else",
			wantMailto:    "mailto:unsub@example.com",
			wantOneClick:  false,
		},
		{
			name:       "extra whitespace handled",
			listUnsub:  "  <mailto:unsub@example.com>  ,  <https://example.com/unsub>  ",
			wantMailto: "mailto:unsub@example.com",
			wantHTTP:   "https://example.com/unsub",
		},
		{
			name:       "http URL accepted",
			listUnsub:  "<http://example.com/unsub>",
			wantHTTP:   "http://example.com/unsub",
		},
		{
			name:       "multiple mailto entries, first wins",
			listUnsub:  "<mailto:first@example.com>, <mailto:second@example.com>",
			wantMailto: "mailto:first@example.com",
		},
		{
			name:       "multiple https entries, first wins",
			listUnsub:  "<https://first.com/unsub>, <https://second.com/unsub>",
			wantHTTP:   "https://first.com/unsub",
		},
		{
			name:       "case insensitive one-click header",
			listUnsub:  "<mailto:unsub@example.com>",
			listUnsubPost: "list-unsubscribe=one-click",
			wantMailto: "mailto:unsub@example.com",
			wantOneClick: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Parse(tt.listUnsub, tt.listUnsubPost)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				if err != tt.wantErr {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.MailtoURI != tt.wantMailto {
				t.Errorf("MailtoURI = %q, want %q", result.MailtoURI, tt.wantMailto)
			}
			if result.HTTPURL != tt.wantHTTP {
				t.Errorf("HTTPURL = %q, want %q", result.HTTPURL, tt.wantHTTP)
			}
			if result.SupportsOneClick != tt.wantOneClick {
				t.Errorf("SupportsOneClick = %v, want %v", result.SupportsOneClick, tt.wantOneClick)
			}
		})
	}
}

func TestParseOneClickPost(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"exact match", "List-Unsubscribe=One-Click", true},
		{"case insensitive", "list-unsubscribe=one-click", true},
		{"mixed case", "LIST-UNSUBSCRIBE=ONE-CLICK", true},
		{"with whitespace", " List-Unsubscribe=One-Click ", true},
		{"empty", "", false},
		{"different value", "List-Unsubscribe=No", false},
		{"random string", "garbage", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseOneClickPost(tt.input)
			if got != tt.want {
				t.Errorf("ParseOneClickPost(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseWithFixtures(t *testing.T) {
	fixtures := []struct {
		path         string
		wantMailto   string
		wantHTTP     string
		wantOneClick bool
	}{
		{
			path:         "testdata/substack/both-with-one-click.txt",
			wantMailto:   "mailto:unsub@substack.com",
			wantHTTP:     "https://example.substack.com/unsubscribe",
			wantOneClick: true,
		},
		{
			path:       "testdata/substack/mailto-only.txt",
			wantMailto: "mailto:unsub@substack.com",
		},
		{
			path:     "testdata/mailchimp/https-only.txt",
			wantHTTP: "https://mailchimp.com/unsubscribe?id=abc123",
		},
		{
			path:         "testdata/sendgrid/both-with-one-click.txt",
			wantMailto:   "mailto:unsubscribe@sendgrid.net",
			wantHTTP:     "https://sendgrid.net/unsubscribe?token=xyz",
			wantOneClick: true,
		},
	}

	for _, tt := range fixtures {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			data, err := os.ReadFile(tt.path)
			if err != nil {
				t.Fatalf("failed to read fixture %s: %v", tt.path, err)
			}

			listUnsub, listUnsubPost := parseFixtureHeaders(string(data))

			result, err := Parse(listUnsub, listUnsubPost)
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}

			if result.MailtoURI != tt.wantMailto {
				t.Errorf("MailtoURI = %q, want %q", result.MailtoURI, tt.wantMailto)
			}
			if result.HTTPURL != tt.wantHTTP {
				t.Errorf("HTTPURL = %q, want %q", result.HTTPURL, tt.wantHTTP)
			}
			if result.SupportsOneClick != tt.wantOneClick {
				t.Errorf("SupportsOneClick = %v, want %v", result.SupportsOneClick, tt.wantOneClick)
			}
		})
	}
}

// parseFixtureHeaders extracts List-Unsubscribe and List-Unsubscribe-Post
// values from raw header text.
func parseFixtureHeaders(raw string) (listUnsub string, listUnsubPost string) {
	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(line), "list-unsubscribe:") && !strings.HasPrefix(strings.ToLower(line), "list-unsubscribe-post:") {
			listUnsub = strings.TrimSpace(strings.TrimPrefix(line, "List-Unsubscribe:"))
			listUnsub = strings.TrimSpace(strings.TrimPrefix(listUnsub, "list-unsubscribe:"))
		}
		if strings.HasPrefix(strings.ToLower(line), "list-unsubscribe-post:") {
			listUnsubPost = strings.TrimSpace(strings.TrimPrefix(line, "List-Unsubscribe-Post:"))
			listUnsubPost = strings.TrimSpace(strings.TrimPrefix(listUnsubPost, "list-unsubscribe-post:"))
		}
	}
	return
}
