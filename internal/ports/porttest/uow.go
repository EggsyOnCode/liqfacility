package porttest

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

var (
	errBoom = errors.New("boom: the use case failed")
	errPub  = errors.New("publisher down")
)

func appendEvents(tx ports.Tx, evs ...events.DomainEvent) error {
	return tx.Outbox().Append(ctx, evs...)
}

// bump advances the scheduler state's cursor by one minute under optimistic concurrency.
func bump(tx ports.Tx) error {
	st, v, err := tx.SchedulerState().Load(ctx)
	if err != nil {
		return err
	}
	if st.Cursor.IsZero() {
		st.Cursor = t0
	} else {
		st.Cursor = st.Cursor.Add(time.Minute)
	}
	return tx.SchedulerState().Save(ctx, st, v)
}

// retry runs fn in transactions until it stops failing with ErrConflict (the use case retry loop of NFR-04).
func retry(s Store, fn func(tx ports.Tx) error) error {
	for {
		err := s.do(fn)
		if !isConflict(err) {
			return err
		}
	}
}

// RunUnitOfWorkSuite runs the ports.UnitOfWork contract (NFR-04, NFR-05, NFR-06, D-L8-01): aggregates, outbox events
// and the idempotency record of one Do commit together or not at all, events are published only after the commit and
// in order, and errors reach the caller unchanged.
func RunUnitOfWorkSuite(t *testing.T, f StoreFactory) {
	t.Helper()
	a := asset(t, "TSLAx")
	e1, e2, e3 := ev(t, "e-1", a, t0), ev(t, "e-2", a, t0.Add(time.Second)), ev(t, "e-3", a, t0.Add(2*time.Second))

	writeAll := func(tx ports.Tx) error {
		if err := tx.CapacityBooks().Save(ctx, newBook(t, a), a, 0); err != nil {
			return err
		}
		if err := tx.Providers().Save(ctx, newProvider(t, "prov-1"), "prov-1", 0); err != nil {
			return err
		}
		if err := bump(tx); err != nil {
			return err
		}
		if err := tx.Idempotency().Record(ctx, "post", "key-1", []byte("done")); err != nil {
			return err
		}
		return appendEvents(tx, e1, e2)
	}
	visible := func(t *testing.T, s Store) (book, prov bool, schedV uint64, idem bool) {
		t.Helper()
		s.mustDo(t, func(tx ports.Tx) error {
			_, _, err := tx.CapacityBooks().Load(ctx, a)
			book = err == nil
			if err != nil {
				wantErr(t, err, shared.ErrNotFound)
			}
			_, _, err = tx.Providers().Load(ctx, "prov-1")
			prov = err == nil
			if err != nil {
				wantErr(t, err, shared.ErrNotFound)
			}
			_, schedV, err = tx.SchedulerState().Load(ctx)
			noErr(t, err)
			_, idem, err = tx.Idempotency().Lookup(ctx, "post", "key-1")
			noErr(t, err)
			return nil
		})
		return
	}

	sub(t, "CommitMakesAggregatesOutboxAndIdempotencyRecordVisibleTogether", func(t *testing.T) {
		s, rec := newStore(t, f)
		noErr(t, s.do(writeAll))
		book, prov, v, idem := visible(t, s)
		if !book || !prov || v != 1 || !idem {
			t.Fatalf("after commit: book=%v provider=%v schedulerVersion=%d idempotency=%v", book, prov, v, idem)
		}
		wantIDs(t, "event log", eventIDs(s.Events()), "e-1", "e-2")
		wantIDs(t, "published", rec.ids(), "e-1", "e-2")
	})
	sub(t, "ErrorFromFnRollsEverythingBackAndIsReturnedUnchanged", func(t *testing.T) {
		s, rec := newStore(t, f)
		err := s.do(func(tx ports.Tx) error {
			noErr(t, writeAll(tx))
			return errBoom
		})
		if !errors.Is(err, errBoom) {
			t.Fatalf("Do returned %v, want the fn error", err)
		}
		book, prov, v, idem := visible(t, s)
		if book || prov || v != 0 || idem {
			t.Fatalf("rollback left traces: book=%v provider=%v schedulerVersion=%d idempotency=%v", book, prov, v, idem)
		}
		if len(s.Events()) != 0 || len(rec.ids()) != 0 {
			t.Fatalf("rollback left events: log=%v published=%v", eventIDs(s.Events()), rec.ids())
		}
	})
	sub(t, "ConflictOnALaterSaveRollsBackTheEarlierWritesAndIsReturnedUnchanged", func(t *testing.T) {
		s, rec := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error { return tx.CapacityBooks().Save(ctx, newBook(t, a), a, 0) })
		err := s.do(func(tx ports.Tx) error {
			if err := tx.Providers().Save(ctx, newProvider(t, "prov-1"), "prov-1", 0); err != nil {
				return err
			}
			if err := appendEvents(tx, e1); err != nil {
				return err
			}
			return tx.CapacityBooks().Save(ctx, newBook(t, a), a, 0) // already exists
		})
		wantErr(t, err, shared.ErrConflict)
		book, prov, _, _ := visible(t, s)
		if !book || prov {
			t.Fatalf("book=%v provider=%v, want the earlier committed book only", book, prov)
		}
		if len(s.Events()) != 0 || len(rec.ids()) != 0 {
			t.Fatalf("events of the failed transaction leaked: log=%v published=%v", eventIDs(s.Events()), rec.ids())
		}
	})
	sub(t, "TransactionSeesItsOwnUncommittedWrites", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error {
			noErr(t, tx.CapacityBooks().Save(ctx, newBook(t, a), a, 0))
			b, v, err := tx.CapacityBooks().Load(ctx, a)
			noErr(t, err)
			if v != 1 {
				t.Fatalf("version inside the transaction = %d, want 1", v)
			}
			post(t, b, "c-1")
			noErr(t, tx.CapacityBooks().Save(ctx, b, a, 1))
			_, found, err := tx.Idempotency().Lookup(ctx, "s", "k")
			noErr(t, err)
			if found {
				t.Fatal("unexpected idempotency record")
			}
			noErr(t, tx.Idempotency().Record(ctx, "s", "k", []byte("r")))
			res, found, err := tx.Idempotency().Lookup(ctx, "s", "k")
			noErr(t, err)
			if !found || string(res) != "r" {
				t.Fatalf("own record not visible: found=%v %q", found, res)
			}
			return nil
		})
		s.mustDo(t, func(tx ports.Tx) error {
			b, v, err := tx.CapacityBooks().Load(ctx, a)
			noErr(t, err)
			if v != 2 || commitmentIDs(b) != "c-1," {
				t.Fatalf("committed v=%d %q, want v=2 with c-1", v, commitmentIDs(b))
			}
			return nil
		})
	})
	sub(t, "EventsAreNotPublishedBeforeCommitAndStateIsVisibleToHandlers", func(t *testing.T) {
		s, rec := newStore(t, f)
		seen := make(chan string, 1)
		rec.setHook(func([]events.DomainEvent) {
			var got string
			err := s.do(func(tx ports.Tx) error { // a handler may open its own transaction
				b, _, err := tx.CapacityBooks().Load(ctx, a)
				if err == nil {
					got = commitmentIDs(b)
				}
				return err
			})
			if err != nil {
				got = "error: " + err.Error()
			}
			seen <- got
		})
		done := make(chan error, 1)
		go func() {
			done <- s.do(func(tx ports.Tx) error {
				b := newBook(t, a)
				post(t, b, "c-1")
				if err := tx.CapacityBooks().Save(ctx, b, a, 0); err != nil {
					return err
				}
				if err := appendEvents(tx, e1); err != nil {
					return err
				}
				if n := len(rec.ids()); n != 0 {
					t.Errorf("%d event(s) published before the commit", n)
				}
				return nil
			})
		}()
		select {
		case err := <-done:
			noErr(t, err)
		case <-time.After(5 * time.Second):
			t.Fatal("Do did not return: re-entrant transaction from a handler deadlocked")
		}
		select {
		case got := <-seen:
			if got != "c-1," {
				t.Fatalf("handler saw %q, want the committed book with c-1", got)
			}
		default:
			t.Fatal("handler was not called")
		}
	})
	sub(t, "PublishesInAppendOrderAcrossAppendCallsAndTransactions", func(t *testing.T) {
		s, rec := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error {
			noErr(t, appendEvents(tx, e1))
			return appendEvents(tx, e2, e3)
		})
		e4 := ev(t, "e-4", a, t0.Add(3*time.Second))
		s.mustDo(t, func(tx ports.Tx) error { return appendEvents(tx, e4) })
		wantIDs(t, "published", rec.ids(), "e-1", "e-2", "e-3", "e-4")
		wantIDs(t, "log", eventIDs(s.Events()), "e-1", "e-2", "e-3", "e-4")
	})
	sub(t, "TransactionWithoutEventsPublishesNothing", func(t *testing.T) {
		s, rec := newStore(t, f)
		s.mustDo(t, bump)
		if len(rec.ids()) != 0 || len(s.Events()) != 0 {
			t.Fatalf("events appeared without an Append: %v %v", rec.ids(), eventIDs(s.Events()))
		}
	})
	sub(t, "PublisherFailureAfterCommitIsReportedButTheCommitStands", func(t *testing.T) {
		s, rec := newStore(t, f)
		rec.setErr(errPub)
		err := s.do(func(tx ports.Tx) error {
			noErr(t, bump(tx))
			return appendEvents(tx, e1)
		})
		wantErr(t, err, errPub)
		if _, v := loadSched(t, s); v != 1 {
			t.Fatalf("scheduler state version = %d, want 1: the commit must stand", v)
		}
		wantIDs(t, "log", eventIDs(s.Events()), "e-1")
	})
	sub(t, "CancelledContextFailsBeforeRunningFn", func(t *testing.T) {
		s, _ := newStore(t, f)
		cctx, cancel := context.WithCancel(ctx)
		cancel()
		called := false
		err := s.UoW.Do(cctx, func(tx ports.Tx) error { called = true; return nil })
		wantErr(t, err, context.Canceled)
		if called {
			t.Fatal("fn ran with a cancelled context")
		}
	})
	sub(t, "ConcurrentTransactionsLoseNeitherStateNorEvents", func(t *testing.T) {
		s, rec := newStore(t, f)
		const workers, rounds = 8, 5
		goAll(t, workers, func(w int) error {
			for r := 0; r < rounds; r++ {
				id := string(rune('a'+w)) + "-" + string(rune('0'+r))
				if err := retry(s, func(tx ports.Tx) error {
					if err := bump(tx); err != nil {
						return err
					}
					return appendEvents(tx, ev(t, id, a, t0))
				}); err != nil {
					return err
				}
			}
			return nil
		})
		st, v := loadSched(t, s)
		const total = workers * rounds
		if v != total || !st.Cursor.Equal(t0.Add((total-1)*time.Minute)) {
			t.Fatalf("scheduler state v=%d cursor=%v, want v=%d: one bump per committed transaction", v, st.Cursor, total)
		}
		seen := map[string]bool{}
		for _, id := range eventIDs(s.Events()) {
			if seen[id] {
				t.Fatalf("event %s logged twice (a retried attempt leaked)", id)
			}
			seen[id] = true
		}
		if len(seen) != total || len(rec.ids()) != total {
			t.Fatalf("logged %d, published %d events, want %d", len(seen), len(rec.ids()), total)
		}
	})
}

// RunOutboxEventLogSuite runs the ports.Outbox contract and the append-only event log (NFR-06, D-L8-01).
func RunOutboxEventLogSuite(t *testing.T, f StoreFactory) {
	t.Helper()
	a, b := asset(t, "TSLAx"), asset(t, "NVDAx")
	e1, e2, e3 := ev(t, "e-1", a, t0), ev(t, "e-2", b, t0.Add(time.Second)), ev(t, "e-3", a, t0.Add(2*time.Second))

	sub(t, "LogKeepsAppendOrderAcrossTransactions", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error { return appendEvents(tx, e3, e1) })
		s.mustDo(t, func(tx ports.Tx) error { return appendEvents(tx, e2) })
		wantIDs(t, "log", eventIDs(s.Events()), "e-3", "e-1", "e-2")
	})
	sub(t, "LogIsAppendOnlyEarlierEntriesNeverMoveOrChange", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error { return appendEvents(tx, e1, e2) })
		before := s.Events()
		s.mustDo(t, func(tx ports.Tx) error { return appendEvents(tx, e3) })
		after := s.Events()
		if len(after) != 3 || !reflect.DeepEqual(after[:2], before) {
			t.Fatalf("log prefix changed: %v then %v", eventIDs(before), eventIDs(after))
		}
	})
	sub(t, "EventsReturnsACopyOfTheLog", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error { return appendEvents(tx, e1, e2) })
		got := s.Events()
		got[0] = nil
		got = append(got[:1], e3)
		wantIDs(t, "log after the caller edited its copy", eventIDs(s.Events()), "e-1", "e-2")
		_ = got
	})
	sub(t, "StoredEventsAreTheAppendedValues", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error { return appendEvents(tx, e1, e2) })
		got := s.Events()
		if len(got) != 2 || !reflect.DeepEqual(got[0], e1) || !reflect.DeepEqual(got[1], e2) {
			t.Fatalf("stored events differ from the appended ones: %#v", got)
		}
		if got[0].Name() != events.NameMarketPhaseChanged || got[0].AggregateID() != a.String() || !got[0].OccurredAt().Equal(t0) {
			t.Fatalf("stored event lost its envelope: %s %s %v", got[0].Name(), got[0].AggregateID(), got[0].OccurredAt())
		}
	})
	sub(t, "EventsForFiltersByAggregateIDInLogOrder", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error { return appendEvents(tx, e1, e2, e3) })
		wantIDs(t, "events of TSLAx", eventIDs(s.EventsFor(a.String())), "e-1", "e-3")
		wantIDs(t, "events of NVDAx", eventIDs(s.EventsFor(b.String())), "e-2")
		if got := s.EventsFor("nobody"); len(got) != 0 {
			t.Fatalf("events of an unknown aggregate: %v", eventIDs(got))
		}
	})
	sub(t, "RolledBackTransactionLeavesNoEventInTheLog", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error { return appendEvents(tx, e1) })
		err := s.do(func(tx ports.Tx) error {
			noErr(t, appendEvents(tx, e2))
			return errBoom
		})
		wantErr(t, err, errBoom)
		wantIDs(t, "log", eventIDs(s.Events()), "e-1")
	})
	sub(t, "AppendWithNoEventsIsANoOp", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error { return appendEvents(tx) })
		if len(s.Events()) != 0 {
			t.Fatal("log not empty")
		}
	})
	sub(t, "AppendOfANilEventIsInvalidAndStoresNoneOfTheCall", func(t *testing.T) {
		s, rec := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error {
			wantErr(t, appendEvents(tx, e1, nil, e2), shared.ErrInvalidValue)
			return nil // the use case ignored the error and commits
		})
		if len(s.Events()) != 0 || len(rec.ids()) != 0 {
			t.Fatalf("a rejected Append left events behind: %v %v", eventIDs(s.Events()), rec.ids())
		}
	})
	sub(t, "BehaviourMethodEventsAreTraceableThroughTheLog", func(t *testing.T) {
		s, _ := newStore(t, f)
		book := newBook(t, a)
		start := t0.Add(2 * time.Hour)
		w, err := shared.NewCapacityWindow(start, start.Add(48*time.Hour), 100*time.Hour)
		noErr(t, err)
		raised, err := book.Post(capacitySpec(t, w), t0)
		noErr(t, err)
		s.mustDo(t, func(tx ports.Tx) error {
			noErr(t, tx.CapacityBooks().Save(ctx, book, a, 0))
			return appendEvents(tx, raised...)
		})
		got := s.EventsFor(a.String())
		if len(got) != len(raised) || len(raised) == 0 {
			t.Fatalf("logged %d events for the book, aggregate raised %d", len(got), len(raised))
		}
		for i := range raised {
			if got[i].EventID() != raised[i].EventID() || got[i].Name() != raised[i].Name() || !reflect.DeepEqual(got[i], raised[i]) {
				t.Fatalf("logged event %d = %#v, raised %#v", i, got[i], raised[i])
			}
		}
	})
}
