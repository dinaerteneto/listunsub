package adapters

import (
	"fmt"
	"strings"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/keychain"
)

// New returns a MailSource implementation for the given email address.
// In the MVP, only @gmail.com is supported. Other domains return a
// descriptive error indicating the provider is not yet supported.
func New(email string, store keychain.Store, verbose bool) (MailSource, error) {
	if email == "" {
		return nil, fmt.Errorf("adapters: empty email address")
	}

	at := strings.LastIndex(email, "@")
	if at < 0 || at == len(email)-1 {
		return nil, fmt.Errorf("adapters: invalid email address %q", email)
	}

	domain := strings.ToLower(email[at+1:])

	switch domain {
	case "gmail.com":
		return NewGmailAdapter(email, store, verbose), nil
	default:
		return nil, fmt.Errorf("adapters: provider for domain %q is not supported in this release. Only Gmail (@gmail.com) is currently supported", domain)
	}
}
