package scenario_test

import (
	"net/http"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// srs 9.4 scenario 1: no liquidations; all commitments expire; fees accrue.
func TestScenario_01_QuietWeekend(t *testing.T) {
	r := runScenario(t, "01_quiet_weekend")
	checkCommon(t, r, "01_quiet_weekend")

	noEvents(t, r, "LiquidationRequested", "LiquidationQueued", "LiquidationFilled", "LiquidationAuctioned", "LiquidationSettling",
		"CapacityReserved", "CapacityExhausted", "ReservationConsumed", "AuctionOpened", "AuctionCleared", "BidPlaced",
		"FillRefused", "SettlementFailed", "CommitmentExhausted", "CommitmentCancelled")
	expectEq(t, "requests", len(r.Requests), 0)
	expectEq(t, "fills", len(r.Fills), 0)
	expectEq(t, "auctions (the queue is empty at every reopening, FR-AUC-01)", len(r.Auctions), 0)
	expectEq(t, "peak queue", r.PeakQueue["TSLAx"], 0)

	// Both commitments post on Friday, activate at the close, and expire unused at the Monday open.
	for _, c := range []struct{ ref, prov string }{{"c-a", "prov-a"}, {"c-b", "prov-b"}} {
		posted := firstEvent(t, r, "CommitmentPosted", c.ref)
		expectTime(t, c.ref+" posted", posted.At, "2026-02-06T15:00:00Z")
		expectEq(t, c.ref+" posted provider", posted.Detail["provider"], c.prov)

		act := firstEvent(t, r, "CommitmentActivated", c.ref)
		expectTime(t, c.ref+" activated", act.At, "2026-02-06T21:00:00Z")

		// FR-COM-10: fee = 10 bp x 100 tokens x reference price 100 at window start.
		fee := firstEvent(t, r, "FeeAccrued", c.ref)
		expectTime(t, c.ref+" fee accrued", fee.At, "2026-02-06T21:00:00Z")
		expectEq(t, c.ref+" fee", fee.Detail["fee"], money(t, "10"))
		expectEq(t, c.ref+" fee provider", fee.Detail["provider"], c.prov)

		exp := firstEvent(t, r, "CommitmentExpired", c.ref)
		expectTime(t, c.ref+" expired", exp.At, "2026-02-09T14:30:00Z")
		expectEq(t, c.ref+" consumed", exp.Detail["consumed_quantity"], qty(t, "0"))
		expectEq(t, c.ref+" expired quantity", exp.Detail["expired_quantity"], qty(t, "100"))

		fin := firstEvent(t, r, "FeeFinalized", c.ref)
		expectTime(t, c.ref+" fee finalized", fin.At, "2026-02-09T14:30:00Z")
		expectEq(t, c.ref+" finalized fee", fin.Detail["fee"], money(t, "10"))

		// FR-ESC-02: locked on acceptance, unlocked on expiry.
		locks := eventsFor(r, "EscrowLocked", c.ref)
		unlocks := eventsFor(r, "EscrowUnlocked", c.ref)
		if len(locks) != 1 || len(unlocks) != 1 {
			t.Fatalf("%s: %d locks, %d unlocks, want 1 and 1", c.ref, len(locks), len(unlocks))
		}
		expectTime(t, c.ref+" lock", locks[0].At, "2026-02-06T15:00:00Z")
		expectTime(t, c.ref+" unlock", unlocks[0].At, "2026-02-09T14:30:00Z")
		expectEq(t, c.ref+" unlock amount", unlocks[0].Detail["amount"], locks[0].Detail["amount"])
		expectEq(t, c.ref+" lock purpose", locks[0].Detail["purpose"], "commitment")

		if !(eventIndex(r, "CommitmentPosted", c.ref) < eventIndex(r, "CommitmentActivated", c.ref) &&
			eventIndex(r, "CommitmentActivated", c.ref) < eventIndex(r, "FeeAccrued", c.ref) &&
			eventIndex(r, "FeeAccrued", c.ref) < eventIndex(r, "CommitmentExpired", c.ref)) {
			t.Errorf("%s: lifecycle events out of order", c.ref)
		}
	}
	expectEq(t, "CommitmentPosted count", len(events(r, "CommitmentPosted")), 2)
	expectEq(t, "CommitmentExpired count", len(events(r, "CommitmentExpired")), 2)

	// The weekend phases still run: reopening events raise no auction because nothing is queued.
	resume := phaseChange(t, r, "TSLAx", "closed", "reopening", at(t, "2026-02-09T01:00:00Z"))
	expectEq(t, "weekend trigger", resume.Detail["trigger"], "weekend_resumption")
	phaseChange(t, r, "TSLAx", "reopening", "closed", at(t, "2026-02-09T01:15:00Z"))
	open := phaseChange(t, r, "TSLAx", "closed", "reopening", at(t, "2026-02-09T14:30:00Z"))
	expectEq(t, "regular open trigger", open.Detail["trigger"], "regular_open")
	phaseChange(t, r, "TSLAx", "reopening", "open", at(t, "2026-02-09T14:45:00Z"))
	phaseChange(t, r, "TSLAx", "open", "closed", at(t, "2026-02-06T21:00:00Z"))

	// Fees accrue to the providers whether or not the commitments are used.
	for _, id := range []string{"prov-a", "prov-b"} {
		p := provider(t, r, id)
		expectEq(t, id+" total", p.Total, money(t, "100000"))
		expectEq(t, id+" free", p.Free, money(t, "100000"))
		expectEq(t, id+" accrued fees", p.AccruedFees, money(t, "10"))
	}
}

// srs 9.4 scenario 2: -8% Saturday move; all liquidations filled from
// commitments; queue stays empty.
func TestScenario_02_ModerateShock(t *testing.T) {
	r := runScenario(t, "02_moderate_shock")
	checkCommon(t, r, "02_moderate_shock")

	requireStates(t, r, map[string]string{"s1": "filled", "s2": "filled", "s3": "filled"})
	expectEq(t, "requests (the refused intruder creates none)", len(r.Requests), 3)
	for _, ref := range []string{"s1", "s2", "s3"} {
		q := request(t, r, ref)
		// FR-LIQ-16: the position (40 tokens, debt 3000, LLTV 80%) is at 81.5% LTV at the reference
		// 92. The fill sells only enough to reach LLTV - 500 bp = 75% at the fill price 89.24:
		// (3000 - 89.24 q) = 0.75 x 92 x (40 - q), so q = 240 / 20.24 = 11.857707509881422925
		// (rounded up), not the 30 that the venue requested.
		expectEq(t, ref+" quantity", q.Quantity, qty(t, "11.857707509881422925"))
		expectEq(t, ref+" filled", q.Filled, qty(t, "11.857707509881422925"))
		expectEq(t, ref+" shortfall", q.Shortfall, money(t, "0"))
		// 92 x (10000 - 300) / 10000 = 89.24, all drawn from the lowest discount (I4, FR-COM-06).
		fills := fillsOf(r, ref)
		if len(fills) != 1 {
			t.Fatalf("%s: %d fills, want 1", ref, len(fills))
		}
		f := fills[0]
		expectEq(t, ref+" fill source", string(f.Source), "commitment")
		expectEq(t, ref+" fill provider", f.Provider, "prov-a")
		expectEq(t, ref+" fill quantity", f.Quantity, qty(t, "11.857707509881422925"))
		expectEq(t, ref+" fill price", f.Price, price(t, "89.24"))
		expectTime(t, ref+" fill", f.At, "2026-02-07T12:05:00Z")
		filled := firstEvent(t, r, "LiquidationFilled", ref)
		expectEq(t, ref+" proceeds", filled.Detail["proceeds"], money(t, "1058.181818")) // 11.857707509881422925 x 89.24
		expectEq(t, ref+" LiquidationFilled shortfall", filled.Detail["shortfall"], money(t, "0"))
		expectTime(t, ref+" requested", firstEvent(t, r, "LiquidationRequested", ref).At, "2026-02-07T12:05:00Z")
	}
	// Filled in submission order.
	if !(eventIndex(r, "LiquidationFilled", "s1") < eventIndex(r, "LiquidationFilled", "s2") &&
		eventIndex(r, "LiquidationFilled", "s2") < eventIndex(r, "LiquidationFilled", "s3")) {
		t.Error("LiquidationFilled events are not in submission order")
	}
	expectEq(t, "LiquidationRequested count", len(events(r, "LiquidationRequested")), 3)

	// The queue stays empty and no auction runs.
	noEvents(t, r, "LiquidationQueued", "LiquidationEnteredAuction", "AuctionOpened", "AuctionCleared", "CapacityExhausted",
		"FillRefused", "SettlementFailed", "LiquidationReturnedToVenue", "LiquidationSplit", "LiquidationAuctioned")
	expectEq(t, "peak queue", r.PeakQueue["TSLAx"], 0)
	for _, s := range r.QueueSizes {
		if s.Size != 0 {
			t.Errorf("queue sample %+v, want an empty queue throughout", s)
		}
	}
	expectEq(t, "auctions", len(r.Auctions), 0)

	// The unused part of each reservation is released at once (FR-LIQ-16); capacity left over
	// expires; the commitment that was never touched expires whole.
	for _, ref := range []string{"s1", "s2", "s3"} {
		rel := firstEvent(t, r, "ReservationReleased", ref)
		expectEq(t, ref+" release reason", rel.Detail["reason"], "debt_capped")
		expectEq(t, ref+" released quantity", rel.Detail["quantity"], qty(t, "18.142292490118577075")) // 30 - 11.857707509881422925
	}
	a := firstEvent(t, r, "CommitmentExpired", "c-a")
	expectEq(t, "c-a consumed", a.Detail["consumed_quantity"], qty(t, "35.573122529644268775")) // 3 x 11.857707509881422925
	expectEq(t, "c-a expired", a.Detail["expired_quantity"], qty(t, "64.426877470355731225"))
	b := firstEvent(t, r, "CommitmentExpired", "c-b")
	expectEq(t, "c-b consumed", b.Detail["consumed_quantity"], qty(t, "0"))
	expectEq(t, "c-b expired", b.Detail["expired_quantity"], qty(t, "100"))
	noEvents(t, r, "CommitmentExhausted")

	// I7: provider A paid 3 x 1058.181818 to the venue; fees accrue to both providers.
	pa, pb := provider(t, r, "prov-a"), provider(t, r, "prov-b")
	expectEq(t, "prov-a total", pa.Total, money(t, "96825.454546"))
	expectEq(t, "prov-a fees", pa.AccruedFees, money(t, "10"))
	expectEq(t, "prov-b total", pb.Total, money(t, "100000"))
	expectEq(t, "prov-b fees", pb.AccruedFees, money(t, "10"))

	// FR-API-04: a provider credential on a venue endpoint is refused and creates nothing.
	intruder := apiCalls(r, "intruder")
	if len(intruder) != 1 {
		t.Fatalf("intruder: %d calls, want 1", len(intruder))
	}
	expectEq(t, "intruder status", intruder[0].Status, http.StatusForbidden)
	expectEq(t, "intruder code", intruder[0].Code, "forbidden")
	expectEq(t, "intruder credential", intruder[0].Credential, "provider:prov-a")
	expectEq(t, "intruder method", intruder[0].Method, http.MethodPost)
	expectEq(t, "intruder path", intruder[0].Path, "/v1/liquidations")

	// FR-API-03: the replay of s1 with the same Idempotency-Key succeeds with the same
	// outcome and creates no second request.
	s1 := apiCalls(r, "s1")
	if len(s1) != 2 {
		t.Fatalf("s1: %d calls, want the call and its replay", len(s1))
	}
	if s1[0].Replay || !s1[1].Replay {
		t.Errorf("s1 calls: replay flags %v %v, want false then true", s1[0].Replay, s1[1].Replay)
	}
	expectEq(t, "s1 replay key", s1[1].IdempotencyKey, s1[0].IdempotencyKey)
	expectEq(t, "s1 status", s1[0].Status, http.StatusCreated)
	expectEq(t, "s1 replay status", s1[1].Status, http.StatusCreated)
	expectEq(t, "s1 replay code", s1[1].Code, "")
	for _, ref := range []string{"s2", "s3"} {
		if len(apiCalls(r, ref)) != 1 {
			t.Errorf("%s: %d calls, want 1", ref, len(apiCalls(r, ref)))
		}
	}
}

// restoreSizedFills pins the FR-LIQ-16 sizing shared by scenarios 3 and 4: five positions of 80
// tokens, debt 5000, LLTV 75%, reference 80 (LTV 78.125%) are restored to LLTV - 500 bp = 70% at
// the fill price, not sold whole. At the 300 bp commitment price 77.60: 5000 - 77.6 q = 0.70 x 80
// x (80 - q), so q = 520 / 21.6 = 24.074074074074074075 (rounded up). At the 500 bp price 76:
// q = 520 / 20 = 26. Every request is covered by the commitments, so nothing queues and no
// auction runs; the auction path is covered by scenarios 5 and 6, which still queue.
func restoreSizedFills(t *testing.T, r *scenario.Report) {
	t.Helper()
	requireStates(t, r, map[string]string{"s1": "filled", "s2": "filled", "s3": "filled", "s4": "filled", "s5": "filled"})
	expectEq(t, "requests (no split children: the commitments cover every request)", len(r.Requests), 5)
	for _, c := range []struct{ ref, qty string }{
		{"s1", "24.074074074074074075"}, {"s2", "24.074074074074074075"}, {"s3", "26"}, {"s4", "26"}, {"s5", "26"},
	} {
		q := request(t, r, c.ref)
		expectEq(t, c.ref+" quantity (restore-sized, not the 60 requested)", q.Quantity, qty(t, c.qty))
		expectEq(t, c.ref+" filled", q.Filled, qty(t, c.qty))
		expectEq(t, c.ref+" shortfall", q.Shortfall, money(t, "0"))
	}

	// Price priority first (I4): 77.60 is 80 less 300 bp, 76.00 is 80 less 500 bp. A holds 100
	// tokens: s1, s2, s3 and 25.85185185185185185 of s4; the rest of s4 and all of s5 come from B.
	type leg struct{ prov, qty, price string }
	want := map[string][]leg{
		"s1": {{"prov-a", "24.074074074074074075", "77.6"}},
		"s2": {{"prov-a", "24.074074074074074075", "77.6"}},
		"s3": {{"prov-a", "26", "77.6"}},
		"s4": {{"prov-a", "25.85185185185185185", "77.6"}, {"prov-b", "0.14814814814814815", "76"}},
		"s5": {{"prov-b", "26", "76"}},
	}
	for ref, legs := range want {
		fills := fillsOf(r, ref)
		if len(fills) != len(legs) {
			t.Fatalf("%s: %d fills, want %d", ref, len(fills), len(legs))
		}
		for i, l := range legs {
			expectEq(t, ref+" fill provider", fills[i].Provider, l.prov)
			expectEq(t, ref+" fill quantity", fills[i].Quantity, qty(t, l.qty))
			expectEq(t, ref+" fill price", fills[i].Price, price(t, l.price))
			expectEq(t, ref+" fill source", string(fills[i].Source), "commitment")
			expectTime(t, ref+" fill at", fills[i].At, "2026-02-07T12:05:00Z")
		}
	}
	for ref, proceeds := range map[string]string{"s1": "1868.148148", "s2": "1868.148148", "s3": "2017.6", "s4": "2017.362962", "s5": "1976"} {
		filled := firstEvent(t, r, "LiquidationFilled", ref)
		expectEq(t, ref+" proceeds", filled.Detail["proceeds"], money(t, proceeds))
		expectEq(t, ref+" LiquidationFilled shortfall", filled.Detail["shortfall"], money(t, "0"))
	}
	// The unused part of every reservation is released at once.
	expectEq(t, "s1 released", firstEvent(t, r, "ReservationReleased", "s1").Detail["quantity"], qty(t, "35.925925925925925925"))
	expectEq(t, "s5 released", firstEvent(t, r, "ReservationReleased", "s5").Detail["quantity"], qty(t, "34"))
	expectEq(t, "s5 release reason", firstEvent(t, r, "ReservationReleased", "s5").Detail["reason"], "debt_capped")

	// The 300 bp commitment is used up (exact); the 500 bp one is mostly unused.
	exA := firstEvent(t, r, "CommitmentExhausted", "c-a")
	expectTime(t, "c-a exhausted", exA.At, "2026-02-07T12:05:00Z")
	expectEq(t, "c-a consumed", exA.Detail["consumed_quantity"], qty(t, "100"))
	expB := firstEvent(t, r, "CommitmentExpired", "c-b")
	expectTime(t, "c-b expired", expB.At, "2026-02-09T14:30:00Z")
	expectEq(t, "c-b consumed", expB.Detail["consumed_quantity"], qty(t, "26.14814814814814815"))
	expectEq(t, "c-b expired quantity", expB.Detail["expired_quantity"], qty(t, "73.85185185185185185"))
	if eventIndex(r, "CommitmentExhausted", "c-b") >= 0 {
		t.Error("c-b was exhausted")
	}

	// Nothing queues, nothing is auctioned, nothing returns to the venue.
	noEvents(t, r, "LiquidationQueued", "LiquidationSplit", "LiquidationEnteredAuction", "AuctionOpened", "AuctionCleared",
		"LiquidationAuctioned", "CapacityExhausted", "FillRefused", "SettlementFailed", "LiquidationReturnedToVenue")
	expectEq(t, "peak queue", r.PeakQueue["TSLAx"], 0)
	for _, s := range r.QueueSizes {
		if s.Size != 0 {
			t.Errorf("queue sample %+v, want an empty queue throughout", s)
		}
	}
	expectEq(t, "auctions", len(r.Auctions), 0)

	// I7: A paid 7760 (2 x 1868.148148 + 2017.6 + 25.85185185185185185 x 77.6, one micro unit of
	// rounding), B paid 0.14814814814814815 x 76 + 1976; the liquidator bought nothing.
	expectEq(t, "prov-a total", provider(t, r, "prov-a").Total, money(t, "92240.000001"))
	expectEq(t, "prov-b total", provider(t, r, "prov-b").Total, money(t, "98012.740741"))
	expectEq(t, "liq-1 total", provider(t, r, "liq-1").Total, money(t, "50000"))
}

// srs 9.4 scenario 3: -20% on one stock; the commitments are drawn in price order and, with
// restore sizing (FR-LIQ-16), cover every request, so the queue stays empty.
func TestScenario_03_SevereShock(t *testing.T) {
	r := runScenario(t, "03_severe_shock")
	checkCommon(t, r, "03_severe_shock")
	restoreSizedFills(t, r)

	// A 500 bp commitment is not touched before the 300 bp one is used up (I4).
	lastA, firstB := -1, len(r.Fills)
	for i, f := range r.Fills {
		if f.Provider == "prov-a" {
			lastA = i
		}
		if f.Provider == "prov-b" && i < firstB {
			firstB = i
		}
	}
	if lastA > firstB {
		t.Error("a 500 bp commitment filled before the 300 bp commitment was used up (I4)")
	}
	expectEq(t, "NVDAx peak queue", r.PeakQueue["NVDAx"], 0)

	// One stock only: NVDAx is never liquidated and its commitment expires unused.
	for _, e := range events(r, "LiquidationRequested") {
		expectEq(t, "requested asset", e.Asset, "TSLAx")
	}
	nv := firstEvent(t, r, "CommitmentExpired", "c-nvda")
	expectEq(t, "c-nvda consumed", nv.Detail["consumed_quantity"], qty(t, "0"))
	expectEq(t, "c-nvda expired", nv.Detail["expired_quantity"], qty(t, "50"))
	expectTime(t, "c-nvda expired at", nv.At, "2026-02-09T14:30:00Z")
	expectEq(t, "prov-b fees (two commitments)", provider(t, r, "prov-b").AccruedFees, money(t, "15"))

	// The scripted Sunday bid finds no auction: nothing was queued (FR-AUC-01).
	bid := apiCalls(r, "bid-1")
	if len(bid) != 1 {
		t.Fatalf("bid-1: %d calls, want 1", len(bid))
	}
	expectEq(t, "bid-1 status", bid[0].Status, http.StatusNotFound)
	expectEq(t, "bid-1 code", bid[0].Code, "not_found")
}

// srs 9.4 scenario 4: a thin auction. With restore sizing (FR-LIQ-16) the commitments cover
// every request, so there is no Sunday auction to thin out: the bids find nothing to bid on and
// no residual returns to the venue. The thin-auction mechanics themselves (partial clear,
// requeue, return to the venue) are asserted on scenarios 5 and 6 and in the auction tests.
func TestScenario_04_ThinAuction(t *testing.T) {
	r := runScenario(t, "04_thin_auction")
	checkCommon(t, r, "04_thin_auction")
	restoreSizedFills(t, r)

	for _, ref := range []string{"bid-sun", "bid-mon"} {
		bid := apiCalls(r, ref)
		if len(bid) != 1 {
			t.Fatalf("%s: %d calls, want 1", ref, len(bid))
		}
		expectEq(t, ref+" status", bid[0].Status, http.StatusNotFound)
		expectEq(t, ref+" code", bid[0].Code, "not_found")
	}
	// The official open (78) has no queue to price either.
	expectEq(t, "returned to venue", len(events(r, "LiquidationReturnedToVenue")), 0)
}

// srs 9.4 scenario 5: borrowers repay while queued; queue order stays correct.
func TestScenario_05_Cures(t *testing.T) {
	r := runScenario(t, "05_cures")
	checkCommon(t, r, "05_cures")

	// FR-LIQ-16: each position (60 tokens, debt 4500, LLTV 80%, reference 90, LTV 83.3%) is restored
	// to 75% at the 300 bp price 87.30: 4500 - 87.3 q = 0.75 x 90 x (60 - q), so
	// q = 450 / 19.8 = 22.727272727272727273 (rounded up), not the 50 or 30 requested. The 50 tokens
	// of capacity cover s1 and s2 and 1.818181818181818181 of s3; the shortfall of s2 and s3
	// against their requested 30 splits off a child each (partial_reservation).
	requireStates(t, r, map[string]string{
		"s1": "filled", "s2": "filled", "s2/c1": "filled", "s3": "filled", "s3/c1": "auctioned", "s4": "cured", "s5": "auctioned",
	})
	expectEq(t, "requests (two split children)", len(r.Requests), 7)
	expectEq(t, "s1 quantity", request(t, r, "s1").Quantity, qty(t, "22.727272727272727273"))
	expectEq(t, "s2 quantity", request(t, r, "s2").Quantity, qty(t, "22.727272727272727273"))
	expectEq(t, "s2/c1 quantity", request(t, r, "s2/c1").Quantity, qty(t, "2.727272727272727273"))
	expectEq(t, "s3 filled (the last of the capacity)", request(t, r, "s3").Filled, qty(t, "1.818181818181818181"))
	expectEq(t, "s3/c1 quantity (the remainder of the requested 30)", request(t, r, "s3/c1").Quantity, qty(t, "28.181818181818181819"))
	expectEq(t, "s3/c1 filled", request(t, r, "s3/c1").Filled, qty(t, "28.181818181818181819"))
	expectEq(t, "s4 filled", request(t, r, "s4").Filled, qty(t, "0"))
	expectEq(t, "s5 filled", request(t, r, "s5").Filled, qty(t, "30"))
	expectEq(t, "s3/c1 keeps the parent's sequence", request(t, r, "s3/c1").Sequence, request(t, r, "s3").Sequence)
	expectEq(t, "peak queue", r.PeakQueue["TSLAx"], 3)

	// s1 and s2 fill from the commitment at 90 less 300 bp = 87.30; the unused part of s1's
	// reservation is released at once.
	for _, c := range []struct{ ref, qty string }{{"s1", "22.727272727272727273"}, {"s2", "22.727272727272727273"}, {"s2/c1", "2.727272727272727273"}, {"s3", "1.818181818181818181"}} {
		f := fillsOf(r, c.ref)
		if len(f) != 1 {
			t.Fatalf("%s: %d fills", c.ref, len(f))
		}
		expectEq(t, c.ref+" source", string(f[0].Source), "commitment")
		expectEq(t, c.ref+" quantity", f[0].Quantity, qty(t, c.qty))
		expectEq(t, c.ref+" price", f[0].Price, price(t, "87.3"))
	}
	rel := firstEvent(t, r, "ReservationReleased", "s1")
	expectEq(t, "s1 release reason", rel.Detail["reason"], "debt_capped")
	expectEq(t, "s1 released quantity", rel.Detail["quantity"], qty(t, "27.272727272727272727")) // 50 - 22.727272727272727273
	expectEq(t, "s1 proceeds", firstEvent(t, r, "LiquidationFilled", "s1").Detail["proceeds"], money(t, "1984.090909"))
	expectEq(t, "c-a consumed", firstEvent(t, r, "CommitmentExhausted", "c-a").Detail["consumed_quantity"], qty(t, "50"))

	// What the commitment cannot cover queues in submission order: the remainder of s3 (the
	// remainder of s2 is filled at once), then s4 and s5 behind it.
	expectEq(t, "queue 12:05 Sat", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-07T12:05:00Z")), 3)
	for _, c := range []struct{ ref, reason string }{{"s2/c1", "partial_fill"}, {"s3/c1", "partial_fill"}, {"s4", "queue_busy"}, {"s5", "queue_busy"}} {
		e := firstEvent(t, r, "LiquidationQueued", c.ref)
		expectEq(t, c.ref+" reason", e.Detail["reason"], c.reason)
	}
	if !(eventIndex(r, "LiquidationQueued", "s3/c1") < eventIndex(r, "LiquidationQueued", "s4") &&
		eventIndex(r, "LiquidationQueued", "s4") < eventIndex(r, "LiquidationQueued", "s5")) {
		t.Error("the queue is not in submission order s3/c1, s4, s5")
	}

	// FR-LIQ-08: a filled request cannot be cured.
	cf := apiCalls(r, "cure-filled")
	if len(cf) != 1 {
		t.Fatalf("cure-filled: %d calls", len(cf))
	}
	expectEq(t, "cure of a filled request: status", cf[0].Status, http.StatusConflict)
	expectEq(t, "cure of a filled request: code", cf[0].Code, "invalid_transition")
	if len(eventsFor(r, "LiquidationCured", "s1")) != 0 {
		t.Error("s1 was cured although it was filled")
	}

	// The scripted cure of s3 on Saturday 18:00 arrives after s3 was partly filled (FR-LIQ-16 sized
	// it to 1.818181818181818181 tokens at 12:05): s3 is Filled, so the cure is refused and the
	// queue keeps its three entries. The cure of a queued request is covered by the request
	// tests; here s4 is cured while in the auction.
	cs3 := apiCalls(r, "cure-s3")
	if len(cs3) != 1 {
		t.Fatalf("cure-s3: %d calls", len(cs3))
	}
	expectEq(t, "cure-s3 status", cs3[0].Status, http.StatusConflict)
	expectEq(t, "cure-s3 code", cs3[0].Code, "invalid_transition")
	if len(eventsFor(r, "LiquidationCured", "s3")) != 0 {
		t.Error("s3 was cured although it was filled")
	}
	expectEq(t, "queue 17:59 Sat", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-07T17:59:00Z")), 3)
	expectEq(t, "queue 18:00 Sat", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-07T18:00:00Z")), 3)

	// The Sunday auction opens with the three queued requests in FIFO order.
	if len(r.Auctions) != 1 {
		t.Fatalf("%d auctions, want 1", len(r.Auctions))
	}
	a := r.Auctions[0]
	expectTime(t, "auction opened", a.OpenedAt, "2026-02-09T01:00:00Z")
	expectTime(t, "auction cleared", a.ClearedAt, "2026-02-09T01:15:00Z")
	expectEq(t, "auction reference", a.ReferencePrice, price(t, "90"))
	expectEq(t, "auction orders", a.Orders, 3)
	expectEq(t, "queue 01:00 Mon", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T01:00:00Z")), 3)
	var entered []string
	for _, e := range events(r, "LiquidationEnteredAuction") {
		entered = append(entered, e.Ref)
	}
	if !equalStrings(entered, []string{"s3/c1", "s4", "s5"}) {
		t.Errorf("sell orders entered the auction as %v, want [s3/c1 s4 s5]", entered)
	}

	// s4 is repaid while the auction is collecting: its order is withdrawn.
	c4 := firstEvent(t, r, "LiquidationCured", "s4")
	expectTime(t, "s4 cured", c4.At, "2026-02-09T01:05:00Z")
	expectEq(t, "s4 cured from", c4.Detail["from"], "in_auction")
	w := firstEvent(t, r, "AuctionOrderWithdrawn", "s4")
	expectTime(t, "s4 withdrawn", w.At, "2026-02-09T01:05:00Z")
	expectEq(t, "s4 withdraw reason", w.Detail["reason"], "cured")
	expectEq(t, "AuctionOrderWithdrawn count", len(events(r, "AuctionOrderWithdrawn")), 1)
	expectEq(t, "queue 01:04", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T01:04:00Z")), 3)
	expectEq(t, "queue 01:05", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T01:05:00Z")), 2)

	// The clear fills the survivors in queue order at one price.
	expectEq(t, "auction outcome", a.Outcome, "cleared")
	expectEq(t, "auction executed", a.ExecutedQuantity, qty(t, "58.181818181818181819")) // 28.181818181818181819 + 30
	expectEq(t, "auction unfilled", len(a.Unfilled), 0)
	// Floor 90 x 0.85 = 76.50; the bid limits at 80.
	if priceCmp(t, a.ClearingPrice, price(t, "76.5")) < 0 || priceCmp(t, a.ClearingPrice, price(t, "80")) > 0 {
		t.Errorf("clearing price %s outside [76.50, 80]", a.ClearingPrice)
	}
	var auctionFills []string
	wantQty := map[string]string{"s3/c1": "28.181818181818181819", "s5": "30"}
	for _, f := range r.Fills {
		if f.Source == "auction" {
			auctionFills = append(auctionFills, f.Ref)
			expectEq(t, f.Ref+" auction price", f.Price, a.ClearingPrice)
			expectEq(t, f.Ref+" auction quantity", f.Quantity, qty(t, wantQty[f.Ref]))
			expectEq(t, f.Ref+" auction provider", f.Provider, "liq-1")
		}
	}
	if !equalStrings(auctionFills, []string{"s3/c1", "s5"}) {
		t.Errorf("auction fills in order %v, want [s3/c1 s5]", auctionFills)
	}
	if len(fillsOf(r, "s4")) != 0 {
		t.Error("s4 was filled although it was cured")
	}
	expectEq(t, "queue 01:15", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T01:15:00Z")), 0)
	noEvents(t, r, "LiquidationReturnedToVenue", "SettlementFailed", "FillRefused")
	expectEq(t, "LiquidationSplit count (s2 and s3, partial_reservation)", len(events(r, "LiquidationSplit")), 2)
	// I7: the liquidator paid 58.181818181818181819 x 80 = 4654.545454 at the clearing price.
	expectEq(t, "liq-1 total", provider(t, r, "liq-1").Total, money(t, "45345.454546"))
	expectEq(t, "prov-a total", provider(t, r, "prov-a").Total, money(t, "95635.000001"))
	expectEq(t, "prov-a fees", provider(t, r, "prov-a").AccruedFees, money(t, "5"))
}

// srs 9.4 scenario 6: a weekday single-stock halt uses the same path (D-09, D-90).
func TestScenario_06_TradingHalt(t *testing.T) {
	r := runScenario(t, "06_trading_halt")
	checkCommon(t, r, "06_trading_halt")

	// FR-LIQ-02: in the regular session before the halt the market is Open and the request is refused.
	early := apiCalls(r, "early")
	if len(early) != 1 {
		t.Fatalf("early: %d calls", len(early))
	}
	expectEq(t, "early status", early[0].Status, http.StatusConflict)
	expectEq(t, "early code", early[0].Code, "market_open")
	expectEq(t, "early credential", early[0].Credential, "venue:venue-1")
	expectEq(t, "LiquidationRequested count", len(events(r, "LiquidationRequested")), 3)
	for _, q := range r.Requests {
		if q.Ref == "early" {
			t.Error("the refused request appears in the report")
		}
	}

	// Phases: a weekday session, a halt of one stock, a halt-resumption Reopening window.
	phaseChange(t, r, "TSLAx", "open", "closed", at(t, "2026-02-10T15:00:00Z"))
	res := phaseChange(t, r, "TSLAx", "closed", "reopening", at(t, "2026-02-10T15:30:00Z"))
	expectEq(t, "halt resumption trigger", res.Detail["trigger"], "halt_resumption")
	phaseChange(t, r, "TSLAx", "reopening", "open", at(t, "2026-02-10T15:45:00Z"))
	open := phaseChange(t, r, "TSLAx", "closed", "reopening", at(t, "2026-02-10T14:30:00Z"))
	expectEq(t, "regular open trigger", open.Detail["trigger"], "regular_open")
	for _, e := range events(r, "MarketPhaseChanged") {
		if e.Detail["trigger"] == "weekend_resumption" {
			t.Errorf("a weekend_resumption on a weekday: %+v", e)
		}
	}

	// Same path as a weekend closure: commitment fills while the halt lasts...
	act := firstEvent(t, r, "CommitmentActivated", "c-a")
	expectTime(t, "c-a activated", act.At, "2026-02-10T14:30:00Z")
	expectEq(t, "c-a fee", firstEvent(t, r, "FeeAccrued", "c-a").Detail["fee"], money(t, "5"))
	// FR-LIQ-16: each position (60 tokens, debt 4500, LLTV 80%, reference 88, LTV 85.2%) is
	// restored to 75% at the 300 bp price 85.36: 4500 - 85.36 q = 0.75 x 88 x (60 - q), so
	// q = 540 / 19.36 = 27.892561983471074381 (rounded up), not the 30 requested. The 50 tokens of
	// capacity cover h1 and the first 22.107438016528925619 of h2; h3 gets none, so it queues.
	requireStates(t, r, map[string]string{"h1": "filled", "h2": "filled", "h2/c1": "auctioned", "h3": "auctioned", "h3/c1": "returned_to_venue"})
	expectEq(t, "requests", len(r.Requests), 5)
	for _, ref := range []string{"h1", "h2"} {
		if eventIndex(r, "CapacityReserved", ref) < 0 || !(eventIndex(r, "CapacityReserved", ref) < eventIndex(r, "LiquidationSettling", ref) &&
			eventIndex(r, "LiquidationSettling", ref) < eventIndex(r, "LiquidationFilled", ref)) {
			t.Errorf("%s: CapacityReserved, LiquidationSettling, LiquidationFilled are missing or out of order", ref)
		}
	}
	expectEq(t, "h1 quantity", request(t, r, "h1").Quantity, qty(t, "27.892561983471074381"))
	expectEq(t, "h2 quantity (the rest of the capacity)", request(t, r, "h2").Quantity, qty(t, "22.107438016528925619"))
	// The child is sized again at the auction: it restores what h2's fill left, 5.894736846889952151
	// of the 7.892561983471074381 that was queued.
	expectEq(t, "h2/c1 quantity", request(t, r, "h2/c1").Quantity, qty(t, "5.894736846889952151"))
	expectEq(t, "h3 quantity (the part of the auction that reached it)", request(t, r, "h3").Quantity, qty(t, "2.107438016528925619"))
	expectEq(t, "h3/c1 quantity (the residual)", request(t, r, "h3/c1").Quantity, qty(t, "22.892561983471074381"))
	// 88 x 0.97 = 85.36.
	for _, c := range []struct{ ref, qty string }{{"h1", "27.892561983471074381"}, {"h2", "22.107438016528925619"}} {
		fills := fillsOf(r, c.ref)
		if len(fills) != 1 {
			t.Fatalf("%s: %d fills", c.ref, len(fills))
		}
		expectEq(t, c.ref+" source", string(fills[0].Source), "commitment")
		expectEq(t, c.ref+" quantity", fills[0].Quantity, qty(t, c.qty))
		expectEq(t, c.ref+" price", fills[0].Price, price(t, "85.36"))
		expectTime(t, c.ref+" fill", fills[0].At, "2026-02-10T15:05:00Z")
	}
	ex := firstEvent(t, r, "CommitmentExhausted", "c-a")
	expectTime(t, "c-a exhausted", ex.At, "2026-02-10T15:05:00Z")
	q2 := firstEvent(t, r, "LiquidationQueued", "h2/c1")
	expectEq(t, "h2/c1 queue reason", q2.Detail["reason"], "partial_fill")
	expectEq(t, "h2/c1 queued quantity", q2.Detail["quantity"], qty(t, "7.892561983471074381"))
	q3 := firstEvent(t, r, "LiquidationQueued", "h3")
	expectEq(t, "h3 queue reason", q3.Detail["reason"], "queue_busy")
	expectEq(t, "peak queue", r.PeakQueue["TSLAx"], 2)
	expectEq(t, "queue 15:05", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-10T15:05:00Z")), 2)

	// ...and a reopening auction at the resumption, then the return to the venue at the session phase Open.
	if len(r.Auctions) != 1 {
		t.Fatalf("%d auctions, want 1", len(r.Auctions))
	}
	a := r.Auctions[0]
	expectTime(t, "auction opened", a.OpenedAt, "2026-02-10T15:30:00Z")
	expectTime(t, "auction cleared", a.ClearedAt, "2026-02-10T15:45:00Z")
	expectEq(t, "auction reference", a.ReferencePrice, price(t, "88"))
	expectEq(t, "auction orders", a.Orders, 2)
	expectEq(t, "auction outcome", a.Outcome, "cleared")
	expectEq(t, "auction executed", a.ExecutedQuantity, qty(t, "10"))
	if !equalStrings(a.Unfilled, []string{"h3"}) {
		t.Errorf("auction unfilled = %v, want [h3]", a.Unfilled)
	}
	// Floor 88 x 0.85 = 74.80; the bid limits at 85.
	if priceCmp(t, a.ClearingPrice, price(t, "74.8")) < 0 || priceCmp(t, a.ClearingPrice, price(t, "85")) > 0 {
		t.Errorf("clearing price %s outside [74.80, 85]", a.ClearingPrice)
	}
	for _, c := range []struct{ ref, qty string }{{"h2/c1", "5.894736846889952151"}, {"h3", "2.107438016528925619"}} {
		fa := fillsOf(r, c.ref)
		if len(fa) != 1 || fa[0].Source != "auction" || fa[0].Price != a.ClearingPrice || fa[0].Quantity != qty(t, c.qty) {
			t.Errorf("%s fills = %+v, want one auction fill of %s at the clearing price", c.ref, fa, c.qty)
		}
	}
	split := firstEvent(t, r, "LiquidationSplit", "h3")
	expectEq(t, "h3 split child", split.Detail["child"], "h3/c1")
	expectEq(t, "h3 split reason", split.Detail["reason"], "partial_auction_fill")
	ret := firstEvent(t, r, "LiquidationReturnedToVenue", "h3/c1")
	expectTime(t, "h3/c1 returned", ret.At, "2026-02-10T15:45:00Z")
	expectEq(t, "h3/c1 returned quantity", ret.Detail["quantity"], qty(t, "22.892561983471074381"))
	expectEq(t, "LiquidationReturnedToVenue count", len(events(r, "LiquidationReturnedToVenue")), 1)
	openChange := phaseChange(t, r, "TSLAx", "reopening", "open", at(t, "2026-02-10T15:45:00Z"))
	if r.Events[eventIndex(r, "LiquidationReturnedToVenue", "h3/c1")].Seq < openChange.Seq {
		t.Error("h3/c1 was returned before the phase became Open")
	}
	expectEq(t, "queue 15:45", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-10T15:45:00Z")), 0)

	// I7: the liquidator paid 5.894736846889952151 x 85 + 2.107438016528925619 x 85 (501.052631 and
	// 179.132231); provider A paid 2380.909090 + 1887.090909 (one micro unit of rounding).
	expectEq(t, "liq-1 total", provider(t, r, "liq-1").Total, money(t, "49319.815138"))
	expectEq(t, "prov-a total", provider(t, r, "prov-a").Total, money(t, "95732.000001"))
}

// srs 9.4 scenario 7: the feed stops updating; no fills occur; reservations
// expire and requests requeue at the head.
func TestScenario_07_StalePrice(t *testing.T) {
	r := runScenario(t, "07_stale_price")
	checkCommon(t, r, "07_stale_price")
	resume := at(t, "2026-02-07T12:50:00Z")

	// The submissions are accepted: staleness is not an error of Submit (D-L9-03).
	for _, c := range r.API {
		if c.Code != "" {
			t.Errorf("api call %s %s refused with %s; no call of this scenario is refused", c.Method, c.Path, c.Code)
		}
	}
	for _, ref := range []string{"s1", "s2"} {
		expectTime(t, ref+" requested", firstEvent(t, r, "LiquidationRequested", ref).At, "2026-02-07T12:10:00Z")
		expectTime(t, ref+" reserved", firstEvent(t, r, "CapacityReserved", ref).At, "2026-02-07T12:10:00Z")
	}

	// No fill, settlement or consumption happens while the price is stale.
	for _, name := range []string{"LiquidationSettling", "LiquidationFilled", "ReservationConsumed", "LiquidationAuctioned"} {
		for _, e := range events(r, name) {
			if e.At.Before(resume) {
				t.Errorf("%s at %s, before the feed resumed at %s", name, e.At, resume)
			}
		}
	}
	for _, f := range r.Fills {
		if f.At.Before(resume) {
			t.Errorf("fill at %s while the feed was stale", f.At)
		}
	}
	noEvents(t, r, "FillRefused", "SettlementFailed", "AuctionOpened", "LiquidationReturnedToVenue", "LiquidationCancelled")

	// The reservations lapse by TTL (15 minutes from 12:10) and the requests requeue at the head, in order.
	for _, ref := range []string{"s1", "s2"} {
		rel := eventsFor(r, "ReservationReleased", ref)
		if len(rel) == 0 {
			t.Fatalf("%s: no ReservationReleased", ref)
		}
		expectTime(t, ref+" first release", rel[0].At, "2026-02-07T12:25:00Z")
		expectEq(t, ref+" release reason", rel[0].Detail["reason"], "ttl_expired")
		expectEq(t, ref+" released quantity", rel[0].Detail["quantity"], qty(t, "30"))
		q := eventsFor(r, "LiquidationQueued", ref)
		if len(q) == 0 {
			t.Fatalf("%s: never requeued", ref)
		}
		expectTime(t, ref+" first requeue", q[0].At, "2026-02-07T12:25:00Z")
		for _, e := range q {
			expectEq(t, ref+" requeue reason", e.Detail["reason"], "reservation_expired")
		}
	}
	if !(eventIndex(r, "ReservationReleased", "s1") < eventIndex(r, "ReservationReleased", "s2") &&
		eventIndex(r, "LiquidationQueued", "s1") < eventIndex(r, "LiquidationQueued", "s2")) {
		t.Error("s1 does not come before s2 when the reservations lapse and the requests requeue")
	}
	if request(t, r, "s1").Sequence >= request(t, r, "s2").Sequence {
		t.Error("s1 does not keep the earlier sequence")
	}
	if eventIndex(r, "ReservationReleased", "s1") > eventIndex(r, "LiquidationFilled", "s1") {
		t.Error("s1 filled before its first reservation lapsed")
	}

	// The fills come with the first fresh price, in queue order, at the new price (88 less 300 bp).
	// FR-LIQ-16: each position (60 tokens, debt 4500, LLTV 80%) is restored to 75% at 85.36:
	// 4500 - 85.36 q = 0.75 x 88 x (60 - q), so q = 540 / 19.36 = 27.892561983471074381 (rounded
	// up), not the 30 requested; the unused 2.107438016528925619 of each reservation is released.
	requireStates(t, r, map[string]string{"s1": "filled", "s2": "filled"})
	expectEq(t, "requests", len(r.Requests), 2)
	for _, ref := range []string{"s1", "s2"} {
		fills := fillsOf(r, ref)
		if len(fills) != 1 {
			t.Fatalf("%s: %d fills", ref, len(fills))
		}
		expectEq(t, ref+" source", string(fills[0].Source), "commitment")
		expectEq(t, ref+" provider", fills[0].Provider, "prov-a")
		expectEq(t, ref+" quantity", fills[0].Quantity, qty(t, "27.892561983471074381"))
		expectEq(t, ref+" price", fills[0].Price, price(t, "85.36"))
		expectTime(t, ref+" fill", fills[0].At, "2026-02-07T12:50:00Z")
		expectEq(t, ref+" proceeds", firstEvent(t, r, "LiquidationFilled", ref).Detail["proceeds"], money(t, "2380.90909"))
		last := eventsFor(r, "ReservationReleased", ref)
		last0 := last[len(last)-1]
		expectTime(t, ref+" last release", last0.At, "2026-02-07T12:50:00Z")
		expectEq(t, ref+" last release reason", last0.Detail["reason"], "debt_capped")
		expectEq(t, ref+" last release quantity", last0.Detail["quantity"], qty(t, "2.107438016528925619"))
	}
	if eventIndex(r, "LiquidationFilled", "s1") > eventIndex(r, "LiquidationFilled", "s2") {
		t.Error("s2 filled before s1")
	}

	// Fees and expiry as usual.
	exp := firstEvent(t, r, "CommitmentExpired", "c-a")
	expectEq(t, "c-a consumed", exp.Detail["consumed_quantity"], qty(t, "55.785123966942148762")) // 2 x 27.892561983471074381
	expectEq(t, "c-a expired", exp.Detail["expired_quantity"], qty(t, "44.214876033057851238"))
	expectEq(t, "prov-a fees", provider(t, r, "prov-a").AccruedFees, money(t, "10"))
	expectEq(t, "prov-a total", provider(t, r, "prov-a").Total, money(t, "95238.18182")) // 100000 - 2 x 2380.90909
	expectEq(t, "prov-b total", provider(t, r, "prov-b").Total, money(t, "100000"))
}
