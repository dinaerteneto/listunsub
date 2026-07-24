package usecases

import (
	"strings"
	"testing"
)

func TestStdinPrompter_Confirm(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    bool
		wantErr bool
	}{
		{"y returns true", "y\n", true, false},
		{"n returns false", "n\n", false, false},
		{"Y returns true (case-insensitive)", "Y\n", true, false},
		{"N returns false (case-insensitive)", "N\n", false, false},
		{"yes returns true", "yes\n", true, false},
		{"no returns false", "no\n", false, false},
		{"YES returns true", "YES\n", true, false},
		{"NO returns false", "NO\n", false, false},
		{"empty input returns error", "\n", false, true},
		{"whitespace returns error", "   \n", false, true},
		{"invalid input returns error", "maybe\n", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prompter := NewPrompterWithReader(strings.NewReader(tt.input))
			got, err := prompter.Confirm("Execute? [y/N]: ")

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewStdinPrompter(t *testing.T) {
	p := NewStdinPrompter()
	if p == nil {
		t.Fatal("NewStdinPrompter returned nil")
	}
	if p.reader == nil {
		t.Fatal("NewStdinPrompter returned nil reader")
	}
}

func TestNewPrompterWithReader(t *testing.T) {
	reader := strings.NewReader("y\n")
	p := NewPrompterWithReader(reader)
	if p == nil {
		t.Fatal("NewPrompterWithReader returned nil")
	}
	if p.reader == nil {
		t.Fatal("NewPrompterWithReader returned nil reader")
	}

	got, err := p.Confirm("Test? [y/N]: ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got {
		t.Error("expected true for 'y' input, got false")
	}
}
