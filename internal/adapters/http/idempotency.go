package http

import (
	"context"
	"crypto/sha256"
	nethttp "net/http"
	"sync"
)

// maxIdempotencyEntries bounds the replay cache; the oldest completed entries
// are evicted first. Eviction only loses the HTTP-level replay: the use case
// still owns NFR-05 for the namespaced command key.
const maxIdempotencyEntries = 100000

// stored is a cached 2xx response.
type stored struct {
	status    int
	body      []byte
	aggregate string
}

// idemEntry is one Idempotency-Key slot. done closes when the first execution
// ends; cached says whether it left a replayable response.
type idemEntry struct {
	fingerprint [sha256.Size]byte
	done        chan struct{}
	cached      bool
	resp        stored
}

// idempotencyCache replays the original response of a repeated mutating call
// (FR-API-03). A slot is scoped by principal, method, concrete path and key.
type idempotencyCache struct {
	mu      sync.Mutex
	entries map[string]*idemEntry
	order   []string
}

func newIdempotencyCache() *idempotencyCache {
	return &idempotencyCache{entries: map[string]*idemEntry{}}
}

func reuseError() error {
	return &apiError{nethttp.StatusUnprocessableEntity, "idempotency_key_reuse", "the Idempotency-Key was used with a different request body"}
}

// begin claims the slot. owner is true for the caller that must execute; any
// other caller gets the finished entry (replay) after waiting for the owner.
// A mismatching body is reuseError. If the owner failed the slot is free again
// and the waiter loops to claim it.
func (c *idempotencyCache) begin(ctx context.Context, slot string, fp [sha256.Size]byte) (*idemEntry, bool, error) {
	for {
		c.mu.Lock()
		e, ok := c.entries[slot]
		if !ok {
			e = &idemEntry{fingerprint: fp, done: make(chan struct{})}
			c.entries[slot] = e
			c.order = append(c.order, slot)
			c.evictLocked()
			c.mu.Unlock()
			return e, true, nil
		}
		c.mu.Unlock()
		if e.fingerprint != fp {
			return nil, false, reuseError()
		}
		select {
		case <-e.done:
		case <-ctx.Done():
			return nil, false, ctx.Err()
		}
		if e.cached {
			return e, false, nil
		}
	}
}

// finish ends the owner's execution: a 2xx response is kept for replay, any
// other outcome frees the slot so the caller may retry.
func (c *idempotencyCache) finish(slot string, e *idemEntry, resp stored, keep bool) {
	c.mu.Lock()
	if keep {
		e.cached = true
		e.resp = resp
	} else if c.entries[slot] == e {
		delete(c.entries, slot)
	}
	c.mu.Unlock()
	close(e.done)
}

func (c *idempotencyCache) evictLocked() {
	for len(c.entries) > maxIdempotencyEntries && len(c.order) > 0 {
		old := c.order[0]
		c.order = c.order[1:]
		if e, ok := c.entries[old]; ok && e.cached {
			delete(c.entries, old)
		}
	}
	if len(c.order) > 2*maxIdempotencyEntries {
		c.compactLocked()
	}
}

func (c *idempotencyCache) compactLocked() {
	kept := c.order[:0]
	for _, k := range c.order {
		if _, ok := c.entries[k]; ok {
			kept = append(kept, k)
		}
	}
	c.order = kept
}
