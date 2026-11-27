package porttest

import (
	"context"
	"sync"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Store is the persistence adapter under test: a UnitOfWork over empty
// repositories plus read access to its append-only event log (NFR-06).
type Store struct {
	// UoW is the unit of work; every repository is reached through its Tx.
	UoW ports.UnitOfWork
	// Events returns the event log: all committed events in commit order.
	Events func() []events.DomainEvent
	// EventsFor returns the logged events of one aggregate ID, in log order.
	EventsFor func(aggregateID string) []events.DomainEvent
}

// StoreFactory builds a fresh, empty Store whose UnitOfWork hands the events of
// every committed transaction to pub, in order.
type StoreFactory func(t *testing.T, pub ports.EventPublisher) Store

// recorder is an EventPublisher that records what it is given.
type recorder struct {
	mu   sync.Mutex
	got  []events.DomainEvent
	err  error
	hook func(evs []events.DomainEvent)
}

func (r *recorder) Publish(_ context.Context, evs ...events.DomainEvent) error {
	r.mu.Lock()
	r.got = append(r.got, evs...)
	err, hook := r.err, r.hook
	r.mu.Unlock()
	if hook != nil {
		hook(evs) // runs without the lock so it may start another transaction
	}
	return err
}

func (r *recorder) setHook(h func(evs []events.DomainEvent)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hook = h
}

func (r *recorder) ids() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return eventIDs(r.got)
}

func (r *recorder) setErr(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.err = err
}

func newStore(t *testing.T, f StoreFactory) (Store, *recorder) {
	t.Helper()
	rec := &recorder{}
	s := f(t, rec)
	if s.UoW == nil || s.Events == nil || s.EventsFor == nil {
		t.Fatal("factory returned an incomplete Store")
	}
	return s, rec
}

// do runs fn in one transaction and returns Do's error.
func (s Store) do(fn func(tx ports.Tx) error) error { return s.UoW.Do(ctx, fn) }

// mustDo runs fn in one transaction and fails the test on error.
func (s Store) mustDo(t testing.TB, fn func(tx ports.Tx) error) {
	t.Helper()
	if err := s.do(fn); err != nil {
		t.Fatalf("Do: %v", err)
	}
}
