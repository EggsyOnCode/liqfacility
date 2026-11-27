package shared

import (
	"fmt"
	"time"
)

// CapacityWindow is a half-open time interval with start < end. The zero value is invalid.
type CapacityWindow struct{ start, end time.Time }

// NewCapacityWindow validates start < end and end-start <= maxLength (> 0).
func NewCapacityWindow(start, end time.Time, maxLength time.Duration) (CapacityWindow, error) {
	if maxLength <= 0 {
		return CapacityWindow{}, fmt.Errorf("%w: max window length must be positive", ErrInvalidValue)
	}
	if !start.Before(end) {
		return CapacityWindow{}, fmt.Errorf("%w: window start must be before end", ErrInvalidValue)
	}
	if end.Sub(start) > maxLength {
		return CapacityWindow{}, fmt.Errorf("%w: window longer than %s", ErrInvalidValue, maxLength)
	}
	return CapacityWindow{start: start, end: end}, nil
}

// Start returns the window start.
func (w CapacityWindow) Start() time.Time { return w.start }

// End returns the window end.
func (w CapacityWindow) End() time.Time { return w.end }

// Duration returns end - start.
func (w CapacityWindow) Duration() time.Duration { return w.end.Sub(w.start) }

// IsValid reports whether w was built by NewCapacityWindow.
func (w CapacityWindow) IsValid() bool { return w.start.Before(w.end) }

// Equal compares instants (zone-independent); max length is not part of identity.
func (w CapacityWindow) Equal(o CapacityWindow) bool {
	return w.start.Equal(o.start) && w.end.Equal(o.end)
}
