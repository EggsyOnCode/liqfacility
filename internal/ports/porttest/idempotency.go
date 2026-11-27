package porttest

import (
	"sync/atomic"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func lookup(t *testing.T, s Store, scope, key string) ([]byte, bool) {
	t.Helper()
	var res []byte
	var found bool
	s.mustDo(t, func(tx ports.Tx) (err error) {
		res, found, err = tx.Idempotency().Lookup(ctx, scope, key)
		return err
	})
	return res, found
}

func record(s Store, scope, key, result string) error {
	return s.do(func(tx ports.Tx) error { return tx.Idempotency().Record(ctx, scope, key, []byte(result)) })
}

// RunIdempotencyStoreSuite runs the ports.IdempotencyStore contract (NFR-05, FR-API-03).
func RunIdempotencyStoreSuite(t *testing.T, f StoreFactory) {
	t.Helper()
	sub(t, "LookupOfUnknownKeyIsNotFoundWithoutError", func(t *testing.T) {
		s, _ := newStore(t, f)
		res, found := lookup(t, s, "post", "k-1")
		if found || len(res) != 0 {
			t.Fatalf("found=%v result=%q", found, res)
		}
	})
	sub(t, "RecordedResultIsReturnedByLaterLookups", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, record(s, "post", "k-1", `{"id":"c-1"}`))
		for i := 0; i < 2; i++ {
			res, found := lookup(t, s, "post", "k-1")
			if !found || string(res) != `{"id":"c-1"}` {
				t.Fatalf("lookup %d: found=%v result=%q", i, found, res)
			}
		}
	})
	sub(t, "ScopesDoNotClash", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, record(s, "post", "k", "A"))
		noErr(t, record(s, "cancel", "k", "B"))
		a, _ := lookup(t, s, "post", "k")
		b, _ := lookup(t, s, "cancel", "k")
		if string(a) != "A" || string(b) != "B" {
			t.Fatalf("results %q and %q, want A and B", a, b)
		}
		if _, found := lookup(t, s, "deposit", "k"); found {
			t.Fatal("a third scope found the key")
		}
		if _, found := lookup(t, s, "post", "other"); found {
			t.Fatal("another key found")
		}
	})
	sub(t, "ScopeAndKeyAreNotConcatenated", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, record(s, "ab", "c", "X"))
		if _, found := lookup(t, s, "a", "bc"); found {
			t.Fatal("(a, bc) collided with (ab, c)")
		}
	})
	sub(t, "RecordingTheSameResultAgainIsANoOp", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, record(s, "post", "k", "R"))
		noErr(t, record(s, "post", "k", "R"))
		if res, _ := lookup(t, s, "post", "k"); string(res) != "R" {
			t.Fatalf("result = %q", res)
		}
	})
	sub(t, "RecordingADifferentResultIsConflictAndKeepsTheOriginal", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, record(s, "post", "k", "R"))
		wantErr(t, record(s, "post", "k", "S"), shared.ErrConflict)
		if res, _ := lookup(t, s, "post", "k"); string(res) != "R" {
			t.Fatalf("result = %q, want the original R", res)
		}
	})
	sub(t, "EmptyResultIsARecordedResult", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error { return tx.Idempotency().Record(ctx, "post", "k", nil) })
		res, found := lookup(t, s, "post", "k")
		if !found || len(res) != 0 {
			t.Fatalf("found=%v result=%q", found, res)
		}
	})
	sub(t, "EmptyScopeOrKeyIsInvalid", func(t *testing.T) {
		s, _ := newStore(t, f)
		wantErr(t, record(s, "", "k", "R"), shared.ErrInvalidValue)
		wantErr(t, record(s, "post", "", "R"), shared.ErrInvalidValue)
		err := s.do(func(tx ports.Tx) error {
			_, _, err := tx.Idempotency().Lookup(ctx, "", "k")
			return err
		})
		wantErr(t, err, shared.ErrInvalidValue)
	})
	sub(t, "StoredResultIsIndependentOfCallerBuffers", func(t *testing.T) {
		s, _ := newStore(t, f)
		in := []byte("ABC")
		s.mustDo(t, func(tx ports.Tx) error { return tx.Idempotency().Record(ctx, "post", "k", in) })
		in[0] = 'X'
		res, _ := lookup(t, s, "post", "k")
		if string(res) != "ABC" {
			t.Fatalf("a change to the recorded buffer reached the store: %q", res)
		}
		res[1] = 'Y'
		again, _ := lookup(t, s, "post", "k")
		if string(again) != "ABC" {
			t.Fatalf("a change to a looked-up buffer reached the store: %q", again)
		}
	})
	sub(t, "RecordRollsBackWithTheCommand", func(t *testing.T) {
		s, _ := newStore(t, f)
		err := s.do(func(tx ports.Tx) error {
			noErr(t, tx.Idempotency().Record(ctx, "post", "k", []byte("R")))
			return errBoom
		})
		wantErr(t, err, errBoom)
		if _, found := lookup(t, s, "post", "k"); found {
			t.Fatal("record of a rolled-back command survived: a retry would be answered with a result that never happened")
		}
	})
	sub(t, "ReplayedCommandHasNoNewSideEffects", func(t *testing.T) {
		s, rec := newStore(t, f)
		a := asset(t, "TSLAx")
		var runs atomic.Int64
		command := func(tx ports.Tx) error {
			if _, found, err := tx.Idempotency().Lookup(ctx, "post", "key-1"); err != nil || found {
				return err // the original result is returned, nothing is done again
			}
			runs.Add(1)
			if err := bump(tx); err != nil {
				return err
			}
			if err := appendEvents(tx, ev(t, "e-1", a, t0)); err != nil {
				return err
			}
			return tx.Idempotency().Record(ctx, "post", "key-1", []byte("ok"))
		}
		noErr(t, s.do(command))
		noErr(t, s.do(command))
		noErr(t, s.do(command))
		if _, v := loadSched(t, s); v != 1 || runs.Load() != 1 {
			t.Fatalf("scheduler version %d, effects ran %d times, want 1 and 1", v, runs.Load())
		}
		if len(s.Events()) != 1 || len(rec.ids()) != 1 {
			t.Fatalf("events logged %d, published %d, want 1 and 1", len(s.Events()), len(rec.ids()))
		}
	})
	sub(t, "ConcurrentDuplicatesOfOneCommandRunItsEffectsOnce", func(t *testing.T) {
		s, rec := newStore(t, f)
		a := asset(t, "TSLAx")
		var effects atomic.Int64
		goAll(t, 8, func(int) error {
			return retry(s, func(tx ports.Tx) error {
				if _, found, err := tx.Idempotency().Lookup(ctx, "post", "key-1"); err != nil || found {
					return err
				}
				if err := bump(tx); err != nil {
					return err
				}
				if err := appendEvents(tx, ev(t, "e-1", a, t0)); err != nil {
					return err
				}
				if err := tx.Idempotency().Record(ctx, "post", "key-1", []byte("ok")); err != nil {
					return err
				}
				effects.Add(1)
				return nil
			})
		})
		_, v := loadSched(t, s)
		if v != 1 || len(s.Events()) != 1 || len(rec.ids()) != 1 {
			t.Fatalf("scheduler version %d, logged %d, published %d events: want exactly one execution", v, len(s.Events()), len(rec.ids()))
		}
	})
	sub(t, "ConcurrentConflictingRecordsHaveExactlyOneWinner", func(t *testing.T) {
		s, _ := newStore(t, f)
		var won, lost atomic.Int64
		goAll(t, 8, func(i int) error {
			err := record(s, "post", "k", string(rune('A'+i)))
			switch {
			case err == nil:
				won.Add(1)
			case isConflict(err):
				lost.Add(1)
			default:
				return err
			}
			return nil
		})
		if won.Load() != 1 || lost.Load() != 7 {
			t.Fatalf("winners %d, conflicts %d, want 1 and 7", won.Load(), lost.Load())
		}
	})
}
