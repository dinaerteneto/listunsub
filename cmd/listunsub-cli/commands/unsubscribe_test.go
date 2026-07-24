package commands

import (
	"testing"
)

func TestUnsubscribeCmd_Help(t *testing.T) {
	cmd := NewUnsubscribeCmd()
	if cmd.Use != "unsubscribe <sender>" {
		t.Errorf("Use = %q, want %q", cmd.Use, "unsubscribe <sender>")
	}
	if cmd.Short == "" {
		t.Error("Short description is empty")
	}
	if cmd.Args == nil {
		t.Error("Args validator is nil")
	}
}

func TestUnsubscribeCmd_Flags(t *testing.T) {
	cmd := NewUnsubscribeCmd()

	// Check --email flag
	emailFlag := cmd.Flags().Lookup("email")
	if emailFlag == nil {
		t.Error("expected --email flag to be registered")
	}
	if emailFlag.DefValue != "" {
		t.Errorf("expected --email default to be empty, got %q", emailFlag.DefValue)
	}

	// Check --execute flag
	executeFlag := cmd.Flags().Lookup("execute")
	if executeFlag == nil {
		t.Error("expected --execute flag to be registered")
	}
	if executeFlag.DefValue != "false" {
		t.Errorf("expected --execute default to be false, got %q", executeFlag.DefValue)
	}

	// Check --method flag
	methodFlag := cmd.Flags().Lookup("method")
	if methodFlag == nil {
		t.Error("expected --method flag to be registered")
	}
	if methodFlag.DefValue != "auto" {
		t.Errorf("expected --method default to be 'auto', got %q", methodFlag.DefValue)
	}
}
