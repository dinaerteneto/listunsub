package anonymize

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

var (
	// emailRegex matches email addresses in headers.
	emailRegex = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)

	// urlRegex matches URLs in headers.
	urlRegex = regexp.MustCompile(`https?://[a-zA-Z0-9._/-]+`)

	// nameInAngleBrackets matches "Name <email>" patterns.
	nameInAngleBrackets = regexp.MustCompile(`([^<]+)\s*<`)
)

// HeaderFields holds the fields of an email header that can be anonymized.
type HeaderFields struct {
	Sender              string
	ListUnsubscribe     string
	ListUnsubscribePost string
}

// Anonymize scrubs personal data from header fields while preserving structure.
// The gateway parameter determines the domain placeholder (e.g., "substack" → "user@substack.com").
func Anonymize(fields HeaderFields, gateway string) HeaderFields {
	return HeaderFields{
		Sender:              anonymizeSender(fields.Sender, gateway),
		ListUnsubscribe:     anonymizeUnsubscribe(fields.ListUnsubscribe, gateway),
		ListUnsubscribePost: fields.ListUnsubscribePost, // Already non-personal
	}
}

// anonymizeSender replaces personal names and emails with generic placeholders.
func anonymizeSender(raw, gateway string) string {
	if raw == "" {
		return ""
	}

	// Replace email with gateway-specific placeholder
	anonymized := emailRegex.ReplaceAllStringFunc(raw, func(email string) string {
		return fmt.Sprintf("user@%s.com", gateway)
	})

	// Replace display name with generic label
	anonymized = nameInAngleBrackets.ReplaceAllStringFunc(anonymized, func(match string) string {
		name := strings.TrimSpace(strings.TrimSuffix(match, "<"))
		if name == "" {
			return match
		}
		return fmt.Sprintf("%s <", anonymizeName(name, gateway))
	})

	// If no angle brackets, just anonymize any remaining email
	if !strings.Contains(anonymized, "<") {
		anonymized = emailRegex.ReplaceAllString(anonymized, fmt.Sprintf("user@%s.com", gateway))
	}

	return anonymized
}

// anonymizeName replaces a personal name with a deterministic generic label.
func anonymizeName(name, gateway string) string {
	hash := sha256.Sum256([]byte(name))
	shortHex := hex.EncodeToString(hash[:4])
	return fmt.Sprintf("%s-sender-%s", gateway, shortHex)
}

// anonymizeUnscrub replaces personal URLs with anonymized versions preserving gateway domain.
func anonymizeUnsubscribe(raw, gateway string) string {
	if raw == "" {
		return ""
	}

	// Anonymize URLs while preserving the gateway domain pattern
	anonymized := urlRegex.ReplaceAllStringFunc(raw, func(url string) string {
		return anonymizeURL(url, gateway)
	})

	// Anonymize any remaining email addresses
	anonymized = emailRegex.ReplaceAllStringFunc(anonymized, func(email string) string {
		return fmt.Sprintf("user@%s.com", gateway)
	})

	return anonymized
}

// anonymizeURL replaces a URL with an anonymized version preserving the gateway domain.
func anonymizeURL(url, gateway string) string {
	// Extract domain from URL
	parts := strings.SplitN(url, "://", 2)
	if len(parts) != 2 {
		return url
	}
	scheme := parts[0]
	rest := parts[1]

	// Split domain from path
	slashIdx := strings.Index(rest, "/")
	var domain, path string
	if slashIdx >= 0 {
		domain = rest[:slashIdx]
		path = rest[slashIdx:]
	} else {
		domain = rest
		path = ""
	}

	// Extract the gateway domain part (e.g., "substack.com" from "example.substack.com")
	anonymizedDomain := anonymizeDomain(domain, gateway)

	return fmt.Sprintf("%s://%s%s", scheme, anonymizedDomain, path)
}

// anonymizeDomain replaces personal subdomains with anonymized versions.
func anonymizeDomain(domain, gateway string) string {
	// For known gateway domains, preserve them
	if strings.Contains(domain, gateway) {
		return domain
	}

	// Otherwise, anonymize the domain
	hash := sha256.Sum256([]byte(domain))
	shortHex := hex.EncodeToString(hash[:4])
	return fmt.Sprintf("anonymized-%s.example.com", shortHex)
}

// AnonymizeRawHeader anonymizes a raw header string (multi-line).
func AnonymizeRawHeader(raw, gateway string) string {
	lines := strings.Split(raw, "\n")
	var result []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), "from:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "From:"))
			value = strings.TrimSpace(strings.TrimPrefix(value, "from:"))
			anonymized := anonymizeSender(value, gateway)
			result = append(result, "From: "+anonymized)
		} else if strings.HasPrefix(strings.ToLower(line), "list-unsubscribe-post:") {
			// Pass through unchanged — no personal data
			result = append(result, line)
		} else if strings.HasPrefix(strings.ToLower(line), "list-unsubscribe:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "List-Unsubscribe:"))
			value = strings.TrimSpace(strings.TrimPrefix(value, "list-unsubscribe:"))
			anonymized := anonymizeUnsubscribe(value, gateway)
			result = append(result, "List-Unsubscribe: "+anonymized)
		} else {
			// Pass through other headers unchanged
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}
