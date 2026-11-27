package shared

import "errors"

// Sentinel domain errors. Callers match them with errors.Is; producers wrap
// them with context using %w.
var (
	ErrMarketOpen         = errors.New("market is open")
	ErrWindowBinding      = errors.New("capacity window is binding")
	ErrInsufficientEscrow = errors.New("insufficient escrow")
	ErrInvalidTransition  = errors.New("invalid state transition")
	ErrStalePrice         = errors.New("stale price")
	ErrConflict           = errors.New("conflict")
	ErrInvalidValue       = errors.New("invalid value")
	ErrNotFound           = errors.New("not found")
)
