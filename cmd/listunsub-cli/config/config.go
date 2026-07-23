package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	configDirName  = "listunsub"
	configFileName = "config.yaml"
)

// Account represents a single email account configuration.
type Account struct {
	Email    string `yaml:"email"`
	Provider string `yaml:"provider"`
}

// Config holds the full CLI configuration.
type Config struct {
	Accounts       []Account `yaml:"accounts"`
	TargetSenders  []string  `yaml:"target_senders"`
}

// ConfigPath returns the absolute path to the config file.
func ConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("config: cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".config", configDirName, configFileName), nil
}

// ConfigDir returns the absolute path to the config directory.
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("config: cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".config", configDirName), nil
}

var (
	// GetConfigPath is overridable for testing.
	GetConfigPath = func() (string, error) { return ConfigPath() }
	// GetConfigDir is overridable for testing.
	GetConfigDir = func() (string, error) { return ConfigDir() }
)

// Load reads the config file from disk. Returns an empty config if the file
// does not exist. Returns an error for malformed YAML or I/O failures.
func Load() (*Config, error) {
	path, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("config: failed to read %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config: failed to parse %q: %w", path, err)
	}

	return &cfg, nil
}

// Save writes the config to disk, creating the directory structure if needed.
func Save(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("config: nil config")
	}

	dir, err := GetConfigDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("config: failed to create directory %q: %w", dir, err)
	}

	path, err := GetConfigPath()
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("config: failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("config: failed to write %q: %w", path, err)
	}

	return nil
}
