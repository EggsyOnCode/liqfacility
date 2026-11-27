package auction

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func threeOrders(t *testing.T) *Auction {
	t.Helper()
	return openAuc(t, "100", ord(t, "r1", "10", 500), ord(t, "r2", "5", 500), ord(t, "r3", "7", 500))
}

func TestFR_AUC_03_WithdrawCuredOrderRaisesAuctionOrderWithdrawn(t *testing.T) {
	a := threeOrders(t)
	at := t0.Add(time.Minute)
	evs, err := a.Withdraw(rid("r2"), events.WithdrawReasonCured, at)
	if err != nil {
		t.Fatal(err)
	}
	wantNames(t, evs, events.NameAuctionOrderWithdrawn)
	ev, ok := evs[0].(events.AuctionOrderWithdrawn)
	if !ok {
		t.Fatalf("evs[0] is %T, want events.AuctionOrderWithdrawn", evs[0])
	}
	if ev.AuctionID != aucID || !ev.Asset.Equal(testAsset()) || ev.RequestID != "r2" ||
		ev.Quantity.Cmp(qty(t, "5")) != 0 || ev.Reason != events.WithdrawReasonCured {
		t.Fatalf("AuctionOrderWithdrawn = %+v", ev)
	}
	if ev.AggregateID() != aucID || !ev.OccurredAt().Equal(at) || ev.EventID() == "" {
		t.Fatalf("envelope = %q %v %q", ev.AggregateID(), ev.OccurredAt(), ev.EventID())
	}
	wantList(t, "orders", sells(a.Orders()), []string{"r1:10@95", "r3:7@95"})
	if a.State() != shared.AuctionStateCollecting {
		t.Fatal("a withdrawal does not close the auction")
	}
}

func TestD56_D14_WithdrawCancelledOrderRecordsTheReason(t *testing.T) {
	a := threeOrders(t)
	evs, err := a.Withdraw(rid("r1"), events.WithdrawReasonCancelled, t0.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	got, ok := evs[0].(events.AuctionOrderWithdrawn)
	if !ok {
		t.Fatalf("evs[0] is %T, want events.AuctionOrderWithdrawn", evs[0])
	}
	if got.Reason != events.WithdrawReasonCancelled || got.RequestID != "r1" ||
		got.Quantity.Cmp(qty(t, "10")) != 0 {
		t.Fatalf("event = %+v", got)
	}
	wantList(t, "orders", sells(a.Orders()), []string{"r2:5@95", "r3:7@95"})
}

func TestFR_AUC_03_WithdrawUnknownOrAlreadyWithdrawnIsNotFound(t *testing.T) {
	a := threeOrders(t)
	_, err := a.Withdraw(rid("nope"), events.WithdrawReasonCured, t0.Add(time.Minute))
	wantErr(t, err, shared.ErrNotFound)
	if _, err := a.Withdraw(rid("r1"), events.WithdrawReasonCured, t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	evs, err := a.Withdraw(rid("r1"), events.WithdrawReasonCancelled, t0.Add(2*time.Minute))
	wantErr(t, err, shared.ErrNotFound)
	if evs != nil || len(a.Orders()) != 2 {
		t.Fatal("a failed withdrawal raises nothing and changes nothing")
	}
}

func TestFR_AUC_03_WithdrawRejectsAnInvalidReason(t *testing.T) {
	a := threeOrders(t)
	for _, r := range []events.WithdrawReason{"", "expired"} {
		evs, err := a.Withdraw(rid("r1"), r, t0.Add(time.Minute))
		wantErr(t, err, shared.ErrInvalidValue)
		if evs != nil || len(a.Orders()) != 3 {
			t.Fatal("a failed withdrawal raises nothing and changes nothing")
		}
	}
}

func TestFR_AUC_03_WithdrawOnlyWhileCollecting(t *testing.T) {
	t.Run("scheduled", func(t *testing.T) {
		a := newAuc(t)
		_, err := a.Withdraw(rid("r1"), events.WithdrawReasonCured, t0)
		wantErr(t, err, shared.ErrInvalidTransition)
	})
	t.Run("cleared", func(t *testing.T) {
		a := threeOrders(t)
		clearOnly(t, a)
		evs, err := a.Withdraw(rid("r1"), events.WithdrawReasonCured, cutoff.Add(time.Second))
		wantErr(t, err, shared.ErrInvalidTransition)
		if evs != nil {
			t.Fatal("no events on failure")
		}
	})
}

func TestD68_WithdrawAfterClearIsInvalidTransition(t *testing.T) {
	// D-68: once the auction left Collecting (same Tx as AuctionCleared) a cure or
	// cancel can no longer withdraw an order; the aggregate refuses it.
	a := threeOrders(t)
	place(t, a, "b1", "p1", "100", "22", t0.Add(time.Second))
	clearOnly(t, a)
	for _, id := range []string{"r1", "r2", "r3", "unknown"} {
		_, err := a.Withdraw(rid(id), events.WithdrawReasonCancelled, cutoff.Add(time.Second))
		wantErr(t, err, shared.ErrInvalidTransition)
	}
}

func TestFR_AUC_03_WithdrawnOrderIsNotSold(t *testing.T) {
	a := threeOrders(t)
	place(t, a, "b1", "p1", "100", "100", t0.Add(time.Second))
	if _, err := a.Withdraw(rid("r2"), events.WithdrawReasonCured, t0.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	c := clearOnly(t, a)
	for _, f := range c.Fills {
		if f.RequestID == "r2" {
			t.Fatalf("withdrawn request r2 was filled: %s", leg(f))
		}
	}
	for _, u := range c.Unfilled {
		if u.RequestID == "r2" {
			t.Fatal("a withdrawn request is not returned to the queue by the auction (Liquidation owns it)")
		}
	}
	wantList(t, "fills", legs(c.Fills), []string{"r1<-b1:10@100", "r3<-b1:7@100"})
}

func TestFR_AUC_03_WithdrawingEveryOrderLeavesNothingToSell(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "10", 500))
	if _, err := a.Withdraw(rid("r1"), events.WithdrawReasonCured, t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(a.Orders()) != 0 || a.State() != shared.AuctionStateCollecting {
		t.Fatal("the auction stays Collecting until cutoff with an empty sell side")
	}
}
