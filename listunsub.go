package listunsub

import (
	"strings"
)

// Result holds the parsed contents of a List-Unsubscribe header pair.
type Result struct {
	MailtoURI        string // e.g. "mailto:unsub@example.com" — empty if absent
	HTTPURL          string // e.g. "https://example.com/unsub?id=123" — empty if absent
	SupportsOneClick bool   // true if List-Unsubscribe-Post: List-Unsubscribe=One-Click also present
}

// Parse parses the raw value of a List-Unsubscribe header (RFC 2369) and,
// if provided, the List-Unsubscribe-Post header (RFC 8058) to determine
// one-click unsubscribe support.
func Parse(listUnsub string, listUnsubPost string) (*Result, error) {
	listUnsub = strings.TrimSpace(listUnsub)
	if listUnsub == "" {
		return nil, ErrEmptyHeader
	}

	r := &Result{}

	entries := splitEntries(listUnsub)
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		// Strip angle brackets if present: <mailto:...> or <https://...>
		if strings.HasPrefix(entry, "<") && strings.HasSuffix(entry, ">") {
			entry = entry[1 : len(entry)-1]
			entry = strings.TrimSpace(entry)
		}

		lower := strings.ToLower(entry)
		switch {
		case strings.HasPrefix(lower, "mailto:"):
			if r.MailtoURI == "" {
				r.MailtoURI = entry
			}
		case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
			if r.HTTPURL == "" {
				r.HTTPURL = entry
			}
		default:
			return nil, ErrMalformedHeader
		}
	}

	if r.MailtoURI == "" && r.HTTPURL == "" {
		return nil, ErrMalformedHeader
	}

	r.SupportsOneClick = ParseOneClickPost(listUnsubPost)

	return r, nil
}

// ParseOneClickPost reports whether the List-Unsubscribe-Post header value
// indicates RFC 8058 one-click unsubscribe support
// (i.e. "List-Unsubscribe=One-Click").
func ParseOneClickPost(header string) bool {
	header = strings.TrimSpace(header)
	return strings.EqualFold(header, "List-Unsubscribe=One-Click")
}

// splitEntries splits a List-Unsubscribe header value by commas,
// respecting that entries may be wrapped in angle brackets.
func splitEntries(header string) []string {
	var entries []string
	var current strings.Builder
	inBracket := false

	for _, ch := range header {
		switch ch {
		case '<':
			inBracket = true
			current.WriteRune(ch)
		case '>':
			inBracket = false
			current.WriteRune(ch)
		case ',':
			if inBracket {
				current.WriteRune(ch)
			} else {
				entries = append(entries, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(ch)
		}
	}

	if current.Len() > 0 {
		entries = append(entries, current.String())
	}

	return entries
}
