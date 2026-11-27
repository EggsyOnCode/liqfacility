// Package fakeclock is the Clock adapter for tests and backtests: time moves
// only when the caller sets or advances it, which keeps replays deterministic
// (NFR-02).
package fakeclock

import (
	"sync"
	"time"
)

// Clock is a manually driven Clock. It is safe for concurrent use.
type Clock struct {
	mu  sync.Mutex
	now time.Time
}

// New returns a Clock reading start, normalised to UTC.
func New(start time.Time) *Clock { return &Clock{now: start.UTC()} }

// Now returns the current fake time in UTC.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Set moves the clock to t, normalised to UTC. It may move backwards.
func (c *Clock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t.UTC()
}

// Advance moves the clock forward by d and returns the new time.
func (c *Clock) Advance(d time.Duration) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	return c.now
}
