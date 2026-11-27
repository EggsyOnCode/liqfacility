package auction

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Prices in the scenarios below are on the 1-micro grid of shared.Price (provisional
// D-L5-04): the clearing price is the grid price with the largest executed quantity,
// then the smallest imbalance, then the smallest distance to the reference price.

func at(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }

func TestFR_AUC_08_ClearTiming(t *testing.T) {
	t.Run("before the cutoff is refused", func(t *testing.T) {
		a := openAuc(t, "100", ord(t, "r1", "1", 0))
		evs, err := a.Clear(cutoff.Add(-time.Nanosecond))
		wantErr(t, err, shared.ErrInvalidTransition)
		if evs != nil || a.State() != shared.AuctionStateCollecting {
			t.Fatal("an early Clear raises nothing and leaves the auction Collecting")
		}
	})
	t.Run("at the cutoff", func(t *testing.T) {
		a := openAuc(t, "100", ord(t, "r1", "1", 0))
		clearOnly(t, a)
		if a.State() != shared.AuctionStateCleared {
			t.Fatalf("State = %s, want cleared", a.State())
		}
	})
	t.Run("after the cutoff", func(t *testing.T) {
		a := openAuc(t, "100", ord(t, "r1", "1", 0))
		if _, err := a.Clear(cutoff.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		if a.State() != shared.AuctionStateCleared {
			t.Fatalf("State = %s, want cleared", a.State())
		}
	})
	t.Run("scheduled", func(t *testing.T) {
		_, err := newAuc(t).Clear(cutoff)
		wantErr(t, err, shared.ErrInvalidTransition)
	})
	t.Run("twice", func(t *testing.T) {
		a := openAuc(t, "100", ord(t, "r1", "1", 0))
		clearOnly(t, a)
		evs, err := a.Clear(cutoff.Add(time.Second))
		wantErr(t, err, shared.ErrInvalidTransition)
		if evs != nil {
			t.Fatal("no events on failure")
		}
	})
}

func TestFR_AUC_05_ClearRaisesExactlyOneAuctionClearedWithEnvelope(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "10", 500))
	place(t, a, "b1", "p1", "100", "10", at(5))
	evs, err := a.Clear(cutoff)
	if err != nil {
		t.Fatal(err)
	}
	wantNames(t, evs, events.NameAuctionCleared)
	c, ok := evs[0].(events.AuctionCleared)
	if !ok {
		t.Fatalf("evs[0] is %T, want events.AuctionCleared", evs[0])
	}
	if c.AuctionID != aucID || !c.Asset.Equal(testAsset()) || c.AggregateID() != aucID ||
		!c.OccurredAt().Equal(cutoff) || c.EventID() == "" || c.Outcome != events.AuctionOutcomeCleared {
		t.Fatalf("AuctionCleared = %+v", c)
	}
}

func TestFR_AUC_05_SimpleCross(t *testing.T) {
	// Floor 95, one bid at 100 for the whole order: every price in [95, 100] clears
	// 10 with no imbalance, so the price closest to the reference (100) wins.
	a := openAuc(t, "100", ord(t, "r1", "10", 500))
	place(t, a, "b1", "p1", "100", "10", at(5))
	c := clearOnly(t, a)
	if c.ClearingPrice.Cmp(px(t, "100")) != 0 || c.ExecutedQuantity.Cmp(qty(t, "10")) != 0 {
		t.Fatalf("price %s volume %s, want 100 / 10", c.ClearingPrice, c.ExecutedQuantity)
	}
	wantList(t, "fills", legs(c.Fills), []string{"r1<-b1:10@100"})
	if len(c.Unfilled) != 0 {
		t.Fatalf("Unfilled = %v, want none", sells(c.Unfilled))
	}
}

func TestFR_AUC_05_MaximizesExecutedQuantityEvenAtAHigherPrice(t *testing.T) {
	// Two orders at floors 90 and 100, two bids at 100 for 10 each. At any price
	// below 100 only 10 executes; at exactly 100 all 20 do.
	a := openAuc(t, "100", ord(t, "r1", "10", 1000), ord(t, "r2", "10", 0))
	place(t, a, "b1", "p1", "100", "10", at(1))
	place(t, a, "b2", "p2", "100", "10", at(2))
	c := clearOnly(t, a)
	if c.ClearingPrice.Cmp(px(t, "100")) != 0 || c.ExecutedQuantity.Cmp(qty(t, "20")) != 0 {
		t.Fatalf("price %s volume %s, want 100 / 20", c.ClearingPrice, c.ExecutedQuantity)
	}
	wantList(t, "fills", legs(c.Fills), []string{"r1<-b1:10@100", "r2<-b2:10@100"})
}

func TestFR_AUC_05_PriceCanBeBelowAWinningBidsLimit(t *testing.T) {
	// Floors 90, 90; bids 100 and 90. Only at 90 do both bids sit in demand, so 20 executes
	// at 90, and the bid at 100 pays 90 as well (uniform price).
	a := openAuc(t, "100", ord(t, "r1", "10", 1000), ord(t, "r2", "10", 1000))
	place(t, a, "b1", "p1", "100", "10", at(1))
	place(t, a, "b2", "p2", "90", "10", at(2))
	c := clearOnly(t, a)
	if c.ClearingPrice.Cmp(px(t, "90")) != 0 || c.ExecutedQuantity.Cmp(qty(t, "20")) != 0 {
		t.Fatalf("price %s volume %s, want 90 / 20", c.ClearingPrice, c.ExecutedQuantity)
	}
	wantList(t, "fills", legs(c.Fills), []string{"r1<-b1:10@90", "r2<-b2:10@90"})
}

func TestFR_AUC_05_TieBreakClosestToReferenceInsideThePlateau(t *testing.T) {
	// Floor 90, bid 110 for the same quantity: every price in [90, 110] gives the same
	// volume and imbalance. The reference is 100, which lies inside, so it is the price.
	// (A bid limit above the reference is legal: only floors are capped by it.)
	a := openAuc(t, "100", ord(t, "r1", "10", 1000))
	place(t, a, "b1", "p1", "110", "10", at(1))
	c := clearOnly(t, a)
	if c.ClearingPrice.Cmp(px(t, "100")) != 0 {
		t.Fatalf("price = %s, want the reference 100", c.ClearingPrice)
	}
}

func TestFR_AUC_05_TieBreakClampsTheReferenceToThePlateauEnd(t *testing.T) {
	// Floor 90, bid 95: the plateau is [90, 95]; the closest price to 100 is 95.
	a := openAuc(t, "100", ord(t, "r1", "10", 1000))
	place(t, a, "b1", "p1", "95", "10", at(1))
	c := clearOnly(t, a)
	if c.ClearingPrice.Cmp(px(t, "95")) != 0 {
		t.Fatalf("price = %s, want 95", c.ClearingPrice)
	}
	// Floor 100 (no discount), bid 120: the plateau is [100, 120]; the closest to 100 is 100.
	b := openAuc(t, "100", ord(t, "r1", "10", 0))
	place(t, b, "b1", "p1", "120", "10", at(1))
	if cb := clearOnly(t, b); cb.ClearingPrice.Cmp(px(t, "100")) != 0 {
		t.Fatalf("price = %s, want 100", cb.ClearingPrice)
	}
}

func TestFR_AUC_05_TieBreakSmallestImbalanceBeatsClosestToReference(t *testing.T) {
	// Orders: 5 at floor 90 and 5 at floor 100. Bid: 5 at limit 100. Volume is 5 for every
	// price in [90, 100]. Below 100 supply is 5 (imbalance 0); at 100 supply is 10
	// (imbalance 5). The reference 100 is closest but has the larger imbalance, so the
	// price is the highest grid price below it: 99.999999 (provisional D-L5-04).
	a := openAuc(t, "100", ord(t, "r1", "5", 1000), ord(t, "r2", "5", 0))
	place(t, a, "b1", "p1", "100", "5", at(1))
	c := clearOnly(t, a)
	if c.ExecutedQuantity.Cmp(qty(t, "5")) != 0 {
		t.Fatalf("volume = %s, want 5", c.ExecutedQuantity)
	}
	if c.ClearingPrice.Cmp(px(t, "99.999999")) != 0 {
		t.Fatalf("price = %s, want 99.999999 (zero imbalance, nearest the reference)", c.ClearingPrice)
	}
	wantList(t, "fills", legs(c.Fills), []string{"r1<-b1:5@99.999999"})
}

func TestFR_AUC_05_TieBreakImbalanceOnTheDemandSide(t *testing.T) {
	// Order: 5 at floor 90. Bids: 5 at 95 and 3 at 95: volume 5 for every price in [90, 95],
	// demand 8 throughout, so the imbalance is constant (3) and the closest price to the
	// reference, 95, wins.
	a := openAuc(t, "100", ord(t, "r1", "5", 1000))
	place(t, a, "b1", "p1", "95", "5", at(1))
	place(t, a, "b2", "p2", "95", "3", at(2))
	c := clearOnly(t, a)
	if c.ClearingPrice.Cmp(px(t, "95")) != 0 || c.ExecutedQuantity.Cmp(qty(t, "5")) != 0 {
		t.Fatalf("price %s volume %s, want 95 / 5", c.ClearingPrice, c.ExecutedQuantity)
	}
	wantList(t, "fills", legs(c.Fills), []string{"r1<-b1:5@95"})
	wantList(t, "bid outcomes", bidOutcomes(c.Bids), []string{"b1:5/5", "b2:0/3"})
}

func TestFR_AUC_06_AllocationSellsInQueueOrderBidsByPriceThenTime(t *testing.T) {
	// Three orders of 4 at floor 95 (supply 12). Bids: bA 5@98 (first), bB 5@100, bC 5@100.
	// Demand is 15 up to 98 and 10 above, so 12 clears at 98. Bids rank bB, bC (same price,
	// earlier first), bA. Sells fill in queue order against that ranking.
	a := openAuc(t, "100", ord(t, "r1", "4", 500), ord(t, "r2", "4", 500), ord(t, "r3", "4", 500))
	place(t, a, "bA", "pA", "98", "5", at(1))
	place(t, a, "bB", "pB", "100", "5", at(2))
	place(t, a, "bC", "pC", "100", "5", at(3))
	c := clearOnly(t, a)
	if c.ClearingPrice.Cmp(px(t, "98")) != 0 || c.ExecutedQuantity.Cmp(qty(t, "12")) != 0 {
		t.Fatalf("price %s volume %s, want 98 / 12", c.ClearingPrice, c.ExecutedQuantity)
	}
	wantList(t, "fills", legs(c.Fills), []string{
		"r1<-bB:4@98", "r2<-bB:1@98", "r2<-bC:3@98", "r3<-bC:2@98", "r3<-bA:2@98",
	})
	wantList(t, "bid outcomes (arrival order)", bidOutcomes(c.Bids), []string{"bA:2/5", "bB:5/5", "bC:5/5"})
	if len(c.Unfilled) != 0 {
		t.Fatalf("Unfilled = %v, want none", sells(c.Unfilled))
	}
}

func TestFR_AUC_06_EqualPriceBidsFillByArrivalNotByQuantity(t *testing.T) {
	// One order of 6 at floor 100; two bids at 100, the first to arrive smaller than the second.
	a := openAuc(t, "100", ord(t, "r1", "6", 0))
	place(t, a, "first", "p1", "100", "5", at(1))
	place(t, a, "second", "p2", "100", "8", at(2))
	c := clearOnly(t, a)
	wantList(t, "fills", legs(c.Fills), []string{"r1<-first:5@100", "r1<-second:1@100"})
}

func TestFR_AUC_06_EarlierOrderIsSkippedWhenItsFloorIsAboveTheClearingPrice(t *testing.T) {
	// r1 (queue head) has floor 100, r2 floor 90. The only bid is 5@95: r1 cannot trade at
	// 95 (I9), so r2 fills and r1 is returned untouched.
	a := openAuc(t, "100", ord(t, "r1", "5", 0), ord(t, "r2", "5", 1000))
	place(t, a, "b1", "p1", "95", "5", at(1))
	c := clearOnly(t, a)
	if c.ClearingPrice.Cmp(px(t, "95")) != 0 {
		t.Fatalf("price = %s, want 95", c.ClearingPrice)
	}
	wantList(t, "fills", legs(c.Fills), []string{"r2<-b1:5@95"})
	wantList(t, "unfilled", sells(c.Unfilled), []string{"r1:5@100"})
}

func TestFR_AUC_07_UnfilledOrdersReturnInOriginalOrderWithRemainders(t *testing.T) {
	// Supply 12 (r1, r2, r3 of 4 at floor 95), demand 7 at 100: r1 fills, r2 fills 3,
	// leaving r2's remainder 1 and all of r3 in their original order (D-49).
	a := openAuc(t, "100", ord(t, "r1", "4", 500), ord(t, "r2", "4", 500), ord(t, "r3", "4", 500))
	place(t, a, "b1", "p1", "100", "7", at(1))
	c := clearOnly(t, a)
	if c.ExecutedQuantity.Cmp(qty(t, "7")) != 0 || c.ClearingPrice.Cmp(px(t, "100")) != 0 {
		t.Fatalf("price %s volume %s, want 100 / 7", c.ClearingPrice, c.ExecutedQuantity)
	}
	wantList(t, "fills", legs(c.Fills), []string{"r1<-b1:4@100", "r2<-b1:3@100"})
	wantList(t, "unfilled", sells(c.Unfilled), []string{"r2:1@95", "r3:4@95"})
}

func TestFR_AUC_07_UnfilledKeepsTheSnapshotFloorAndOrderAcrossWithdrawals(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "4", 500), ord(t, "r2", "4", 700), ord(t, "r3", "4", 900))
	if _, err := a.Withdraw(rid("r2"), events.WithdrawReasonCured, at(1)); err != nil {
		t.Fatal(err)
	}
	place(t, a, "b1", "p1", "100", "5", at(2))
	c := clearOnly(t, a)
	wantList(t, "fills", legs(c.Fills), []string{"r1<-b1:4@100", "r3<-b1:1@100"})
	wantList(t, "unfilled", sells(c.Unfilled), []string{"r3:3@91"})
}

func TestFR_AUC_08_NoBidsClosesWithZeroFillsAndAReason(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "4", 500), ord(t, "r2", "6", 0))
	evs, err := a.Clear(cutoff)
	if err != nil {
		t.Fatal(err)
	}
	wantNames(t, evs, events.NameAuctionCleared)
	c, ok := evs[0].(events.AuctionCleared)
	if !ok {
		t.Fatalf("evs[0] is %T, want events.AuctionCleared", evs[0])
	}
	if c.Outcome != events.AuctionOutcomeNoBids {
		t.Fatalf("Outcome = %s, want no_bids", c.Outcome)
	}
	assertZeroFill(t, c)
	wantList(t, "unfilled", sells(c.Unfilled), []string{"r1:4@95", "r2:6@100"})
	if len(c.Bids) != 0 {
		t.Fatalf("Bids = %v, want none", bidOutcomes(c.Bids))
	}
	if a.State() != shared.AuctionStateCleared {
		t.Fatal("a zero-fill auction still ends Cleared")
	}
}

func TestFR_AUC_08_NoCrossingClosesWithZeroFillsAndAReason(t *testing.T) {
	// The only bid, 90, is below the only floor, 95.
	a := openAuc(t, "100", ord(t, "r1", "4", 500))
	place(t, a, "b1", "p1", "90", "4", at(1))
	c := clearOnly(t, a)
	if c.Outcome != events.AuctionOutcomeNoCrossing {
		t.Fatalf("Outcome = %s, want no_crossing", c.Outcome)
	}
	assertZeroFill(t, c)
	wantList(t, "unfilled", sells(c.Unfilled), []string{"r1:4@95"})
	wantList(t, "bid outcomes", bidOutcomes(c.Bids), []string{"b1:0/4"})
}

func TestFR_AUC_08_NoOrdersClosesWithZeroFillsAndAReason(t *testing.T) {
	// Every request was cured or cancelled during collection; the bid is released unfilled.
	a := openAuc(t, "100", ord(t, "r1", "4", 500), ord(t, "r2", "6", 0))
	place(t, a, "b1", "p1", "100", "10", at(1))
	if _, err := a.Withdraw(rid("r1"), events.WithdrawReasonCured, at(2)); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Withdraw(rid("r2"), events.WithdrawReasonCancelled, at(3)); err != nil {
		t.Fatal(err)
	}
	c := clearOnly(t, a)
	if c.Outcome != events.AuctionOutcomeNoOrders {
		t.Fatalf("Outcome = %s, want no_orders", c.Outcome)
	}
	assertZeroFill(t, c)
	if len(c.Unfilled) != 0 {
		t.Fatalf("Unfilled = %v, want none", sells(c.Unfilled))
	}
	wantList(t, "bid outcomes", bidOutcomes(c.Bids), []string{"b1:0/10"})
}

func TestFR_AUC_08_NoOrdersAndNoBids(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "4", 500))
	if _, err := a.Withdraw(rid("r1"), events.WithdrawReasonCured, at(1)); err != nil {
		t.Fatal(err)
	}
	c := clearOnly(t, a)
	if c.Outcome != events.AuctionOutcomeNoOrders {
		t.Fatalf("Outcome = %s, want no_orders (the empty sell side is reported first)", c.Outcome)
	}
	assertZeroFill(t, c)
}

// assertZeroFill checks the shape of an AuctionCleared with no clearing (FR-AUC-08, D-62).
func assertZeroFill(t *testing.T, c events.AuctionCleared) {
	t.Helper()
	if !c.Outcome.IsValid() || c.Outcome == events.AuctionOutcomeCleared {
		t.Fatalf("Outcome = %q, want a zero-fill reason", c.Outcome)
	}
	if c.ClearingPrice.IsValid() {
		t.Fatalf("ClearingPrice = %s, want the unset Price (D-62)", c.ClearingPrice)
	}
	if !c.ExecutedQuantity.IsValid() || !c.ExecutedQuantity.IsZero() {
		t.Fatal("ExecutedQuantity must be ZeroQuantity(), not the unset value (D-62)")
	}
	if len(c.Fills) != 0 {
		t.Fatalf("Fills = %v, want none", legs(c.Fills))
	}
	for _, b := range c.Bids {
		if !b.FilledQuantity.IsValid() || !b.FilledQuantity.IsZero() {
			t.Fatalf("bid %s FilledQuantity must be ZeroQuantity() (D-62)", b.BidID)
		}
	}
}

func TestD56_BidOutcomeCarriesEveryBidInArrivalOrder(t *testing.T) {
	// One order of 5 at floor 95. Bids: b1 3@100, b2 3@100, b3 4@50 (below the floor), b4 2@100.
	// Demand at 100 is 8, so 5 executes: b1 3, b2 2; b4 and the below-floor b3 lose.
	a := openAuc(t, "100", ord(t, "r1", "5", 500))
	place(t, a, "b1", "pa", "100", "3", at(1))
	place(t, a, "b2", "pb", "100", "3", at(2))
	place(t, a, "b3", "pc", "50", "4", at(3))
	place(t, a, "b4", "pa", "100", "2", at(4))
	c := clearOnly(t, a)
	wantList(t, "bid outcomes", bidOutcomes(c.Bids), []string{"b1:3/3", "b2:2/3", "b3:0/4", "b4:0/2"})
	wantList(t, "fills", legs(c.Fills), []string{"r1<-b1:3@100", "r1<-b2:2@100"})
	wantProv := []string{"pa", "pb", "pc", "pa"}
	for i, b := range c.Bids {
		if string(b.ProviderID) != wantProv[i] {
			t.Fatalf("bid %s provider = %s, want %s", b.BidID, b.ProviderID, wantProv[i])
		}
	}
	// Bid filled quantities add up to the executed quantity, and equal the legs per bid.
	sum := shared.ZeroQuantity()
	for _, b := range c.Bids {
		sum, _ = sum.Add(b.FilledQuantity)
	}
	if sum.Cmp(c.ExecutedQuantity) != 0 {
		t.Fatalf("bid fills sum %s != executed %s", sum, c.ExecutedQuantity)
	}
}

func TestD62_LosingBidFilledQuantityIsAValidZero(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "5", 500))
	place(t, a, "b1", "p1", "100", "5", at(1))
	place(t, a, "b2", "p2", "100", "5", at(2))
	c := clearOnly(t, a)
	for _, b := range c.Bids {
		if !b.FilledQuantity.IsValid() {
			t.Fatalf("bid %s has an unset FilledQuantity", b.BidID)
		}
	}
	if !c.Bids[1].FilledQuantity.IsZero() {
		t.Fatal("the second bid loses and must be ZeroQuantity()")
	}
}

func TestD46_D49_FillLegsHaveUniqueIDsAndOnlyBidReferences(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "4", 500), ord(t, "r2", "4", 500), ord(t, "r3", "4", 500))
	place(t, a, "bA", "pA", "98", "5", at(1))
	place(t, a, "bB", "pB", "100", "5", at(2))
	place(t, a, "bC", "pC", "100", "5", at(3))
	c := clearOnly(t, a)
	if len(c.Fills) != 5 {
		t.Fatalf("Fills = %d, want 5", len(c.Fills))
	}
	seen := map[shared.FillID]bool{}
	for _, f := range c.Fills {
		if !f.FillID.IsValid() {
			t.Fatal("every leg has a fill ID")
		}
		if seen[f.FillID] {
			t.Fatalf("fill ID %s repeats", f.FillID)
		}
		seen[f.FillID] = true
		if f.BidID == "" || f.ProviderID == "" || f.RequestID == "" {
			t.Fatalf("leg %+v lacks bid, provider or request", f)
		}
		if f.CommitmentID != "" || f.ReservationID != "" {
			t.Fatalf("an auction leg references no commitment or reservation (D-63): %+v", f)
		}
		if !f.Quantity.IsValid() || f.Quantity.IsZero() {
			t.Fatalf("leg %s has a non-positive quantity", f.FillID)
		}
	}
	wantProv := map[shared.BidID]shared.ProviderID{"bA": "pA", "bB": "pB", "bC": "pC"}
	for _, f := range c.Fills {
		if f.ProviderID != wantProv[f.BidID] {
			t.Fatalf("leg %s provider = %s, want %s", leg(f), f.ProviderID, wantProv[f.BidID])
		}
	}
}

func TestFR_AUC_06_I8_EveryLegExecutesAtTheClearingPrice(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "4", 500), ord(t, "r2", "4", 800), ord(t, "r3", "4", 100))
	place(t, a, "b1", "p1", "100", "5", at(1))
	place(t, a, "b2", "p2", "97", "5", at(2))
	place(t, a, "b3", "p3", "92", "5", at(3))
	c := clearOnly(t, a)
	if len(c.Fills) == 0 {
		t.Fatal("expected fills")
	}
	for _, f := range c.Fills {
		if f.Price.Cmp(c.ClearingPrice) != 0 {
			t.Fatalf("leg %s at %s, clearing price %s (I8)", f.FillID, f.Price, c.ClearingPrice)
		}
	}
}

func TestD62_ExecutedQuantityEqualsTheSumOfTheLegs(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "4", 500), ord(t, "r2", "4", 500))
	place(t, a, "b1", "p1", "100", "3", at(1))
	place(t, a, "b2", "p2", "100", "3", at(2))
	c := clearOnly(t, a)
	sum := shared.ZeroQuantity()
	for _, f := range c.Fills {
		sum, _ = sum.Add(f.Quantity)
	}
	if sum.Cmp(c.ExecutedQuantity) != 0 || c.ExecutedQuantity.Cmp(qty(t, "6")) != 0 {
		t.Fatalf("sum %s executed %s, want 6", sum, c.ExecutedQuantity)
	}
}

func TestFR_AUC_05_ClearIsDeterministicAcrossIdenticalRuns(t *testing.T) {
	run := func() string {
		a := newAuc(t)
		var all []events.Event
		ev, err := a.Open(t0, px(t, "100"), []QueuedOrder{ord(t, "r1", "4", 500), ord(t, "r2", "4", 500), ord(t, "r3", "4", 700)})
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, ev...)
		all = append(all, place(t, a, "bA", "pA", "98", "5", at(1))...)
		all = append(all, place(t, a, "bB", "pB", "100", "5", at(2))...)
		ev, err = a.Withdraw(rid("r3"), events.WithdrawReasonCured, at(3))
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, ev...)
		ev, err = a.Clear(cutoff)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, ev...)
		return describe(all)
	}
	first, second := run(), run()
	if first != second {
		t.Fatalf("identical histories produced different events:\n%s\n%s", first, second)
	}
}

func TestNFR_06_EventIDsAreUniqueAcrossTheLifecycle(t *testing.T) {
	a := newAuc(t)
	var all []events.Event
	ev, _ := a.Open(t0, px(t, "100"), []QueuedOrder{ord(t, "r1", "4", 500), ord(t, "r2", "4", 500)})
	all = append(all, ev...)
	all = append(all, place(t, a, "b1", "p1", "100", "5", at(1))...)
	all = append(all, place(t, a, "b2", "p2", "100", "1", at(2))...)
	ev, err := a.Withdraw(rid("r2"), events.WithdrawReasonCured, at(3))
	if err != nil {
		t.Fatal(err)
	}
	all = append(all, ev...)
	ev, _ = a.Clear(cutoff)
	all = append(all, ev...)
	wantNames(t, all, events.NameAuctionOpened, events.NameBidPlaced, events.NameBidPlaced,
		events.NameAuctionOrderWithdrawn, events.NameAuctionCleared)
	seen := map[string]bool{}
	for _, e := range all {
		if e.EventID() == "" || seen[e.EventID()] {
			t.Fatalf("event %s has an empty or repeated ID %q", e.Name(), e.EventID())
		}
		seen[e.EventID()] = true
		if e.AggregateID() != aucID {
			t.Fatalf("event %s AggregateID = %q", e.Name(), e.AggregateID())
		}
	}
}

func TestFR_AUC_05_FailedCallsLeaveTheAggregateUnchanged(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "4", 500))
	place(t, a, "b1", "p1", "100", "4", at(1))
	if _, err := a.Clear(at(2)); err == nil {
		t.Fatal("early clear must fail")
	}
	if _, err := a.PlaceBid(bidSpecOf(t, "b1", "p1", "1", "1"), ample, at(3)); err == nil {
		t.Fatal("duplicate bid must fail")
	}
	if _, err := a.Withdraw(rid("zz"), events.WithdrawReasonCured, at(4)); err == nil {
		t.Fatal("unknown withdraw must fail")
	}
	c := clearOnly(t, a)
	wantList(t, "fills", legs(c.Fills), []string{"r1<-b1:4@100"})
}

func TestI9_NoFillExecutesBelowARequestsFloor(t *testing.T) {
	// Floors 100, 97, 92 against bids that reach 95 at most: only the order with floor 92
	// may trade, and never below 92; the others come back untouched.
	a := openAuc(t, "100", ord(t, "r1", "5", 0), ord(t, "r2", "5", 300), ord(t, "r3", "5", 800))
	place(t, a, "b1", "p1", "95", "20", at(1))
	c := clearOnly(t, a)
	floors := map[shared.RequestID]shared.Price{}
	for _, o := range a.Orders() {
		floors[o.RequestID] = o.Floor
	}
	if len(c.Fills) == 0 {
		t.Fatal("expected a fill")
	}
	for _, f := range c.Fills {
		if f.Price.Cmp(floors[f.RequestID]) < 0 {
			t.Fatalf("I9: %s executed at %s below floor %s", f.RequestID, f.Price, floors[f.RequestID])
		}
	}
	wantList(t, "fills", legs(c.Fills), []string{"r3<-b1:5@95"})
	wantList(t, "unfilled", sells(c.Unfilled), []string{"r1:5@100", "r2:5@97"})
}
