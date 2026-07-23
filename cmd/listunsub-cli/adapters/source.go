package adapters

import "context"

// RawHeaders holds the unsubscribe-related headers extracted from a single email message.
type RawHeaders struct {
	Sender              string // e.g. "Substack <news@substack.com>"
	ListUnsubscribe     string // raw List-Unsubscribe header value
	ListUnsubscribePost string // raw List-Unsubscribe-Post header value
}

// MailSource abstracts a mailbox provider for header collection.
type MailSource interface {
	// Fetch retrieves raw unsubscribe-related headers for messages matching the
	// given target senders. An empty targetSenders slice fetches all messages.
	Fetch(ctx context.Context, targetSenders []string) ([]RawHeaders, error)
}
