package adapters

import "context"

// RawHeaders holds the unsubscribe-related headers extracted from a single email message.
type RawHeaders struct {
	Sender              string // e.g. "Substack <news@substack.com>"
	ListUnsubscribe     string // raw List-Unsubscribe header value
	ListUnsubscribePost string // raw List-Unsubscribe-Post header value
	MessageID           string // Gmail message ID (msg.Id)
}

// FetchOptions carries pagination, search, and incremental saving parameters.
// Passing nil or &FetchOptions{} preserves current behavior.
type FetchOptions struct {
	StartPage      int                                            // skip pages 1..N-1
	StopPage       int                                            // stop after page M (0 = no limit)
	OutputDir      string                                         // base directory for run output
	SearchQuery    string                                         // Gmail search query (e.g., "has:unsubscribe")
	OnPageComplete func(page int, headers []RawHeaders) error     // called after each successful page
}

// MailSource abstracts a mailbox provider for header collection.
type MailSource interface {
	// Fetch retrieves raw unsubscribe-related headers for messages matching the
	// given target senders. An empty targetSenders slice fetches all messages.
	// Passing nil or an empty FetchOptions preserves backward-compatible behavior.
	Fetch(ctx context.Context, targetSenders []string, opts *FetchOptions) ([]RawHeaders, error)
	
	// FetchMessageIDs retrieves message IDs for messages matching the given query.
	FetchMessageIDs(ctx context.Context, query string) ([]string, error)
}

// MessageModifier abstracts mailbox operations that modify messages.
type MessageModifier interface {
	// TrashMessages moves the specified message IDs to the trash.
	TrashMessages(ctx context.Context, messageIDs []string) error
}
