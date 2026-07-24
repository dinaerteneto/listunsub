package commands

import (
	"testing"
)

func TestCleanCmd_Help(t *testing.T) {
	cmd := NewCleanCmd()
	if cmd.Use != "clean" {
		t.Errorf("Use = %q, want %q", cmd.Use, "clean")
	}
	if cmd.Short == "" {
		t.Error("Short description is empty")
	}
}

func TestCleanCmd_Flags(t *testing.T) {
	cmd := NewCleanCmd()

	flags := []struct {
		name      string
		shorthand string
	}{
		{"email", "e"},
		{"execute", ""},
		{"from-json", ""},
		{"from-latest-run", ""},
		{"yes", ""},
	}

	for _, f := range flags {
		if cmd.Flags().Lookup(f.name) == nil {
			t.Errorf("expected --%s flag to be registered", f.name)
		}
		if f.shorthand != "" && cmd.Flags().ShorthandLookup(f.shorthand) == nil {
			t.Errorf("expected -%s shorthand to be registered", f.shorthand)
		}
	}
}
