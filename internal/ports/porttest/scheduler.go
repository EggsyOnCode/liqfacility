package porttest

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func schedState(t testing.TB) ports.SchedulerState {
	t.Helper()
	return ports.SchedulerState{
		Cursor: t0,
		Assets: []ports.AssetPhaseState{
			{Asset: asset(t, "NVDAx"), Phase: shared.MarketPhaseOpen, ValidUntil: t0.Add(8 * time.Hour), PublishedAt: t0.Add(-time.Minute)},
			{Asset: asset(t, "TSLAx"), Phase: shared.MarketPhaseClosed, ValidUntil: t0.Add(30 * time.Hour), PublishedAt: t0},
		},
		LastReconciledAt: t0.Add(-time.Hour),
	}
}

func sameSched(a, b ports.SchedulerState) bool {
	if !a.Cursor.Equal(b.Cursor) || !a.LastReconciledAt.Equal(b.LastReconciledAt) || len(a.Assets) != len(b.Assets) {
		return false
	}
	for i := range a.Assets {
		x, y := a.Assets[i], b.Assets[i]
		if x.Asset != y.Asset || x.Phase != y.Phase || !x.ValidUntil.Equal(y.ValidUntil) || !x.PublishedAt.Equal(y.PublishedAt) {
			return false
		}
	}
	return true
}

func loadSched(t *testing.T, s Store) (ports.SchedulerState, uint64) {
	t.Helper()
	var st ports.SchedulerState
	var v uint64
	s.mustDo(t, func(tx ports.Tx) (err error) {
		st, v, err = tx.SchedulerState().Load(ctx)
		return err
	})
	return st, v
}

func saveSched(s Store, st ports.SchedulerState, expected uint64) error {
	return s.do(func(tx ports.Tx) error { return tx.SchedulerState().Save(ctx, st, expected) })
}

// RunSchedulerStateRepoSuite runs the ports.SchedulerStateRepo contract (D-52, NFR-04): the single state, the zero
// state at version 0 before the first save, optimistic versions and independence of stored and returned values.
func RunSchedulerStateRepoSuite(t *testing.T, f StoreFactory) {
	t.Helper()
	sub(t, "LoadOfNeverSavedStoreIsTheZeroStateAtVersionZeroWithoutError", func(t *testing.T) {
		s, _ := newStore(t, f)
		st, v := loadSched(t, s)
		if v != 0 || !st.Cursor.IsZero() || !st.LastReconciledAt.IsZero() || len(st.Assets) != 0 {
			t.Fatalf("zero state expected, got v=%d %+v", v, st)
		}
	})
	sub(t, "SaveWithVersionZeroCreatesVersionOneAndRoundTripsEveryField", func(t *testing.T) {
		s, _ := newStore(t, f)
		want := schedState(t)
		noErr(t, saveSched(s, want, 0))
		got, v := loadSched(t, s)
		if v != 1 || !sameSched(got, want) {
			t.Fatalf("after creation: v=%d, state %+v, want v=1 %+v", v, got, want)
		}
	})
	sub(t, "AssetOrderIsKeptAsSaved", func(t *testing.T) {
		s, _ := newStore(t, f)
		st := schedState(t)
		st.Assets[0], st.Assets[1] = st.Assets[1], st.Assets[0]
		noErr(t, saveSched(s, st, 0))
		got, _ := loadSched(t, s)
		if !sameSched(got, st) {
			t.Fatalf("asset order changed: %+v", got.Assets)
		}
	})
	sub(t, "CreatingTwiceIsConflict", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, saveSched(s, schedState(t), 0))
		other := schedState(t)
		other.Cursor = t0.Add(time.Hour)
		wantErr(t, saveSched(s, other, 0), shared.ErrConflict)
		got, v := loadSched(t, s)
		if v != 1 || !got.Cursor.Equal(t0) {
			t.Fatalf("a conflicting create changed the state: v=%d cursor=%v", v, got.Cursor)
		}
	})
	sub(t, "NonZeroExpectedVersionOfNeverSavedStoreIsConflict", func(t *testing.T) {
		s, _ := newStore(t, f)
		wantErr(t, saveSched(s, schedState(t), 1), shared.ErrConflict)
		if _, v := loadSched(t, s); v != 0 {
			t.Fatalf("version = %d, want 0", v)
		}
	})
	sub(t, "EverySaveIncrementsTheVersionAndStaleOnesAreConflict", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, saveSched(s, schedState(t), 0))
		next := schedState(t)
		next.Cursor = t0.Add(time.Minute)
		noErr(t, saveSched(s, next, 1))
		later := schedState(t)
		later.Cursor = t0.Add(2 * time.Minute)
		wantErr(t, saveSched(s, later, 1), shared.ErrConflict)
		wantErr(t, saveSched(s, later, 3), shared.ErrConflict)
		noErr(t, saveSched(s, later, 2))
		got, v := loadSched(t, s)
		if v != 3 || !got.Cursor.Equal(t0.Add(2*time.Minute)) {
			t.Fatalf("v=%d cursor=%v, want v=3 cursor=%v", v, got.Cursor, t0.Add(2*time.Minute))
		}
	})
	sub(t, "StoredStateIsIndependentOfCallerAndReturnedSlices", func(t *testing.T) {
		s, _ := newStore(t, f)
		st := schedState(t)
		noErr(t, saveSched(s, st, 0))
		st.Assets[0].Phase = shared.MarketPhaseReopening // the caller edits its own slice after Save
		got, _ := loadSched(t, s)
		if got.Assets[0].Phase != shared.MarketPhaseOpen {
			t.Fatal("a change to the saved slice reached the store")
		}
		got.Assets[1].Phase = shared.MarketPhaseOpen // the caller edits a returned slice
		again, _ := loadSched(t, s)
		if !sameSched(again, schedState(t)) {
			t.Fatalf("a change to a loaded slice reached the store: %+v", again.Assets)
		}
	})
	sub(t, "ConcurrentSaversNeverLoseOrDuplicateAVersion", func(t *testing.T) {
		s, _ := newStore(t, f)
		const workers, rounds = 8, 5
		goAll(t, workers, func(int) error {
			for r := 0; r < rounds; r++ {
				for {
					err := s.do(func(tx ports.Tx) error {
						st, v, err := tx.SchedulerState().Load(ctx)
						if err != nil {
							return err
						}
						st.Cursor = t0.Add(time.Duration(v+1) * time.Minute)
						return tx.SchedulerState().Save(ctx, st, v)
					})
					if err == nil {
						break
					}
					if !isConflict(err) {
						return err
					}
				}
			}
			return nil
		})
		st, v := loadSched(t, s)
		if want := uint64(workers * rounds); v != want || !st.Cursor.Equal(t0.Add(time.Duration(want)*time.Minute)) {
			t.Fatalf("final v=%d cursor=%v, want v=%d (every committed save counted once)", v, st.Cursor, want)
		}
	})
}
