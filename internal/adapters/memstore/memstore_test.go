package memstore_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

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

// factory is the porttest.StoreFactory of the memstore adapter.
func factory(t *testing.T, pub ports.EventPublisher) porttest.Store {
	s := memstore.New(pub)
	return porttest.Store{UoW: s, Events: s.Events, EventsFor: s.EventsFor}
}

func phaseEvent(t testing.TB, id string, a shared.AssetID) events.DomainEvent {
	t.Helper()
	m, err := events.NewMeta(id, a.String(), t0)
	if err != nil {
		t.Fatal(err)
	}
	return events.MarketPhaseChanged{Meta: m, Asset: a, From: shared.MarketPhaseOpen, To: shared.MarketPhaseClosed, ValidUntil: t0.Add(time.Hour)}
}

func assetOf(t testing.TB, symbol string) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID(symbol, "base", "0x"+symbol)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestD44_Contract_MemstoreCapacityBookRepo(t *testing.T) {
	porttest.RunCapacityBookRepoSuite(t, factory)
}

func TestD44_Contract_MemstoreRequestRepo(t *testing.T) { porttest.RunRequestRepoSuite(t, factory) }

func TestD44_Contract_MemstoreQueueRepo(t *testing.T) { porttest.RunQueueRepoSuite(t, factory) }

func TestD44_Contract_MemstoreAuctionRepo(t *testing.T) { porttest.RunAuctionRepoSuite(t, factory) }

func TestD44_Contract_MemstoreProviderAccountRepo(t *testing.T) {
	porttest.RunProviderAccountRepoSuite(t, factory)
}

func TestD66c_Contract_MemstoreListOrder(t *testing.T) { porttest.RunListOrderSuite(t, factory) }

func TestD52_Contract_MemstoreSchedulerStateRepo(t *testing.T) {
	porttest.RunSchedulerStateRepoSuite(t, factory)
}

func TestNFR_04_Contract_MemstoreUnitOfWork(t *testing.T) { porttest.RunUnitOfWorkSuite(t, factory) }

func TestNFR_05_Contract_MemstoreIdempotencyStore(t *testing.T) {
	porttest.RunIdempotencyStoreSuite(t, factory)
}

func TestNFR_06_Contract_MemstoreOutboxEventLog(t *testing.T) {
	porttest.RunOutboxEventLogSuite(t, factory)
}

// TestNFR_06_MemstoreLogHasNoMutationAPI: the event log is append-only, so Store offers no way to remove, replace or truncate it.
func TestNFR_06_MemstoreLogHasNoMutationAPI(t *testing.T) {
	defer porttest.Guard(t)
	typ := reflect.TypeOf(&memstore.Store{})
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		for _, bad := range []string{"Delete", "Remove", "Update", "Truncate", "Clear", "Reset", "Replace", "Set", "Purge"} {
			if strings.HasPrefix(name, bad) {
				t.Errorf("Store exports %s: the event log must be append-only", name)
			}
		}
	}
	var _ ports.UnitOfWork = (*memstore.Store)(nil)
}

// TestNFR_06_MemstoreWorksWithoutAPublisher: a nil publisher disables publication, the log still records.
func TestNFR_06_MemstoreWorksWithoutAPublisher(t *testing.T) {
	defer porttest.Guard(t)
	s := memstore.New(nil)
	a := assetOf(t, "TSLAx")
	err := s.Do(ctx, func(tx ports.Tx) error { return tx.Outbox().Append(ctx, phaseEvent(t, "e-1", a)) })
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Events(); len(got) != 1 || got[0].EventID() != "e-1" {
		t.Fatalf("log = %v", got)
	}
}

// TestNFR_02_MemstoreInstancesShareNoState: no package-level state, two stores are independent.
func TestNFR_02_MemstoreInstancesShareNoState(t *testing.T) {
	defer porttest.Guard(t)
	s1, s2 := memstore.New(nil), memstore.New(nil)
	a := assetOf(t, "TSLAx")
	if err := s1.Do(ctx, func(tx ports.Tx) error {
		if err := tx.Idempotency().Record(ctx, "post", "k", []byte("R")); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, phaseEvent(t, "e-1", a))
	}); err != nil {
		t.Fatal(err)
	}
	if err := s2.Do(ctx, func(tx ports.Tx) error {
		if _, found, err := tx.Idempotency().Lookup(ctx, "post", "k"); err != nil || found {
			t.Errorf("second store sees the first store's record: found=%v err=%v", found, err)
		}
		_, v, err := tx.SchedulerState().Load(ctx)
		if err != nil || v != 0 {
			t.Errorf("second store scheduler state: v=%d err=%v", v, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(s2.Events()) != 0 {
		t.Fatal("second store sees the first store's events")
	}
}

// TestNFR_02_MemstoreSameCommandsGiveIdenticalStateAndEvents: the same script on two fresh stores yields identical logs,
// published events and list results.
func TestNFR_02_MemstoreSameCommandsGiveIdenticalStateAndEvents(t *testing.T) {
	defer porttest.Guard(t)
	run := func() ([]events.DomainEvent, []string) {
		var published []events.DomainEvent
		s := memstore.New(pubFunc(func(evs ...events.DomainEvent) { published = append(published, evs...) }))
		a := assetOf(t, "TSLAx")
		for i, id := range []string{"e-3", "e-1", "e-2"} {
			if err := s.Do(ctx, func(tx ports.Tx) error {
				st, v, err := tx.SchedulerState().Load(ctx)
				if err != nil {
					return err
				}
				st.Cursor = t0.Add(time.Duration(i) * time.Minute)
				if err := tx.SchedulerState().Save(ctx, st, v); err != nil {
					return err
				}
				return tx.Outbox().Append(ctx, phaseEvent(t, id, a))
			}); err != nil {
				t.Fatal(err)
			}
		}
		var ids []string
		for _, e := range published {
			ids = append(ids, e.EventID())
		}
		return s.Events(), ids
	}
	log1, pub1 := run()
	log2, pub2 := run()
	if !reflect.DeepEqual(log1, log2) || !reflect.DeepEqual(pub1, pub2) {
		t.Fatalf("runs differ:\n%v %v\n%v %v", log1, pub1, log2, pub2)
	}
	if want := []string{"e-3", "e-1", "e-2"}; !reflect.DeepEqual(pub1, want) {
		t.Fatalf("published %v, want %v", pub1, want)
	}
}

type pubFunc func(evs ...events.DomainEvent)

func (f pubFunc) Publish(_ context.Context, evs ...events.DomainEvent) error { f(evs...); return nil }

// TestNFR_04_MemstoreSavingAnAggregateUnderAnotherKeyIsRejected: the key must be the aggregate's own (asset or ID), so a
// repository can never hold a book under the wrong asset.
func TestNFR_04_MemstoreSavingAnAggregateUnderAnotherKeyIsRejected(t *testing.T) {
	defer porttest.Guard(t)
	s := memstore.New(nil)
	a, b := assetOf(t, "TSLAx"), assetOf(t, "NVDAx")
	book := porttestBook(t, a)
	err := s.Do(ctx, func(tx ports.Tx) error { return tx.CapacityBooks().Save(ctx, book, b, 0) })
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("Save under the wrong asset = %v, want ErrInvalidValue", err)
	}
	err = s.Do(ctx, func(tx ports.Tx) error { _, _, err := tx.CapacityBooks().Load(ctx, b); return err })
	if !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("Load = %v, want ErrNotFound", err)
	}
}
