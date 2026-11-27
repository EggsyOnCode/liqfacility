package liquidation_test

import (
	"errors"
	"math/big"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// sizing is the reference sizing: LLTV 75%, buffer 5%, so the target LTV is 70%; underwater from 100%.
func sizing(t testing.TB, collateral string) liquidation.RestoreSizing {
	t.Helper()
	return liquidation.RestoreSizing{Collateral: qty(t, collateral), LLTVBP: 7500, TargetBufferBP: 500, UnderwaterLTVBP: 10000}
}

func restore(t *testing.T, s liquidation.RestoreSizing, debt, ref, fill string) liquidation.Restore {
	t.Helper()
	r, err := liquidation.RestoreQuantity(s, usd(t, debt), px(t, ref), px(t, fill))
	if err != nil {
		t.Fatalf("RestoreQuantity: %v", err)
	}
	return r
}

// ---- FR-LIQ-16: the pure sizing rule ----

func TestFR_LIQ_16_RestoresToLLTVMinusBuffer(t *testing.T) {
	defer guard(t)
	// 80 tokens at reference 80, debt 5000 (LTV 78.1%), fill price 76 (5% discount), target 70%:
	// q = (5000 - 0.7*80*80) / (76 - 0.7*80) = 520 / 20 = 26 tokens. After: debt 3024, collateral 54*80 = 4320 -> 70%.
	r := restore(t, sizing(t, "80"), "5000", "80", "76")
	wantQty(t, r.Quantity, "26")
	if r.Full {
		t.Error("Full = true for a restorable position")
	}
}

func TestFR_LIQ_16_QuantityRoundsUpToTheTokenUnit(t *testing.T) {
	defer guard(t)
	// 520 / 21.6 = 24.074074074074074074...: rounded UP to 18 decimals so the target is reached, never missed.
	r := restore(t, sizing(t, "80"), "5000", "80", "77.6")
	wantQty(t, r.Quantity, "24.074074074074074075")
	if r.Full {
		t.Error("Full = true")
	}
}

func TestFR_LIQ_16_QuantityIsTheSmallestThatReachesTheTarget(t *testing.T) {
	defer guard(t)
	cases := []struct{ collateral, debt, ref, fill string }{
		{"80", "5000", "80", "77.6"},
		{"80", "5000", "80", "76"},
		{"10", "800", "100", "95"},
		{"123.456789", "7000", "80.5", "78.1"},
		{"1", "0.77", "1", "0.97"},
	}
	for _, tc := range cases {
		s := sizing(t, tc.collateral)
		r := restore(t, s, tc.debt, tc.ref, tc.fill)
		if r.Full {
			t.Fatalf("%+v: unexpected full sale", tc)
		}
		reached := func(q *big.Int) bool {
			// (debt - q*fill) * 10000 <= T * (collateral - q) * ref, exact rationals in token units.
			unit := new(big.Rat).SetFrac(q, big.NewInt(1_000_000_000_000_000_000))
			coll := new(big.Rat).SetFrac(qty(t, tc.collateral).Units(), big.NewInt(1_000_000_000_000_000_000))
			debt, _ := new(big.Rat).SetString(tc.debt)
			ref, _ := new(big.Rat).SetString(tc.ref)
			fill, _ := new(big.Rat).SetString(tc.fill)
			left := new(big.Rat).Sub(debt, new(big.Rat).Mul(unit, fill))
			left.Mul(left, big.NewRat(10000, 1))
			right := new(big.Rat).Mul(new(big.Rat).Sub(coll, unit), ref)
			right.Mul(right, big.NewRat(7000, 1))
			return left.Cmp(right) <= 0
		}
		q := r.Quantity.Units()
		if !reached(q) {
			t.Errorf("%+v: selling %s does not reach LTV 70%%", tc, r.Quantity)
		}
		if q.Sign() > 0 && reached(new(big.Int).Sub(q, big.NewInt(1))) {
			t.Errorf("%+v: %s is not the smallest quantity (one unit less also reaches the target)", tc, r.Quantity)
		}
	}
}

func TestFR_LIQ_16_PositionAtOrBelowTheTargetNeedsNoSale(t *testing.T) {
	defer guard(t)
	for _, debt := range []string{"4000", "4480"} { // 62.5% and exactly 70%
		r := restore(t, sizing(t, "80"), debt, "80", "76")
		if !r.Quantity.IsZero() || r.Full {
			t.Errorf("debt %s: %+v, want a zero quantity and no full sale", debt, r)
		}
	}
}

func TestFR_LIQ_16_UnderwaterPositionIsAFullSale(t *testing.T) {
	defer guard(t)
	for _, debt := range []string{"6400", "7000"} { // LTV 100% and 109%
		r := restore(t, sizing(t, "80"), debt, "80", "76")
		wantQty(t, r.Quantity, "80")
		if !r.Full {
			t.Errorf("debt %s: Full = false", debt)
		}
	}
}

func TestFR_LIQ_16_UnderwaterLineIsInclusive(t *testing.T) {
	defer guard(t)
	s := sizing(t, "80")
	s.UnderwaterLTVBP = 8000 // debt 5120 on 6400 of collateral is exactly 80%
	if r := restore(t, s, "5120", "80", "76"); !r.Full {
		t.Errorf("exactly at the line: %+v, want a full sale", r)
	}
	r := restore(t, s, "5119.999999", "80", "76")
	if r.Full || r.Quantity.Cmp(qty(t, "80")) >= 0 || r.Quantity.IsZero() {
		t.Errorf("one micro below the line: %+v, want a restoring sale", r)
	}
}

func TestD27_FR_LIQ_16_UnderwaterThresholdIsConfigurable(t *testing.T) {
	defer guard(t)
	s := sizing(t, "80")
	s.UnderwaterLTVBP = 9000
	r := restore(t, s, "5800", "80", "76") // LTV 90.6%
	wantQty(t, r.Quantity, "80")
	if !r.Full {
		t.Error("90.6% with underwater_ltv_bp 9000 must be a full sale")
	}
}

func TestFR_LIQ_16_ImpossibleRestorationIsAFullSale(t *testing.T) {
	defer guard(t)
	// Fill price 56 = 70% of the reference: every token sold repays exactly its share of the target debt, so the LTV never falls.
	for _, fill := range []string{"56", "50"} {
		r := restore(t, sizing(t, "80"), "5000", "80", fill)
		wantQty(t, r.Quantity, "80")
		if !r.Full {
			t.Errorf("fill %s: Full = false", fill)
		}
	}
	// Restoring would need 91 tokens, more than the 80 held.
	r := restore(t, sizing(t, "80"), "6300", "80", "76")
	wantQty(t, r.Quantity, "80")
	if !r.Full {
		t.Error("a quantity above the collateral must be a full sale")
	}
}

func TestFR_LIQ_16_BufferChangesTheTarget(t *testing.T) {
	defer guard(t)
	// Buffer 0: target = LLTV 75%: q = (5000 - 0.75*6400) / (76 - 60) = 200 / 16 = 12.5.
	s := sizing(t, "80")
	s.TargetBufferBP = 0
	wantQty(t, restore(t, s, "5000", "80", "76").Quantity, "12.5")
	// Buffer 1000: target 65%: q = (5000 - 4160) / (76 - 52) = 35.
	s.TargetBufferBP = 1000
	wantQty(t, restore(t, s, "5000", "80", "76").Quantity, "35")
}

func TestFR_LIQ_16_RestoreQuantityRejectsBadInput(t *testing.T) {
	defer guard(t)
	good := sizing(t, "80")
	bad := func(name string, s liquidation.RestoreSizing, debt string, ref, fill shared.Price) {
		t.Helper()
		if _, err := liquidation.RestoreQuantity(s, usd(t, debt), ref, fill); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
	bad("zero reference", good, "5000", shared.Price{}, px(t, "76"))
	bad("zero fill price", good, "5000", px(t, "80"), shared.Price{})
	z := good
	z.Collateral = shared.ZeroQuantity()
	bad("zero collateral", z, "5000", px(t, "80"), px(t, "76"))
	z = good
	z.Collateral = shared.Quantity{}
	bad("invalid collateral", z, "5000", px(t, "80"), px(t, "76"))
	z = good
	z.TargetBufferBP = -1
	bad("negative buffer", z, "5000", px(t, "80"), px(t, "76"))
	z = good
	z.TargetBufferBP = 7500
	bad("buffer equal to the LLTV", z, "5000", px(t, "80"), px(t, "76"))
	z = good
	z.LLTVBP = 0
	bad("zero LLTV", z, "5000", px(t, "80"), px(t, "76"))
	z = good
	z.LLTVBP = 10001
	bad("LLTV above 100%", z, "5000", px(t, "80"), px(t, "76"))
	z = good
	z.UnderwaterLTVBP = 0
	bad("zero underwater line", z, "5000", px(t, "80"), px(t, "76"))
	if _, err := liquidation.RestoreQuantity(good, shared.Money{}, px(t, "80"), px(t, "76")); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("invalid debt: err = %v", err)
	}
}

// ---- FR-LIQ-16 / D-95: DecideFill sizes the legs ----

func sizedDecision(t testing.TB, auction shared.AuctionID, debt, collateral string, ltv int64, legs ...events.FillLeg) liquidation.FillDecision {
	t.Helper()
	d := decision(t, auction, legs...)
	s := sizing(t, collateral)
	d.Health = liquidation.PositionHealth{LTVBasisPoints: ltv, Debt: usd(t, debt), Sizing: &s}
	return d
}

func TestFR_LIQ_16_DecideFillSellsOnlyWhatRestoresTheTarget(t *testing.T) {
	defer guard(t)
	// 10 tokens at reference 100, debt 800 (LTV 80%), fill 95: q = (800 - 700) / (95 - 70) = 4.
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := sizedDecision(t, "", "800", "10", 8000, commitLeg(t, "req-1", "fill-a", "10", "95"))
	child, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	if child != nil {
		t.Fatal("a restore-sized commitment fill creates no child")
	}
	wantState(t, r, shared.RequestStateSettling)
	wantQty(t, r.Quantity(), "4")
	e := one[events.LiquidationSettling](t, evs)
	if len(e.Legs) != 1 || !e.Legs[0].Quantity.Equal(qty(t, "4")) || e.Legs[0].FillID != "fill-a" {
		t.Fatalf("legs = %+v, want one leg of 4 tokens", e.Legs)
	}
	// The fill is sized below the reserved quantity, which is what DebtCapped/UnsoldQuantity report (the
	// capacity book releases the unused 6 tokens): FR-LIQ-16 reuses the D-28 shape.
	if !e.DebtCapped || !e.UnsoldQuantity.Equal(qty(t, "6")) {
		t.Errorf("DebtCapped = %v, UnsoldQuantity = %s, want true and 6", e.DebtCapped, e.UnsoldQuantity)
	}
	if e.Underwater {
		t.Error("Underwater = true for an 80% position")
	}
}

func TestFR_LIQ_16_WithoutSizingTheFullReservedQuantityIsSold(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	_, evs, err := r.DecideFill(decision(t, "", commitLeg(t, "req-1", "fill-a", "10", "95")), t0)
	if err != nil {
		t.Fatal(err)
	}
	wantQty(t, r.Quantity(), "10")
	if e := one[events.LiquidationSettling](t, evs); e.DebtCapped {
		t.Error("DebtCapped = true without sizing")
	}
}

func TestFR_LIQ_16_UnderwaterPositionSellsEverythingUpToTheDebtCap(t *testing.T) {
	defer guard(t)
	// Underwater: debt 1200 on 1000 of collateral. The full 10 tokens are sold, proceeds 950 <= debt.
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := sizedDecision(t, "", "1200", "10", 12000, commitLeg(t, "req-1", "fill-a", "10", "95"))
	_, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantQty(t, r.Quantity(), "10")
	e := one[events.LiquidationSettling](t, evs)
	if !e.Underwater || e.DebtCapped {
		t.Errorf("Underwater = %v DebtCapped = %v, want true and false", e.Underwater, e.DebtCapped)
	}
}

func TestD28_FR_LIQ_16_DebtCapStillAppliesToAFullSale(t *testing.T) {
	defer guard(t)
	// underwater_ltv_bp 9000: a 94% position is a full sale by sizing, but 10 tokens at 95 would pay 950 > debt 940.
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := sizedDecision(t, "", "940", "10", 9400, commitLeg(t, "req-1", "fill-a", "10", "95"))
	d.Health.Sizing.UnderwaterLTVBP = 9000
	_, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	e := one[events.LiquidationSettling](t, evs)
	if !e.DebtCapped || r.Quantity().Cmp(qty(t, "10")) >= 0 {
		t.Fatalf("DebtCapped = %v quantity = %s, want the D-28 cap to trim the sale", e.DebtCapped, r.Quantity())
	}
	n, err := shared.Notional(r.Quantity(), px(t, "95"), shared.RoundDown)
	if err != nil || n.Cmp(usd(t, "940")) > 0 {
		t.Errorf("proceeds %s exceed the debt 940 (err %v)", n, err)
	}
}

func TestFR_LIQ_16_SizingTrimsLegsInOrderAndDropsTheRest(t *testing.T) {
	defer guard(t)
	// Two legs 6 + 4 at 95; 4 tokens restore the target: leg a is trimmed to 4, leg b is dropped.
	r, _ := inAuctionReq(t, "req-1", 1, "10")
	d := sizedDecision(t, "auc-1", "800", "10", 8000, auctionLeg(t, "req-1", "fill-a", "6", "95"), auctionLeg(t, "req-1", "fill-b", "4", "95"))
	_, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	e := one[events.LiquidationSettling](t, evs)
	if len(e.Legs) != 1 || e.Legs[0].FillID != "fill-a" || !e.Legs[0].Quantity.Equal(qty(t, "4")) {
		t.Fatalf("legs = %+v, want fill-a trimmed to 4", e.Legs)
	}
	if len(e.DroppedFillIDs) != 1 || e.DroppedFillIDs[0] != "fill-b" {
		t.Errorf("DroppedFillIDs = %v, want [fill-b]", e.DroppedFillIDs)
	}
}

func TestFR_LIQ_16_InvalidSizingLeavesTheRequestUnchanged(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := sizedDecision(t, "", "800", "10", 8000, commitLeg(t, "req-1", "fill-a", "10", "95"))
	d.Health.Sizing.Collateral = shared.ZeroQuantity()
	if _, _, err := r.DecideFill(d, t0); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v, want ErrInvalidValue", err)
	}
	wantState(t, r, shared.RequestStateReserved)
}

func TestFR_LIQ_16_SizedFillIsDeterministic(t *testing.T) {
	defer guard(t)
	run := func() []string {
		r, _ := reservedReq(t, "req-1", 1, "10")
		_, evs, err := r.DecideFill(sizedDecision(t, "", "800", "10", 8000, commitLeg(t, "req-1", "fill-a", "10", "95")), t0)
		if err != nil {
			t.Fatal(err)
		}
		return append(names(evs), r.Quantity().String())
	}
	a, b := run(), run()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("runs differ: %v vs %v", a, b)
		}
	}
}

func TestFR_LIQ_16_PositionAlreadyAtTheTargetLeavesTheLegsUnsized(t *testing.T) {
	defer guard(t)
	// LTV 62.5% is below the 70% target: no sale is needed, but the venue asked for the liquidation, so the
	// fill is served under the D-28 debt cap alone instead of failing on a zero quantity.
	r, _ := reservedReq(t, "req-1", 1, "10")
	d := sizedDecision(t, "", "6250", "100", 6250, commitLeg(t, "req-1", "fill-a", "10", "95"))
	_, evs, err := r.DecideFill(d, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantQty(t, r.Quantity(), "10")
	if e := one[events.LiquidationSettling](t, evs); e.DebtCapped || len(e.Legs) != 1 {
		t.Errorf("DebtCapped = %v legs = %d, want an unsized single leg", e.DebtCapped, len(e.Legs))
	}
}
