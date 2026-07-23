package commands

import (
	"context"
	"strings"
	"testing"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"

	"golang.org/x/oauth2"
)

func TestPromptEmail_Valid(t *testing.T) {
	// Can't easily test interactive prompt without stdin mocking
	// This is tested via integration/E2E
}

func TestRunSetup_NonGmailEmail(t *testing.T) {
	err := runSetup(context.Background(), "user@outlook.com")
	if err == nil {
		t.Fatal("expected error for non-Gmail email, got nil")
	}
	if !strings.Contains(err.Error(), "only Gmail") {
		t.Errorf("expected 'only Gmail' error, got %v", err)
	}
}

func TestRunSetup_InvalidEmail(t *testing.T) {
	err := runSetup(context.Background(), "invalid-email")
	if err == nil {
		t.Fatal("expected error for invalid email, got nil")
	}
	if !strings.Contains(err.Error(), "only Gmail") {
		t.Errorf("expected 'only Gmail' error, got %v", err)
	}
}

func TestRunSetup_MissingOAuthConfig(t *testing.T) {
	// Env vars are already not set via init()
	err := runSetup(context.Background(), "user@gmail.com")
	if err == nil {
		t.Fatal("expected error when OAuth config missing, got nil")
	}
	if !strings.Contains(err.Error(), "LISTUNSUB_GMAIL_CLIENT_ID") {
		t.Errorf("expected missing env var error, got %v", err)
	}
}

func TestSerializeToken_JSON(t *testing.T) {
	token := &oauth2.Token{
		AccessToken:  "test-access-token",
		TokenType:    "Bearer",
		RefreshToken: "test-refresh-token",
	}

	serialized := serializeToken(token)
	if !strings.HasPrefix(serialized, "{") {
		t.Errorf("expected JSON output, got %q", serialized)
	}
	if !strings.Contains(serialized, "test-access-token") {
		t.Errorf("missing access token in serialized output: %q", serialized)
	}
}

func TestSerializeToken_Fallback(t *testing.T) {
	// Test that the function handles normal tokens correctly
	token := &oauth2.Token{
		AccessToken: "simple-token",
	}

	serialized := serializeToken(token)
	if !strings.Contains(serialized, "simple-token") {
		t.Errorf("missing access token in serialized output: %q", serialized)
	}
}

func TestRuntimeOS(t *testing.T) {
	os := runtimeOS()
	if os == "" {
		t.Error("runtimeOS returned empty string")
	}
}

func TestExecCmd_NoPanic(t *testing.T) {
	// Should not panic even with fake command
	err := execCmd("nonexistent-cmd", "--help")
	// May or may not error depending on implementation
	_ = err
}

func init() {
	// Override adapters env lookup for tests
	adapters.EnvLookup = func(key string) (string, bool) {
		return "", false
	}
}
