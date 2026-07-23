package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/config"
)

// setupTestConfigForCommands overrides config paths for testing.
func setupTestConfigForCommands(t *testing.T) (dir string, cleanup func()) {
	t.Helper()
	dir = t.TempDir()
	origGetConfigPath := config.GetConfigPath
	origGetConfigDir := config.GetConfigDir
	config.GetConfigPath = func() (string, error) {
		return filepath.Join(dir, "config.yaml"), nil
	}
	config.GetConfigDir = func() (string, error) {
		return dir, nil
	}
	return dir, func() {
		config.GetConfigPath = origGetConfigPath
		config.GetConfigDir = origGetConfigDir
	}
}

func TestConfigList_NoAccounts(t *testing.T) {
	_, cleanup := setupTestConfigForCommands(t)
	defer cleanup()

	err := runConfigList()
	if err != nil {
		t.Fatalf("runConfigList returned error: %v", err)
	}
	// Should print "No accounts configured" message
}

func TestConfigList_WithAccounts(t *testing.T) {
	_, cleanup := setupTestConfigForCommands(t)
	defer cleanup()

	// Write a config with accounts
	cfg := &config.Config{
		Accounts: []config.Account{
			{Email: "user@gmail.com", Provider: "gmail"},
			{Email: "test@gmail.com", Provider: "gmail"},
		},
	}
	if err := config.Save(cfg); err != nil {
		t.Fatalf("failed to save test config: %v", err)
	}

	err := runConfigList()
	if err != nil {
		t.Fatalf("runConfigList returned error: %v", err)
	}
}

func TestConfigRemove_InvalidEmail(t *testing.T) {
	_, cleanup := setupTestConfigForCommands(t)
	defer cleanup()

	err := runConfigRemove("invalid-email")
	if err == nil {
		t.Fatal("expected error for invalid email, got nil")
	}
	if !strings.Contains(err.Error(), "invalid email") {
		t.Errorf("expected 'invalid email' error, got %v", err)
	}
}

func TestConfigRemove_NonExistentAccount(t *testing.T) {
	_, cleanup := setupTestConfigForCommands(t)
	defer cleanup()

	// Write empty config
	cfg := &config.Config{}
	if err := config.Save(cfg); err != nil {
		t.Fatalf("failed to save test config: %v", err)
	}

	err := runConfigRemove("nonexistent@gmail.com")
	if err == nil {
		t.Fatal("expected error for non-existent account, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' error, got %v", err)
	}
}

func TestConfigRemove_Success(t *testing.T) {
	_, cleanup := setupTestConfigForCommands(t)
	defer cleanup()

	// Write config with an account
	cfg := &config.Config{
		Accounts: []config.Account{
			{Email: "keep@gmail.com", Provider: "gmail"},
			{Email: "remove@gmail.com", Provider: "gmail"},
		},
	}
	if err := config.Save(cfg); err != nil {
		t.Fatalf("failed to save test config: %v", err)
	}

	// Use mock keychain
	origKeychainStore := keychainStore
	keychainStore = &mockKeychainStore{tokens: make(map[string]string)}
	defer func() { keychainStore = origKeychainStore }()

	err := runConfigRemove("remove@gmail.com")
	if err != nil {
		t.Fatalf("runConfigRemove returned error: %v", err)
	}

	// Verify account was removed from config
	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config after removal: %v", err)
	}
	if len(loaded.Accounts) != 1 {
		t.Errorf("expected 1 account after removal, got %d", len(loaded.Accounts))
	}
	if loaded.Accounts[0].Email != "keep@gmail.com" {
		t.Errorf("expected remaining account %q, got %q", "keep@gmail.com", loaded.Accounts[0].Email)
	}
}

func TestConfigRemove_KeychainFailure(t *testing.T) {
	_, cleanup := setupTestConfigForCommands(t)
	defer cleanup()

	// Write config with an account
	cfg := &config.Config{
		Accounts: []config.Account{
			{Email: "remove@gmail.com", Provider: "gmail"},
		},
	}
	if err := config.Save(cfg); err != nil {
		t.Fatalf("failed to save test config: %v", err)
	}

	// Use mock keychain that fails on Remove
	origKeychainStore := keychainStore
	keychainStore = &mockKeychainStore{removeErr: true, tokens: make(map[string]string)}
	defer func() { keychainStore = origKeychainStore }()

	// Should succeed but print warning
	err := runConfigRemove("remove@gmail.com")
	if err != nil {
		t.Fatalf("runConfigRemove should succeed even with keychain failure: %v", err)
	}

	// Verify config was still updated
	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	if len(loaded.Accounts) != 0 {
		t.Errorf("expected 0 accounts after removal, got %d", len(loaded.Accounts))
	}
}

func TestConfigCmd_Help(t *testing.T) {
	cmd := NewConfigCmd()
	if cmd.Use != "config" {
		t.Errorf("Use = %q, want %q", cmd.Use, "config")
	}
	if len(cmd.Commands()) != 2 {
		t.Errorf("expected 2 subcommands, got %d", len(cmd.Commands()))
	}
}

func TestConfigListCmd_Help(t *testing.T) {
	cmd := newConfigListCmd()
	if cmd.Use != "list" {
		t.Errorf("Use = %q, want %q", cmd.Use, "list")
	}
}

func TestConfigRemoveCmd_Help(t *testing.T) {
	cmd := newConfigRemoveCmd()
	if cmd.Use != "remove <email>" {
		t.Errorf("Use = %q, want %q", cmd.Use, "remove <email>")
	}
}

// mockKeychainStore is a test double for keychain.Store.
type mockKeychainStore struct {
	tokens    map[string]string
	removeErr bool
}

func (m *mockKeychainStore) Set(email, token string) error {
	m.tokens[email] = token
	return nil
}

func (m *mockKeychainStore) Get(email string) (string, error) {
	token, ok := m.tokens[email]
	if !ok {
		return "", os.ErrNotExist
	}
	return token, nil
}

func (m *mockKeychainStore) Remove(email string) error {
	if m.removeErr {
		return os.ErrPermission
	}
	delete(m.tokens, email)
	return nil
}
