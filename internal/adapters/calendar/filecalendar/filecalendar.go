// Package filecalendar loads the versioned NYSE calendar YAML (D-05) and serves it as a ports.MarketCalendar.
package filecalendar

import (
	"context"
	"time"
)

// Calendar is the loaded, immutable calendar.
type Calendar struct{}

// Parse strictly parses calendar YAML: unknown keys, a missing or empty
// version, bad dates or times, duplicates, weekend holidays, early closes on
// holidays or outside (09:30, 16:00), and years outside `years` all wrap
// shared.ErrInvalidValue (YAML syntax errors may be returned as is). loc is
// the reference zone.
func Parse(data []byte, loc *time.Location) (*Calendar, error) { panic("unimplemented") }

// Load reads and parses the file; a missing file wraps fs.ErrNotExist.
func Load(path string, loc *time.Location) (*Calendar, error) { panic("unimplemented") }

// Version returns the YAML version field.
func (c *Calendar) Version() string { panic("unimplemented") }

// Holidays returns the full-day holidays of year, ascending, each as midnight of
// its date in the reference zone. A year outside the file wraps shared.ErrNotFound.
func (c *Calendar) Holidays(ctx context.Context, year int) ([]time.Time, error) {
	panic("unimplemented")
}

// Session returns the regular session of the calendar day containing day in
// the reference zone (UTC instants). Weekends and holidays give ok false and a
// nil error; a day in a year outside the file wraps shared.ErrNotFound.
func (c *Calendar) Session(ctx context.Context, day time.Time) (open, close time.Time, ok bool, err error) {
	panic("unimplemented")
}
