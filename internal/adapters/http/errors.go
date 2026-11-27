package http

import (
	"errors"
	nethttp "net/http"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// apiError is an error produced by the adapter itself (auth, framing,
// validation); domain errors are mapped by StatusFor instead.
type apiError struct {
	status  int
	code    string
	message string
}

func (e *apiError) Error() string { return e.code + ": " + e.message }

func badRequest(msg string) error {
	return &apiError{nethttp.StatusBadRequest, "invalid_request", msg}
}

func forbidden() error {
	return &apiError{nethttp.StatusForbidden, "forbidden", "the credential may not act on this resource"}
}

type domainRow struct {
	sentinel error
	status   int
	code     string
}

// domainRows is the FR-API-01 mapping table, most specific first.
var domainRows = []domainRow{
	{shared.ErrMarketOpen, nethttp.StatusConflict, "market_open"},
	{shared.ErrWindowBinding, nethttp.StatusConflict, "window_binding"},
	{shared.ErrInsufficientEscrow, nethttp.StatusUnprocessableEntity, "insufficient_escrow"},
	{shared.ErrNotFound, nethttp.StatusNotFound, "not_found"},
	{shared.ErrConflict, nethttp.StatusConflict, "conflict"},
	{shared.ErrInvalidTransition, nethttp.StatusConflict, "invalid_transition"},
	{shared.ErrStalePrice, nethttp.StatusServiceUnavailable, "stale_price"},
	{shared.ErrInvalidValue, nethttp.StatusBadRequest, "invalid_request"},
}

// StatusFor maps a domain error to its HTTP status and stable error code (FR-API-01):
// ErrMarketOpen 409 market_open, ErrWindowBinding 409 window_binding,
// ErrInsufficientEscrow 422 insufficient_escrow, ErrNotFound 404 not_found,
// ErrConflict 409 conflict, ErrInvalidTransition 409 invalid_transition,
// ErrStalePrice 503 stale_price, ErrInvalidValue 400 invalid_request,
// anything else 500 internal. Wrapped errors are matched with errors.Is.
func StatusFor(err error) (status int, code string) {
	var ae *apiError
	if errors.As(err, &ae) {
		return ae.status, ae.code
	}
	for _, r := range domainRows {
		if errors.Is(err, r.sentinel) {
			return r.status, r.code
		}
	}
	return nethttp.StatusInternalServerError, "internal"
}

// messageFor is the client-facing text of an error: the sentinel's own text for
// a domain error, never the wrapped detail, which may carry internals or input.
func messageFor(err error) string {
	var ae *apiError
	if errors.As(err, &ae) {
		return ae.message
	}
	for _, r := range domainRows {
		if errors.Is(err, r.sentinel) {
			return r.sentinel.Error()
		}
	}
	return "internal error"
}
