package schedule

import (
	"testing"
	"time"
)

// D-90: a halt that resumed at or before `from` still shapes (from, to]: it
// fixes the phase at from (Reopening) and the Reopening->Open transition.
func TestD90_HaltResumedBeforeFromGivesReopeningThenOpen(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	h := []Halt{halt(a, ny(2026, time.January, 12, 10, 0), ny(2026, time.January, 12, 10, 10))}
	from, to := ny(2026, time.January, 12, 10, 20), ny(2026, time.January, 12, 10, 40)
	if st := mustPhase(t, m, a, from, h); st.Phase != pReopen || st.Trigger != trHalt {
		t.Fatalf("phase at from = %s/%s, want reopening/halt_resumption", st.Phase, st.Trigger)
	}
	got := mustTransitions(t, m, a, from, to, h)
	checkTransitions(t, got, []tr{{at: ny(2026, time.January, 12, 10, 25), from: pReopen, to: pOpen}})
}

// A halt that resumed more than one auction duration before from has no
// effect: the look-back feed may include it harmlessly.
func TestD90_HaltResumedLongBeforeFromIsHarmless(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	h := []Halt{halt(a, ny(2026, time.January, 12, 10, 0), ny(2026, time.January, 12, 10, 10))}
	from, to := ny(2026, time.January, 12, 11, 0), ny(2026, time.January, 12, 17, 0)
	with := mustTransitions(t, m, a, from, to, h)
	without := mustTransitions(t, m, a, from, to, nil)
	if fmtTransitions(with) != fmtTransitions(without) {
		t.Fatalf("with:\n%s\nwithout:\n%s", fmtTransitions(with), fmtTransitions(without))
	}
}

// The two-tick catch-up with the look-back feed equals one wide window.
func TestD90_TwoTicksWithLookBackEqualOneWindow(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	h := []Halt{halt(a, ny(2026, time.January, 12, 10, 0), ny(2026, time.January, 12, 10, 10))}
	t1, t2, t3 := ny(2026, time.January, 12, 9, 50), ny(2026, time.January, 12, 10, 20), ny(2026, time.January, 12, 10, 40)
	whole := mustTransitions(t, m, a, t1, t3, h)
	joined := append(mustTransitions(t, m, a, t1, t2, h), mustTransitions(t, m, a, t2, t3, h)...)
	if fmtTransitions(joined) != fmtTransitions(whole) {
		t.Fatalf("joined:\n%s\nwhole:\n%s", fmtTransitions(joined), fmtTransitions(whole))
	}
}
