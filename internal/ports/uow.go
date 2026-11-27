package ports

import (
	"context"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
)

// Tx is the transactional view handed to a UnitOfWork function. Everything done
// through it commits or rolls back together.
type Tx interface {
	// CapacityBooks returns the transaction's CapacityBookRepo.
	CapacityBooks() CapacityBookRepo
	// Requests returns the transaction's RequestRepo.
	Requests() RequestRepo
	// Queues returns the transaction's QueueRepo.
	Queues() QueueRepo
	// Auctions returns the transaction's AuctionRepo.
	Auctions() AuctionRepo
	// Providers returns the transaction's ProviderAccountRepo.
	Providers() ProviderAccountRepo
	// SchedulerState returns the transaction's SchedulerStateRepo.
	SchedulerState() SchedulerStateRepo
	// Idempotency returns the transaction's IdempotencyStore.
	Idempotency() IdempotencyStore
	// Outbox returns the transaction's Outbox.
	Outbox() Outbox
}

// Outbox stores domain events in the same transaction as the aggregates that
// raised them. The event log it keeps is append-only (NFR-06). After commit the
// UnitOfWork hands the stored events to the EventPublisher in order.
type Outbox interface {
	// Append stores events in order. It never reorders or drops an event.
	Append(ctx context.Context, evs ...events.DomainEvent) error
}

// UnitOfWork saves aggregates and outbox events atomically.
type UnitOfWork interface {
	// Do runs fn in one transaction. If fn returns nil the transaction commits
	// and the appended events are published in order; if fn returns an error the
	// transaction rolls back and nothing is published. An error wrapping
	// shared.ErrConflict from a Save is returned unchanged so the use case can
	// retry the whole function (NFR-04).
	Do(ctx context.Context, fn func(tx Tx) error) error
}

// EventPublisher publishes domain events after commit (outbox pattern). The MVP
// adapter is a synchronous, ordered in-memory bus.
type EventPublisher interface {
	// Publish delivers events in order to every subscriber. Delivery is
	// at-least-once; handlers are idempotent.
	Publish(ctx context.Context, evs ...events.DomainEvent) error
}
