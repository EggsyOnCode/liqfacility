package schedule

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

type phaseCase struct {
	name    string
	at      time.Time
	halts   []Halt
	phase   shared.MarketPhase
	trigger events.ReopeningTrigger
	until   time.Time // zero: not checked
}

func runPhaseCases(t *testing.T, dur time.Duration, cases []phaseCase) {
	t.Helper()
	m := newMarket(t, dur)
	a := mustAsset(t, "TSLA")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mustPhase(t, m, a, c.at, c.halts)
			if p.Phase != c.phase || p.Trigger != c.trigger {
				t.Fatalf("at %s: got %s/%q, want %s/%q", c.at.In(nyc), p.Phase, p.Trigger, c.phase, c.trigger)
			}
			if !c.until.IsZero() && !p.ValidUntil.Equal(c.until) {
				t.Fatalf("at %s: ValidUntil %s, want %s", c.at.In(nyc), p.ValidUntil.In(nyc), c.until.In(nyc))
			}
		})
	}
}

// TestFR_MKT_01_PhaseOverRegularWeek: Open 09:30-16:00 on trading days (after the
// Reopening window), Closed at all other times, weeknight 20:00 raises nothing.
func TestFR_MKT_01_PhaseOverRegularWeek(t *testing.T) {
	runPhaseCases(t, auction, []phaseCase{
		{"mon 03:00 closed", ny(2026, 1, 12, 3, 0), nil, pClosed, trNone, ny(2026, 1, 12, 9, 30)},
		{"mon 09:29:59 closed", nys(2026, 1, 12, 9, 29, 59), nil, pClosed, trNone, ny(2026, 1, 12, 9, 30)},
		{"mon 09:30 reopening regular open", ny(2026, 1, 12, 9, 30), nil, pReopen, trOpen, ny(2026, 1, 12, 9, 45)},
		{"mon 09:44:59 reopening", nys(2026, 1, 12, 9, 44, 59), nil, pReopen, trOpen, ny(2026, 1, 12, 9, 45)},
		{"mon 09:45 open", ny(2026, 1, 12, 9, 45), nil, pOpen, trNone, ny(2026, 1, 12, 16, 0)},
		{"mon 12:00 open", ny(2026, 1, 12, 12, 0), nil, pOpen, trNone, ny(2026, 1, 12, 16, 0)},
		{"mon 15:59:59 open", nys(2026, 1, 12, 15, 59, 59), nil, pOpen, trNone, ny(2026, 1, 12, 16, 0)},
		{"mon 16:00 closed", ny(2026, 1, 12, 16, 0), nil, pClosed, trNone, ny(2026, 1, 13, 9, 30)},
		{"mon 19:59 closed", ny(2026, 1, 12, 19, 59), nil, pClosed, trNone, ny(2026, 1, 13, 9, 30)},
		{"mon 20:00 weeknight resumption raises nothing", ny(2026, 1, 12, 20, 0), nil, pClosed, trNone, ny(2026, 1, 13, 9, 30)},
		{"mon 20:05 still closed", ny(2026, 1, 12, 20, 5), nil, pClosed, trNone, ny(2026, 1, 13, 9, 30)},
		{"tue 23:59 closed", ny(2026, 1, 13, 23, 59), nil, pClosed, trNone, ny(2026, 1, 14, 9, 30)},
		{"thu 20:00 closed", ny(2026, 1, 15, 20, 0), nil, pClosed, trNone, nil2()},
	})
}

func nil2() time.Time { return time.Time{} }

// TestFR_MKT_01_WeekendReopeningSunday2000: the Sunday 20:00 resumption starts a
// Reopening phase; after its window the market is Closed until 09:30 (D-07, D-08).
func TestFR_MKT_01_WeekendReopeningSunday2000(t *testing.T) {
	runPhaseCases(t, auction, []phaseCase{
		{"fri 16:00 closed", ny(2026, 1, 9, 16, 0), nil, pClosed, trNone, ny(2026, 1, 11, 20, 0)},
		{"sat noon closed", ny(2026, 1, 10, 12, 0), nil, pClosed, trNone, ny(2026, 1, 11, 20, 0)},
		{"sat 20:00 closed", ny(2026, 1, 10, 20, 0), nil, pClosed, trNone, ny(2026, 1, 11, 20, 0)},
		{"fri 20:00 closed", ny(2026, 1, 9, 20, 0), nil, pClosed, trNone, ny(2026, 1, 11, 20, 0)},
		{"sun 19:59:59 closed", nys(2026, 1, 11, 19, 59, 59), nil, pClosed, trNone, ny(2026, 1, 11, 20, 0)},
		{"sun 20:00 reopening", ny(2026, 1, 11, 20, 0), nil, pReopen, trWeek, ny(2026, 1, 11, 20, 15)},
		{"sun 20:14:59 reopening", nys(2026, 1, 11, 20, 14, 59), nil, pReopen, trWeek, ny(2026, 1, 11, 20, 15)},
		{"sun 20:15 closed again (D-08)", ny(2026, 1, 11, 20, 15), nil, pClosed, trNone, ny(2026, 1, 12, 9, 30)},
		{"sun 23:59 closed", ny(2026, 1, 11, 23, 59), nil, pClosed, trNone, ny(2026, 1, 12, 9, 30)},
		{"mon 09:00 closed (overnight is closed)", ny(2026, 1, 12, 9, 0), nil, pClosed, trNone, ny(2026, 1, 12, 9, 30)},
	})
}

// TestD08_OvernightClosedAfterSundayWindow checks a long auction duration: the
// Sunday window may pass midnight and still ends in Closed, not Open.
func TestD08_OvernightClosedAfterSundayWindow(t *testing.T) {
	runPhaseCases(t, 5*time.Hour, []phaseCase{
		{"sun 20:00", ny(2026, 1, 11, 20, 0), nil, pReopen, trWeek, ny(2026, 1, 12, 1, 0)},
		{"mon 00:59", ny(2026, 1, 12, 0, 59), nil, pReopen, trWeek, ny(2026, 1, 12, 1, 0)},
		{"mon 01:00 closed", ny(2026, 1, 12, 1, 0), nil, pClosed, trNone, ny(2026, 1, 12, 9, 30)},
		{"mon 09:30 reopening again", ny(2026, 1, 12, 9, 30), nil, pReopen, trOpen, ny(2026, 1, 12, 14, 30)},
	})
}

// TestD07_ReopeningClippedAtSessionClose: a window longer than the session
// remainder is clipped at the close (FR-MKT-01), also on half days.
func TestD07_ReopeningClippedAtSessionClose(t *testing.T) {
	runPhaseCases(t, 7*time.Hour, []phaseCase{
		{"mon 09:30", ny(2026, 1, 12, 9, 30), nil, pReopen, trOpen, ny(2026, 1, 12, 16, 0)},
		{"mon 15:59:59", nys(2026, 1, 12, 15, 59, 59), nil, pReopen, trOpen, ny(2026, 1, 12, 16, 0)},
		{"mon 16:00 closed, never Open", ny(2026, 1, 12, 16, 0), nil, pClosed, trNone, ny(2026, 1, 13, 9, 30)},
	})
	runPhaseCases(t, 4*time.Hour, []phaseCase{
		{"half day 09:30", ny(2026, 11, 27, 9, 30), nil, pReopen, trOpen, ny(2026, 11, 27, 13, 0)},
		{"half day 13:00", ny(2026, 11, 27, 13, 0), nil, pClosed, trNone, nil2()},
	})
}

// TestD07_ReopeningDurationFollowsConfig: Reopening lasts event + auction duration.
func TestD07_ReopeningDurationFollowsConfig(t *testing.T) {
	for _, d := range []time.Duration{time.Minute, 15 * time.Minute, 90 * time.Minute} {
		runPhaseCases(t, d, []phaseCase{
			{"in window", ny(2026, 1, 12, 9, 30).Add(d - time.Second), nil, pReopen, trOpen, ny(2026, 1, 12, 9, 30).Add(d)},
			{"after window", ny(2026, 1, 12, 9, 30).Add(d), nil, pOpen, trNone, ny(2026, 1, 12, 16, 0)},
		})
	}
}

// TestD10_HalfDayClosedAfterEarlyClose: on early-close days the session ends at
// 13:00 and the phase after it is Closed (D-10, FR-MKT-02).
func TestD10_HalfDayClosedAfterEarlyClose(t *testing.T) {
	runPhaseCases(t, auction, []phaseCase{
		{"fri after thanksgiving 09:30", ny(2026, 11, 27, 9, 30), nil, pReopen, trOpen, ny(2026, 11, 27, 9, 45)},
		{"12:59:59 open", nys(2026, 11, 27, 12, 59, 59), nil, pOpen, trNone, ny(2026, 11, 27, 13, 0)},
		{"13:00 closed", ny(2026, 11, 27, 13, 0), nil, pClosed, trNone, ny(2026, 11, 29, 20, 0)},
		{"15:59 closed", ny(2026, 11, 27, 15, 59), nil, pClosed, trNone, ny(2026, 11, 29, 20, 0)},
		{"16:00 closed", ny(2026, 11, 27, 16, 0), nil, pClosed, trNone, ny(2026, 11, 29, 20, 0)},
		{"sun 20:00 reopening", ny(2026, 11, 29, 20, 0), nil, pReopen, trWeek, ny(2026, 11, 29, 20, 15)},
		{"christmas eve 12:59", nys(2026, 12, 24, 12, 59, 59), nil, pOpen, trNone, ny(2026, 12, 24, 13, 0)},
		{"christmas eve 13:00", ny(2026, 12, 24, 13, 0), nil, pClosed, trNone, ny(2026, 12, 27, 20, 0)},
		{"christmas eve 20:00 nothing", ny(2026, 12, 24, 20, 0), nil, pClosed, trNone, ny(2026, 12, 27, 20, 0)},
		{"christmas day 20:00 nothing (next day is Saturday)", ny(2026, 12, 25, 20, 0), nil, pClosed, trNone, ny(2026, 12, 27, 20, 0)},
	})
}

// TestFR_MKT_04_HolidayEveResumption: after a weekday holiday the market
// resumes at 20:00 of the holiday evening, with a reopening event when the next
// day trades; the evening before the holiday raises nothing.
func TestFR_MKT_04_HolidayEveResumption(t *testing.T) {
	runPhaseCases(t, auction, []phaseCase{
		// Thanksgiving Thursday 2026-11-26.
		{"wed before thanksgiving 20:00 nothing", ny(2026, 11, 25, 20, 0), nil, pClosed, trNone, ny(2026, 11, 26, 20, 0)},
		{"thanksgiving 09:30 closed", ny(2026, 11, 26, 9, 30), nil, pClosed, trNone, ny(2026, 11, 26, 20, 0)},
		{"thanksgiving 12:00 closed", ny(2026, 11, 26, 12, 0), nil, pClosed, trNone, ny(2026, 11, 26, 20, 0)},
		{"thanksgiving 19:59 closed", ny(2026, 11, 26, 19, 59), nil, pClosed, trNone, ny(2026, 11, 26, 20, 0)},
		{"thanksgiving 20:00 reopening", ny(2026, 11, 26, 20, 0), nil, pReopen, trWeek, ny(2026, 11, 26, 20, 15)},
		{"thanksgiving 20:15 closed", ny(2026, 11, 26, 20, 15), nil, pClosed, trNone, ny(2026, 11, 27, 9, 30)},
		// Monday holiday 2026-01-19 (MLK): Sunday 20:00 raises nothing, Monday 20:00 does.
		{"mlk sunday 20:00 nothing", ny(2026, 1, 18, 20, 0), nil, pClosed, trNone, ny(2026, 1, 19, 20, 0)},
		{"mlk monday 20:00 reopening", ny(2026, 1, 19, 20, 0), nil, pReopen, trWeek, ny(2026, 1, 19, 20, 15)},
		{"mlk tuesday 09:30 regular open", ny(2026, 1, 20, 9, 30), nil, pReopen, trOpen, ny(2026, 1, 20, 9, 45)},
		// New Year's Day Thursday 2026-01-01.
		{"new year 20:00 reopening", ny(2026, 1, 1, 20, 0), nil, pReopen, trWeek, ny(2026, 1, 1, 20, 15)},
	})
}

// TestFR_MKT_01_GoodFriday: Good Friday 2026-04-03 is a holiday; the market is
// Closed from Thursday 16:00 until the Sunday 20:00 reopening.
func TestFR_MKT_01_GoodFriday(t *testing.T) {
	runPhaseCases(t, auction, []phaseCase{
		{"thu 15:59 open", nys(2026, 4, 2, 15, 59, 59), nil, pOpen, trNone, ny(2026, 4, 2, 16, 0)},
		{"thu 16:00 closed", ny(2026, 4, 2, 16, 0), nil, pClosed, trNone, ny(2026, 4, 5, 20, 0)},
		{"good friday 09:30 closed", ny(2026, 4, 3, 9, 30), nil, pClosed, trNone, ny(2026, 4, 5, 20, 0)},
		{"good friday 10:00 closed", ny(2026, 4, 3, 10, 0), nil, pClosed, trNone, ny(2026, 4, 5, 20, 0)},
		{"good friday 20:00 closed", ny(2026, 4, 3, 20, 0), nil, pClosed, trNone, ny(2026, 4, 5, 20, 0)},
		{"sun 20:00 reopening", ny(2026, 4, 5, 20, 0), nil, pReopen, trWeek, ny(2026, 4, 5, 20, 15)},
		{"mon 09:30 regular open", ny(2026, 4, 6, 9, 30), nil, pReopen, trOpen, ny(2026, 4, 6, 9, 45)},
	})
}

// TestFR_MKT_01_HolidayFridayJuly3: a Friday holiday (Independence Day observed).
func TestFR_MKT_01_HolidayFridayJuly3(t *testing.T) {
	runPhaseCases(t, auction, []phaseCase{
		{"thu 09:30 regular open", ny(2026, 7, 2, 9, 30), nil, pReopen, trOpen, nil2()},
		{"fri 10:00 closed", ny(2026, 7, 3, 10, 0), nil, pClosed, trNone, ny(2026, 7, 5, 20, 0)},
		{"sun 20:00 reopening", ny(2026, 7, 5, 20, 0), nil, pReopen, trWeek, nil2()},
	})
}

// TestD06_DSTSpringForward: 2026-03-08 New York springs forward; the schedule
// is in New York wall-clock time, the instants in UTC differ by an hour.
func TestD06_DSTSpringForward(t *testing.T) {
	runPhaseCases(t, auction, []phaseCase{
		// Friday 2026-03-06 close 16:00 EST = 21:00Z.
		{"fri 20:59:59Z open", time.Date(2026, 3, 6, 20, 59, 59, 0, time.UTC), nil, pOpen, trNone, utcT(2026, 3, 6, 21, 0)},
		{"fri 21:00Z closed", utcT(2026, 3, 6, 21, 0), nil, pClosed, trNone, utcT(2026, 3, 9, 0, 0)},
		// Sunday 2026-03-08 20:00 EDT = Monday 00:00Z.
		{"sun 19:59:59 EDT closed", time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC).Add(-time.Second), nil, pClosed, trNone, nil2()},
		{"sun 20:00 EDT reopening", utcT(2026, 3, 9, 0, 0), nil, pReopen, trWeek, utcT(2026, 3, 9, 0, 15)},
		{"sun 20:15 EDT closed", utcT(2026, 3, 9, 0, 15), nil, pClosed, trNone, utcT(2026, 3, 9, 13, 30)},
		// Monday 09:30 EDT = 13:30Z.
		{"mon 13:29:59Z closed", time.Date(2026, 3, 9, 13, 29, 59, 0, time.UTC), nil, pClosed, trNone, utcT(2026, 3, 9, 13, 30)},
		{"mon 13:30Z reopening", utcT(2026, 3, 9, 13, 30), nil, pReopen, trOpen, utcT(2026, 3, 9, 13, 45)},
		// The Monday before: 09:30 EST = 14:30Z.
		{"prev mon 13:30Z closed", utcT(2026, 3, 2, 13, 30), nil, pClosed, trNone, utcT(2026, 3, 2, 14, 30)},
		{"prev mon 14:30Z reopening", utcT(2026, 3, 2, 14, 30), nil, pReopen, trOpen, nil2()},
		// Monday after DST closes 16:00 EDT = 20:00Z.
		{"mon 19:59:59Z open", time.Date(2026, 3, 9, 19, 59, 59, 0, time.UTC), nil, pOpen, trNone, utcT(2026, 3, 9, 20, 0)},
		{"mon 20:00Z closed", utcT(2026, 3, 9, 20, 0), nil, pClosed, trNone, nil2()},
	})
}

// TestD06_DSTFallBack: 2026-11-01 New York falls back.
func TestD06_DSTFallBack(t *testing.T) {
	runPhaseCases(t, auction, []phaseCase{
		// Friday 2026-10-30 close 16:00 EDT = 20:00Z.
		{"fri 19:59:59Z open", time.Date(2026, 10, 30, 19, 59, 59, 0, time.UTC), nil, pOpen, trNone, utcT(2026, 10, 30, 20, 0)},
		{"fri 20:00Z closed", utcT(2026, 10, 30, 20, 0), nil, pClosed, trNone, utcT(2026, 11, 2, 1, 0)},
		// Sunday 2026-11-01 20:00 EST = Monday 01:00Z.
		{"sun 00:59:59Z closed", time.Date(2026, 11, 2, 0, 59, 59, 0, time.UTC), nil, pClosed, trNone, utcT(2026, 11, 2, 1, 0)},
		{"sun 20:00 EST reopening", utcT(2026, 11, 2, 1, 0), nil, pReopen, trWeek, utcT(2026, 11, 2, 1, 15)},
		{"sun 20:15 EST closed", utcT(2026, 11, 2, 1, 15), nil, pClosed, trNone, utcT(2026, 11, 2, 14, 30)},
		// Monday 09:30 EST = 14:30Z.
		{"mon 14:29:59Z closed", time.Date(2026, 11, 2, 14, 29, 59, 0, time.UTC), nil, pClosed, trNone, utcT(2026, 11, 2, 14, 30)},
		{"mon 14:30Z reopening", utcT(2026, 11, 2, 14, 30), nil, pReopen, trOpen, utcT(2026, 11, 2, 14, 45)},
		{"mon 21:00Z closed (16:00 EST)", utcT(2026, 11, 2, 21, 0), nil, pClosed, trNone, nil2()},
		{"mon 20:59:59Z open", time.Date(2026, 11, 2, 20, 59, 59, 0, time.UTC), nil, pOpen, trNone, utcT(2026, 11, 2, 21, 0)},
	})
}

// TestFR_MKT_01_DSTSundayWeekendHasNoSpuriousEvents: the whole DST weekends have
// exactly the expected transitions (the 2 AM wall-clock gap and repeated hour
// must not create or hide any).
func TestFR_MKT_01_DSTWeekendTransitions(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	got := mustTransitions(t, m, a, ny(2026, 3, 6, 12, 0), ny(2026, 3, 9, 17, 0), nil)
	checkTransitions(t, got, []tr{
		{ny(2026, 3, 6, 16, 0), pOpen, pClosed, trNone, utcT(2026, 3, 9, 0, 0)},
		{ny(2026, 3, 8, 20, 0), pClosed, pReopen, trWeek, ny(2026, 3, 8, 20, 15)},
		{ny(2026, 3, 8, 20, 15), pReopen, pClosed, trNone, ny(2026, 3, 9, 9, 30)},
		{ny(2026, 3, 9, 9, 30), pClosed, pReopen, trOpen, ny(2026, 3, 9, 9, 45)},
		{ny(2026, 3, 9, 9, 45), pReopen, pOpen, trNone, ny(2026, 3, 9, 16, 0)},
		{ny(2026, 3, 9, 16, 0), pOpen, pClosed, trNone, nil2()},
	})
	got = mustTransitions(t, m, a, ny(2026, 10, 30, 12, 0), ny(2026, 11, 2, 17, 0), nil)
	checkTransitions(t, got, []tr{
		{ny(2026, 10, 30, 16, 0), pOpen, pClosed, trNone, utcT(2026, 11, 2, 1, 0)},
		{ny(2026, 11, 1, 20, 0), pClosed, pReopen, trWeek, ny(2026, 11, 1, 20, 15)},
		{ny(2026, 11, 1, 20, 15), pReopen, pClosed, trNone, ny(2026, 11, 2, 9, 30)},
		{ny(2026, 11, 2, 9, 30), pClosed, pReopen, trOpen, ny(2026, 11, 2, 9, 45)},
		{ny(2026, 11, 2, 9, 45), pReopen, pOpen, trNone, ny(2026, 11, 2, 16, 0)},
		{ny(2026, 11, 2, 16, 0), pOpen, pClosed, trNone, nil2()},
	})
}

// TestFR_MKT_03_HaltRules: a halt sets Closed from start to resumption,
// overriding the session; resumption inside a session raises a reopening event.
func TestFR_MKT_03_HaltRules(t *testing.T) {
	a := mustAsset(t, "TSLA")
	other := mustAsset(t, "AAPL")
	mon := func(h, mi int) time.Time { return ny(2026, 1, 12, h, mi) }
	hMid := []Halt{halt(a, mon(10, 0), mon(10, 30))}
	runPhaseCases(t, auction, []phaseCase{
		{"before halt open, validUntil is halt start", mon(9, 59), hMid, pOpen, trNone, mon(10, 0)},
		{"halt start is closed", mon(10, 0), hMid, pClosed, trNone, mon(10, 30)},
		{"halt 10:29:59 closed", nys(2026, 1, 12, 10, 29, 59), hMid, pClosed, trNone, mon(10, 30)},
		{"resumption in session: reopening", mon(10, 30), hMid, pReopen, trHalt, mon(10, 45)},
		{"after window open", mon(10, 45), hMid, pOpen, trNone, mon(16, 0)},
		{"halt of another asset ignored", mon(10, 10), []Halt{halt(other, mon(10, 0), mon(10, 30))}, pOpen, trNone, mon(16, 0)},
		{"future halt not yet in force", mon(9, 50), []Halt{halt(a, mon(11, 0), mon(11, 30))}, pOpen, trNone, mon(11, 0)},
		{"past halt over", mon(12, 0), []Halt{halt(a, mon(10, 0), mon(10, 30))}, pOpen, trNone, mon(16, 0)},
		{"halt starts inside reopening window", mon(9, 35), []Halt{halt(a, mon(9, 35), mon(10, 0))}, pClosed, trNone, mon(10, 0)},
		{"reopening truncated before halt", nys(2026, 1, 12, 9, 34, 59), []Halt{halt(a, mon(9, 35), mon(10, 0))}, pReopen, trOpen, mon(9, 35)},
		{"resumption after halt in window", mon(10, 0), []Halt{halt(a, mon(9, 35), mon(10, 0))}, pReopen, trHalt, mon(10, 15)},
		{"halt spanning the open: closed at 09:30", mon(9, 30), []Halt{halt(a, mon(9, 0), mon(10, 0))}, pClosed, trNone, mon(10, 0)},
		{"halt spanning the open: resumption 10:00", mon(10, 0), []Halt{halt(a, mon(9, 0), mon(10, 0))}, pReopen, trHalt, mon(10, 15)},
		{"halt ends before open (off-session): regular open follows", mon(9, 30), []Halt{halt(a, mon(8, 0), mon(9, 0))}, pReopen, trOpen, mon(9, 45)},
		{"halt ends before open: closed at 09:00", mon(9, 0), []Halt{halt(a, mon(8, 0), mon(9, 0))}, pClosed, trNone, mon(9, 30)},
		{"halt resumes exactly at open: one regular_open event", mon(9, 30), []Halt{halt(a, mon(8, 0), mon(9, 30))}, pReopen, trOpen, mon(9, 45)},
		{"in-session halt: reopening clipped at close", mon(15, 55), []Halt{halt(a, mon(15, 50), mon(15, 55))}, pReopen, trHalt, mon(16, 0)},
		{"clipped window ends Closed", mon(16, 0), []Halt{halt(a, mon(15, 50), mon(15, 55))}, pClosed, trNone, ny(2026, 1, 13, 9, 30)},
	})
}

// TestFR_MKT_03_OffSessionHaltResumptionRaisesNothing (D-09).
func TestFR_MKT_03_OffSessionHaltResumptionRaisesNothing(t *testing.T) {
	a := mustAsset(t, "TSLA")
	mon := func(h, mi int) time.Time { return ny(2026, 1, 12, h, mi) }
	h := []Halt{halt(a, mon(15, 0), mon(17, 0))}
	runPhaseCases(t, auction, []phaseCase{
		{"15:30 closed by halt", mon(15, 30), h, pClosed, trNone, nil2()},
		{"16:00 closed", mon(16, 0), h, pClosed, trNone, nil2()},
		{"17:00 resumption off-session: closed, no event", mon(17, 0), h, pClosed, trNone, ny(2026, 1, 13, 9, 30)},
		{"tue 09:30 regular open", ny(2026, 1, 13, 9, 30), h, pReopen, trOpen, nil2()},
	})
	// Resumption exactly at the close is outside the session.
	h2 := []Halt{halt(a, mon(15, 0), mon(16, 0))}
	runPhaseCases(t, auction, []phaseCase{
		{"resumption at close: closed", mon(16, 0), h2, pClosed, trNone, ny(2026, 1, 13, 9, 30)},
	})
	// A halt on a holiday or weekend resuming off-session raises nothing.
	h3 := []Halt{halt(a, ny(2026, 1, 10, 10, 0), ny(2026, 1, 10, 12, 0))}
	runPhaseCases(t, auction, []phaseCase{
		{"saturday resumption: closed", ny(2026, 1, 10, 12, 0), h3, pClosed, trNone, ny(2026, 1, 11, 20, 0)},
	})
}

// TestFR_MKT_03_HaltOverWeekendSuppressesSundayEvent: a halt in force at Sunday
// 20:00 overrides the resumption; an off-session resumption raises nothing.
func TestFR_MKT_03_HaltOverWeekendSuppressesSundayEvent(t *testing.T) {
	a := mustAsset(t, "TSLA")
	h := []Halt{halt(a, ny(2026, 1, 9, 15, 0), ny(2026, 1, 11, 21, 0))}
	runPhaseCases(t, auction, []phaseCase{
		{"sun 20:00 halted", ny(2026, 1, 11, 20, 0), h, pClosed, trNone, ny(2026, 1, 11, 21, 0)},
		{"sun 21:00 off-session resumption: no event", ny(2026, 1, 11, 21, 0), h, pClosed, trNone, ny(2026, 1, 12, 9, 30)},
		{"mon 09:30 regular open", ny(2026, 1, 12, 9, 30), h, pReopen, trOpen, ny(2026, 1, 12, 9, 45)},
	})
	h2 := []Halt{halt(a, ny(2026, 1, 11, 19, 0), ny(2026, 1, 11, 20, 0))}
	runPhaseCases(t, auction, []phaseCase{
		{"resumption exactly at sunday 20:00: weekend event", ny(2026, 1, 11, 20, 0), h2, pReopen, trWeek, ny(2026, 1, 11, 20, 15)},
	})
}

// TestFR_MKT_03_OpenEndedHalt: a halt with no known resumption keeps the asset
// Closed through following sessions.
func TestFR_MKT_03_OpenEndedHalt(t *testing.T) {
	a := mustAsset(t, "TSLA")
	h := []Halt{{Asset: a, Start: ny(2026, 1, 12, 10, 0).UTC()}}
	m := newMarket(t, auction)
	for _, at := range []time.Time{ny(2026, 1, 12, 10, 0), ny(2026, 1, 12, 14, 0), ny(2026, 1, 13, 10, 0), ny(2026, 1, 14, 9, 30), ny(2026, 1, 18, 20, 0)} {
		p := mustPhase(t, m, a, at, h)
		if p.Phase != pClosed || p.Trigger != trNone {
			t.Fatalf("at %s: %s/%q, want closed", at.In(nyc), p.Phase, p.Trigger)
		}
		if !p.ValidUntil.After(at) {
			t.Fatalf("at %s: ValidUntil %s must be after the instant", at.In(nyc), p.ValidUntil)
		}
	}
	// Before the start the halt does not count.
	if p := mustPhase(t, m, a, ny(2026, 1, 12, 9, 59), h); p.Phase != pOpen {
		t.Fatalf("before start: %s", p.Phase)
	}
}

// TestFR_MKT_03_OverlappingAndAdjacentHalts: halts of one asset are unioned, so
// resumption happens only when the last overlapping halt ends.
func TestFR_MKT_03_OverlappingAndAdjacentHalts(t *testing.T) {
	a := mustAsset(t, "TSLA")
	mon := func(h, mi int) time.Time { return ny(2026, 1, 12, h, mi) }
	overlap := []Halt{halt(a, mon(10, 0), mon(11, 0)), halt(a, mon(10, 30), mon(12, 0))}
	adjacent := []Halt{halt(a, mon(10, 0), mon(11, 0)), halt(a, mon(11, 0), mon(12, 0))}
	nested := []Halt{halt(a, mon(10, 0), mon(13, 0)), halt(a, mon(10, 30), mon(11, 0))}
	for name, hs := range map[string][]Halt{"overlap": overlap, "adjacent": adjacent} {
		hs := hs
		t.Run(name, func(t *testing.T) {
			runPhaseCases(t, auction, []phaseCase{
				{"11:00 still halted", mon(11, 0), hs, pClosed, trNone, mon(12, 0)},
				{"11:59:59 halted", nys(2026, 1, 12, 11, 59, 59), hs, pClosed, trNone, mon(12, 0)},
				{"12:00 single resumption", mon(12, 0), hs, pReopen, trHalt, mon(12, 15)},
			})
			m := newMarket(t, auction)
			ts := mustTransitions(t, m, a, mon(9, 50), mon(13, 0), hs)
			checkTransitions(t, ts, []tr{
				{mon(10, 0), pOpen, pClosed, trNone, mon(12, 0)},
				{mon(12, 0), pClosed, pReopen, trHalt, mon(12, 15)},
				{mon(12, 15), pReopen, pOpen, trNone, mon(16, 0)},
			})
		})
	}
	t.Run("nested", func(t *testing.T) {
		runPhaseCases(t, auction, []phaseCase{
			{"11:30 halted", mon(11, 30), nested, pClosed, trNone, mon(13, 0)},
			{"13:00 resumed", mon(13, 0), nested, pReopen, trHalt, mon(13, 15)},
		})
	})
}

// TestFR_MKT_01_HaltedAtOpenOfUnknownAssetIsPure: the same query repeated, or
// with halts in another order or the instant in another zone, gives the same result.
func TestFR_MKT_06_PurityAndDeterminism(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	b := mustAsset(t, "AAPL")
	h := []Halt{halt(a, ny(2026, 1, 12, 10, 0), ny(2026, 1, 12, 10, 30)), halt(b, ny(2026, 1, 12, 11, 0), ny(2026, 1, 12, 11, 30)),
		halt(a, ny(2026, 1, 12, 14, 0), ny(2026, 1, 12, 14, 20))}
	rev := []Halt{h[2], h[1], h[0]}
	orig := append([]Halt(nil), h...)
	tokyo, _ := time.LoadLocation("Asia/Tokyo")
	for _, at := range []time.Time{ny(2026, 1, 12, 10, 10), ny(2026, 1, 12, 10, 30), ny(2026, 1, 12, 14, 10), ny(2026, 1, 12, 20, 0)} {
		p1 := mustPhase(t, m, a, at, h)
		p2 := mustPhase(t, m, a, at, h)
		p3 := mustPhase(t, m, a, at, rev)
		p4 := mustPhase(t, m, a, at.In(tokyo), h)
		p5 := mustPhase(t, m, a, at.UTC(), h)
		for i, p := range []PhaseState{p2, p3, p4, p5} {
			if p.Phase != p1.Phase || p.Trigger != p1.Trigger || !p.ValidUntil.Equal(p1.ValidUntil) {
				t.Fatalf("at %s variant %d differs: %+v vs %+v", at, i, p, p1)
			}
		}
	}
	for i := range h {
		if h[i] != orig[i] {
			t.Fatalf("PhaseAt modified the halts slice")
		}
	}
	t1 := mustTransitions(t, m, a, ny(2026, 1, 12, 0, 0), ny(2026, 1, 13, 0, 0), h)
	t2 := mustTransitions(t, m, a, ny(2026, 1, 12, 0, 0), ny(2026, 1, 13, 0, 0), rev)
	t3 := mustTransitions(t, m, a, ny(2026, 1, 11, 18, 0).In(tokyo), ny(2026, 1, 13, 0, 0).In(tokyo), h)
	if fmtTransitions(t1) != fmtTransitions(t2) {
		t.Fatalf("halt order changed transitions:\n%s\nvs\n%s", fmtTransitions(t1), fmtTransitions(t2))
	}
	if len(t3) < len(t1) {
		t.Fatalf("zone of the instants changed transitions")
	}
	for i := range orig {
		if h[i] != orig[i] {
			t.Fatalf("Transitions modified the halts slice")
		}
	}
	// Output instants are UTC.
	for _, x := range t1 {
		if x.At.Location() != time.UTC || x.ValidUntil.Location() != time.UTC && !x.ValidUntil.IsZero() {
			t.Fatalf("transition instants must be UTC: %s", fmtTr(x))
		}
	}
}

// TestFR_MKT_06_NoHiddenClockRead scans the package sources: no wall-clock reads
// and no environment lookups (CLAUDE.md rule 4, D-06).
func TestFR_MKT_06_NoHiddenClockRead(t *testing.T) {
	entries, err := osReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range entries {
		src := osReadFile(t, name)
		for _, bad := range []string{"time.Now(", "time.Since(", "time.Until(", "os.Getenv", "time.Local", "time.After(", "time.Sleep("} {
			if containsOutsideComments(src, bad) {
				t.Errorf("%s uses %s: phase computation must be pure (FR-MKT-06)", name, bad)
			}
		}
	}
}

// TestD06_ConfigValidation: NewMarket needs an injected zone, a positive
// duration and calendar data.
func TestD06_ConfigValidation(t *testing.T) {
	cal := &fakeCal{}
	cases := map[string]Config{
		"nil location":  {Location: nil, AuctionDuration: auction, Sessions: cal},
		"zero duration": {Location: nyc, AuctionDuration: 0, Sessions: cal},
		"negative":      {Location: nyc, AuctionDuration: -time.Minute, Sessions: cal},
		"nil sessions":  {Location: nyc, AuctionDuration: auction, Sessions: nil},
	}
	for name, cfg := range cases {
		t.Run(name, func(t *testing.T) {
			m, err := NewMarket(cfg)
			if !errorsIs(err, shared.ErrInvalidValue) {
				t.Fatalf("got %v, want ErrInvalidValue", err)
			}
			if m != nil {
				t.Fatalf("no market on error")
			}
		})
	}
	if _, err := NewMarket(Config{Location: nyc, AuctionDuration: auction, Sessions: cal}); err != nil {
		t.Fatal(err)
	}
}

// TestD06_LocationIsInjected: the same instants with a different injected zone
// give a different schedule (the zone is an input, not read from the environment).
func TestD06_LocationIsInjected(t *testing.T) {
	tokyo, _ := time.LoadLocation("Asia/Tokyo")
	m, err := NewMarket(Config{Location: tokyo, AuctionDuration: auction, Sessions: &fakeCalTokyo{}})
	if err != nil {
		t.Fatal(err)
	}
	a := mustAsset(t, "TSLA")
	// Session 09:30-16:00 Tokyo on 2026-01-13 (Tuesday).
	p := mustPhase(t, m, a, time.Date(2026, 1, 13, 9, 30, 0, 0, tokyo), nil)
	if p.Phase != pReopen || p.Trigger != trOpen {
		t.Fatalf("tokyo 09:30 = %s/%q", p.Phase, p.Trigger)
	}
	p = mustPhase(t, m, a, time.Date(2026, 1, 13, 9, 30, 0, 0, nyc), nil) // 23:30 Tokyo
	if p.Phase != pClosed {
		t.Fatalf("09:30 New York is closed in a Tokyo-zone market, got %s", p.Phase)
	}
}

// fakeCalTokyo gives weekday 09:30-16:00 Tokyo sessions, no holidays.
type fakeCalTokyo struct{}

func (fakeCalTokyo) Session(day time.Time) (time.Time, time.Time, bool, error) {
	tokyo, _ := time.LoadLocation("Asia/Tokyo")
	d := day.In(tokyo)
	if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		return time.Time{}, time.Time{}, false, nil
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 9, 30, 0, 0, tokyo).UTC(), time.Date(d.Year(), d.Month(), d.Day(), 16, 0, 0, 0, tokyo).UTC(), true, nil
}

// TestFR_MKT_02_CalendarErrorsPropagate: the phase function returns calendar
// errors wrapped, errors.Is against the shared sentinel.
func TestFR_MKT_02_CalendarErrorsPropagate(t *testing.T) {
	a := mustAsset(t, "TSLA")
	m := newMarket(t, auction)
	// Out of calendar coverage: the fake returns ErrNotFound for 2028.
	if _, err := m.PhaseAt(a, ny(2028, 1, 10, 10, 0), nil); !errorsIs(err, shared.ErrNotFound) {
		t.Fatalf("PhaseAt out of coverage: %v", err)
	}
	if _, err := m.Transitions(a, ny(2028, 1, 10, 0, 0), ny(2028, 1, 11, 0, 0), nil); !errorsIs(err, shared.ErrNotFound) {
		t.Fatalf("Transitions out of coverage: %v", err)
	}
	if _, err := m.Advance(a, ny(2028, 1, 10, 0, 0), ny(2028, 1, 11, 0, 0), nil); !errorsIs(err, shared.ErrNotFound) {
		t.Fatalf("Advance out of coverage: %v", err)
	}
	boom := &fakeCal{err: shared.ErrConflict}
	m2, err := NewMarket(Config{Location: nyc, AuctionDuration: auction, Sessions: boom})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m2.PhaseAt(a, ny(2026, 1, 12, 10, 0), nil); !errorsIs(err, shared.ErrConflict) {
		t.Fatalf("got %v", err)
	}
}

// TestFR_MKT_01_InputValidation: invalid asset, zero instant, reversed window.
func TestFR_MKT_01_InputValidation(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	if _, err := m.PhaseAt(shared.AssetID{}, ny(2026, 1, 12, 10, 0), nil); !errorsIs(err, shared.ErrInvalidValue) {
		t.Fatalf("zero asset: %v", err)
	}
	if _, err := m.PhaseAt(a, time.Time{}, nil); !errorsIs(err, shared.ErrInvalidValue) {
		t.Fatalf("zero instant: %v", err)
	}
	if _, err := m.Transitions(shared.AssetID{}, ny(2026, 1, 12, 10, 0), ny(2026, 1, 13, 10, 0), nil); !errorsIs(err, shared.ErrInvalidValue) {
		t.Fatalf("zero asset transitions: %v", err)
	}
	if _, err := m.Transitions(a, ny(2026, 1, 13, 10, 0), ny(2026, 1, 12, 10, 0), nil); !errorsIs(err, shared.ErrInvalidValue) {
		t.Fatalf("reversed window: %v", err)
	}
	if _, err := m.Transitions(a, time.Time{}, ny(2026, 1, 12, 10, 0), nil); !errorsIs(err, shared.ErrInvalidValue) {
		t.Fatalf("zero from: %v", err)
	}
	if _, err := m.Advance(a, ny(2026, 1, 13, 10, 0), ny(2026, 1, 12, 10, 0), nil); !errorsIs(err, shared.ErrInvalidValue) {
		t.Fatalf("advance reversed: %v", err)
	}
	ts := mustTransitions(t, m, a, ny(2026, 1, 12, 10, 0), ny(2026, 1, 12, 10, 0), nil)
	if len(ts) != 0 {
		t.Fatalf("empty window must give no transitions, got %d", len(ts))
	}
}

// TestFR_MKT_06_PhaseIsAlwaysValid: every phase over two weeks is a known
// phase; ValidUntil is always after the instant.
func TestFR_MKT_06_PhaseAlwaysValidAndValidUntilAhead(t *testing.T) {
	m := newMarket(t, auction)
	a := mustAsset(t, "TSLA")
	for at := ny(2026, 3, 1, 0, 0); at.Before(ny(2026, 3, 16, 0, 0)); at = at.Add(13 * time.Minute) {
		p := mustPhase(t, m, a, at, nil)
		if !p.Phase.IsValid() {
			t.Fatalf("invalid phase %q at %s", p.Phase, at)
		}
		if !p.ValidUntil.After(at) {
			t.Fatalf("at %s ValidUntil %s not ahead", at.In(nyc), p.ValidUntil.In(nyc))
		}
		if (p.Phase == pReopen) != (p.Trigger != trNone) || !p.Trigger.IsValid() {
			t.Fatalf("at %s phase %s trigger %q", at.In(nyc), p.Phase, p.Trigger)
		}
	}
}
