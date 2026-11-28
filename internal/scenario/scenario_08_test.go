package scenario_test

import "testing"

// D-140 scenario 8: a holiday weekend (MLK 2026, Friday close to Tuesday open, 89.5h). The commitments
// span the whole closure, the Sunday-night shock is filled from them, and the phase timeline has no
// Sunday reopening because Monday is a holiday.
func TestD140_Scenario_08_HolidayWeekend(t *testing.T) {
	r := runScenario(t, "08_holiday_weekend")
	checkCommon(t, r, "08_holiday_weekend")

	// Both commitments are accepted although the window is longer than 72h, and cover the full closure.
	for _, ref := range []string{"c-a", "c-b"} {
		expectTime(t, ref+" posted", firstEvent(t, r, "CommitmentPosted", ref).At, "2026-01-16T15:00:00Z")
		expectTime(t, ref+" activated", firstEvent(t, r, "CommitmentActivated", ref).At, "2026-01-16T21:00:00Z")
		expectTime(t, ref+" expired", firstEvent(t, r, "CommitmentExpired", ref).At, "2026-01-20T14:30:00Z")
	}

	// The facility fills during the closure, at the shock instant, from the cheapest commitment (I4).
	requireStates(t, r, map[string]string{"s1": "filled", "s2": "filled", "s3": "filled"})
	expectEq(t, "fills", len(r.Fills), 3)
	for _, ref := range []string{"s1", "s2", "s3"} {
		q := request(t, r, ref)
		expectEq(t, ref+" filled", q.Filled, qty(t, "11.857707509881422925"))
		expectEq(t, ref+" shortfall", q.Shortfall, money(t, "0"))
		fills := fillsOf(r, ref)
		if len(fills) != 1 {
			t.Fatalf("%s: %d fills, want 1", ref, len(fills))
		}
		expectEq(t, ref+" fill source", string(fills[0].Source), "commitment")
		expectEq(t, ref+" fill provider", fills[0].Provider, "prov-a")
		expectEq(t, ref+" fill price", fills[0].Price, price(t, "89.24"))
		expectTime(t, ref+" fill", fills[0].At, "2026-01-19T02:05:00Z")
	}
	noEvents(t, r, "LiquidationQueued", "AuctionOpened", "CapacityExhausted", "FillRefused")
	expectEq(t, "peak queue", r.PeakQueue["TSLAx"], 0)

	// The closed phase spans the whole closure: closed at Friday 21:00Z, no Sunday-evening reopening
	// (Monday 2026-01-19 is a holiday), reopening at the holiday-eve 20:00 New York (Tue 01:00Z) and at
	// the Tuesday regular open.
	phaseChange(t, r, "TSLAx", "open", "closed", at(t, "2026-01-16T21:00:00Z"))
	for _, e := range events(r, "MarketPhaseChanged") {
		if e.At.After(at(t, "2026-01-16T21:00:00Z")) && e.At.Before(at(t, "2026-01-20T01:00:00Z")) {
			t.Errorf("phase change at %s inside the closure before the holiday-eve reopening: %+v", e.At, e.Detail)
		}
	}
	expectEq(t, "holiday-eve trigger", phaseChange(t, r, "TSLAx", "closed", "reopening", at(t, "2026-01-20T01:00:00Z")).Detail["trigger"], "weekend_resumption")
	expectEq(t, "open trigger", phaseChange(t, r, "TSLAx", "closed", "reopening", at(t, "2026-01-20T14:30:00Z")).Detail["trigger"], "regular_open")
}
