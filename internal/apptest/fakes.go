// Package apptest is the shared test rig of the application layer (lane L9-app):
// it wires the real in-memory adapters (memstore, membus, simledger, simvenue,
// staticfeed, fakeclock, filecalendar) to facility.New and adds the small
// fault-injection decorators the use-case tests need (forced optimistic
// conflicts, settlement failures, lost receipts, hooks). It is test support:
// test_integrity.sh treats it like a _test.go file, and no production code may
// import it.
package apptest

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// UoW decorates a ports.UnitOfWork with fault injection for NFR-04 and FR-ESC-06.
type UoW struct {
	inner ports.UnitOfWork

	mu        sync.Mutex
	calls     int
	conflicts int
	failNext  error
}

// NewUoW wraps inner.
func NewUoW(inner ports.UnitOfWork) *UoW { return &UoW{inner: inner} }

// ForceConflicts makes each of the next n Do calls run its function, roll back
// and return shared.ErrConflict, as a lost optimistic race would.
func (u *UoW) ForceConflicts(n int) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.conflicts = n
}

// FailNext makes the next Do call return err without running its function.
func (u *UoW) FailNext(err error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.failNext = err
}

// Calls is the number of Do calls so far.
func (u *UoW) Calls() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.calls
}

// Do implements ports.UnitOfWork.
func (u *UoW) Do(ctx context.Context, fn func(tx ports.Tx) error) error {
	u.mu.Lock()
	u.calls++
	conflict := u.conflicts > 0
	if conflict {
		u.conflicts--
	}
	fail := u.failNext
	u.failNext = nil
	u.mu.Unlock()
	if fail != nil {
		return fail
	}
	return u.inner.Do(ctx, func(tx ports.Tx) error {
		if err := fn(tx); err != nil {
			return err
		}
		if conflict {
			return fmt.Errorf("%w: forced by the test", shared.ErrConflict)
		}
		return nil
	})
}

// Universe is a ports.AssetUniverse over a fixed list.
type Universe struct {
	mu     sync.Mutex
	assets []shared.AssetID
}

// Set replaces the asset list.
func (u *Universe) Set(a ...shared.AssetID) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.assets = append([]shared.AssetID(nil), a...)
}

// Assets implements ports.AssetUniverse in ascending ID order (D-66c).
func (u *Universe) Assets(context.Context) ([]shared.AssetID, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	out := append([]shared.AssetID(nil), u.assets...)
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out, nil
}

// Halts is a ports.HaltFeed with D-51 semantics that records every
// HaltsBetween query, so tests can check the D-90 look-back.
type Halts struct {
	mu      sync.Mutex
	halts   []schedule.Halt
	queries [][2]time.Time
}

// Add registers a halt.
func (h *Halts) Add(x schedule.Halt) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.halts = append(h.halts, x)
}

// Queries returns the (from, to) of every HaltsBetween call so far.
func (h *Halts) Queries() [][2]time.Time {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([][2]time.Time(nil), h.queries...)
}

// ActiveHalts implements ports.HaltFeed.
func (h *Halts) ActiveHalts(_ context.Context, at time.Time) ([]schedule.Halt, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []schedule.Halt
	for _, x := range h.halts {
		if !x.Start.After(at) && (x.Resumption.IsZero() || x.Resumption.After(at)) {
			out = append(out, x)
		}
	}
	return out, nil
}

// HaltsBetween implements ports.HaltFeed: halts overlapping (from, to].
func (h *Halts) HaltsBetween(_ context.Context, from, to time.Time) ([]schedule.Halt, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.queries = append(h.queries, [2]time.Time{from, to})
	var out []schedule.Halt
	for _, x := range h.halts {
		if !x.Start.After(to) && (x.Resumption.IsZero() || x.Resumption.After(from)) {
			out = append(out, x)
		}
	}
	return out, nil
}
