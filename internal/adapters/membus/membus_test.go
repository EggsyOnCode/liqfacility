package membus_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/membus"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/memstore"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
	"github.com/EggsyOnCode/liqfacility/internal/ports/porttest"
)

var (
	ctx = context.Background()
	t0  = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
)

func asset(t testing.TB) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc")
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func phaseEvent(t testing.TB, id string) events.DomainEvent {
	t.Helper()
	a := asset(t)
	m, err := events.NewMeta(id, a.String(), t0)
	if err != nil {
		t.Fatal(err)
	}
	return events.MarketPhaseChanged{Meta: m, Asset: a, From: shared.MarketPhaseOpen, To: shared.MarketPhaseClosed, ValidUntil: t0.Add(time.Hour)}
}

func ids(evs []events.DomainEvent) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = e.EventID()
	}
	return out
}

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestNFR_02_Contract_MembusEventPublisher(t *testing.T) {
	porttest.RunEventPublisherSuite(t, func(t *testing.T) porttest.BusHarness {
		b := membus.New()
		return porttest.BusHarness{
			Publisher: b,
			Subscribe: func(h func(ctx context.Context, ev events.DomainEvent) error) { b.Subscribe(h) },
		}
	})
}

// TestNFR_02_MembusSubscribeToFiltersByEventNameAndKeepsRegistrationOrder: handlers of all events and of one event name
// interleave in the order they were registered.
func TestNFR_02_MembusSubscribeToFiltersByEventNameAndKeepsRegistrationOrder(t *testing.T) {
	defer porttest.Guard(t)
	b := membus.New()
	var log []string
	rec := func(tag string) membus.Handler {
		return func(_ context.Context, e events.DomainEvent) error {
			log = append(log, tag+":"+e.EventID())
			return nil
		}
	}
	b.Subscribe(rec("all1"))
	b.SubscribeTo(events.NameMarketPhaseChanged, rec("phase"))
	b.SubscribeTo(events.NameEscrowDeposited, rec("deposit"))
	b.Subscribe(rec("all2"))
	if err := b.Publish(ctx, phaseEvent(t, "e-1"), phaseEvent(t, "e-2")); err != nil {
		t.Fatal(err)
	}
	want := []string{"all1:e-1", "phase:e-1", "all2:e-1", "all1:e-2", "phase:e-2", "all2:e-2"}
	if !eq(log, want) {
		t.Fatalf("deliveries %v, want %v", log, want)
	}
}

// TestNFR_02_MembusSubscribedAfterPublishSeesOnlyLaterEvents: there is no replay of past events to a new handler.
func TestNFR_02_MembusSubscribedAfterPublishSeesOnlyLaterEvents(t *testing.T) {
	defer porttest.Guard(t)
	b := membus.New()
	if err := b.Publish(ctx, phaseEvent(t, "e-1")); err != nil {
		t.Fatal(err)
	}
	var got []string
	b.Subscribe(func(_ context.Context, e events.DomainEvent) error { got = append(got, e.EventID()); return nil })
	if err := b.Publish(ctx, phaseEvent(t, "e-2")); err != nil {
		t.Fatal(err)
	}
	if !eq(got, []string{"e-2"}) {
		t.Fatalf("deliveries %v, want [e-2]", got)
	}
}

// TestNFR_02_MembusReportsEveryFailingHandler: every handler error stays visible to errors.Is on the joined result.
func TestNFR_02_MembusReportsEveryFailingHandler(t *testing.T) {
	defer porttest.Guard(t)
	b := membus.New()
	e1, e2 := errors.New("first"), errors.New("second")
	b.SubscribeTo(events.NameMarketPhaseChanged, func(context.Context, events.DomainEvent) error { return e1 })
	b.Subscribe(func(context.Context, events.DomainEvent) error { return e2 })
	err := b.Publish(ctx, phaseEvent(t, "e-1"))
	if !errors.Is(err, e1) || !errors.Is(err, e2) {
		t.Fatalf("Publish = %v, want both handler errors", err)
	}
}

// TestNFR_06_MembusBehindMemstoreDeliversCommittedEventsInOrderAndHandlersMayStartTransactions wires the two adapters the
// way the service does: the store publishes after commit, a handler reacts with its own transaction.
func TestNFR_06_MembusBehindMemstoreDeliversCommittedEventsInOrderAndHandlersMayStartTransactions(t *testing.T) {
	defer porttest.Guard(t)
	bus := membus.New()
	store := memstore.New(bus)
	var seen []string
	bus.Subscribe(func(c context.Context, e events.DomainEvent) error {
		seen = append(seen, e.EventID())
		if e.EventID() != "e-1" {
			return nil
		}
		return store.Do(c, func(tx ports.Tx) error { // the reaction raises a follow-up event
			return tx.Outbox().Append(c, phaseEvent(t, "e-3"))
		})
	})
	err := store.Do(ctx, func(tx ports.Tx) error {
		return tx.Outbox().Append(ctx, phaseEvent(t, "e-1"), phaseEvent(t, "e-2"))
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"e-1", "e-3", "e-2"}; !eq(seen, want) {
		t.Fatalf("handler saw %v, want %v (nested commit delivered inside the first delivery)", seen, want)
	}
	if want := []string{"e-1", "e-2", "e-3"}; !eq(ids(store.Events()), want) {
		t.Fatalf("log %v, want %v (commit order)", ids(store.Events()), want)
	}
}
