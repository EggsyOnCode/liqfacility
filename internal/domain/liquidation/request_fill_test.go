package liquidation_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_LIQ_05_CommitmentFillGoesThroughSettlingNotFilled(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 4, "10")
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "6", "95"), commitLeg(t, "req-1", "fill-b", "4", "90"))
	child, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	if child != nil {
		t.Fatal("no child for a full commitment fill")
	}
	wantState(t, r, shared.RequestStateSettling)
	wantNames(t, evs, events.NameLiquidationSettling)
	checkMeta(t, evs, "req-1", t0)
	e := one[events.LiquidationSettling](t, evs)
	if e.RequestID != "req-1" || e.VenueID != "venue-1" || e.PositionID != r.Position() || !e.Asset.Equal(mustAsset(t)) {
		t.Fatalf("%+v", e)
	}
	if !e.ReferencePrice.Equal(px(t, "100")) || e.MaxDiscount.Value() != 1500 {
		t.Fatalf("reference/max discount: %+v", e)
	}
	if e.Underwater || !e.ExpectedShortfall.IsZero() || e.DebtCapped || !e.UnsoldQuantity.IsZero() || len(e.DroppedFillIDs) != 0 {
		t.Fatalf("healthy uncapped fill flags wrong: %+v", e)
	}
	if len(e.Legs) != 2 || e.Legs[0].FillID != "fill-a" || e.Legs[1].FillID != "fill-b" {
		t.Fatalf("legs: %+v", e.Legs)
	}
	if got := r.Legs(); len(got) != 2 {
		t.Fatalf("Legs() = %+v", got)
	}
	wantQty(t, r.Quantity(), "10")
	// D-61: first attempt due at the decision instant, zero attempts.
	for _, f := range []shared.FillID{"fill-a", "fill-b"} {
		la, ok := r.LegAttempt(f)
		if !ok || la.State != liquidation.LegStatePending || la.Attempts != 0 || !la.NextAttemptAt.Equal(t0) {
			t.Fatalf("leg %s attempt state: %+v ok=%v", f, la, ok)
		}
	}
	if len(r.Slices()) != 0 && r.State() != shared.RequestStateSettling {
		t.Fatal("unexpected slices")
	}
}

func TestD23_FilledOnlyOnReceiptAndOnlyAfterEveryLeg(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	now := t0.Add(2 * time.Second)
	child, evs, err := r.RecordSettled(receipt(t, "fill-a", "570", "0", now), closed, now)
	if err != nil || child != nil || len(evs) != 0 {
		t.Fatalf("first receipt: child=%v evs=%v err=%v", child, names(evs), err)
	}
	wantState(t, r, shared.RequestStateSettling)
	la, _ := r.LegAttempt("fill-a")
	if la.State != liquidation.LegStateSettled || la.Attempts != 1 {
		t.Fatalf("%+v", la)
	}
	now = now.Add(time.Second)
	child, evs, err = r.RecordSettled(receipt(t, "fill-b", "360", "0", now), closed, now)
	if err != nil || child != nil {
		t.Fatalf("child=%v err=%v", child, err)
	}
	wantState(t, r, shared.RequestStateFilled)
	wantNames(t, evs, events.NameLiquidationFilled)
	checkMeta(t, evs, "req-1", now)
	f := one[events.LiquidationFilled](t, evs)
	if len(f.Legs) != 2 || !f.Proceeds.Equal(usd(t, "930")) || !f.Shortfall.IsZero() || f.RequestID != "req-1" || f.VenueID != "venue-1" {
		t.Fatalf("%+v", f)
	}
	if !r.Proceeds().Equal(usd(t, "930")) || !r.Shortfall().IsZero() {
		t.Fatalf("proceeds=%s shortfall=%s", r.Proceeds(), r.Shortfall())
	}
	// Recording the same leg again is rejected; no double settlement.
	_, _, err = r.RecordSettled(receipt(t, "fill-b", "360", "0", now), closed, now)
	wantIs(t, err, shared.ErrInvalidTransition)
}

func TestD23_AuctionFillEndsInAuctionedWithAuctionID(t *testing.T) {
	defer guard(t)
	r, _ := settlingAuctionReq(t, "req-1")
	if id, ok := r.AuctionID(); !ok || id != "auc-1" {
		t.Fatalf("auction id %v %v", id, ok)
	}
	_, _, _ = r.RecordSettled(receipt(t, "fill-a", "570", "0", t0), closed, t0)
	_, evs, err := r.RecordSettled(receipt(t, "fill-b", "380", "0", t0), closed, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateAuctioned)
	wantNames(t, evs, events.NameLiquidationAuctioned)
	a := one[events.LiquidationAuctioned](t, evs)
	if a.AuctionID != "auc-1" || len(a.Legs) != 2 || !a.Proceeds.Equal(usd(t, "950")) {
		t.Fatalf("%+v", a)
	}
}

func TestD53_ShortfallIsSumOfLegBadDebtOnFilledAndAuctioned(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	_, _, _ = r.RecordSettled(receipt(t, "fill-a", "570", "10", t0), closed, t0)
	_, evs, _ := r.RecordSettled(receipt(t, "fill-b", "360", "2.5", t0), closed, t0)
	f := one[events.LiquidationFilled](t, evs)
	if !f.Shortfall.Equal(usd(t, "12.5")) || !r.Shortfall().Equal(usd(t, "12.5")) {
		t.Fatalf("shortfall = %s / %s", f.Shortfall, r.Shortfall())
	}
	a, _ := settlingAuctionReq(t, "req-2")
	_, _, _ = a.RecordSettled(receipt(t, "fill-a", "570", "7", t0), closed, t0)
	_, evs, _ = a.RecordSettled(receipt(t, "fill-b", "380", "3", t0), closed, t0)
	au := one[events.LiquidationAuctioned](t, evs)
	if !au.Shortfall.Equal(usd(t, "10")) {
		t.Fatalf("auction shortfall = %s", au.Shortfall)
	}
}

func TestD23_RecordSettledRejectsUnknownFillAndBadAmounts(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	_, _, err := r.RecordSettled(receipt(t, "fill-zzz", "1", "0", t0), closed, t0)
	wantIs(t, err, shared.ErrNotFound)
	_, _, err = r.RecordSettled(liquidation.LegReceipt{FillID: "fill-a", SettledAt: t0}, closed, t0)
	wantIs(t, err, shared.ErrInvalidValue)
	_, _, err = r.RecordFailed("fill-zzz", "x", liquidation.RetryPolicy{}, closed, t0)
	wantIs(t, err, shared.ErrNotFound)
	_, _, err = r.RecordFailed("fill-a", "x", liquidation.RetryPolicy{MaxRetries: -1}, closed, t0)
	wantIs(t, err, shared.ErrInvalidValue)
	la, _ := r.LegAttempt("fill-a")
	if la.Attempts != 0 || la.State != liquidation.LegStatePending {
		t.Fatalf("failed calls must not change leg state: %+v", la)
	}
}

func TestFR_LIQ_05_StaleObservationRejectedStaysReserved(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "10", "95"))
	d.Observation.ObservedAt = t0.Add(-61 * time.Second)
	child, evs, err := r.DecideFill(d, t0)
	wantIs(t, err, shared.ErrStalePrice)
	if child != nil || len(evs) != 0 {
		t.Fatal("stale decision must raise nothing")
	}
	wantState(t, r, shared.RequestStateReserved)
	// A fresh price afterwards works: it stays Reserved until fresh.
	d.Observation.ObservedAt = t0.Add(-60 * time.Second) // exactly at the limit is fresh
	if _, _, err := r.DecideFill(d, t0); err != nil {
		t.Fatalf("exactly-at-limit observation must be fresh: %v", err)
	}
	wantState(t, r, shared.RequestStateSettling)
}

func TestFR_LIQ_05_StalenessPredicate(t *testing.T) {
	defer guard(t)
	lim := 60 * time.Second
	if err := liquidation.CheckPriceFresh(t0.Add(-30*time.Second), t0, lim); err != nil {
		t.Fatal(err)
	}
	if err := liquidation.CheckPriceFresh(t0.Add(-60*time.Second), t0, lim); err != nil {
		t.Fatalf("age == limit is fresh: %v", err)
	}
	wantIs(t, liquidation.CheckPriceFresh(t0.Add(-60*time.Second-time.Nanosecond), t0, lim), shared.ErrStalePrice)
	if err := liquidation.CheckPriceFresh(t0.Add(time.Second), t0, lim); err != nil {
		t.Fatalf("an observation after now is fresh: %v", err)
	}
	wantIs(t, liquidation.CheckPriceFresh(time.Time{}, t0, lim), shared.ErrInvalidValue)
	wantIs(t, liquidation.CheckPriceFresh(t0, t0, 0), shared.ErrInvalidValue)
	wantIs(t, liquidation.CheckPriceFresh(t0, t0, -time.Second), shared.ErrInvalidValue)
}

func TestFR_LIQ_05_DiscountAboveMaximumRejectedForCommitmentFill(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10") // max discount 1500
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "10", "84.9"))
	_, evs, err := r.DecideFill(d, t0)
	wantIs(t, err, liquidation.ErrDiscountExceedsMaximum)
	wantIs(t, err, shared.ErrInvalidValue)
	if len(evs) != 0 {
		t.Fatal("no events on a rejected decision")
	}
	wantState(t, r, shared.RequestStateReserved)
	// Exactly at the maximum (85.0 = 15% off) is allowed.
	d = decision(t, "", commitLeg(t, "req-1", "fill-a", "10", "85"))
	d.Health.LTVBasisPoints = 5000
	if _, _, err := r.DecideFill(d, t0); err != nil {
		t.Fatalf("discount == max is within the maximum: %v", err)
	}
}

func TestI6_FillDecisionInOpenPhaseIsRejected(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "10", "95"))
	d.Phase = open
	_, _, err := r.DecideFill(d, t0)
	wantIs(t, err, shared.ErrMarketOpen)
	wantState(t, r, shared.RequestStateReserved)
}

func TestD23_DecideFillValidatesDecisionShape(t *testing.T) {
	defer guard(t)
	mk := func() *liquidation.Request { r, _ := reservedReq(t, "req-1", 1, "10"); return r }
	good := func() liquidation.FillDecision {
		return decision(t, "", commitLeg(t, "req-1", "fill-a", "6", "95"), commitLeg(t, "req-1", "fill-b", "4", "95"))
	}
	cases := map[string]func(d *liquidation.FillDecision){
		"no legs":           func(d *liquidation.FillDecision) { d.Legs = nil },
		"quantity short":    func(d *liquidation.FillDecision) { d.Legs = d.Legs[:1] },
		"quantity over":     func(d *liquidation.FillDecision) { d.Legs[1] = commitLeg(t, "req-1", "fill-b", "5", "95") },
		"duplicate fill id": func(d *liquidation.FillDecision) { d.Legs[1].FillID = "fill-a" },
		"empty fill id":     func(d *liquidation.FillDecision) { d.Legs[1].FillID = "" },
		"foreign request":   func(d *liquidation.FillDecision) { d.Legs[1].RequestID = "other" },
		"zero leg":          func(d *liquidation.FillDecision) { d.Legs[1].Quantity = shared.ZeroQuantity() },
		"no reservation id": func(d *liquidation.FillDecision) { d.Legs[1].ReservationID = "" },
		"zero price":        func(d *liquidation.FillDecision) { d.Legs[1].Price = shared.Price{} },
		"bad reference":     func(d *liquidation.FillDecision) { d.Observation.Price = shared.Price{} },
		"zero observed at":  func(d *liquidation.FillDecision) { d.Observation.ObservedAt = time.Time{} },
		"zero staleness":    func(d *liquidation.FillDecision) { d.StalenessLimit = 0 },
		"zero debt":         func(d *liquidation.FillDecision) { d.Health.Debt = usd(t, "0") },
		"invalid debt":      func(d *liquidation.FillDecision) { d.Health.Debt = shared.Money{} },
		"negative ltv":      func(d *liquidation.FillDecision) { d.Health.LTVBasisPoints = -1 },
		"unknown phase":     func(d *liquidation.FillDecision) { d.Phase = "x" },
	}
	for name, mutate := range cases {
		r := mk()
		d := good()
		mutate(&d)
		child, evs, err := r.DecideFill(d, t0)
		if err == nil || child != nil || len(evs) != 0 {
			t.Fatalf("%s: want rejection, got child=%v evs=%v err=%v", name, child, names(evs), err)
		}
		wantIs(t, err, shared.ErrInvalidValue)
		wantState(t, r, shared.RequestStateReserved)
	}
}

func TestD23_DecideFillWrongStateOrAuctionMismatch(t *testing.T) {
	defer guard(t)
	q, _ := queuedReq(t, "req-1", 1, "10")
	_, _, err := q.DecideFill(decision(t, "", commitLeg(t, "req-1", "fill-a", "10", "95")), t0)
	wantIs(t, err, shared.ErrInvalidTransition)
	p, _ := newReq(t, "req-2", 1, "10")
	_, _, err = p.DecideFill(decision(t, "", commitLeg(t, "req-2", "fill-a", "10", "95")), t0)
	wantIs(t, err, shared.ErrInvalidTransition)
	// A commitment decision (no auction ID) for an InAuction request, and an auction decision for a Reserved one.
	a, _ := inAuctionReq(t, "req-3", 1, "10")
	_, _, err = a.DecideFill(decision(t, "", commitLeg(t, "req-3", "fill-a", "10", "95")), t0)
	wantIs(t, err, shared.ErrInvalidTransition)
	rs, _ := reservedReq(t, "req-4", 1, "10")
	_, _, err = rs.DecideFill(decision(t, "auc-1", auctionLeg(t, "req-4", "fill-a", "10", "95")), t0)
	wantIs(t, err, shared.ErrInvalidTransition)
	// An auction decision naming another auction.
	_, _, err = a.DecideFill(decision(t, "auc-OTHER", auctionLeg(t, "req-3", "fill-a", "10", "95")), t0)
	wantIs(t, err, shared.ErrInvalidTransition)
	wantState(t, a, shared.RequestStateInAuction)
	// A settling request cannot be decided twice.
	s, _ := settlingReq(t, "req-5")
	_, _, err = s.DecideFill(decision(t, "", commitLeg(t, "req-5", "fill-c", "10", "95")), t0)
	wantIs(t, err, shared.ErrInvalidTransition)
}

func TestD27_CheckFillHealthAllowedIffDiscountBelowOneMinusLTV(t *testing.T) {
	defer guard(t)
	ref := px(t, "100")
	leg := func(p string) []events.FillLeg { return []events.FillLeg{auctionLeg(t, "r", "f", "1", p)} }
	cases := []struct {
		name       string
		price      string
		ltv        int64
		allowed    bool
		underwater bool
	}{
		{"discount 10% ltv 80%: 10% < 20%", "90", 8000, true, false},
		{"discount 20% ltv 80%: equality refused", "80", 8000, false, false},
		{"discount 20.0001% ltv 80%", "79.9999", 8000, false, false},
		{"discount 19.9999% ltv 80%", "80.0001", 8000, true, false},
		{"no discount ltv 99.99%", "100", 9999, true, false},
		{"ltv 99.99% discount 0.01% equality", "99.99", 9999, false, false},
		{"ltv 0", "1", 0, true, false},
		{"ltv exactly 1 is underwater and allowed", "50", 10000, true, true},
		{"ltv 1.2 underwater allowed at any discount", "10", 12000, true, true},
		{"price above reference, healthy", "101", 9000, true, false},
	}
	for _, c := range cases {
		v, err := liquidation.CheckFillHealth(ref, leg(c.price), c.ltv)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if v.Allowed != c.allowed || v.Underwater != c.underwater {
			t.Fatalf("%s: got %+v, want allowed=%v underwater=%v", c.name, v, c.allowed, c.underwater)
		}
	}
}

func TestD59_CheckFillHealthEvaluatedOnHighestLegDiscount(t *testing.T) {
	defer guard(t)
	ref := px(t, "100")
	legs := []events.FillLeg{auctionLeg(t, "r", "f1", "5", "95"), auctionLeg(t, "r", "f2", "5", "70"), auctionLeg(t, "r", "f3", "5", "99")}
	v, _ := liquidation.CheckFillHealth(ref, legs, 8000) // 30% leg breaches 20%
	if v.Allowed {
		t.Fatal("any leg at or above 1 - LTV refuses the whole fill")
	}
	v, _ = liquidation.CheckFillHealth(ref, legs[:1], 8000)
	if !v.Allowed {
		t.Fatal("the 5% leg alone is fine")
	}
}

func TestD27_CheckFillHealthRejectsBadInput(t *testing.T) {
	defer guard(t)
	leg := []events.FillLeg{auctionLeg(t, "r", "f", "1", "90")}
	_, err := liquidation.CheckFillHealth(px(t, "100"), nil, 8000)
	wantIs(t, err, shared.ErrInvalidValue)
	_, err = liquidation.CheckFillHealth(shared.Price{}, leg, 8000)
	wantIs(t, err, shared.ErrInvalidValue)
	_, err = liquidation.CheckFillHealth(px(t, "100"), leg, -1)
	wantIs(t, err, shared.ErrInvalidValue)
}

func TestD27_UnderwaterFillAllowedAndExpectedShortfallRecorded(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "10", "90")) // proceeds 900
	d.Health = liquidation.PositionHealth{LTVBasisPoints: 11000, Debt: usd(t, "1000")}
	_, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateSettling)
	e := one[events.LiquidationSettling](t, evs)
	if !e.Underwater || !e.ExpectedShortfall.Equal(usd(t, "100")) || e.DebtCapped {
		t.Fatalf("underwater flags: %+v", e)
	}
}

func TestD27_HealthyFillHasZeroExpectedShortfallEvenWithDebtAboveProceeds(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "10", "90"))
	d.Health = liquidation.PositionHealth{LTVBasisPoints: 7000, Debt: usd(t, "5000")}
	_, evs, _ := r.DecideFill(d, t0)
	e := one[events.LiquidationSettling](t, evs)
	if e.Underwater || !e.ExpectedShortfall.IsZero() {
		t.Fatalf("%+v", e)
	}
}

func TestD59_RefusedFillRaisesFillRefusedAndRequeuesReservedAtHead(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 6, "10")
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "6", "95"), commitLeg(t, "req-1", "fill-b", "4", "90"))
	d.Health.LTVBasisPoints = 9000 // 1-LTV = 10%; leg b discount is exactly 10%: refused
	now := t0.Add(time.Second)
	child, evs, err := r.DecideFill(d, now)
	if err != nil {
		t.Fatalf("a refusal is an outcome, not an error: %v", err)
	}
	if child != nil {
		t.Fatal("refusal creates no child")
	}
	wantState(t, r, shared.RequestStateQueued)
	wantNames(t, evs, events.NameFillRefused, events.NameLiquidationQueued)
	checkMeta(t, evs, "req-1", now)
	fr := one[events.FillRefused](t, evs)
	if fr.RequestID != "req-1" || fr.AuctionID != "" || !fr.ReferencePrice.Equal(px(t, "100")) || len(fr.RefusedLegs) != 2 ||
		len(fr.RefusedFillIDs) != 2 || fr.RefusedFillIDs[0] != "fill-a" || fr.RefusedFillIDs[1] != "fill-b" {
		t.Fatalf("%+v", fr)
	}
	wantQty(t, fr.RefusedQuantity, "10")
	q := one[events.LiquidationQueued](t, evs)
	if q.Reason != events.QueueReasonFillRefused || q.Sequence.Value() != 6 || q.RequestID != "req-1" || !q.Reason.IsHead() {
		t.Fatalf("%+v", q)
	}
	wantQty(t, q.Quantity, "10")
	wantQty(t, r.Quantity(), "10")
	if at, ok := r.RefusedAt(); !ok || !at.Equal(now) {
		t.Fatalf("RefusedAt = %v %v", at, ok)
	}
	if len(r.Slices()) != 0 {
		t.Fatal("refused reservation slices are released by Capacity; the request holds none")
	}
}

func TestD59_RefusedAuctionFillReturnsInAuctionRequestToQueue(t *testing.T) {
	defer guard(t)
	r, _ := inAuctionReq(t, "req-1", 2, "10")
	d := decision(t, "auc-1", auctionLeg(t, "req-1", "fill-a", "6", "70"), auctionLeg(t, "req-1", "fill-b", "4", "70"))
	_, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateQueued)
	wantNames(t, evs, events.NameFillRefused, events.NameLiquidationQueued)
	fr := one[events.FillRefused](t, evs)
	if fr.AuctionID != "auc-1" {
		t.Fatalf("auction id on refusal: %+v", fr)
	}
	// An auction refusal queues the request whole, including the unfilled part.
	wantQty(t, r.Quantity(), "10")
}

func TestD59_RefusedPartialAuctionFillRequeuesWholeRequestWithoutChild(t *testing.T) {
	defer guard(t)
	r, _ := inAuctionReq(t, "req-1", 2, "10")
	d := decision(t, "auc-1", auctionLeg(t, "req-1", "fill-a", "6", "70"))
	child, evs, err := r.DecideFill(d, t0)
	if err != nil || child != nil {
		t.Fatalf("child=%v err=%v", child, err)
	}
	wantNames(t, evs, events.NameFillRefused, events.NameLiquidationQueued)
	wantQty(t, r.Quantity(), "10")
}

func TestD59_NoRetryBeforePriceObservedAfterRefusal(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "10", "70"))
	_, _, err := r.DecideFill(d, t0)
	if err != nil || r.State() != shared.RequestStateQueued {
		t.Fatalf("setup refusal failed: %v %s", err, r.State())
	}
	// Capacity again reserves (new slice), same tick.
	if _, _, err := r.Reserve([]events.ReservationSlice{slice(t, "res-2", "c1", "10", 500)}, closed, t0); err != nil {
		t.Fatal(err)
	}
	// Price observed at or before the refusal instant: rejected as stale, whatever the age.
	retry := decision(t, "", commitLeg(t, "req-1", "fill-b", "10", "95"))
	retry.Observation.ObservedAt = t0
	_, _, err = r.DecideFill(retry, t0)
	wantIs(t, err, shared.ErrStalePrice)
	wantState(t, r, shared.RequestStateReserved)
	// Strictly later observation is accepted.
	retry.Observation.ObservedAt = t0.Add(time.Nanosecond)
	_, _, err = r.DecideFill(retry, t0.Add(time.Second))
	if err != nil {
		t.Fatalf("observation after the refusal must be accepted: %v", err)
	}
	wantState(t, r, shared.RequestStateSettling)
}

func TestD28_DebtCapTrimsLastLegAndReportsUnsold(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "6", "95"), commitLeg(t, "req-1", "fill-b", "4", "90"))
	d.Health.Debt = usd(t, "700") // leg a pays 570, leaving 130 for leg b
	child, evs, err := r.DecideFill(d, t0)
	if err != nil || child != nil {
		t.Fatalf("child=%v err=%v", child, err)
	}
	wantState(t, r, shared.RequestStateSettling)
	wantNames(t, evs, events.NameLiquidationSettling) // no child, nothing requeued (D-59)
	e := one[events.LiquidationSettling](t, evs)
	if !e.DebtCapped || len(e.Legs) != 2 || len(e.DroppedFillIDs) != 0 {
		t.Fatalf("%+v", e)
	}
	wantQty(t, e.Legs[0].Quantity, "6")
	trimmed, _ := shared.QuantityForMoney(usd(t, "130"), px(t, "90"), shared.RoundDown)
	if !e.Legs[1].Quantity.Equal(trimmed) || e.Legs[1].FillID != "fill-b" {
		t.Fatalf("trimmed leg = %s, want %s", e.Legs[1].Quantity, trimmed)
	}
	sum, _ := qty(t, "6").Add(trimmed)
	unsold, _ := qty(t, "10").Sub(sum)
	if !e.UnsoldQuantity.Equal(unsold) {
		t.Fatalf("unsold = %s, want %s", e.UnsoldQuantity, unsold)
	}
	if !r.Quantity().Equal(sum) {
		t.Fatalf("request quantity must become the legs' sum: %s vs %s", r.Quantity(), sum)
	}
	paid := usd(t, "0")
	for _, l := range e.Legs {
		n, _ := shared.Notional(l.Quantity, l.Price, shared.RoundDown)
		paid, _ = paid.Add(n)
	}
	if paid.Cmp(usd(t, "700")) > 0 {
		t.Fatalf("USDC paid %s exceeds the debt", paid)
	}
}

func TestD28_DebtCapDropsLegsWithNothingLeftCommitment(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "6", "95"), commitLeg(t, "req-1", "fill-b", "4", "90"))
	d.Health.Debt = usd(t, "570") // exactly leg a
	_, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	e := one[events.LiquidationSettling](t, evs)
	if !e.DebtCapped || len(e.Legs) != 1 || e.Legs[0].FillID != "fill-a" {
		t.Fatalf("%+v", e)
	}
	wantQty(t, e.UnsoldQuantity, "4")
	wantQty(t, r.Quantity(), "6")
	if _, ok := r.LegAttempt("fill-b"); ok {
		t.Fatal("a dropped leg is not a leg of the request")
	}
}

func TestD59_DebtCapDroppedAuctionLegsAreListed(t *testing.T) {
	defer guard(t)
	r, _ := inAuctionReq(t, "req-1", 1, "10")
	d := decision(t, "auc-1", auctionLeg(t, "req-1", "fill-a", "6", "95"), auctionLeg(t, "req-1", "fill-b", "2", "95"), auctionLeg(t, "req-1", "fill-c", "2", "95"))
	d.Health.Debt = usd(t, "570")
	child, evs, err := r.DecideFill(d, t0)
	if err != nil || child != nil {
		t.Fatalf("child=%v err=%v", child, err)
	}
	e := one[events.LiquidationSettling](t, evs)
	if !e.DebtCapped || len(e.Legs) != 1 || len(e.DroppedFillIDs) != 2 || e.DroppedFillIDs[0] != "fill-b" || e.DroppedFillIDs[1] != "fill-c" {
		t.Fatalf("%+v", e)
	}
	wantQty(t, e.UnsoldQuantity, "4")
}

func TestD28_DebtExactlyEqualToProceedsIsNotCapped(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := decision(t, "", commitLeg(t, "req-1", "fill-a", "6", "95"), commitLeg(t, "req-1", "fill-b", "4", "90"))
	d.Health.Debt = usd(t, "930")
	_, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	e := one[events.LiquidationSettling](t, evs)
	if e.DebtCapped || !e.UnsoldQuantity.IsZero() || len(e.Legs) != 2 {
		t.Fatalf("%+v", e)
	}
}

func TestD49_PartialAuctionFillSplitsUnfilledRemainderToChildAtHead(t *testing.T) {
	defer guard(t)
	r, _ := inAuctionReq(t, "req-1", 11, "10")
	d := decision(t, "auc-1", auctionLeg(t, "req-1", "fill-a", "7", "95"))
	child, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	if child == nil {
		t.Fatal("partial auction fill must return the child")
	}
	wantNames(t, evs, events.NameLiquidationSplit, events.NameLiquidationQueued, events.NameLiquidationSettling)
	sp := one[events.LiquidationSplit](t, evs)
	if sp.Reason != events.SplitReasonPartialAuctionFill || sp.ParentRequestID != "req-1" || sp.ChildRequestID != child.ID() || sp.Sequence.Value() != 11 {
		t.Fatalf("%+v", sp)
	}
	wantQty(t, sp.ParentQuantity, "7")
	wantQty(t, sp.ChildQuantity, "3")
	q := one[events.LiquidationQueued](t, evs)
	if q.RequestID != child.ID() || q.Reason != events.QueueReasonAuctionUnfilled || q.Sequence.Value() != 11 {
		t.Fatalf("%+v", q)
	}
	wantState(t, r, shared.RequestStateSettling)
	wantQty(t, r.Quantity(), "7")
	wantState(t, child, shared.RequestStateQueued)
	wantQty(t, child.Quantity(), "3")
	if pid, ok := child.ParentID(); !ok || pid != "req-1" || child.Sequence() != r.Sequence() {
		t.Fatal("child lineage/sequence wrong")
	}
	checkMeta(t, evs, "req-1", t0)
}

func TestD49_PartialAuctionFillWithDebtCapKeepsRemainderChildAndCapsLegs(t *testing.T) {
	defer guard(t)
	r, _ := inAuctionReq(t, "req-1", 1, "10")
	d := decision(t, "auc-1", auctionLeg(t, "req-1", "fill-a", "6", "95"), auctionLeg(t, "req-1", "fill-b", "2", "95"))
	d.Health.Debt = usd(t, "570")
	child, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantQty(t, child.Quantity(), "2") // unfilled auction remainder: 10 - 8
	e := one[events.LiquidationSettling](t, evs)
	wantQty(t, e.UnsoldQuantity, "2") // debt-capped part, not requeued
	wantQty(t, r.Quantity(), "6")
	if len(e.DroppedFillIDs) != 1 || e.DroppedFillIDs[0] != "fill-b" {
		t.Fatalf("%+v", e)
	}
}

func TestD49_AuctionLegsMayNotExceedRequestQuantity(t *testing.T) {
	defer guard(t)
	r, _ := inAuctionReq(t, "req-1", 1, "10")
	_, _, err := r.DecideFill(decision(t, "auc-1", auctionLeg(t, "req-1", "fill-a", "10.5", "95")), t0)
	wantIs(t, err, shared.ErrInvalidValue)
	wantState(t, r, shared.RequestStateInAuction)
}

func TestD49_RequestFilledBySeveralProvidersHasSeveralLegs(t *testing.T) {
	defer guard(t)
	r, _ := settlingAuctionReq(t, "req-1")
	got := r.Legs()
	if len(got) != 2 || got[0].FillID != "fill-a" || got[1].FillID != "fill-b" {
		t.Fatalf("%+v", got)
	}
}
