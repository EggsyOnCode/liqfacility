package liquidation_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// FR-LIQ-10: every state change is reported, so the venue gateway can notify the venue. The domain side is that
// each state-changing command raises at least one event naming the request.
func TestFR_LIQ_10_EveryStateChangeRaisesAnEventForTheRequest(t *testing.T) {
	defer guard(t)
	type step struct {
		name string
		run  func() ([]events.Event, shared.RequestState, shared.RequestState)
	}
	r1, _ := newReq(t, "a", 1, "1")
	r2, _ := newReq(t, "b", 2, "1")
	r3, _ := queuedReq(t, "c", 3, "1")
	r4, _ := queuedReq(t, "d", 4, "1")
	r5, _ := reservedReq(t, "e", 5, "1")
	steps := []step{
		{"queue", func() ([]events.Event, shared.RequestState, shared.RequestState) {
			b := r1.State()
			e, _ := r1.Queue(events.QueueReasonQueueBusy, closed, t0)
			return e, b, r1.State()
		}},
		{"cure", func() ([]events.Event, shared.RequestState, shared.RequestState) {
			b := r2.State()
			e, _ := r2.Cure(true, t0)
			return e, b, r2.State()
		}},
		{"auction", func() ([]events.Event, shared.RequestState, shared.RequestState) {
			b := r3.State()
			e, _ := r3.EnterAuction("auc-1", t0)
			return e, b, r3.State()
		}},
		{"return", func() ([]events.Event, shared.RequestState, shared.RequestState) {
			b := r4.State()
			e, _ := r4.ReturnToVenue(t0)
			return e, b, r4.State()
		}},
		{"cancel", func() ([]events.Event, shared.RequestState, shared.RequestState) {
			b := r5.State()
			e, _ := r5.Cancel(shared.CancelReasonLiquidatedElsewhere, true, t0)
			return e, b, r5.State()
		}},
	}
	for _, s := range steps {
		evs, before, after := s.run()
		if before == after {
			t.Fatalf("%s: state did not change", s.name)
		}
		if len(evs) == 0 {
			t.Fatalf("%s: state change %s -> %s raised no event", s.name, before, after)
		}
		for _, e := range evs {
			if e.AggregateID() == "" {
				t.Fatalf("%s: event without aggregate", s.name)
			}
		}
	}
	// Decide-fill and the receipts too.
	r, _ := reservedReq(t, "f", 6, "1")
	_, evs, _ := r.DecideFill(decision(t, "", commitLeg(t, "f", "fill-1", "1", "95")), t0)
	if !has[events.LiquidationSettling](evs) {
		t.Fatal("Reserved -> Settling must raise LiquidationSettling")
	}
	_, evs, _ = r.RecordSettled(receipt(t, "fill-1", "95", "0", t0), closed, t0)
	if !has[events.LiquidationFilled](evs) {
		t.Fatal("Settling -> Filled must raise LiquidationFilled")
	}
}

func TestFR_LIQ_14_HealthyFillAllowedRefusedAndUnderwaterEndToEnd(t *testing.T) {
	defer guard(t)
	mk := func(price string, ltv int64) (*liquidation.Request, []events.Event) {
		r, _ := reservedReq(t, "r", 1, "10")
		d := decision(t, "", commitLeg(t, "r", "fill-1", "10", price))
		d.Health.LTVBasisPoints = ltv
		_, evs, err := r.DecideFill(d, t0)
		if err != nil {
			t.Fatal(err)
		}
		return r, evs
	}
	r, _ := mk("90", 8000) // 10% < 20%
	wantState(t, r, shared.RequestStateSettling)
	r, evs := mk("80", 8000) // 20% == 1 - LTV: refused
	wantState(t, r, shared.RequestStateQueued)
	if !has[events.FillRefused](evs) {
		t.Fatal("refusal must raise FillRefused")
	}
	r, evs = mk("50", 10000) // underwater: allowed to cap loss
	wantState(t, r, shared.RequestStateSettling)
	if !one[events.LiquidationSettling](t, evs).Underwater {
		t.Fatal("underwater flag")
	}
}

func TestFR_LIQ_14_FillSizedSoUSDCPaidDoesNotExceedRemainingDebt(t *testing.T) {
	defer guard(t)
	for _, debt := range []string{"1", "250.5", "569.999999", "570", "570.000001", "929.999999", "930", "100000"} {
		r, _ := reservedReq(t, "r", 1, "10")
		d := decision(t, "", commitLeg(t, "r", "fill-a", "6", "95"), commitLeg(t, "r", "fill-b", "4", "90"))
		d.Health.Debt = usd(t, debt)
		_, evs, err := r.DecideFill(d, t0)
		if err != nil {
			t.Fatalf("debt %s: %v", debt, err)
		}
		e := one[events.LiquidationSettling](t, evs)
		paid := usd(t, "0")
		for _, l := range e.Legs {
			n, _ := shared.Notional(l.Quantity, l.Price, shared.RoundDown)
			paid, _ = paid.Add(n)
		}
		if paid.Cmp(d.Health.Debt) > 0 {
			t.Fatalf("debt %s: paid %s exceeds debt", debt, paid)
		}
	}
}

func TestFR_LIQ_14_RefusalLeavesRequestRequeuedNotSettling(t *testing.T) {
	defer guard(t)
	r, _ := inAuctionReq(t, "r", 1, "10")
	d := decision(t, "auc-1", auctionLeg(t, "r", "fill-1", "10", "60"))
	_, evs, _ := r.DecideFill(d, t0)
	wantState(t, r, shared.RequestStateQueued)
	if has[events.LiquidationSettling](evs) {
		t.Fatal("a refused fill never reaches Settling")
	}
	if len(r.Legs()) != 0 {
		t.Fatal("refused legs are not kept")
	}
}

func TestI9_CommitmentFillAtOrAboveRequestFloorOnly(t *testing.T) {
	defer guard(t)
	// Request maximum discount 1500 => floor 85 at reference 100.
	for _, c := range []struct {
		price string
		ok    bool
	}{{"85", true}, {"85.000001", true}, {"84.999999", false}, {"60", false}, {"100", true}} {
		r, _ := reservedReq(t, "r", 1, "10")
		d := decision(t, "", commitLeg(t, "r", "fill-1", "10", c.price))
		d.Health.LTVBasisPoints = 5000
		_, _, err := r.DecideFill(d, t0)
		if c.ok && err != nil {
			t.Fatalf("price %s: %v", c.price, err)
		}
		if !c.ok {
			wantIs(t, err, liquidation.ErrDiscountExceedsMaximum)
		}
	}
}

func TestI5_RequeuedRequestsKeepTheirSequenceAcrossEveryRequeuePath(t *testing.T) {
	defer guard(t)
	// TTL expiry.
	a, _ := reservedReq(t, "a", 17, "1")
	_, _ = a.Queue(events.QueueReasonReservationExpired, closed, t0)
	// Auction unfilled.
	b, _ := inAuctionReq(t, "b", 18, "1")
	_, _ = b.Queue(events.QueueReasonAuctionUnfilled, reopening, t0)
	// Refusal.
	c, _ := reservedReq(t, "c", 19, "1")
	_, _, _ = c.DecideFill(decision(t, "", commitLeg(t, "c", "fill-1", "1", "70")), t0)
	for i, r := range []*liquidation.Request{a, b, c} {
		wantState(t, r, shared.RequestStateQueued)
		if r.Sequence().Value() != uint64(17+i) {
			t.Fatalf("request %s sequence changed to %d", r.ID(), r.Sequence().Value())
		}
		if !r.EligibleAt().Equal(t0) {
			t.Fatal("eligibility changed")
		}
	}
}

func TestI6_FillsOnlyInClosedOrReopening(t *testing.T) {
	defer guard(t)
	for _, ph := range []shared.MarketPhase{closed, reopening} {
		r, _ := reservedReq(t, "r", 1, "1")
		d := decision(t, "", commitLeg(t, "r", "fill-1", "1", "95"))
		d.Phase = ph
		if _, _, err := r.DecideFill(d, t0); err != nil {
			t.Fatalf("%s: %v", ph, err)
		}
	}
	r, _ := reservedReq(t, "r", 1, "1")
	d := decision(t, "", commitLeg(t, "r", "fill-1", "1", "95"))
	d.Phase = open
	_, _, err := r.DecideFill(d, t0)
	wantIs(t, err, shared.ErrMarketOpen)
}

func TestNFR_06_EveryTransitionEventIsCompleteForAudit(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	_, _, _ = r.RecordSettled(receipt(t, "fill-a", "570", "0", t0), closed, t0)
	_, evs, _ := r.RecordSettled(receipt(t, "fill-b", "360", "0", t0), closed, t0)
	for _, e := range evs {
		if e.EventID() == "" || e.AggregateID() != "req-1" || e.OccurredAt().IsZero() || e.Name() == "" {
			t.Fatalf("incomplete event %+v", e)
		}
	}
}
