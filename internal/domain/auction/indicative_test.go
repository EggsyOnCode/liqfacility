package auction

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Indicative fixture: r1 10 at floor 95 and r2 10 at floor 100 (reference 100).
// With only b1 (10 at 100) the volume is 10 and the price 99.999999 (zero imbalance,
// nearest the reference); with b1 and b2 (10 at 100 each) the volume is 20 at 100.
func indicativeAuction(t *testing.T) *Auction {
	t.Helper()
	a := openAuc(t, "100", ord(t, "r1", "10", 500), ord(t, "r2", "10", 0))
	place(t, a, "b1", "p1", "100", "10", at(10))
	place(t, a, "b2", "p2", "100", "10", at(40))
	return a
}

func TestFR_AUC_02_D66d_IndicativeUsesOnlyBidsPlacedByTheLatestBoundary(t *testing.T) {
	a := indicativeAuction(t)

	// Before the first boundary after open there is only the open boundary, with no bids.
	v, err := a.Indicative(at(29))
	if err != nil {
		t.Fatal(err)
	}
	if v.HasIndicative || v.Price.IsValid() || !v.Volume.IsValid() || !v.Volume.IsZero() || !v.PublishedAt.Equal(t0) {
		t.Fatalf("at +29s: %+v, want no indicative published at the open boundary", v)
	}

	// At +30s the boundary is +30s and b1 (+10s) counts, b2 (+40s) does not.
	for _, s := range []int{30, 45, 59} {
		v, err = a.Indicative(at(s))
		if err != nil {
			t.Fatal(err)
		}
		if !v.HasIndicative || v.Volume.Cmp(qty(t, "10")) != 0 || v.Price.Cmp(px(t, "99.999999")) != 0 || !v.PublishedAt.Equal(at(30)) {
			t.Fatalf("at +%ds: %+v, want 10 @ 99.999999 published at +30s", s, v)
		}
	}

	// At +60s the boundary is +60s and both bids count.
	v, err = a.Indicative(at(60))
	if err != nil {
		t.Fatal(err)
	}
	if !v.HasIndicative || v.Volume.Cmp(qty(t, "20")) != 0 || v.Price.Cmp(px(t, "100")) != 0 || !v.PublishedAt.Equal(at(60)) {
		t.Fatalf("at +60s: %+v, want 20 @ 100 published at +60s", v)
	}
}

func TestD66d_BidPlacedExactlyAtTheBoundaryCounts(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "10", 500))
	place(t, a, "b0", "p1", "100", "4", t0)     // at the open boundary itself
	place(t, a, "b1", "p2", "100", "6", at(30)) // at the +30s boundary
	v, err := a.Indicative(at(5))
	if err != nil {
		t.Fatal(err)
	}
	if !v.HasIndicative || v.Volume.Cmp(qty(t, "4")) != 0 || !v.PublishedAt.Equal(t0) {
		t.Fatalf("at +5s: %+v, want the bid placed at open to count (volume 4)", v)
	}
	v, err = a.Indicative(at(31))
	if err != nil {
		t.Fatal(err)
	}
	if !v.HasIndicative || v.Volume.Cmp(qty(t, "10")) != 0 || !v.PublishedAt.Equal(at(30)) {
		t.Fatalf("at +31s: %+v, want the bid placed at +30s to count (volume 10)", v)
	}
}

func TestD66d_IndicativeIsComputedOnReadAndDoesNotChangeTheAuction(t *testing.T) {
	a := indicativeAuction(t)
	first, err := a.Indicative(at(60))
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.Indicative(at(60))
	if err != nil {
		t.Fatal(err)
	}
	if first.Price.Cmp(second.Price) != 0 || first.Volume.Cmp(second.Volume) != 0 ||
		first.HasIndicative != second.HasIndicative || !first.PublishedAt.Equal(second.PublishedAt) {
		t.Fatalf("equal state and clock gave different views: %+v vs %+v (NFR-02)", first, second)
	}
	if a.State() != shared.AuctionStateCollecting || len(a.Bids()) != 2 || len(a.Orders()) != 2 {
		t.Fatal("reading the indicative must not change the auction")
	}
	c := clearOnly(t, a)
	if c.ExecutedQuantity.Cmp(qty(t, "20")) != 0 {
		t.Fatalf("Clear after Indicative reads executed %s, want 20", c.ExecutedQuantity)
	}
}

func TestFR_AUC_02_IndicativeAtTheCutoffEqualsTheClearing(t *testing.T) {
	a := indicativeAuction(t)
	v, err := a.Indicative(cutoff)
	if err != nil {
		t.Fatal(err)
	}
	c := clearOnly(t, a)
	if !v.HasIndicative || v.Price.Cmp(c.ClearingPrice) != 0 || v.Volume.Cmp(c.ExecutedQuantity) != 0 {
		t.Fatalf("indicative %+v differs from the clearing %s / %s", v, c.ClearingPrice, c.ExecutedQuantity)
	}
}

func TestFR_AUC_02_NoIndicativeWhenNothingWouldClear(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "10", 500))
	place(t, a, "b1", "p1", "80", "10", at(5)) // below the floor
	v, err := a.Indicative(at(60))
	if err != nil {
		t.Fatal(err)
	}
	if v.HasIndicative || v.Price.IsValid() || !v.Volume.IsValid() || !v.Volume.IsZero() {
		t.Fatalf("%+v, want no indicative with a valid zero volume (D-62)", v)
	}
	if !v.PublishedAt.Equal(at(60)) {
		t.Fatalf("PublishedAt = %v, want the +60s boundary", v.PublishedAt)
	}
}

func TestFR_AUC_02_IndicativeWithAnIntervalThatDoesNotDivideTheDuration(t *testing.T) {
	a, err := New(aucID, testAsset(), Config{Duration: 10 * time.Minute, IndicativeInterval: 45 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Open(t0, px(t, "100"), []QueuedOrder{ord(t, "r1", "10", 500)}); err != nil {
		t.Fatal(err)
	}
	place(t, a, "b1", "p1", "100", "10", at(50))
	v, err := a.Indicative(at(89)) // boundaries are +45s and +90s
	if err != nil {
		t.Fatal(err)
	}
	if v.HasIndicative || !v.PublishedAt.Equal(at(45)) {
		t.Fatalf("at +89s: %+v, want boundary +45s without the +50s bid", v)
	}
	v, err = a.Indicative(at(90))
	if err != nil {
		t.Fatal(err)
	}
	if !v.HasIndicative || !v.PublishedAt.Equal(at(90)) {
		t.Fatalf("at +90s: %+v, want boundary +90s with the bid", v)
	}
}

func TestFR_AUC_02_IndicativeErrors(t *testing.T) {
	t.Run("scheduled", func(t *testing.T) {
		_, err := newAuc(t).Indicative(t0)
		wantErr(t, err, shared.ErrInvalidTransition)
	})
	t.Run("cleared", func(t *testing.T) {
		a := openAuc(t, "100", ord(t, "r1", "10", 500))
		clearOnly(t, a)
		_, err := a.Indicative(cutoff)
		wantErr(t, err, shared.ErrInvalidTransition)
	})
	t.Run("before the open instant", func(t *testing.T) {
		a := openAuc(t, "100", ord(t, "r1", "10", 500))
		_, err := a.Indicative(t0.Add(-time.Second))
		wantErr(t, err, shared.ErrInvalidValue)
	})
}

func TestFR_AUC_02_IndicativeSeesWithdrawalsAlreadyMade(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "10", 500))
	place(t, a, "b1", "p1", "100", "10", at(5))
	if _, err := a.Withdraw(rid("r1"), events.WithdrawReasonCured, at(10)); err != nil {
		t.Fatal(err)
	}
	v, err := a.Indicative(at(60))
	if err != nil {
		t.Fatal(err)
	}
	if v.HasIndicative {
		t.Fatalf("%+v, want no indicative once the only order is withdrawn", v)
	}
}
