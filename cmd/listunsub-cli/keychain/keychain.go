package keychain

import (
	"fmt"

	"github.com/zalando/go-keyring"
)

const servicePrefix = "listunsub-cli"

// Store provides secure credential storage via the OS keychain.
type Store interface {
	// Set stores an OAuth token for the given email address.
	Set(email, token string) error
	// Get retrieves the stored OAuth token for the given email address.
	Get(email string) (string, error)
	// Remove deletes the stored OAuth token for the given email address.
	Remove(email string) error
}

// OSKeychain implements Store using the OS-native keychain via go-keyring.
type OSKeychain struct{}

var _ Store = (*OSKeychain)(nil)

func credentialKey(email string) string {
	return servicePrefix + ":" + email
}

// Set stores an OAuth token for the given email address in the OS keychain.
func (o *OSKeychain) Set(email, token string) error {
	if email == "" {
		return fmt.Errorf("keychain: empty email")
	}
	if token == "" {
		return fmt.Errorf("keychain: empty token")
	}

	err := keyring.Set(servicePrefix, credentialKey(email), token)
	if err != nil {
		return fmt.Errorf("keychain: failed to store credential for %q: %w", email, err)
	}
	return nil
}

// Get retrieves the stored OAuth token for the given email address from the OS keychain.
func (o *OSKeychain) Get(email string) (string, error) {
	if email == "" {
		return "", fmt.Errorf("keychain: empty email")
	}

	token, err := keyring.Get(servicePrefix, credentialKey(email))
	if err != nil {
		return "", fmt.Errorf("keychain: failed to retrieve credential for %q: %w", email, err)
	}

	return token, nil
}

// Remove deletes the stored OAuth token for the given email address from the OS keychain.
func (o *OSKeychain) Remove(email string) error {
	if email == "" {
		return fmt.Errorf("keychain: empty email")
	}

	err := keyring.Delete(servicePrefix, credentialKey(email))
	if err != nil {
		return fmt.Errorf("keychain: failed to remove credential for %q: %w", email, err)
	}
	return nil
}
