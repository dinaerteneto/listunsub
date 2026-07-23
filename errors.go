package listunsub

import "errors"

var (
	// ErrEmptyHeader is returned when the List-Unsubscribe header is empty or missing.
	ErrEmptyHeader = errors.New("listunsub: empty List-Unsubscribe header")

	// ErrMalformedHeader is returned when the List-Unsubscribe header cannot be parsed.
	ErrMalformedHeader = errors.New("listunsub: malformed List-Unsubscribe header")
)
