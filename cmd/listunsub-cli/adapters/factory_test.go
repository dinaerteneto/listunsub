package adapters

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"
)

// mockStore is a test double for keychain.Store.
type mockStore struct {
	tokens map[string]string
}

func (m *mockStore) Set(email, token string) error {
	if m.tokens == nil {
		m.tokens = make(map[string]string)
	}
	m.tokens[email] = token
	return nil
}

func (m *mockStore) Get(email string) (string, error) {
	if m.tokens == nil {
		return "", fmt.Errorf("keychain: no credential found for %q", email)
	}
	token, ok := m.tokens[email]
	if !ok {
		return "", fmt.Errorf("keychain: no credential found for %q", email)
	}
	return token, nil
}

func (m *mockStore) Remove(email string) error {
	if m.tokens == nil {
		return fmt.Errorf("keychain: no credential found for %q", email)
	}
	if _, ok := m.tokens[email]; !ok {
		return fmt.Errorf("keychain: no credential found for %q", email)
	}
	delete(m.tokens, email)
	return nil
}

func TestNew(t *testing.T) {
	store := &mockStore{tokens: make(map[string]string)}

	tests := []struct {
		name       string
		email      string
		wantType   string // expected type name, empty means error expected
		wantErrSub string // substring expected in error message, empty means no error
	}{
		{
			name:       "gmail.com returns GmailAdapter",
			email:      "user@gmail.com",
			wantType:   "*adapters.GmailAdapter",
			wantErrSub: "",
		},
		{
			name:       "gmail.com with different local part",
			email:      "test.account@gmail.com",
			wantType:   "*adapters.GmailAdapter",
			wantErrSub: "",
		},
		{
			name:       "outlook.com returns error",
			email:      "user@outlook.com",
			wantErrSub: "not supported",
		},
		{
			name:       "yahoo.com returns error",
			email:      "user@yahoo.com",
			wantErrSub: "not supported",
		},
		{
			name:       "hotmail.com returns error",
			email:      "user@hotmail.com",
			wantErrSub: "not supported",
		},
		{
			name:       "empty email returns error",
			email:      "",
			wantErrSub: "empty email",
		},
		{
			name:       "email without @ returns error",
			email:      "invalid",
			wantErrSub: "invalid email",
		},
		{
			name:       "email ending with @ returns error",
			email:      "user@",
			wantErrSub: "invalid email",
		},
		{
			name:       "case insensitive domain",
			email:      "user@GMAIL.COM",
			wantType:   "*adapters.GmailAdapter",
			wantErrSub: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, err := New(tt.email, store, false)

			if tt.wantErrSub != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErrSub)
				}
				if !strings.Contains(err.Error(), tt.wantErrSub) {
					t.Fatalf("expected error containing %q, got %v", tt.wantErrSub, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if src == nil {
				t.Fatal("expected non-nil MailSource")
			}

			typeName := fmt.Sprintf("%T", src)
			if tt.wantType != "" && typeName != tt.wantType {
				t.Errorf("expected type %q, got %q", tt.wantType, typeName)
			}
		})
	}
}

func TestGmailAdapterImplementsInterface(t *testing.T) {
	store := &mockStore{tokens: make(map[string]string)}
	adapter := NewGmailAdapter("test@gmail.com", store, false)

	var _ keychain.Store = store
	var _ MailSource = adapter
}
