package apptest

import (
	"errors"
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// WantErr fails unless errors.Is(err, target).
func WantErr(t testing.TB, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want errors.Is %v", err, target)
	}
}

// NoErr fails on a non-nil error.
func NoErr(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// WantMoney fails unless got is the valid decimal want.
func WantMoney(t testing.TB, what string, got shared.Money, want string) {
	t.Helper()
	if !got.IsValid() || !got.Equal(M(t, want)) {
		t.Fatalf("%s = %s, want %s", what, got, want)
	}
}

// WantQty fails unless got is the valid decimal want.
func WantQty(t testing.TB, what string, got shared.Quantity, want string) {
	t.Helper()
	if !got.IsValid() || !got.Equal(Q(t, want)) {
		t.Fatalf("%s = %s, want %s", what, got, want)
	}
}

// WantPrice fails unless got is the valid decimal want.
func WantPrice(t testing.TB, what string, got shared.Price, want string) {
	t.Helper()
	if !got.IsValid() || !got.Equal(P(t, want)) {
		t.Fatalf("%s = %s, want %s", what, got, want)
	}
}

// WantState fails unless the request is in the wanted state.
func (r *Rig) WantState(id shared.RequestID, want shared.RequestState) {
	r.TB.Helper()
	if got := r.State(id); got != want {
		r.TB.Fatalf("request %s state = %s, want %s", id, got, want)
	}
}

// WantSubsequence fails unless the names of the log's events from index `from` on
// contain want as a subsequence, in order.
func (r *Rig) WantSubsequence(from int, want ...string) {
	r.TB.Helper()
	names := r.Names()
	if from > len(names) {
		from = len(names)
	}
	i := 0
	for _, n := range names[from:] {
		if i < len(want) && n == want[i] {
			i++
		}
	}
	if i != len(want) {
		r.TB.Fatalf("events %s do not contain %v in order", strings.Join(names[from:], ","), want)
	}
}

// WantNone fails when an event of one of the given names exists at index from or later.
func (r *Rig) WantNone(from int, names ...string) {
	r.TB.Helper()
	for i, e := range r.Store.Events() {
		if i < from {
			continue
		}
		for _, n := range names {
			if e.Name() == n {
				r.TB.Fatalf("unexpected event %s at index %d", n, i)
			}
		}
	}
}

// Mark is the current length of the event log, for "since" assertions.
func (r *Rig) Mark() int { return len(r.Store.Events()) }
