package usecases

import (
	"context"
	"strings"

	"github.com/dinaerteneto/listunsub/cmd/listunsub-cli/adapters"

	listunsub "github.com/dinaerteneto/listunsub"
)

// SubscriberSummary holds aggregated unsubscribe info for a single sender.
type SubscriberSummary struct {
	Sender           string   `json:"sender"`
	MessageCount     int      `json:"message_count"`
	MessageIDs       []string `json:"message_ids"`
	SupportsOneClick bool     `json:"supports_one_click"`
	MailtoURI        string   `json:"mailto_uri,omitempty"`
	HTTPURL          string   `json:"http_url,omitempty"`
}

// ListUseCase orchestrates fetching headers, parsing, and grouping by sender.
type ListUseCase struct {
	mailSource    adapters.MailSource
	targetSenders []string
}

// NewListUseCase creates a new ListUseCase with the given dependencies.
func NewListUseCase(mailSource adapters.MailSource, targetSenders []string) *ListUseCase {
	return &ListUseCase{mailSource: mailSource, targetSenders: targetSenders}
}

// Execute fetches headers, parses them, and groups by sender.
func (u *ListUseCase) Execute(ctx context.Context, opts *adapters.FetchOptions) ([]SubscriberSummary, error) {
	if opts == nil {
		opts = &adapters.FetchOptions{}
	}
	rawHeaders, err := u.mailSource.Fetch(ctx, u.targetSenders, opts)
	if err != nil {
		return nil, err
	}

	return groupBySender(rawHeaders), nil
}

// groupBySender aggregates raw headers into SubscriberSummary per sender.
func groupBySender(headers []adapters.RawHeaders) []SubscriberSummary {
	m := make(map[string]*SubscriberSummary)

	for _, h := range headers {
		if h.ListUnsubscribe == "" {
			continue
		}

		result, err := listunsub.Parse(h.ListUnsubscribe, h.ListUnsubscribePost)
		if err != nil {
			continue
		}

		sender := normalizeSender(h.Sender)
		if sender == "" {
			sender = "(unknown sender)"
		}

		if _, ok := m[sender]; !ok {
			m[sender] = &SubscriberSummary{Sender: sender}
		}

		m[sender].MessageCount++
		m[sender].MessageIDs = append(m[sender].MessageIDs, h.MessageID)
		if result.SupportsOneClick {
			m[sender].SupportsOneClick = true
		}
		if m[sender].MailtoURI == "" {
			m[sender].MailtoURI = result.MailtoURI
		}
		if m[sender].HTTPURL == "" {
			m[sender].HTTPURL = result.HTTPURL
		}
	}

	summaries := make([]SubscriberSummary, 0, len(m))
	for _, s := range m {
		summaries = append(summaries, *s)
	}

	return summaries
}

// normalizeSender extracts a clean sender name from the raw "From" header.
func normalizeSender(raw string) string {
	if raw == "" {
		return ""
	}

	if start := strings.Index(raw, "<"); start >= 0 {
		if end := strings.Index(raw, ">"); end > start {
			return strings.TrimSpace(raw[start+1 : end])
		}
	}

	return strings.TrimSpace(raw)
}
