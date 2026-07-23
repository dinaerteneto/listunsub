package keychain

import (
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func init() {
	keyring.MockInit()
}

func TestStore_Set(t *testing.T) {
	store := &OSKeychain{}

	t.Run("stores token with correct key pattern", func(t *testing.T) {
		err := store.Set("user@gmail.com", "test-token-123")
		if err != nil {
			t.Fatalf("Set failed: %v", err)
		}

		got, err := store.Get("user@gmail.com")
		if err != nil {
			t.Fatalf("Get after Set failed: %v", err)
		}
		if got != "test-token-123" {
			t.Errorf("got token %q, want %q", got, "test-token-123")
		}
	})

	t.Run("empty email returns error", func(t *testing.T) {
		err := store.Set("", "some-token")
		if err == nil {
			t.Fatal("expected error for empty email, got nil")
		}
		if !strings.Contains(err.Error(), "empty email") {
			t.Errorf("expected 'empty email' error, got %v", err)
		}
	})

	t.Run("empty token returns error", func(t *testing.T) {
		err := store.Set("user@gmail.com", "")
		if err == nil {
			t.Fatal("expected error for empty token, got nil")
		}
		if !strings.Contains(err.Error(), "empty token") {
			t.Errorf("expected 'empty token' error, got %v", err)
		}
	})
}

func TestStore_Get(t *testing.T) {
	store := &OSKeychain{}

	t.Run("retrieves previously stored token", func(t *testing.T) {
		err := store.Set("get-test@gmail.com", "retrievable-token")
		if err != nil {
			t.Fatalf("Set failed: %v", err)
		}

		got, err := store.Get("get-test@gmail.com")
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		if got != "retrievable-token" {
			t.Errorf("got %q, want %q", got, "retrievable-token")
		}
	})

	t.Run("returns error for email with no stored credential", func(t *testing.T) {
		_, err := store.Get("nonexistent@gmail.com")
		if err == nil {
			t.Fatal("expected error for missing credential, got nil")
		}
	})

	t.Run("empty email returns error", func(t *testing.T) {
		_, err := store.Get("")
		if err == nil {
			t.Fatal("expected error for empty email, got nil")
		}
		if !strings.Contains(err.Error(), "empty email") {
			t.Errorf("expected 'empty email' error, got %v", err)
		}
	})
}

func TestStore_Remove(t *testing.T) {
	store := &OSKeychain{}

	t.Run("deletes stored credential successfully", func(t *testing.T) {
		err := store.Set("remove-test@gmail.com", "to-be-removed")
		if err != nil {
			t.Fatalf("Set failed: %v", err)
		}

		err = store.Remove("remove-test@gmail.com")
		if err != nil {
			t.Fatalf("Remove failed: %v", err)
		}

		_, err = store.Get("remove-test@gmail.com")
		if err == nil {
			t.Fatal("expected error after Remove, got nil")
		}
	})

	t.Run("returns error for email with no stored credential", func(t *testing.T) {
		err := store.Remove("nonexistent@gmail.com")
		if err == nil {
			t.Fatal("expected error for missing credential, got nil")
		}
	})

	t.Run("empty email returns error", func(t *testing.T) {
		err := store.Remove("")
		if err == nil {
			t.Fatal("expected error for empty email, got nil")
		}
		if !strings.Contains(err.Error(), "empty email") {
			t.Errorf("expected 'empty email' error, got %v", err)
		}
	})
}

func TestStore_Lifecycle(t *testing.T) {
	store := &OSKeychain{}
	email := "lifecycle@gmail.com"
	token := "lifecycle-token"

	// Set → Get → Remove → Get returns error
	err := store.Set(email, token)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := store.Get(email)
	if err != nil {
		t.Fatalf("Get after Set failed: %v", err)
	}
	if got != token {
		t.Errorf("got %q, want %q", got, token)
	}

	err = store.Remove(email)
	if err != nil {
		t.Fatalf("Remove failed: %v", err)
	}

	_, err = store.Get(email)
	if err == nil {
		t.Fatal("expected error after Remove, got nil")
	}
}
