package porttest

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// BusHarness is an EventPublisher together with the adapter-specific way to register handlers.
type BusHarness struct {
	Publisher ports.EventPublisher
	// Subscribe registers h for every event; handlers are invoked in registration order.
	Subscribe func(h func(ctx context.Context, ev events.DomainEvent) error)
}

// BusFactory builds a fresh bus with no handlers.
type BusFactory func(t *testing.T) BusHarness

// trace records deliveries as "h<handler>:<event>".
type trace struct {
	mu  sync.Mutex
	log []string
}

func (tr *trace) add(s string) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.log = append(tr.log, s)
}

func (tr *trace) get() []string {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return append([]string(nil), tr.log...)
}

func (b BusHarness) handler(tr *trace, n int, fail error) {
	b.Subscribe(func(_ context.Context, e events.DomainEvent) error {
		tr.add(fmt.Sprintf("h%d:%s", n, e.EventID()))
		return fail
	})
}

// RunEventPublisherSuite runs the ports.EventPublisher contract (outbox consumer, NFR-02, D-L8-03): synchronous,
// ordered, deterministic delivery to every handler.
func RunEventPublisherSuite(t *testing.T, f BusFactory) {
	t.Helper()
	a := asset(t, "TSLAx")
	e1, e2, e3 := ev(t, "e-1", a, t0), ev(t, "e-2", a, t0), ev(t, "e-3", a, t0)

	sub(t, "PublishWithNoHandlersOrNoEventsSucceeds", func(t *testing.T) {
		b := f(t)
		noErr(t, b.Publisher.Publish(ctx, e1))
		var tr trace
		b.handler(&tr, 1, nil)
		noErr(t, b.Publisher.Publish(ctx))
		if got := tr.get(); len(got) != 0 {
			t.Fatalf("handler called without events: %v", got)
		}
	})
	sub(t, "DeliveryIsSynchronous", func(t *testing.T) {
		b := f(t)
		var tr trace
		b.handler(&tr, 1, nil)
		noErr(t, b.Publisher.Publish(ctx, e1))
		wantIDs(t, "deliveries when Publish returned", tr.get(), "h1:e-1")
	})
	sub(t, "EventsReachEveryHandlerInOrderEventByEventInRegistrationOrder", func(t *testing.T) {
		b := f(t)
		var tr trace
		b.handler(&tr, 1, nil)
		b.handler(&tr, 2, nil)
		noErr(t, b.Publisher.Publish(ctx, e1, e2, e3))
		wantIDs(t, "deliveries", tr.get(), "h1:e-1", "h2:e-1", "h1:e-2", "h2:e-2", "h1:e-3", "h2:e-3")
	})
	sub(t, "OrderHoldsAcrossPublishCalls", func(t *testing.T) {
		b := f(t)
		var tr trace
		b.handler(&tr, 1, nil)
		noErr(t, b.Publisher.Publish(ctx, e2, e1))
		noErr(t, b.Publisher.Publish(ctx, e3))
		wantIDs(t, "deliveries", tr.get(), "h1:e-2", "h1:e-1", "h1:e-3")
	})
	sub(t, "HandlersReceiveTheEventValueUnchanged", func(t *testing.T) {
		b := f(t)
		var got []events.DomainEvent
		b.Subscribe(func(_ context.Context, e events.DomainEvent) error { got = append(got, e); return nil })
		noErr(t, b.Publisher.Publish(ctx, e1, e2))
		if len(got) != 2 || got[0] != e1 || got[1] != e2 {
			t.Fatalf("handlers received %v", got)
		}
	})
	sub(t, "HandlerContextIsThePublishContext", func(t *testing.T) {
		b := f(t)
		type key struct{}
		var seen any
		b.Subscribe(func(c context.Context, _ events.DomainEvent) error { seen = c.Value(key{}); return nil })
		noErr(t, b.Publisher.Publish(context.WithValue(ctx, key{}, "v"), e1))
		if seen != "v" {
			t.Fatalf("handler context value = %v", seen)
		}
	})
	sub(t, "FailingHandlerDoesNotStopOtherHandlersOrEventsAndErrorsAreReported", func(t *testing.T) {
		b := f(t)
		errA, errB := errors.New("handler 1 failed"), errors.New("handler 3 failed")
		var tr trace
		b.handler(&tr, 1, errA)
		b.handler(&tr, 2, nil)
		b.handler(&tr, 3, errB)
		err := b.Publisher.Publish(ctx, e1, e2)
		wantErr(t, err, errA)
		wantErr(t, err, errB)
		wantIDs(t, "deliveries", tr.get(), "h1:e-1", "h2:e-1", "h3:e-1", "h1:e-2", "h2:e-2", "h3:e-2")
	})
	sub(t, "HandlerMayPublishAndNestedEventsAreDeliveredDepthFirst", func(t *testing.T) {
		b := f(t)
		var tr trace
		nested := ev(t, "e-9", a, t0)
		b.Subscribe(func(c context.Context, e events.DomainEvent) error {
			tr.add("h1:" + e.EventID())
			if e.EventID() == "e-1" {
				return b.Publisher.Publish(c, nested)
			}
			return nil
		})
		b.handler(&tr, 2, nil)
		noErr(t, b.Publisher.Publish(ctx, e1, e2))
		wantIDs(t, "deliveries", tr.get(), "h1:e-1", "h1:e-9", "h2:e-9", "h2:e-1", "h1:e-2", "h2:e-2")
	})
	sub(t, "DeliveryIsDeterministicAcrossRuns", func(t *testing.T) {
		run := func() []string {
			b := f(t)
			var tr trace
			for n := 1; n <= 4; n++ {
				b.handler(&tr, n, nil)
			}
			noErr(t, b.Publisher.Publish(ctx, e3, e1, e2))
			noErr(t, b.Publisher.Publish(ctx, e2))
			return tr.get()
		}
		first, second := run(), run()
		if len(first) != 16 || !sameStrings(first, second) {
			t.Fatalf("runs differ or are incomplete:\n%v\n%v", first, second)
		}
	})
	sub(t, "ConcurrentPublishersEachDeliverEveryEventToEveryHandlerExactlyOnce", func(t *testing.T) {
		b := f(t)
		var tr trace
		b.handler(&tr, 1, nil)
		b.handler(&tr, 2, nil)
		const workers, per = 8, 10
		goAll(t, workers, func(w int) error {
			for i := 0; i < per; i++ {
				if err := b.Publisher.Publish(ctx, ev(t, fmt.Sprintf("w%d-%d", w, i), a, t0)); err != nil {
					return err
				}
			}
			return nil
		})
		counts := map[string]int{}
		for _, d := range tr.get() {
			counts[d]++
		}
		if len(counts) != workers*per*2 {
			t.Fatalf("%d distinct deliveries, want %d", len(counts), workers*per*2)
		}
		for d, n := range counts {
			if n != 1 {
				t.Fatalf("delivery %s happened %d times", d, n)
			}
		}
	})
}
