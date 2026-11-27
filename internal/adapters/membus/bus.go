package membus

import (
	"context"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Handler reacts to one published event. Handlers must be idempotent (delivery
// is at-least-once, ports.EventPublisher).
type Handler func(ctx context.Context, ev events.DomainEvent) error

// Bus is the synchronous, ordered in-memory ports.EventPublisher (D-L8-03).
type Bus struct{}

var _ ports.EventPublisher = (*Bus)(nil)

// New returns a Bus with no handlers.
func New() *Bus { panic("unimplemented: membus.New") }

// Subscribe registers h for every event. Handlers run in registration order.
func (b *Bus) Subscribe(h Handler) { panic("unimplemented: membus.Subscribe") }

// SubscribeTo registers h for the events whose Name() equals name.
func (b *Bus) SubscribeTo(name string, h Handler) { panic("unimplemented: membus.SubscribeTo") }

// Publish implements ports.EventPublisher.
func (b *Bus) Publish(ctx context.Context, evs ...events.DomainEvent) error {
	panic("unimplemented: membus.Publish")
}
