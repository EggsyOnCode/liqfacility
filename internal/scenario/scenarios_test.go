package scenario_test

import (
	"net/http"
	"testing"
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
		expectEq(t, ref+" quantity", q.Quantity, qty(t, "30"))
		expectEq(t, ref+" filled", q.Filled, qty(t, "30"))
		expectEq(t, ref+" shortfall", q.Shortfall, money(t, "0"))
		// 92 x (10000 - 300) / 10000 = 89.24, all drawn from the lowest discount (I4, FR-COM-06).
		fills := fillsOf(r, ref)
		if len(fills) != 1 {
			t.Fatalf("%s: %d fills, want 1", ref, len(fills))
		}
		f := fills[0]
		expectEq(t, ref+" fill source", string(f.Source), "commitment")
		expectEq(t, ref+" fill provider", f.Provider, "prov-a")
		expectEq(t, ref+" fill quantity", f.Quantity, qty(t, "30"))
		expectEq(t, ref+" fill price", f.Price, price(t, "89.24"))
		expectTime(t, ref+" fill", f.At, "2026-02-07T12:05:00Z")
		filled := firstEvent(t, r, "LiquidationFilled", ref)
		expectEq(t, ref+" proceeds", filled.Detail["proceeds"], money(t, "2677.2"))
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

	// Capacity left over expires; the commitment that was never touched expires whole.
	a := firstEvent(t, r, "CommitmentExpired", "c-a")
	expectEq(t, "c-a consumed", a.Detail["consumed_quantity"], qty(t, "90"))
	expectEq(t, "c-a expired", a.Detail["expired_quantity"], qty(t, "10"))
	b := firstEvent(t, r, "CommitmentExpired", "c-b")
	expectEq(t, "c-b consumed", b.Detail["consumed_quantity"], qty(t, "0"))
	expectEq(t, "c-b expired", b.Detail["expired_quantity"], qty(t, "100"))
	noEvents(t, r, "CommitmentExhausted")

	// I7: provider A paid 3 x 2677.2 to the venue; fees accrue to both providers.
	pa, pb := provider(t, r, "prov-a"), provider(t, r, "prov-b")
	expectEq(t, "prov-a total", pa.Total, money(t, "91968.4"))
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

// srs 9.4 scenario 3: -20% on one stock; commitments exhausted; queue clears in
// the Sunday 20:00 auction.
func TestScenario_03_SevereShock(t *testing.T) {
	r := runScenario(t, "03_severe_shock")
	checkCommon(t, r, "03_severe_shock")

	requireStates(t, r, map[string]string{
		"s1": "filled", "s2": "filled", "s3": "filled", "s4": "filled", "s4/c1": "auctioned", "s5": "auctioned",
	})
	expectEq(t, "requests", len(r.Requests), 6)
	expectEq(t, "s4 quantity (the reserved part)", request(t, r, "s4").Quantity, qty(t, "20"))
	expectEq(t, "s4/c1 quantity (the remainder)", request(t, r, "s4/c1").Quantity, qty(t, "40"))
	expectEq(t, "s4/c1 filled", request(t, r, "s4/c1").Filled, qty(t, "40"))
	expectEq(t, "s5 filled", request(t, r, "s5").Filled, qty(t, "60"))
	expectEq(t, "s4/c1 keeps the parent's sequence", request(t, r, "s4/c1").Sequence, request(t, r, "s4").Sequence)

	// Commitments are exhausted on Saturday, price priority first (I4): 77.60 is 80 less 300 bp,
	// 76.00 is 80 less 500 bp.
	exA := firstEvent(t, r, "CommitmentExhausted", "c-a")
	exB := firstEvent(t, r, "CommitmentExhausted", "c-b")
	expectTime(t, "c-a exhausted", exA.At, "2026-02-07T12:05:00Z")
	expectTime(t, "c-b exhausted", exB.At, "2026-02-07T12:05:00Z")
	expectEq(t, "CapacityExhausted count", len(events(r, "CapacityExhausted")), 1)
	if eventIndex(r, "CapacityExhausted", "s4") < 0 {
		t.Error("CapacityExhausted is not about s4, the request that did not fit")
	}
	type leg struct{ prov, qty, price string }
	want := map[string][]leg{
		"s1": {{"prov-a", "60", "77.6"}},
		"s2": {{"prov-a", "40", "77.6"}, {"prov-b", "20", "76"}},
		"s3": {{"prov-b", "60", "76"}},
		"s4": {{"prov-b", "20", "76"}},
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
	lastA, firstB := -1, len(r.Fills)
	for i, f := range r.Fills {
		if f.Source == "commitment" && f.Provider == "prov-a" {
			lastA = i
		}
		if f.Source == "commitment" && f.Provider == "prov-b" && i < firstB {
			firstB = i
		}
	}
	if lastA > firstB {
		t.Error("a 500 bp commitment filled before the 300 bp commitment was used up (I4)")
	}

	// The remainder of s4 and all of s5 queue behind each other in FIFO order.
	split := firstEvent(t, r, "LiquidationSplit", "s4")
	expectEq(t, "split child", split.Detail["child"], "s4/c1")
	expectEq(t, "split reason", split.Detail["reason"], "partial_reservation")
	q41 := firstEvent(t, r, "LiquidationQueued", "s4/c1")
	expectEq(t, "s4/c1 queue reason", q41.Detail["reason"], "partial_fill")
	expectEq(t, "s4/c1 queued quantity", q41.Detail["quantity"], qty(t, "40"))
	q5 := firstEvent(t, r, "LiquidationQueued", "s5")
	expectEq(t, "s5 queue reason", q5.Detail["reason"], "queue_busy")
	expectEq(t, "LiquidationQueued count", len(events(r, "LiquidationQueued")), 2)
	if eventIndex(r, "LiquidationQueued", "s4/c1") > eventIndex(r, "LiquidationQueued", "s5") {
		t.Error("s5 queued ahead of the remainder of s4")
	}

	// Queue: two requests from Saturday 12:05 until the Sunday auction clears at 20:15 NY.
	expectEq(t, "peak queue", r.PeakQueue["TSLAx"], 2)
	expectEq(t, "queue 12:05 Sat", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-07T12:05:00Z")), 2)
	expectEq(t, "queue Sun noon", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-08T12:00:00Z")), 2)
	expectEq(t, "queue 01:14 Mon", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T01:14:00Z")), 2)
	expectEq(t, "queue 01:15 Mon", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T01:15:00Z")), 0)
	expectEq(t, "NVDAx peak queue", r.PeakQueue["NVDAx"], 0)

	// The Sunday 20:00 NY auction (Monday 01:00Z) clears the whole queue.
	if len(r.Auctions) != 1 {
		t.Fatalf("%d auctions, want 1 (only TSLAx has a queue)", len(r.Auctions))
	}
	a := r.Auctions[0]
	expectEq(t, "auction asset", a.Asset, "TSLAx")
	expectTime(t, "auction opened", a.OpenedAt, "2026-02-09T01:00:00Z")
	expectTime(t, "auction cleared", a.ClearedAt, "2026-02-09T01:15:00Z")
	expectEq(t, "auction reference price", a.ReferencePrice, price(t, "80"))
	expectEq(t, "auction orders", a.Orders, 2)
	expectEq(t, "auction outcome", a.Outcome, "cleared")
	expectEq(t, "auction executed", a.ExecutedQuantity, qty(t, "100"))
	expectEq(t, "auction unfilled", len(a.Unfilled), 0)
	// Floor 80 x (10000 - 1500) / 10000 = 68; the only bid limits at 75 (I9 and the bid).
	if priceCmp(t, a.ClearingPrice, price(t, "68")) < 0 || priceCmp(t, a.ClearingPrice, price(t, "75")) > 0 {
		t.Errorf("clearing price %s outside [68, 75]", a.ClearingPrice)
	}
	enter4 := eventIndex(r, "LiquidationEnteredAuction", "s4/c1")
	enter5 := eventIndex(r, "LiquidationEnteredAuction", "s5")
	if enter4 < 0 || enter5 < 0 || enter4 > enter5 {
		t.Error("sell orders did not enter the auction in queue order s4/c1, s5")
	}
	for _, c := range []struct{ ref, qty string }{{"s4/c1", "40"}, {"s5", "60"}} {
		fills := fillsOf(r, c.ref)
		if len(fills) != 1 {
			t.Fatalf("%s: %d fills, want 1", c.ref, len(fills))
		}
		expectEq(t, c.ref+" source", string(fills[0].Source), "auction")
		expectEq(t, c.ref+" provider", fills[0].Provider, "liq-1")
		expectEq(t, c.ref+" quantity", fills[0].Quantity, qty(t, c.qty))
		expectEq(t, c.ref+" price (I8)", fills[0].Price, a.ClearingPrice)
		expectTime(t, c.ref+" fill at", fills[0].At, "2026-02-09T01:15:00Z")
	}
	// The bidder's lock is released when the auction clears.
	unlock := firstEvent(t, r, "EscrowUnlocked", "bid-1")
	expectTime(t, "bid unlock", unlock.At, "2026-02-09T01:15:00Z")
	expectEq(t, "bid lock purpose", unlock.Detail["purpose"], "bid")

	// One stock only: NVDAx is never liquidated and its commitment expires unused.
	for _, e := range events(r, "LiquidationRequested") {
		expectEq(t, "requested asset", e.Asset, "TSLAx")
	}
	nv := firstEvent(t, r, "CommitmentExpired", "c-nvda")
	expectEq(t, "c-nvda consumed", nv.Detail["consumed_quantity"], qty(t, "0"))
	expectEq(t, "c-nvda expired", nv.Detail["expired_quantity"], qty(t, "50"))
	expectTime(t, "c-nvda expired at", nv.At, "2026-02-09T14:30:00Z")

	// I7 across the weekend: A paid 4656 + 3104, B paid 1520 + 4560 + 1520, the liquidator 3000 + 4500.
	expectEq(t, "prov-a total", provider(t, r, "prov-a").Total, money(t, "92240"))
	expectEq(t, "prov-b total", provider(t, r, "prov-b").Total, money(t, "92400"))
	expectEq(t, "prov-b fees (two commitments)", provider(t, r, "prov-b").AccruedFees, money(t, "15"))
	expectEq(t, "liq-1 total", provider(t, r, "liq-1").Total, money(t, "42500"))
}

// srs 9.4 scenario 4: the Sunday auction clears only part; the remainder clears
// at the Monday open; any residual returns to the venue.
func TestScenario_04_ThinAuction(t *testing.T) {
	r := runScenario(t, "04_thin_auction")
	checkCommon(t, r, "04_thin_auction")

	requireStates(t, r, map[string]string{
		"s1": "filled", "s2": "filled", "s3": "filled", "s4": "filled",
		"s4/c1": "auctioned", "s5": "auctioned", "s5/c1": "returned_to_venue",
	})
	expectEq(t, "requests", len(r.Requests), 7)
	expectEq(t, "s4/c1 filled", request(t, r, "s4/c1").Filled, qty(t, "40"))
	expectEq(t, "s5 quantity (the part that cleared Monday)", request(t, r, "s5").Quantity, qty(t, "40"))
	expectEq(t, "s5 filled", request(t, r, "s5").Filled, qty(t, "40"))
	expectEq(t, "s5/c1 quantity (the residual)", request(t, r, "s5/c1").Quantity, qty(t, "20"))
	expectEq(t, "s5/c1 filled", request(t, r, "s5/c1").Filled, qty(t, "0"))

	if len(r.Auctions) != 2 {
		t.Fatalf("%d auctions, want the Sunday and the Monday auction", len(r.Auctions))
	}
	sun, mon := r.Auctions[0], r.Auctions[1]
	expectEq(t, "Sunday asset", sun.Asset, "TSLAx")
	expectTime(t, "Sunday opened", sun.OpenedAt, "2026-02-09T01:00:00Z")
	expectTime(t, "Sunday cleared", sun.ClearedAt, "2026-02-09T01:15:00Z")
	expectEq(t, "Sunday reference", sun.ReferencePrice, price(t, "80"))
	expectEq(t, "Sunday orders", sun.Orders, 2)
	expectEq(t, "Sunday outcome", sun.Outcome, "cleared")
	expectEq(t, "Sunday executed (thin demand)", sun.ExecutedQuantity, qty(t, "40"))
	if !equalStrings(sun.Unfilled, []string{"s5"}) {
		t.Errorf("Sunday unfilled = %v, want [s5]", sun.Unfilled)
	}
	if priceCmp(t, sun.ClearingPrice, price(t, "68")) < 0 || priceCmp(t, sun.ClearingPrice, price(t, "75")) > 0 {
		t.Errorf("Sunday clearing price %s outside [68, 75]", sun.ClearingPrice)
	}
	// The official open (78) replaces the 24/7 reference (80) at the regular open.
	expectTime(t, "Monday opened", mon.OpenedAt, "2026-02-09T14:30:00Z")
	expectTime(t, "Monday cleared", mon.ClearedAt, "2026-02-09T14:45:00Z")
	expectEq(t, "Monday reference (the official open)", mon.ReferencePrice, price(t, "78"))
	expectEq(t, "Monday orders", mon.Orders, 1)
	expectEq(t, "Monday outcome", mon.Outcome, "cleared")
	expectEq(t, "Monday executed", mon.ExecutedQuantity, qty(t, "40"))
	if !equalStrings(mon.Unfilled, []string{"s5"}) {
		t.Errorf("Monday unfilled = %v, want [s5] (its remainder)", mon.Unfilled)
	}
	// Floor 78 x 0.85 = 66.30.
	if priceCmp(t, mon.ClearingPrice, price(t, "66.3")) < 0 || priceCmp(t, mon.ClearingPrice, price(t, "75")) > 0 {
		t.Errorf("Monday clearing price %s outside [66.30, 75]", mon.ClearingPrice)
	}

	f41, f5 := fillsOf(r, "s4/c1"), fillsOf(r, "s5")
	if len(f41) != 1 || len(f5) != 1 {
		t.Fatalf("fills: s4/c1 %d, s5 %d, want 1 each", len(f41), len(f5))
	}
	expectEq(t, "s4/c1 price", f41[0].Price, sun.ClearingPrice)
	expectEq(t, "s5 price", f5[0].Price, mon.ClearingPrice)
	expectEq(t, "s4/c1 source", string(f41[0].Source), "auction")
	expectEq(t, "s5 source", string(f5[0].Source), "auction")
	expectTime(t, "s4/c1 fill", f41[0].At, "2026-02-09T01:15:00Z")
	expectTime(t, "s5 fill", f5[0].At, "2026-02-09T14:45:00Z")
	for _, f := range r.Fills {
		if f.Source == "commitment" && !f.At.Equal(at(t, "2026-02-07T12:05:00Z")) {
			t.Errorf("commitment fill at %s, want only Saturday 12:05 (the commitments are used up)", f.At)
		}
	}

	// The unfilled order requeues at the end of the Sunday auction (the phase is Closed)...
	if got := eventsFor(r, "LiquidationQueued", "s5"); len(got) != 2 {
		t.Fatalf("s5 queued %d times, want at submission and after the Sunday auction", len(got))
	}
	sunQueued := eventsFor(r, "LiquidationQueued", "s5")[1]
	expectTime(t, "s5 requeue", sunQueued.At, "2026-02-09T01:15:00Z")
	expectEq(t, "s5 requeue reason", sunQueued.Detail["reason"], "auction_unfilled")
	expectEq(t, "s5 requeued quantity", sunQueued.Detail["quantity"], qty(t, "60"))
	expectEq(t, "queue Sun 20:16 NY", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T01:16:00Z")), 1)
	expectEq(t, "queue before the Monday open", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T14:29:00Z")), 1)
	expectEq(t, "queue 12:05 Sat", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-07T12:05:00Z")), 2)
	expectEq(t, "queue after the Monday auction", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T14:45:00Z")), 0)
	expectEq(t, "peak queue", r.PeakQueue["TSLAx"], 2)

	// ...and the residual of the Monday auction goes back to the venue once the phase is Open (FR-LIQ-11).
	ret := eventsFor(r, "LiquidationReturnedToVenue", "s5/c1")
	expectEq(t, "LiquidationReturnedToVenue count", len(events(r, "LiquidationReturnedToVenue")), 1)
	if len(ret) != 1 {
		t.Fatal("s5/c1 was not returned to the venue")
	}
	expectTime(t, "return", ret[0].At, "2026-02-09T14:45:00Z")
	expectEq(t, "returned quantity", ret[0].Detail["quantity"], qty(t, "20"))
	open := phaseChange(t, r, "TSLAx", "reopening", "open", at(t, "2026-02-09T14:45:00Z"))
	clear := -1
	openIdx := -1
	for i, e := range r.Events {
		if e.Name == "AuctionCleared" && e.At.Equal(mon.ClearedAt) {
			clear = i
		}
		if e.Seq == open.Seq {
			openIdx = i
		}
	}
	retIdx := eventIndex(r, "LiquidationReturnedToVenue", "s5/c1")
	if !(clear >= 0 && clear < openIdx && openIdx < retIdx) {
		t.Errorf("order: AuctionCleared %d, phase to Open %d, return %d; want the return after both", clear, openIdx, retIdx)
	}

	// I7: the liquidator paid 40 x Sunday price and 40 x Monday price.
	expectEq(t, "liq-1 total", provider(t, r, "liq-1").Total, money(t, "44000"))
	expectEq(t, "prov-a total", provider(t, r, "prov-a").Total, money(t, "92240"))
	expectEq(t, "prov-b total", provider(t, r, "prov-b").Total, money(t, "92400"))
}

// srs 9.4 scenario 5: borrowers repay while queued; queue order stays correct.
func TestScenario_05_Cures(t *testing.T) {
	r := runScenario(t, "05_cures")
	checkCommon(t, r, "05_cures")

	requireStates(t, r, map[string]string{
		"s1": "filled", "s2": "auctioned", "s3": "cured", "s4": "cured", "s5": "auctioned",
	})
	expectEq(t, "requests (no splits)", len(r.Requests), 5)
	expectEq(t, "s3 filled", request(t, r, "s3").Filled, qty(t, "0"))
	expectEq(t, "s4 filled", request(t, r, "s4").Filled, qty(t, "0"))
	expectEq(t, "peak queue", r.PeakQueue["TSLAx"], 4)

	// s1 took all 50 of the capacity; s2..s5 queue in submission order.
	f1 := fillsOf(r, "s1")
	if len(f1) != 1 {
		t.Fatalf("s1: %d fills", len(f1))
	}
	expectEq(t, "s1 source", string(f1[0].Source), "commitment")
	expectEq(t, "s1 quantity", f1[0].Quantity, qty(t, "50"))
	expectEq(t, "s1 price", f1[0].Price, price(t, "87.3")) // 90 less 300 bp
	expectEq(t, "queue 12:05 Sat", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-07T12:05:00Z")), 4)
	for i, c := range []struct{ ref, reason string }{{"s2", "no_capacity"}, {"s3", "queue_busy"}, {"s4", "queue_busy"}, {"s5", "queue_busy"}} {
		e := firstEvent(t, r, "LiquidationQueued", c.ref)
		expectEq(t, c.ref+" reason", e.Detail["reason"], c.reason)
		if i > 0 && eventIndex(r, "LiquidationQueued", c.ref) < eventIndex(r, "LiquidationQueued", []string{"s2", "s3", "s4", "s5"}[i-1]) {
			t.Errorf("%s queued before its predecessor", c.ref)
		}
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

	// s3 is repaid while Queued on Saturday: the queue shrinks, the order of the rest is kept.
	c3 := firstEvent(t, r, "LiquidationCured", "s3")
	expectTime(t, "s3 cured", c3.At, "2026-02-07T18:00:00Z")
	expectEq(t, "s3 cured from", c3.Detail["from"], "queued")
	expectEq(t, "queue 17:59 Sat", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-07T17:59:00Z")), 4)
	expectEq(t, "queue 18:00 Sat", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-07T18:00:00Z")), 3)

	// The Sunday auction opens with the remaining three in FIFO order.
	if len(r.Auctions) != 1 {
		t.Fatalf("%d auctions, want 1", len(r.Auctions))
	}
	a := r.Auctions[0]
	expectTime(t, "auction opened", a.OpenedAt, "2026-02-09T01:00:00Z")
	expectTime(t, "auction cleared", a.ClearedAt, "2026-02-09T01:15:00Z")
	expectEq(t, "auction reference", a.ReferencePrice, price(t, "90"))
	expectEq(t, "auction orders (s3 is gone)", a.Orders, 3)
	expectEq(t, "queue 01:00 Mon", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T01:00:00Z")), 3)
	var entered []string
	for _, e := range events(r, "LiquidationEnteredAuction") {
		entered = append(entered, e.Ref)
	}
	if !equalStrings(entered, []string{"s2", "s4", "s5"}) {
		t.Errorf("sell orders entered the auction as %v, want [s2 s4 s5]", entered)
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
	expectEq(t, "auction executed", a.ExecutedQuantity, qty(t, "60"))
	expectEq(t, "auction unfilled", len(a.Unfilled), 0)
	// Floor 90 x 0.85 = 76.50; the bid limits at 80.
	if priceCmp(t, a.ClearingPrice, price(t, "76.5")) < 0 || priceCmp(t, a.ClearingPrice, price(t, "80")) > 0 {
		t.Errorf("clearing price %s outside [76.50, 80]", a.ClearingPrice)
	}
	var auctionFills []string
	for _, f := range r.Fills {
		if f.Source == "auction" {
			auctionFills = append(auctionFills, f.Ref)
			expectEq(t, f.Ref+" auction price", f.Price, a.ClearingPrice)
			expectEq(t, f.Ref+" auction quantity", f.Quantity, qty(t, "30"))
			expectEq(t, f.Ref+" auction provider", f.Provider, "liq-1")
		}
	}
	if !equalStrings(auctionFills, []string{"s2", "s5"}) {
		t.Errorf("auction fills in order %v, want [s2 s5]", auctionFills)
	}
	for _, ref := range []string{"s3", "s4"} {
		if len(fillsOf(r, ref)) != 0 {
			t.Errorf("%s was filled although it was cured", ref)
		}
	}
	expectEq(t, "queue 01:15", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-09T01:15:00Z")), 0)
	noEvents(t, r, "LiquidationReturnedToVenue", "LiquidationSplit", "SettlementFailed", "FillRefused")
	expectEq(t, "liq-1 total", provider(t, r, "liq-1").Total, money(t, "45200"))
	expectEq(t, "prov-a total", provider(t, r, "prov-a").Total, money(t, "95635"))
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
	requireStates(t, r, map[string]string{"h1": "filled", "h2": "filled", "h2/c1": "auctioned", "h3": "returned_to_venue"})
	expectEq(t, "requests", len(r.Requests), 4)
	for _, ref := range []string{"h1", "h2"} {
		if eventIndex(r, "CapacityReserved", ref) < 0 || !(eventIndex(r, "CapacityReserved", ref) < eventIndex(r, "LiquidationSettling", ref) &&
			eventIndex(r, "LiquidationSettling", ref) < eventIndex(r, "LiquidationFilled", ref)) {
			t.Errorf("%s: CapacityReserved, LiquidationSettling, LiquidationFilled are missing or out of order", ref)
		}
	}
	expectEq(t, "h2 quantity", request(t, r, "h2").Quantity, qty(t, "20"))
	expectEq(t, "h2/c1 quantity", request(t, r, "h2/c1").Quantity, qty(t, "10"))
	// 88 x 0.97 = 85.36.
	for _, c := range []struct{ ref, qty string }{{"h1", "30"}, {"h2", "20"}} {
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
	fa := fillsOf(r, "h2/c1")
	if len(fa) != 1 || fa[0].Source != "auction" || fa[0].Price != a.ClearingPrice || fa[0].Quantity != qty(t, "10") {
		t.Errorf("h2/c1 fills = %+v, want one auction fill of 10 at the clearing price", fa)
	}
	ret := firstEvent(t, r, "LiquidationReturnedToVenue", "h3")
	expectTime(t, "h3 returned", ret.At, "2026-02-10T15:45:00Z")
	expectEq(t, "LiquidationReturnedToVenue count", len(events(r, "LiquidationReturnedToVenue")), 1)
	openChange := phaseChange(t, r, "TSLAx", "reopening", "open", at(t, "2026-02-10T15:45:00Z"))
	if r.Events[eventIndex(r, "LiquidationReturnedToVenue", "h3")].Seq < openChange.Seq {
		t.Error("h3 was returned before the phase became Open")
	}
	expectEq(t, "queue 15:45", queueSizeAt(t, r, "TSLAx", at(t, "2026-02-10T15:45:00Z")), 0)

	expectEq(t, "liq-1 total", provider(t, r, "liq-1").Total, money(t, "49150"))
	expectEq(t, "prov-a total", provider(t, r, "prov-a").Total, money(t, "95732"))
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
	requireStates(t, r, map[string]string{"s1": "filled", "s2": "filled"})
	expectEq(t, "requests", len(r.Requests), 2)
	for _, ref := range []string{"s1", "s2"} {
		fills := fillsOf(r, ref)
		if len(fills) != 1 {
			t.Fatalf("%s: %d fills", ref, len(fills))
		}
		expectEq(t, ref+" source", string(fills[0].Source), "commitment")
		expectEq(t, ref+" provider", fills[0].Provider, "prov-a")
		expectEq(t, ref+" quantity", fills[0].Quantity, qty(t, "30"))
		expectEq(t, ref+" price", fills[0].Price, price(t, "85.36"))
		expectTime(t, ref+" fill", fills[0].At, "2026-02-07T12:50:00Z")
	}
	if eventIndex(r, "LiquidationFilled", "s1") > eventIndex(r, "LiquidationFilled", "s2") {
		t.Error("s2 filled before s1")
	}

	// Fees and expiry as usual.
	exp := firstEvent(t, r, "CommitmentExpired", "c-a")
	expectEq(t, "c-a consumed", exp.Detail["consumed_quantity"], qty(t, "60"))
	expectEq(t, "c-a expired", exp.Detail["expired_quantity"], qty(t, "40"))
	expectEq(t, "prov-a fees", provider(t, r, "prov-a").AccruedFees, money(t, "10"))
	expectEq(t, "prov-a total", provider(t, r, "prov-a").Total, money(t, "94878.4"))
	expectEq(t, "prov-b total", provider(t, r, "prov-b").Total, money(t, "100000"))
}
