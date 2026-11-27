package memstore

import (
	"context"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Store is the in-memory persistence adapter: every repository of ports.Tx, the
// Outbox, the IdempotencyStore, the SchedulerStateRepo and an append-only event
// log, behind one UnitOfWork (NFR-04, NFR-05, NFR-06, D-44, D-52). The contract
// the tests specify is recorded in docs/decisions.md (D-L8-01, D-L8-02, D-L8-09).
type Store struct{}

var _ ports.UnitOfWork = (*Store)(nil)

// New returns an empty Store. After every committed Do the events appended
// through the Outbox are handed to pub in order; pub may be nil (nothing is
// published, the event log still records them).
func New(pub ports.EventPublisher) *Store { panic("unimplemented: memstore.New") }

// Do implements ports.UnitOfWork.
func (s *Store) Do(ctx context.Context, fn func(tx ports.Tx) error) error {
	panic("unimplemented: memstore.Store.Do")
}

// Events returns a copy of the append-only event log: every event of every
// committed transaction, in commit order and, within a transaction, in Append
// order (NFR-06). Events of rolled-back transactions never appear.
func (s *Store) Events() []events.DomainEvent { panic("unimplemented: memstore.Store.Events") }

// EventsFor returns the events of the log whose AggregateID is aggregateID, in log order.
func (s *Store) EventsFor(aggregateID string) []events.DomainEvent {
	panic("unimplemented: memstore.Store.EventsFor")
}
