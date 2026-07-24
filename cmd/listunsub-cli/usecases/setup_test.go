package usecases

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/config"

	"golang.org/x/oauth2"
)

// mockKeychainStore is a test double for keychain.Store.
type mockKeychainStore struct {
	tokens map[string]string
	setErr error
}

func (m *mockKeychainStore) Set(email, token string) error {
	if m.setErr != nil {
		return m.setErr
	}
	if m.tokens == nil {
		m.tokens = make(map[string]string)
	}
	m.tokens[email] = token
	return nil
}

func (m *mockKeychainStore) Get(email string) (string, error) {
	token, ok := m.tokens[email]
	if !ok {
		return "", fmt.Errorf("keychain: no credential found for %q", email)
	}
	return token, nil
}

func (m *mockKeychainStore) Remove(email string) error {
	if m.tokens == nil {
		return fmt.Errorf("keychain: no credential found for %q", email)
	}
	delete(m.tokens, email)
	return nil
}

// mockHTTPClient is a test double for http.Client.
type mockHTTPClient struct {
	statusCode int
	err        error
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &http.Response{StatusCode: m.statusCode}, nil
}

func TestSetupUseCase_Execute_Success(t *testing.T) {
	// Override config paths for testing
	origGetConfigPath := config.GetConfigPath
	origGetConfigDir := config.GetConfigDir
	dir := t.TempDir()
	config.GetConfigPath = func() (string, error) {
		return filepath.Join(dir, "config.yaml"), nil
	}
	config.GetConfigDir = func() (string, error) {
		return dir, nil
	}
	defer func() {
		config.GetConfigPath = origGetConfigPath
		config.GetConfigDir = origGetConfigDir
	}()

	store := &mockKeychainStore{tokens: make(map[string]string)}
	deps := SetupDeps{
		OAuthConfig:   &oauth2.Config{},
		KeychainStore: store,
		BrowserOpener: func(url string) error { return nil },
	}

	// Mock HTTP client for connection test
	origHTTPClient := http.DefaultClient
	http.DefaultClient = &http.Client{
		Transport: &mockRoundTripper{statusCode: 200},
	}
	defer func() { http.DefaultClient = origHTTPClient }()

	uc := NewSetupUseCase(deps)
	token := &oauth2.Token{AccessToken: "test-token"}

	err := uc.Execute(context.Background(), "test@gmail.com", token)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify token was stored
	if store.tokens["test@gmail.com"] == "" {
		t.Error("expected token to be stored in keychain")
	}
}

func TestSetupUseCase_Execute_ConnectionTestFails(t *testing.T) {
	store := &mockKeychainStore{tokens: make(map[string]string)}
	deps := SetupDeps{
		OAuthConfig:   &oauth2.Config{},
		KeychainStore: store,
		BrowserOpener: func(url string) error { return nil },
	}

	// Mock HTTP client to return error
	origHTTPClient := http.DefaultClient
	http.DefaultClient = &http.Client{
		Transport: &mockRoundTripper{err: fmt.Errorf("connection failed")},
	}
	defer func() { http.DefaultClient = origHTTPClient }()

	uc := NewSetupUseCase(deps)
	token := &oauth2.Token{AccessToken: "test-token"}

	err := uc.Execute(context.Background(), "test@gmail.com", token)
	if err == nil {
		t.Fatal("expected error when connection test fails, got nil")
	}
	if !strings.Contains(err.Error(), "connection test failed") {
		t.Errorf("expected 'connection test failed' error, got %v", err)
	}
}

func TestSetupUseCase_Execute_KeychainSaveFails(t *testing.T) {
	store := &mockKeychainStore{setErr: fmt.Errorf("keychain error")}
	deps := SetupDeps{
		OAuthConfig:   &oauth2.Config{},
		KeychainStore: store,
		BrowserOpener: func(url string) error { return nil },
	}

	// Mock HTTP client to succeed
	origHTTPClient := http.DefaultClient
	http.DefaultClient = &http.Client{
		Transport: &mockRoundTripper{statusCode: 200},
	}
	defer func() { http.DefaultClient = origHTTPClient }()

	uc := NewSetupUseCase(deps)
	token := &oauth2.Token{AccessToken: "test-token"}

	err := uc.Execute(context.Background(), "test@gmail.com", token)
	if err == nil {
		t.Fatal("expected error when keychain save fails, got nil")
	}
	if !strings.Contains(err.Error(), "failed to store credential") {
		t.Errorf("expected 'failed to store credential' error, got %v", err)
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
	// Test that serialization handles normal tokens correctly
	token := &oauth2.Token{AccessToken: "simple-token"}

	serialized := serializeToken(token)
	if !strings.Contains(serialized, "simple-token") {
		t.Errorf("missing access token in serialized output: %q", serialized)
	}
}

// mockRoundTripper is a test double for http.RoundTripper.
type mockRoundTripper struct {
	statusCode int
	err        error
}

func (m *mockRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &http.Response{StatusCode: m.statusCode}, nil
}
