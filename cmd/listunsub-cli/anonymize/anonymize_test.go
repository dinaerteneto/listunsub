package anonymize

import (
	"strings"
	"testing"
)

func TestAnonymize_EmailReplaced(t *testing.T) {
	fields := HeaderFields{
		Sender:              "John Doe <john@example.com>",
		ListUnsubscribe:     "<mailto:unsub@example.com>, <https://example.com/unsub?id=123>",
		ListUnsubscribePost: "List-Unsubscribe=One-Click",
	}

	result := Anonymize(fields, "example")

	if !strings.Contains(result.Sender, "user@example.com") {
		t.Errorf("Sender should contain 'user@example.com', got %q", result.Sender)
	}
	if strings.Contains(result.Sender, "john@example.com") {
		t.Errorf("Sender should not contain original email, got %q", result.Sender)
	}
	if !strings.Contains(result.ListUnsubscribe, "user@example.com") {
		t.Errorf("ListUnsubscribe should contain anonymized email, got %q", result.ListUnsubscribe)
	}
	if strings.Contains(result.ListUnsubscribe, "unsub@example.com") {
		t.Errorf("ListUnsubscribe should not contain original email, got %q", result.ListUnsubscribe)
	}
	// Post header should pass through unchanged
	if result.ListUnsubscribePost != "List-Unsubscribe=One-Click" {
		t.Errorf("ListUnsubscribePost = %q, want unchanged", result.ListUnsubscribePost)
	}
}

func TestAnonymize_EmptyFields(t *testing.T) {
	fields := HeaderFields{}
	result := Anonymize(fields, "test")

	if result.Sender != "" {
		t.Errorf("empty Sender should remain empty, got %q", result.Sender)
	}
	if result.ListUnsubscribe != "" {
		t.Errorf("empty ListUnsubscribe should remain empty, got %q", result.ListUnsubscribe)
	}
}

func TestAnonymizeSender_NameAnonymized(t *testing.T) {
	sender := "Newsletter Team <news@substack.com>"
	result := anonymizeSender(sender, "substack")

	if strings.Contains(result, "Newsletter Team") {
		t.Errorf("Sender should not contain original name, got %q", result)
	}
	if !strings.Contains(result, "substack-sender-") {
		t.Errorf("Sender should contain anonymized name, got %q", result)
	}
	if !strings.Contains(result, "user@substack.com") {
		t.Errorf("Sender should contain anonymized email, got %q", result)
	}
}

func TestAnonymizeSender_EmailOnly(t *testing.T) {
	sender := "user@substack.com"
	result := anonymizeSender(sender, "substack")

	if result != "user@substack.com" {
		t.Errorf("Email-only sender = %q, want %q", result, "user@substack.com")
	}
}

func TestAnonymizeSender_Empty(t *testing.T) {
	result := anonymizeSender("", "test")
	if result != "" {
		t.Errorf("empty sender should remain empty, got %q", result)
	}
}

func TestAnonymizeName_Deterministic(t *testing.T) {
	name1 := anonymizeName("John Doe", "test")
	name2 := anonymizeName("John Doe", "test")

	if name1 != name2 {
		t.Errorf("anonymizeName not deterministic: %q != %q", name1, name2)
	}
}

func TestAnonymizeName_DifferentInputs(t *testing.T) {
	name1 := anonymizeName("John Doe", "test")
	name2 := anonymizeName("Jane Smith", "test")

	if name1 == name2 {
		t.Errorf("different names should produce different outputs: %q == %q", name1, name2)
	}
}

func TestAnonymizeUnsubscribe_URLPreservesGateway(t *testing.T) {
	raw := "<https://example.substack.com/unsubscribe?token=abc123>"
	result := anonymizeUnsubscribe(raw, "substack")

	// Gateway domain should be preserved
	if !strings.Contains(result, "example.substack.com") {
		t.Errorf("Gateway domain should be preserved, got %q", result)
	}
	// Query params should be preserved (structure)
	if !strings.Contains(result, "unsubscribe") {
		t.Errorf("URL path should be preserved, got %q", result)
	}
}

func TestAnonymizeUnsubscribe_NonGatewayDomain(t *testing.T) {
	raw := "<https://personal-site.com/unsub?id=secret>"
	result := anonymizeUnsubscribe(raw, "substack")

	// Non-gateway domain should be anonymized
	if strings.Contains(result, "personal-site.com") {
		t.Errorf("Non-gateway domain should be anonymized, got %q", result)
	}
	if !strings.Contains(result, "anonymized-") {
		t.Errorf("Should contain anonymized domain, got %q", result)
	}
}

func TestAnonymizeURL_StructurePreserved(t *testing.T) {
	url := "https://example.substack.com/unsubscribe?token=abc"
	result := anonymizeURL(url, "substack")

	if !strings.HasPrefix(result, "https://") {
		t.Errorf("URL scheme should be preserved, got %q", result)
	}
	if !strings.Contains(result, "/unsubscribe") {
		t.Errorf("URL path should be preserved, got %q", result)
	}
	// Query params are preserved in structure but may be anonymized
	if !strings.Contains(result, "?") {
		t.Errorf("URL should preserve query structure, got %q", result)
	}
}

func TestAnonymizeRawHeader_FromHeader(t *testing.T) {
	raw := "From: John Doe <john@example.com>\nList-Unsubscribe: <mailto:unsub@example.com>"
	result := AnonymizeRawHeader(raw, "example")

	if strings.Contains(result, "john@example.com") {
		t.Errorf("Raw header should not contain original email, got %q", result)
	}
	if !strings.Contains(result, "From:") {
		t.Errorf("Should preserve From: prefix, got %q", result)
	}
}

func TestAnonymizeRawHeader_PassThrough(t *testing.T) {
	raw := "List-Unsubscribe-Post: List-Unsubscribe=One-Click"
	result := AnonymizeRawHeader(raw, "test")

	if result != raw {
		t.Errorf("Pass-through header changed: got %q, want %q", result, raw)
	}
}

func TestAnonymizeRawHeader_Empty(t *testing.T) {
	result := AnonymizeRawHeader("", "test")
	if result != "" {
		t.Errorf("empty input should produce empty output, got %q", result)
	}
}

func TestAnonymize_Deterministic(t *testing.T) {
	fields := HeaderFields{
		Sender:              "Test User <test@substack.com>",
		ListUnsubscribe:     "<https://substack.com/unsub>",
		ListUnsubscribePost: "List-Unsubscribe=One-Click",
	}

	result1 := Anonymize(fields, "substack")
	result2 := Anonymize(fields, "substack")

	if result1 != result2 {
		t.Errorf("Anonymize not deterministic:\n%v\n!=\n%v", result1, result2)
	}
}

func TestAnonymizeDomain_GatewayPreserved(t *testing.T) {
	domain := "mail.substack.com"
	result := anonymizeDomain(domain, "substack")

	if result != domain {
		t.Errorf("Gateway domain should be preserved, got %q, want %q", result, domain)
	}
}

func TestAnonymizeDomain_NonGatewayAnonymized(t *testing.T) {
	domain := "personal-domain.com"
	result := anonymizeDomain(domain, "substack")

	if result == domain {
		t.Errorf("Non-gateway domain should be anonymized, got %q", result)
	}
	if !strings.Contains(result, "anonymized-") {
		t.Errorf("Should contain anonymized prefix, got %q", result)
	}
}
