package porttest

import (
	"sync"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// RunIDGeneratorSuite runs the ports.IDGenerator contract (NFR-02, FR-BT-04): unique, non-empty and reproducible by a
// fresh generator, also under concurrent use. The factory must return a generator that starts from scratch.
func RunIDGeneratorSuite(t *testing.T, f func(t *testing.T) ports.IDGenerator) {
	t.Helper()
	sub(t, "IDsAreNonEmptyAndUnique", func(t *testing.T) {
		g := f(t)
		seen := map[string]bool{}
		for i := 0; i < 1000; i++ {
			id := g.New()
			if id == "" || seen[id] {
				t.Fatalf("call %d returned %q (empty or repeated)", i, id)
			}
			seen[id] = true
		}
	})
	sub(t, "FreshGeneratorsReproduceTheSameSequence", func(t *testing.T) {
		g1, g2 := f(t), f(t)
		for i := 0; i < 100; i++ {
			if a, b := g1.New(), g2.New(); a != b {
				t.Fatalf("call %d: %q vs %q", i, a, b)
			}
		}
	})
	sub(t, "ConcurrentCallersNeverShareAnID", func(t *testing.T) {
		g := f(t)
		const workers, per = 8, 200
		var mu sync.Mutex
		seen := map[string]bool{}
		goAll(t, workers, func(int) error {
			mine := make([]string, 0, per)
			for i := 0; i < per; i++ {
				mine = append(mine, g.New())
			}
			mu.Lock()
			defer mu.Unlock()
			for _, id := range mine {
				if id == "" || seen[id] {
					t.Errorf("ID %q empty or repeated", id)
				}
				seen[id] = true
			}
			return nil
		})
		if len(seen) != workers*per {
			t.Fatalf("%d distinct IDs, want %d", len(seen), workers*per)
		}
	})
}

// RunSequenceSourceSuite runs the ports.SequenceSource contract: values start at 1, rise by exactly 1, never repeat
// (also concurrently) and a fresh source reproduces them (NFR-02). The factory must return a source that starts from scratch.
func RunSequenceSourceSuite(t *testing.T, f func(t *testing.T) ports.SequenceSource) {
	t.Helper()
	next := func(t testing.TB, s ports.SequenceSource) shared.Sequence {
		t.Helper()
		v, err := s.Next(ctx)
		noErr(t, err)
		if !v.IsValid() {
			t.Fatal("Next returned an invalid Sequence")
		}
		return v
	}
	sub(t, "StartsAtOneAndRisesByOne", func(t *testing.T) {
		s := f(t)
		for want := uint64(1); want <= 50; want++ {
			if got := next(t, s).Value(); got != want {
				t.Fatalf("Next = %d, want %d", got, want)
			}
		}
	})
	sub(t, "FreshSourcesReproduceTheSameSequence", func(t *testing.T) {
		s1, s2 := f(t), f(t)
		for i := 0; i < 20; i++ {
			if a, b := next(t, s1), next(t, s2); a.Cmp(b) != 0 {
				t.Fatalf("call %d: %d vs %d", i, a.Value(), b.Value())
			}
		}
	})
	sub(t, "ConcurrentCallersGetDistinctGaplessValues", func(t *testing.T) {
		s := f(t)
		const workers, per = 8, 200
		var mu sync.Mutex
		seen := map[uint64]bool{}
		goAll(t, workers, func(int) error {
			for i := 0; i < per; i++ {
				v, err := s.Next(ctx)
				if err != nil {
					return err
				}
				mu.Lock()
				if seen[v.Value()] {
					t.Errorf("value %d issued twice", v.Value())
				}
				seen[v.Value()] = true
				mu.Unlock()
			}
			return nil
		})
		for v := uint64(1); v <= workers*per; v++ {
			if !seen[v] {
				t.Fatalf("value %d never issued: the sequence has a gap", v)
			}
		}
		if len(seen) != workers*per {
			t.Fatalf("%d values issued, want %d", len(seen), workers*per)
		}
	})
}
