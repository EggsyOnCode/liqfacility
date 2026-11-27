package schedule

import (
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// TestD11_TransitionsWeekendToMonday lists every transition of a weekend window
// with its trigger and validUntil (FR-MKT-04, D-67 c).
func TestD11_TransitionsWeekendToMonday(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	got := mustTransitions(t, m, a, ny(2026, 1, 9, 12, 0), ny(2026, 1, 12, 17, 0), nil)
	checkTransitions(t, got, []tr{
		{ny(2026, 1, 9, 16, 0), pOpen, pClosed, trNone, ny(2026, 1, 11, 20, 0)},
		{ny(2026, 1, 11, 20, 0), pClosed, pReopen, trWeek, ny(2026, 1, 11, 20, 15)},
		{ny(2026, 1, 11, 20, 15), pReopen, pClosed, trNone, ny(2026, 1, 12, 9, 30)},
		{ny(2026, 1, 12, 9, 30), pClosed, pReopen, trOpen, ny(2026, 1, 12, 9, 45)},
		{ny(2026, 1, 12, 9, 45), pReopen, pOpen, trNone, ny(2026, 1, 12, 16, 0)},
		{ny(2026, 1, 12, 16, 0), pOpen, pClosed, trNone, ny(2026, 1, 13, 9, 30)},
	})
}

// TestFR_MKT_04_WeeknightRaisesNothing: Tuesday afternoon to Wednesday morning
// has one transition (the close) and no 20:00 transition.
func TestFR_MKT_04_WeeknightRaisesNothing(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	got := mustTransitions(t, m, a, ny(2026, 1, 13, 12, 0), ny(2026, 1, 14, 9, 0), nil)
	checkTransitions(t, got, []tr{{ny(2026, 1, 13, 16, 0), pOpen, pClosed, trNone, ny(2026, 1, 14, 9, 30)}})
}

// TestD11_WindowIsHalfOpenFromExcludedToIncluded: (from, to].
func TestD11_WindowIsHalfOpenFromExcludedToIncluded(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	at := ny(2026, 1, 12, 9, 30)
	// to == the transition instant: included.
	got := mustTransitions(t, m, a, ny(2026, 1, 12, 9, 0), at, nil)
	checkTransitions(t, got, []tr{{at, pClosed, pReopen, trOpen, ny(2026, 1, 12, 9, 45)}})
	// from == the transition instant: excluded.
	got = mustTransitions(t, m, a, at, ny(2026, 1, 12, 9, 45), nil)
	checkTransitions(t, got, []tr{{ny(2026, 1, 12, 9, 45), pReopen, pOpen, trNone, ny(2026, 1, 12, 16, 0)}})
	// one nanosecond before: both included.
	got = mustTransitions(t, m, a, at.Add(-time.Nanosecond), ny(2026, 1, 12, 9, 45), nil)
	if len(got) != 2 {
		t.Fatalf("want 2 transitions, got\n%s", fmtTransitions(got))
	}
	// from before to, no transition inside.
	if got = mustTransitions(t, m, a, ny(2026, 1, 12, 10, 0), ny(2026, 1, 12, 15, 0), nil); len(got) != 0 {
		t.Fatalf("want none, got\n%s", fmtTransitions(got))
	}
}

// TestD11_FirstTransitionStartsFromPhaseAtFrom: the chain starts at PhaseAt(from).
func TestD11_FirstTransitionStartsFromPhaseAtFrom(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	for _, from := range []time.Time{ny(2026, 1, 12, 9, 40), ny(2026, 1, 12, 12, 0), ny(2026, 1, 11, 20, 5), ny(2026, 1, 10, 3, 0)} {
		ts := mustTransitions(t, m, a, from, from.Add(48*time.Hour), nil)
		if len(ts) == 0 {
			t.Fatal("expected transitions")
		}
		if want := mustPhase(t, m, a, from, nil).Phase; ts[0].From != want {
			t.Fatalf("from %s: first From %s, want %s", from, ts[0].From, want)
		}
	}
}

// TestD11_WindowsAreAdjacentWithoutOverlapOrGap: splitting a window at any
// point and concatenating the parts gives the whole, over a year with halts
// and across both DST changes.
func TestD11_WindowsAreAdjacentWithoutOverlapOrGap(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	halts := []Halt{
		halt(a, ny(2026, 3, 9, 10, 0), ny(2026, 3, 9, 10, 20)),
		halt(a, ny(2026, 11, 2, 11, 0), ny(2026, 11, 2, 17, 0)),
		halt(a, ny(2026, 6, 1, 9, 0), ny(2026, 6, 1, 9, 40)),
	}
	whole := mustTransitions(t, m, a, ny(2026, 1, 1, 0, 0), ny(2026, 12, 31, 0, 0), halts)
	// The window (Jan 1, Dec 31 00:00] holds 250 trading days (Dec 31 opens
	// after the window) with 3 transitions each (Closed->Reopening at
	// the open, Reopening->Open, Open->Closed), 54 weekend resumptions with
	// 2 each (D-07, D-08, D-L1a), and the 10:00-10:20 halt on 2026-03-09
	// adds Open->Closed, Closed->Reopening, Reopening->Open = 3. The other
	// two halts add none (the 11:00 halt swallows the close, the 09:00 halt
	// swallows the open): 250*3 + 54*2 + 3 = 861.
	if len(whole) != 861 {
		t.Fatalf("2026 should have exactly 861 transitions, got %d", len(whole))
	}
	// Split at every boundary day and at every transition instant of a sample.
	var cuts []time.Time
	for d := ny(2026, 1, 2, 0, 0); d.Before(ny(2026, 12, 30, 0, 0)); d = d.AddDate(0, 0, 3) {
		cuts = append(cuts, d, d.Add(9*time.Hour+30*time.Minute), d.Add(16*time.Hour))
	}
	for i := 0; i < len(whole); i += 17 {
		cuts = append(cuts, whole[i].At, whole[i].At.Add(-time.Nanosecond), whole[i].At.Add(time.Nanosecond))
	}
	for _, c := range cuts {
		left := mustTransitions(t, m, a, ny(2026, 1, 1, 0, 0), c, halts)
		right := mustTransitions(t, m, a, c, ny(2026, 12, 31, 0, 0), halts)
		if len(left)+len(right) != len(whole) {
			t.Fatalf("cut %s: %d + %d != %d", c, len(left), len(right), len(whole))
		}
		joined := append(append([]Transition(nil), left...), right...)
		if fmtTransitions(joined) != fmtTransitions(whole) {
			t.Fatalf("cut %s: concatenation differs from the whole", c)
		}
	}
}

// TestD11_ChainInvariantsOverYear: strictly ascending, chained phases, triggers
// only on Reopening, validUntil equals the next transition; trading-day counts.
func TestD11_ChainInvariantsOverYear(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	ts := mustTransitions(t, m, a, ny(2025, 12, 31, 12, 0), ny(2026, 12, 31, 23, 59), nil)
	regular, weekend, halted := 0, 0, 0
	for i, x := range ts {
		if x.From == x.To {
			t.Fatalf("%d: no-op transition %s", i, fmtTr(x))
		}
		if !x.From.IsValid() || !x.To.IsValid() || !x.Trigger.IsValid() {
			t.Fatalf("%d: invalid values %s", i, fmtTr(x))
		}
		if (x.To == pReopen) != (x.Trigger != trNone) {
			t.Fatalf("%d: trigger %q with To=%s", i, x.Trigger, x.To)
		}
		if i > 0 {
			p := ts[i-1]
			if !x.At.After(p.At) {
				t.Fatalf("%d: not strictly ascending: %s then %s", i, fmtTr(p), fmtTr(x))
			}
			if x.From != p.To {
				t.Fatalf("%d: chain broken: %s then %s", i, fmtTr(p), fmtTr(x))
			}
			if !p.ValidUntil.Equal(x.At) {
				t.Fatalf("%d: validUntil %s != next transition %s", i-1, p.ValidUntil, x.At)
			}
		}
		switch x.Trigger {
		case trOpen:
			regular++
		case trWeek:
			weekend++
		case trHalt:
			halted++
		}
	}
	// 2026 has 251 NYSE trading days; 48 Sunday + 6 weekday-holiday evenings resume after a closure.
	if regular != 251 || weekend != 54 || halted != 0 {
		t.Fatalf("regular_open %d (want 251), weekend_resumption %d (want 54), halt_resumption %d (want 0)", regular, weekend, halted)
	}
}

// TestD11_PhaseAtAgreesWithTransitions: stepping through the transitions
// reproduces PhaseAt at sampled instants across DST changes, with halts.
func TestD11_PhaseAtAgreesWithTransitions(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	for _, w := range [][2]time.Time{
		{ny(2026, 3, 2, 0, 0), ny(2026, 3, 16, 0, 0)},
		{ny(2026, 10, 26, 0, 0), ny(2026, 11, 9, 0, 0)},
		{ny(2026, 11, 22, 0, 0), ny(2026, 12, 1, 0, 0)},
		{ny(2026, 3, 30, 0, 0), ny(2026, 4, 9, 0, 0)},
	} {
		halts := []Halt{
			halt(a, w[0].AddDate(0, 0, 7).Add(10*time.Hour), w[0].AddDate(0, 0, 7).Add(10*time.Hour+25*time.Minute)),
			halt(a, w[0].AddDate(0, 0, 8).Add(15*time.Hour+50*time.Minute), w[0].AddDate(0, 0, 8).Add(17*time.Hour)),
			{Asset: a, Start: w[0].AddDate(0, 0, 3).Add(11 * time.Hour).UTC(), Resumption: w[0].AddDate(0, 0, 3).Add(11*time.Hour + 5*time.Minute).UTC()},
		}
		ts := mustTransitions(t, m, a, w[0], w[1], halts)
		state := mustPhase(t, m, a, w[0], halts)
		idx := 0
		for at := w[0]; !at.After(w[1]); at = at.Add(7 * time.Minute) {
			for idx < len(ts) && !ts[idx].At.After(at) {
				state = PhaseState{Phase: ts[idx].To, Trigger: ts[idx].Trigger, ValidUntil: ts[idx].ValidUntil}
				idx++
			}
			got := mustPhase(t, m, a, at, halts)
			if got.Phase != state.Phase || got.Trigger != state.Trigger || !got.ValidUntil.Equal(state.ValidUntil) {
				t.Fatalf("at %s: PhaseAt %+v, replay %+v", at.In(nyc), got, state)
			}
		}
	}
}

// TestFR_MKT_05_HaltBetweenTicksStillProducesTransitions: a halt that starts and
// resumes between two scheduler ticks is visible to Transitions (D-51).
func TestFR_MKT_05_HaltBetweenTicksStillProducesTransitions(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	h := []Halt{halt(a, ny(2026, 1, 12, 10, 0), ny(2026, 1, 12, 10, 10))}
	got := mustTransitions(t, m, a, ny(2026, 1, 12, 9, 50), ny(2026, 1, 12, 10, 20), h)
	checkTransitions(t, got, []tr{
		{ny(2026, 1, 12, 10, 0), pOpen, pClosed, trNone, ny(2026, 1, 12, 10, 10)},
		{ny(2026, 1, 12, 10, 10), pClosed, pReopen, trHalt, ny(2026, 1, 12, 10, 25)},
	})
	// The following window continues with the end of the Reopening window.
	got = mustTransitions(t, m, a, ny(2026, 1, 12, 10, 20), ny(2026, 1, 12, 10, 30), h)
	checkTransitions(t, got, []tr{{ny(2026, 1, 12, 10, 25), pReopen, pOpen, trNone, ny(2026, 1, 12, 16, 0)}})
}

// TestFR_MKT_03_HaltTransitionsClipAndOffSession: in-session resumption clipped
// at the close, off-session resumption and Closed-to-Closed halts raise no
// transitions or events (D-09).
func TestFR_MKT_03_HaltTransitionsClipAndOffSession(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	mon := func(h, mi int) time.Time { return ny(2026, 1, 12, h, mi) }
	// Clipped at close.
	got := mustTransitions(t, m, a, mon(15, 0), mon(17, 0), []Halt{halt(a, mon(15, 50), mon(15, 55))})
	checkTransitions(t, got, []tr{
		{mon(15, 50), pOpen, pClosed, trNone, mon(15, 55)},
		{mon(15, 55), pClosed, pReopen, trHalt, mon(16, 0)},
		{mon(16, 0), pReopen, pClosed, trNone, ny(2026, 1, 13, 9, 30)},
	})
	// Off-session resumption: close, then nothing until the next regular open.
	got = mustTransitions(t, m, a, mon(15, 0), ny(2026, 1, 13, 10, 0), []Halt{halt(a, mon(15, 30), mon(17, 0))})
	checkTransitions(t, got, []tr{
		{mon(15, 30), pOpen, pClosed, trNone, nil2()},
		{ny(2026, 1, 13, 9, 30), pClosed, pReopen, trOpen, ny(2026, 1, 13, 9, 45)},
		{ny(2026, 1, 13, 9, 45), pReopen, pOpen, trNone, nil2()},
	})
	// A halt entirely while Closed changes nothing.
	got = mustTransitions(t, m, a, mon(17, 0), ny(2026, 1, 13, 9, 0), []Halt{halt(a, mon(18, 0), mon(19, 0))})
	if len(got) != 0 {
		t.Fatalf("closed-only halt must raise nothing:\n%s", fmtTransitions(got))
	}
	// Halt of another asset: nothing.
	got = mustTransitions(t, m, a, mon(9, 50), mon(10, 20), []Halt{halt(mustAsset(t, "AAPL"), mon(10, 0), mon(10, 10))})
	if len(got) != 0 {
		t.Fatalf("foreign halt must raise nothing:\n%s", fmtTransitions(got))
	}
	// Halt start exactly at the close and open-ended halts.
	got = mustTransitions(t, m, a, mon(15, 0), mon(17, 0), []Halt{halt(a, mon(16, 0), mon(16, 30))})
	checkTransitions(t, got, []tr{{mon(16, 0), pOpen, pClosed, trNone, nil2()}})
	got = mustTransitions(t, m, a, mon(9, 50), ny(2026, 1, 13, 12, 0), []Halt{{Asset: a, Start: mon(10, 0).UTC()}})
	checkTransitions(t, got, []tr{{mon(10, 0), pOpen, pClosed, trNone, nil2()}})
}

// TestFR_MKT_04_HalfDayAndHolidayTransitions: half-day close, Good Friday and
// Thanksgiving week over the real 2026 calendar.
func TestFR_MKT_04_HalfDayAndHolidayTransitions(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	got := mustTransitions(t, m, a, ny(2026, 11, 25, 12, 0), ny(2026, 11, 30, 0, 0), nil)
	checkTransitions(t, got, []tr{
		{ny(2026, 11, 25, 16, 0), pOpen, pClosed, trNone, ny(2026, 11, 26, 20, 0)},
		{ny(2026, 11, 26, 20, 0), pClosed, pReopen, trWeek, ny(2026, 11, 26, 20, 15)},
		{ny(2026, 11, 26, 20, 15), pReopen, pClosed, trNone, ny(2026, 11, 27, 9, 30)},
		{ny(2026, 11, 27, 9, 30), pClosed, pReopen, trOpen, ny(2026, 11, 27, 9, 45)},
		{ny(2026, 11, 27, 9, 45), pReopen, pOpen, trNone, ny(2026, 11, 27, 13, 0)},
		{ny(2026, 11, 27, 13, 0), pOpen, pClosed, trNone, ny(2026, 11, 29, 20, 0)},
		{ny(2026, 11, 29, 20, 0), pClosed, pReopen, trWeek, ny(2026, 11, 29, 20, 15)},
		{ny(2026, 11, 29, 20, 15), pReopen, pClosed, trNone, nil2()},
	})
	got = mustTransitions(t, m, a, ny(2026, 4, 2, 12, 0), ny(2026, 4, 6, 10, 0), nil)
	checkTransitions(t, got, []tr{
		{ny(2026, 4, 2, 16, 0), pOpen, pClosed, trNone, ny(2026, 4, 5, 20, 0)},
		{ny(2026, 4, 5, 20, 0), pClosed, pReopen, trWeek, ny(2026, 4, 5, 20, 15)},
		{ny(2026, 4, 5, 20, 15), pReopen, pClosed, trNone, ny(2026, 4, 6, 9, 30)},
		{ny(2026, 4, 6, 9, 30), pClosed, pReopen, trOpen, ny(2026, 4, 6, 9, 45)},
		{ny(2026, 4, 6, 9, 45), pReopen, pOpen, trNone, nil2()},
	})
}

// TestFR_MKT_05_EventsPerTransitionExactlyOnce: Advance returns one
// MarketPhaseChanged per transition, in order, with the schedule's fields; two
// adjacent windows (a scheduler restart between them) emit each event once.
func TestFR_MKT_05_EventsPerTransitionExactlyOnce(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	from, to := ny(2026, 1, 9, 12, 0), ny(2026, 1, 12, 17, 0)
	ts := mustTransitions(t, m, a, from, to, nil)
	evs, err := m.Advance(a, from, to, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != len(ts) {
		t.Fatalf("got %d events for %d transitions", len(evs), len(ts))
	}
	ids := map[string]bool{}
	for i, e := range evs {
		pc, ok := e.(events.MarketPhaseChanged)
		if !ok {
			t.Fatalf("event %d is %T, want events.MarketPhaseChanged", i, e)
		}
		if pc.Name() != events.NameMarketPhaseChanged {
			t.Fatalf("name %q", pc.Name())
		}
		if pc.Asset != a || pc.From != ts[i].From || pc.To != ts[i].To || pc.Trigger != ts[i].Trigger || !pc.ValidUntil.Equal(ts[i].ValidUntil) {
			t.Fatalf("event %d fields %+v do not match %s", i, pc, fmtTr(ts[i]))
		}
		if !pc.OccurredAt().Equal(ts[i].At) || pc.OccurredAt().Location() != time.UTC {
			t.Fatalf("event %d occurred at %s, want %s (UTC)", i, pc.OccurredAt(), ts[i].At)
		}
		if pc.AggregateID() != a.String() {
			t.Fatalf("aggregate id %q, want %q", pc.AggregateID(), a.String())
		}
		if pc.EventID() == "" || ids[pc.EventID()] {
			t.Fatalf("event %d: id %q empty or duplicated", i, pc.EventID())
		}
		ids[pc.EventID()] = true
		if !pc.Meta.IsValid() {
			t.Fatalf("event %d: invalid meta", i)
		}
	}
	// Restart in the middle: windows (from, cut] and (cut, to] give the same events.
	cut := ny(2026, 1, 11, 20, 15) // exactly a transition instant
	e1, err1 := m.Advance(a, from, cut, nil)
	e2, err2 := m.Advance(a, cut, to, nil)
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	if len(e1)+len(e2) != len(evs) {
		t.Fatalf("restart emitted %d+%d events, want %d", len(e1), len(e2), len(evs))
	}
	for i, e := range append(append([]events.Event(nil), e1...), e2...) {
		if e.EventID() != evs[i].EventID() {
			t.Fatalf("event %d id differs across restart: %q vs %q", i, e.EventID(), evs[i].EventID())
		}
	}
	// Replaying the same window gives identical IDs (idempotent publication).
	again, _ := m.Advance(a, from, to, nil)
	for i := range evs {
		if again[i].EventID() != evs[i].EventID() {
			t.Fatalf("event id not deterministic at %d", i)
		}
	}
	// Different assets get different IDs for the same instant.
	b := mustAsset(t, "AAPL")
	eb, _ := m.Advance(b, from, to, nil)
	if eb[0].EventID() == evs[0].EventID() || eb[0].AggregateID() != b.String() {
		t.Fatalf("asset must be part of the event identity")
	}
	// An empty window raises nothing.
	if none, err := m.Advance(a, ny(2026, 1, 12, 10, 0), ny(2026, 1, 12, 12, 0), nil); err != nil || len(none) != 0 {
		t.Fatalf("empty window: %v %d", err, len(none))
	}
}

// TestFR_MKT_05_TransitionEventBuilder: Transition.Event on its own.
func TestFR_MKT_05_TransitionEventBuilder(t *testing.T) {
	a := mustAsset(t, "TSLA")
	x := Transition{At: ny(2026, 1, 12, 9, 30), From: pClosed, To: pReopen, Trigger: trOpen, ValidUntil: ny(2026, 1, 12, 9, 45)}
	e1, err := x.Event(a)
	if err != nil {
		t.Fatal(err)
	}
	e2, _ := x.Event(a)
	if e1.EventID() != e2.EventID() || e1.EventID() == "" {
		t.Fatalf("ids %q %q", e1.EventID(), e2.EventID())
	}
	if !strings.Contains(e1.AggregateID(), "TSLA") || e1.To != pReopen || e1.Trigger != trOpen {
		t.Fatalf("%+v", e1)
	}
	if _, err := x.Event(shared.AssetID{}); !errorsIs(err, shared.ErrInvalidValue) {
		t.Fatalf("zero asset: %v", err)
	}
	if _, err := (Transition{}).Event(a); !errorsIs(err, shared.ErrInvalidValue) {
		t.Fatalf("zero transition: %v", err)
	}
}

// TestD67_TriggersEmittedBySchedule: the schedule emits exactly the three
// reopening triggers, only on Closed -> Reopening, in the documented situations.
func TestD67_TriggersEmittedBySchedule(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	h := []Halt{halt(a, ny(2026, 1, 14, 10, 0), ny(2026, 1, 14, 10, 30))}
	ts := mustTransitions(t, m, a, ny(2026, 1, 9, 12, 0), ny(2026, 1, 16, 12, 0), h)
	seen := map[events.ReopeningTrigger]int{}
	for _, x := range ts {
		if x.Trigger != trNone {
			if x.From != pClosed || x.To != pReopen {
				t.Fatalf("trigger %q on %s->%s", x.Trigger, x.From, x.To)
			}
			seen[x.Trigger]++
		}
	}
	if seen[trWeek] != 1 || seen[trHalt] != 1 || seen[trOpen] != 5 || len(seen) != 3 {
		t.Fatalf("triggers %v, want weekend 1, halt 1, regular_open 5", seen)
	}
}
