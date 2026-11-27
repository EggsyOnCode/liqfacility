// Package systemclock is the production Clock adapter. It is the only place in
// the repository that reads the wall clock (SRS 6.4, D-06).
package systemclock

import "time"

// Clock reports the current wall-clock time in UTC.
type Clock struct{}

// New returns the production Clock.
func New() Clock { return Clock{} }

// Now returns the current time in UTC.
func (Clock) Now() time.Time { return time.Now().UTC() }
