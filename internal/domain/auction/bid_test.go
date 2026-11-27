package auction

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func collecting(t *testing.T) *Auction {
	t.Helper()
	return openAuc(t, "100", ord(t, "r1", "10", 500))
}

func TestFR_AUC_04_PlaceBidRaisesBidPlaced(t *testing.T) {
	a := collecting(t)
	at := t0.Add(90 * time.Second)
	evs, err := a.PlaceBid(bidSpecOf(t, "b1", "liq-7", "99.5", "4"), ample, at)
	if err != nil {
		t.Fatal(err)
	}
	wantNames(t, evs, events.NameBidPlaced)
	ev, ok := evs[0].(events.BidPlaced)
	if !ok {
		t.Fatalf("evs[0] is %T, want events.BidPlaced", evs[0])
	}
	if ev.AuctionID != aucID || ev.BidID != "b1" || ev.ProviderID != "liq-7" ||
		ev.LimitPrice.Cmp(px(t, "99.5")) != 0 || ev.Quantity.Cmp(qty(t, "4")) != 0 {
		t.Fatalf("BidPlaced = %+v", ev)
	}
	if ev.AggregateID() != aucID || !ev.OccurredAt().Equal(at) || ev.EventID() == "" {
		t.Fatalf("envelope = %q %v %q", ev.AggregateID(), ev.OccurredAt(), ev.EventID())
	}
	bids := a.Bids()
	if len(bids) != 1 || bids[0].ID != "b1" || bids[0].Provider != "liq-7" || !bids[0].PlacedAt.Equal(at) ||
		bids[0].LimitPrice.Cmp(px(t, "99.5")) != 0 || bids[0].Quantity.Cmp(qty(t, "4")) != 0 {
		t.Fatalf("Bids = %+v", bids)
	}
}

func TestFR_AUC_04_BidsAreKeptInArrivalOrderAndBidsReturnsAFreshSlice(t *testing.T) {
	a := collecting(t)
	place(t, a, "b2", "p1", "100", "1", t0.Add(time.Second))
	place(t, a, "b1", "p2", "101", "1", t0.Add(2*time.Second))
	place(t, a, "b3", "p1", "99", "1", t0.Add(3*time.Second))
	got := a.Bids()
	if len(got) != 3 || got[0].ID != "b2" || got[1].ID != "b1" || got[2].ID != "b3" {
		t.Fatalf("Bids = %+v, want arrival order b2 b1 b3", got)
	}
	got[0] = BidView{}
	if a.Bids()[0].ID != "b2" {
		t.Fatal("Bids must return a fresh slice")
	}
}

func TestFR_AUC_04_SameProviderMayPlaceSeveralBids(t *testing.T) {
	a := collecting(t)
	place(t, a, "b1", "p1", "100", "1", t0.Add(time.Second))
	place(t, a, "b2", "p1", "100", "1", t0.Add(2*time.Second))
	if len(a.Bids()) != 2 {
		t.Fatalf("Bids = %d, want 2", len(a.Bids()))
	}
}

func TestFR_AUC_04_BidMustBeFullyBackedByFreeEscrow(t *testing.T) {
	// limit 99.5 x quantity 4 = 398 USD.
	spec := bidSpecOf(t, "b1", "p1", "99.5", "4")
	t.Run("exactly backed is accepted", func(t *testing.T) {
		a := collecting(t)
		if _, err := a.PlaceBid(spec, usd(t, "398"), t0.Add(time.Second)); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("one micro short is refused", func(t *testing.T) {
		a := collecting(t)
		evs, err := a.PlaceBid(spec, usd(t, "397.999999"), t0.Add(time.Second))
		wantErr(t, err, shared.ErrInsufficientEscrow)
		if evs != nil || len(a.Bids()) != 0 {
			t.Fatal("a refused bid raises nothing and is not stored")
		}
	})
	t.Run("zero free escrow is refused", func(t *testing.T) {
		a := collecting(t)
		_, err := a.PlaceBid(spec, shared.ZeroMoney(), t0.Add(time.Second))
		wantErr(t, err, shared.ErrInsufficientEscrow)
	})
	t.Run("negative free escrow is refused", func(t *testing.T) {
		a := collecting(t)
		_, err := a.PlaceBid(spec, usd(t, "-1"), t0.Add(time.Second))
		wantErr(t, err, shared.ErrInsufficientEscrow)
	})
	t.Run("the requirement rounds up (provisional D-L5-03)", func(t *testing.T) {
		// 1e-18 tokens x 1 USD = 1e-18 USD, which needs 1 micro when rounded up (D-13).
		tiny := bidSpecOf(t, "b1", "p1", "1", "0.000000000000000001")
		a := collecting(t)
		_, err := a.PlaceBid(tiny, shared.ZeroMoney(), t0.Add(time.Second))
		wantErr(t, err, shared.ErrInsufficientEscrow)
		if _, err := a.PlaceBid(tiny, usd(t, "0.000001"), t0.Add(time.Second)); err != nil {
			t.Fatal(err)
		}
	})
}

func TestFR_AUC_04_BidRejectedOutsideTheCollectionWindow(t *testing.T) {
	spec := bidSpecOf(t, "b1", "p1", "100", "1")
	t.Run("before open", func(t *testing.T) {
		a := newAuc(t)
		evs, err := a.PlaceBid(spec, ample, t0)
		wantErr(t, err, shared.ErrInvalidTransition)
		if evs != nil {
			t.Fatal("no events on failure")
		}
	})
	t.Run("last instant before cutoff is accepted", func(t *testing.T) {
		a := collecting(t)
		if _, err := a.PlaceBid(spec, ample, cutoff.Add(-time.Nanosecond)); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("at the cutoff is refused", func(t *testing.T) {
		a := collecting(t)
		_, err := a.PlaceBid(spec, ample, cutoff)
		wantErr(t, err, shared.ErrInvalidTransition)
		if len(a.Bids()) != 0 {
			t.Fatal("a refused bid is not stored")
		}
	})
	t.Run("after clear", func(t *testing.T) {
		a := collecting(t)
		clearOnly(t, a)
		_, err := a.PlaceBid(spec, ample, cutoff.Add(time.Second))
		wantErr(t, err, shared.ErrInvalidTransition)
	})
}

func TestFR_AUC_04_BidRejectsInvalidInput(t *testing.T) {
	base := bidSpecOf(t, "b1", "p1", "100", "1")
	mut := func(f func(*BidSpec)) BidSpec { s := base; f(&s); return s }
	cases := map[string]BidSpec{
		"empty bid id":     mut(func(s *BidSpec) { s.ID = "" }),
		"empty provider":   mut(func(s *BidSpec) { s.Provider = "" }),
		"zero limit price": mut(func(s *BidSpec) { s.LimitPrice = shared.Price{} }),
		"unset quantity":   mut(func(s *BidSpec) { s.Quantity = shared.Quantity{} }),
		"zero quantity":    mut(func(s *BidSpec) { s.Quantity = shared.ZeroQuantity() }),
	}
	for name, spec := range cases {
		t.Run(name, func(t *testing.T) {
			a := collecting(t)
			evs, err := a.PlaceBid(spec, ample, t0.Add(time.Second))
			wantErr(t, err, shared.ErrInvalidValue)
			if evs != nil || len(a.Bids()) != 0 {
				t.Fatal("a failed call raises nothing and stores nothing")
			}
		})
	}
	t.Run("unset free escrow", func(t *testing.T) {
		a := collecting(t)
		_, err := a.PlaceBid(base, shared.Money{}, t0.Add(time.Second))
		wantErr(t, err, shared.ErrInvalidValue)
	})
}

func TestFR_AUC_04_DuplicateBidIDIsAConflict(t *testing.T) {
	a := collecting(t)
	place(t, a, "b1", "p1", "100", "1", t0.Add(time.Second))
	evs, err := a.PlaceBid(bidSpecOf(t, "b1", "p2", "50", "9"), ample, t0.Add(2*time.Second))
	wantErr(t, err, shared.ErrConflict)
	if evs != nil || len(a.Bids()) != 1 || a.Bids()[0].Provider != "p1" {
		t.Fatal("the first bid stays and nothing is added")
	}
}

func TestFR_AUC_04_BidDoesNotChangeTheSellSide(t *testing.T) {
	a := collecting(t)
	before := sells(a.Orders())
	place(t, a, "b1", "p1", "100", "1", t0.Add(time.Second))
	wantList(t, "orders", sells(a.Orders()), before)
	if a.State() != shared.AuctionStateCollecting {
		t.Fatal("a bid never clears the auction")
	}
}
