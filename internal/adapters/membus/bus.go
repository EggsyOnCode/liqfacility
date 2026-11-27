package membus

import (
	"context"
	"errors"
	"sync"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Handler reacts to one published event. Handlers must be idempotent (delivery
// is at-least-once, ports.EventPublisher).
type Handler func(ctx context.Context, ev events.DomainEvent) error

type subscription struct {
	name    string // empty: every event
	handler Handler
}

// Bus is the synchronous, ordered in-memory ports.EventPublisher (D-L8-03).
type Bus struct {
	mu   sync.RWMutex
	subs []subscription
}

var _ ports.EventPublisher = (*Bus)(nil)

// New returns a Bus with no handlers.
func New() *Bus { return &Bus{} }

// Subscribe registers h for every event. Handlers run in registration order.
func (b *Bus) Subscribe(h Handler) { b.add(subscription{handler: h}) }

// SubscribeTo registers h for the events whose Name() equals name.
func (b *Bus) SubscribeTo(name string, h Handler) { b.add(subscription{name: name, handler: h}) }

func (b *Bus) add(s subscription) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs = append(b.subs, s)
}

func (b *Bus) snapshot() []subscription {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return append([]subscription(nil), b.subs...)
}

// Publish implements ports.EventPublisher: event-major, handlers in registration
// order, every handler error joined; no lock is held while handlers run.
func (b *Bus) Publish(ctx context.Context, evs ...events.DomainEvent) error {
	var errs []error
	for _, ev := range evs {
		for _, s := range b.snapshot() {
			if s.name != "" && s.name != ev.Name() {
				continue
			}
			if err := s.handler(ctx, ev); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}
