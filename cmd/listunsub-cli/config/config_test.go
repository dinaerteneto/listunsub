package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setupTestConfig overrides the config path to a temporary directory.
func setupTestConfig(t *testing.T) (dir string, cleanup func()) {
	t.Helper()
	dir = t.TempDir()
	origConfigPath := GetConfigPath
	origConfigDir := GetConfigDir
	GetConfigPath = func() (string, error) {
		return filepath.Join(dir, configFileName), nil
	}
	GetConfigDir = func() (string, error) {
		return dir, nil
	}
	return dir, func() {
		GetConfigPath = origConfigPath
		GetConfigDir = origConfigDir
	}
}

func TestLoad_MissingFile(t *testing.T) {
	_, cleanup := setupTestConfig(t)
	defer cleanup()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error for missing file: %v", err)
	}
	if cfg == nil {
		t.Fatal("Load returned nil config")
	}
	if len(cfg.Accounts) != 0 {
		t.Errorf("expected empty accounts, got %d", len(cfg.Accounts))
	}
	if len(cfg.TargetSenders) != 0 {
		t.Errorf("expected empty target_senders, got %d", len(cfg.TargetSenders))
	}
}

func TestLoad_ValidYAML(t *testing.T) {
	dir, cleanup := setupTestConfig(t)
	defer cleanup()

	// Write a valid config file directly
	path := filepath.Join(dir, configFileName)
	data := `accounts:
  - email: user@gmail.com
    provider: gmail
  - email: other@gmail.com
    provider: gmail
target_senders:
  - newsletter@example.com
`
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(cfg.Accounts) != 2 {
		t.Errorf("expected 2 accounts, got %d", len(cfg.Accounts))
	}
	if cfg.Accounts[0].Email != "user@gmail.com" {
		t.Errorf("expected first account email %q, got %q", "user@gmail.com", cfg.Accounts[0].Email)
	}
	if cfg.Accounts[0].Provider != "gmail" {
		t.Errorf("expected first account provider %q, got %q", "gmail", cfg.Accounts[0].Provider)
	}
	if len(cfg.TargetSenders) != 1 {
		t.Errorf("expected 1 target_sender, got %d", len(cfg.TargetSenders))
	}
	if cfg.TargetSenders[0] != "newsletter@example.com" {
		t.Errorf("expected target_sender %q, got %q", "newsletter@example.com", cfg.TargetSenders[0])
	}
}

func TestLoad_MalformedYAML(t *testing.T) {
	dir, cleanup := setupTestConfig(t)
	defer cleanup()

	path := filepath.Join(dir, configFileName)

	// Write invalid YAML
	if err := os.WriteFile(path, []byte("accounts:\n  - email: [invalid"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for malformed YAML, got nil")
	}
	if !strings.Contains(err.Error(), "failed to parse") {
		t.Errorf("expected 'failed to parse' error, got %v", err)
	}
}

func TestSave_CreatesDirectory(t *testing.T) {
	dir, cleanup := setupTestConfig(t)
	defer cleanup()

	cfg := &Config{
		Accounts: []Account{
			{Email: "user@gmail.com", Provider: "gmail"},
		},
	}

	err := Save(cfg)
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	// Verify directory was created
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Fatal("expected config directory to be created")
	}

	// Verify file exists and has content
	path := filepath.Join(dir, configFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read saved file: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("saved file is empty")
	}
	if !strings.Contains(string(data), "user@gmail.com") {
		t.Errorf("saved file missing account email, got:\n%s", string(data))
	}
}

func TestSave_NilConfig(t *testing.T) {
	_, cleanup := setupTestConfig(t)
	defer cleanup()

	err := Save(nil)
	if err == nil {
		t.Fatal("expected error for nil config, got nil")
	}
	if !strings.Contains(err.Error(), "nil config") {
		t.Errorf("expected 'nil config' error, got %v", err)
	}
}

func TestSave_EmptyConfig(t *testing.T) {
	_, cleanup := setupTestConfig(t)
	defer cleanup()

	cfg := &Config{}

	err := Save(cfg)
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	// Verify it round-trips
	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load after Save returned error: %v", err)
	}
	if len(loaded.Accounts) != 0 {
		t.Errorf("expected 0 accounts after round-trip, got %d", len(loaded.Accounts))
	}
	if len(loaded.TargetSenders) != 0 {
		t.Errorf("expected 0 target_senders after round-trip, got %d", len(loaded.TargetSenders))
	}
}

func TestLifecycle_SaveLoadRoundTrip(t *testing.T) {
	_, cleanup := setupTestConfig(t)
	defer cleanup()

	original := &Config{
		Accounts: []Account{
			{Email: "user@gmail.com", Provider: "gmail"},
			{Email: "test@outlook.com", Provider: "imap"},
		},
		TargetSenders: []string{"spam@example.com"},
	}

	err := Save(original)
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(loaded.Accounts) != len(original.Accounts) {
		t.Fatalf("expected %d accounts, got %d", len(original.Accounts), len(loaded.Accounts))
	}
	for i, acc := range original.Accounts {
		if loaded.Accounts[i].Email != acc.Email {
			t.Errorf("account[%d].Email = %q, want %q", i, loaded.Accounts[i].Email, acc.Email)
		}
		if loaded.Accounts[i].Provider != acc.Provider {
			t.Errorf("account[%d].Provider = %q, want %q", i, loaded.Accounts[i].Provider, acc.Provider)
		}
	}

	if len(loaded.TargetSenders) != len(original.TargetSenders) {
		t.Fatalf("expected %d target_senders, got %d", len(original.TargetSenders), len(loaded.TargetSenders))
	}
	if loaded.TargetSenders[0] != original.TargetSenders[0] {
		t.Errorf("target_senders[0] = %q, want %q", loaded.TargetSenders[0], original.TargetSenders[0])
	}
}

func TestLifecycle_MultipleCycles(t *testing.T) {
	_, cleanup := setupTestConfig(t)
	defer cleanup()

	for i := 0; i < 3; i++ {
		cfg := &Config{
			Accounts: []Account{
				{Email: "user@gmail.com", Provider: "gmail"},
			},
			TargetSenders: []string{"sender@example.com"},
		}
		if err := Save(cfg); err != nil {
			t.Fatalf("cycle %d: Save failed: %v", i, err)
		}
		loaded, err := Load()
		if err != nil {
			t.Fatalf("cycle %d: Load failed: %v", i, err)
		}
		if len(loaded.Accounts) != 1 {
			t.Errorf("cycle %d: expected 1 account, got %d", i, len(loaded.Accounts))
		}
	}
}

func TestConfigPath(t *testing.T) {
	path, err := ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath returned error: %v", err)
	}
	if !strings.Contains(path, "listunsub") {
		t.Errorf("expected path to contain 'listunsub', got %q", path)
	}
	if !strings.HasSuffix(path, "config.yaml") {
		t.Errorf("expected path to end with 'config.yaml', got %q", path)
	}
}

func TestConfigDir(t *testing.T) {
	dir, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir returned error: %v", err)
	}
	if !strings.Contains(dir, "listunsub") {
		t.Errorf("expected dir to contain 'listunsub', got %q", dir)
	}
}

func TestSave_OverwritesExisting(t *testing.T) {
	_, cleanup := setupTestConfig(t)
	defer cleanup()

	// Save initial config
	cfg1 := &Config{
		Accounts: []Account{{Email: "old@gmail.com", Provider: "gmail"}},
	}
	if err := Save(cfg1); err != nil {
		t.Fatalf("first Save failed: %v", err)
	}

	// Overwrite with different config
	cfg2 := &Config{
		Accounts: []Account{{Email: "new@gmail.com", Provider: "gmail"}},
	}
	if err := Save(cfg2); err != nil {
		t.Fatalf("second Save failed: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load after overwrite failed: %v", err)
	}
	if loaded.Accounts[0].Email != "new@gmail.com" {
		t.Errorf("expected overwritten email %q, got %q", "new@gmail.com", loaded.Accounts[0].Email)
	}
}

func TestLoad_ReadError(t *testing.T) {
	_, cleanup := setupTestConfig(t)
	defer cleanup()

	// Point to a directory instead of a file — should cause read error
	GetConfigPath = func() (string, error) { return t.TempDir(), nil }

	_, err := Load()
	if err == nil {
		t.Fatal("expected error when path is a directory, got nil")
	}
	if !strings.Contains(err.Error(), "failed to read") {
		t.Errorf("expected 'failed to read' error, got %v", err)
	}
}

func TestSave_MkdirAllError(t *testing.T) {
	_, cleanup := setupTestConfig(t)
	defer cleanup()

	// Point to an unwritable path (root-owned on most systems)
	GetConfigDir = func() (string, error) { return "/proc/does-not-exist/subdir", nil }

	cfg := &Config{Accounts: []Account{{Email: "test@gmail.com", Provider: "gmail"}}}
	err := Save(cfg)
	if err == nil {
		t.Fatal("expected error for unwritable directory, got nil")
	}
	if !strings.Contains(err.Error(), "failed to create directory") {
		t.Errorf("expected 'failed to create directory' error, got %v", err)
	}
}
