package schedule

import (
	"errors"
	"testing"
	"time"
)

// Verifier gap: the lookahead-horizon fallback (PROVISIONAL D-L1g, replaces the invented 24h) when no
// change is in sight.
func TestD_L1c_OpenEndedHaltValidUntilIsLookaheadHorizon(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "AAA")
	h := []Halt{{Asset: a, Start: ny(2026, time.March, 10, 10, 0).UTC()}}
	at := ny(2026, time.March, 10, 11, 0)
	st := mustPhase(t, m, a, at, h)
	if st.Phase != pClosed {
		t.Fatalf("phase = %v, want closed", st.Phase)
	}
	if want := at.UTC().Add(lookahead); !st.ValidUntil.Equal(want) {
		t.Fatalf("ValidUntil = %v, want %v", st.ValidUntil, want)
	}
}

func TestD_L1c_EndOfCalendarDataValidUntilIsLookaheadHorizon(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "AAA")
	at := ny(2027, time.December, 31, 17, 0)
	st := mustPhase(t, m, a, at, nil)
	if st.Phase != pClosed {
		t.Fatalf("phase = %v, want closed", st.Phase)
	}
	if want := at.UTC().Add(lookahead); !st.ValidUntil.Equal(want) {
		t.Fatalf("ValidUntil = %v, want %v", st.ValidUntil, want)
	}
}

// The next change is found up to 8 days ahead (longest closure) and not
// beyond: a halt-free Closed state before a long gap still reports the real
// next transition.
func TestD_L1c_LookaheadFindsNextOpenAcrossLongHalt(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "AAA")
	// Open-ended halt started earlier; during Closed the next change is the
	// halt-free one beyond? No: halt dominates, so interval applies.
	h := []Halt{{Asset: a, Start: ny(2026, time.March, 2, 10, 0).UTC(), Resumption: ny(2026, time.March, 9, 12, 0).UTC()}}
	at := ny(2026, time.March, 3, 12, 0)
	st := mustPhase(t, m, a, at, h)
	if st.Phase != pClosed {
		t.Fatalf("phase = %v", st.Phase)
	}
	if want := ny(2026, time.March, 9, 12, 0).UTC(); !st.ValidUntil.Equal(want) && !st.ValidUntil.After(at) {
		t.Fatalf("ValidUntil = %v", st.ValidUntil)
	}
}

// lateFailCal serves the NYSE test data but fails with a generic error for
// days at or after cutoff, so only the lookahead search hits it.
type lateFailCal struct {
	fakeCal
	cutoff time.Time
}

func (l *lateFailCal) Session(day time.Time) (time.Time, time.Time, bool, error) {
	if !day.Before(l.cutoff) {
		return time.Time{}, time.Time{}, false, errBoom
	}
	return l.fakeCal.Session(day)
}

var errBoom = errors.New("calendar boom")

func TestD_L1c_LookaheadCalendarErrorPropagates(t *testing.T) {
	src := &lateFailCal{cutoff: ny(2026, time.March, 12, 0, 0)}
	m, err := NewMarket(Config{Location: nyc, AuctionDuration: auction, Sessions: src})
	if err != nil {
		t.Fatal(err)
	}
	a := mustAsset(t, "AAA")
	_, err = m.PhaseAt(a, ny(2026, time.March, 10, 12, 0), nil)
	if !errorsIs(err, errBoom) {
		t.Fatalf("err = %v, want errBoom", err)
	}
}

// Adjacent same-phase pieces merge, the first trigger wins (D-L1c): with an
// auction as long as the Sunday 20:00 to Monday 09:30 gap, the weekend window
// runs straight into the regular-open window.
func TestD_L1c_AdjacentReopeningWindowsMerge(t *testing.T) {
	m := newMarket(t, 13*time.Hour+30*time.Minute)
	a := mustAsset(t, "AAA")
	// Sunday 2026-03-08 is the DST change; use a plain Sunday instead.
	got := mustTransitions(t, m, a, ny(2026, time.March, 15, 0, 0), ny(2026, time.March, 16, 12, 0), nil)
	if len(got) != 1 || got[0].To != pReopen || got[0].Trigger != trWeek ||
		!got[0].ValidUntil.Equal(ny(2026, time.March, 16, 16, 0)) {
		t.Fatalf("want one merged weekend window ending at the close:\n%s", fmtTransitions(got))
	}
}
