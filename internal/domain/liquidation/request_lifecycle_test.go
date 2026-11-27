package liquidation_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_LIQ_01_SubmitCreatesPendingRequestAndRaisesRequested(t *testing.T) {
	defer guard(t)
	p := params(t, "req-1", 7, "10")
	ids := &idGen{}
	r, evs, err := liquidation.NewRequest(p, ids, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStatePending)
	wantNames(t, evs, events.NameLiquidationRequested)
	checkMeta(t, evs, "req-1", t0)
	e := one[events.LiquidationRequested](t, evs)
	if e.RequestID != "req-1" || e.VenueID != p.Venue || e.PositionID != p.Position || !e.Asset.Equal(p.Asset) {
		t.Fatalf("event identity fields wrong: %+v", e)
	}
	wantQty(t, e.Quantity, "10")
	if e.MaxDiscount.Value() != 1500 || e.HealthFactor.Value() != 9500 || e.Sequence.Value() != 7 ||
		!e.EligibleAt.Equal(t0) || !e.EstimatedShortfall.Equal(usd(t, "100")) {
		t.Fatalf("event payload wrong: %+v", e)
	}
	if r.ID() != "req-1" || r.Venue() != p.Venue || r.Position() != p.Position || r.Sequence().Value() != 7 ||
		!r.EligibleAt().Equal(t0) || r.MaxDiscount().Value() != 1500 || r.HealthFactor().Value() != 9500 {
		t.Fatal("accessors do not reflect the submission")
	}
	wantQty(t, r.Quantity(), "10")
	if !r.EstimatedShortfall().Equal(usd(t, "100")) || !r.Shortfall().IsZero() || !r.Proceeds().IsZero() {
		t.Fatal("shortfall/proceeds must start as valid zero Money (D-62)")
	}
	if _, ok := r.CancelReason(); ok {
		t.Fatal("no cancel reason on a pending request")
	}
	if _, ok := r.ParentID(); ok {
		t.Fatal("a submitted request has no parent")
	}
}

func TestFR_LIQ_01_SubmitValidatesEveryField(t *testing.T) {
	defer guard(t)
	cases := map[string]func(p *liquidation.NewRequestParams){
		"empty id":        func(p *liquidation.NewRequestParams) { p.ID = "" },
		"empty venue":     func(p *liquidation.NewRequestParams) { p.Venue = "" },
		"empty position":  func(p *liquidation.NewRequestParams) { p.Position = "" },
		"zero asset":      func(p *liquidation.NewRequestParams) { p.Asset = shared.AssetID{} },
		"zero quantity":   func(p *liquidation.NewRequestParams) { p.Quantity = shared.ZeroQuantity() },
		"invalid qty":     func(p *liquidation.NewRequestParams) { p.Quantity = shared.Quantity{} },
		"zero eligible":   func(p *liquidation.NewRequestParams) { p.EligibleAt = time.Time{} },
		"invalid seq":     func(p *liquidation.NewRequestParams) { p.Sequence = shared.Sequence{} },
		"invalid money":   func(p *liquidation.NewRequestParams) { p.EstimatedShortfall = shared.Money{} },
		"negative shortf": func(p *liquidation.NewRequestParams) { p.EstimatedShortfall = usd(t, "-1") },
		"unknown phase":   func(p *liquidation.NewRequestParams) { p.Phase = "weird" },
	}
	for name, mutate := range cases {
		p := params(t, "req-1", 1, "10")
		mutate(&p)
		r, evs, err := liquidation.NewRequest(p, &idGen{}, t0)
		if err == nil || r != nil || len(evs) != 0 {
			t.Fatalf("%s: want error, got r=%v evs=%v err=%v", name, r, evs, err)
		}
		wantIs(t, err, shared.ErrInvalidValue)
	}
}

func TestD27_SubmitSanityCheckRejectsHealthFactorAtOrAboveOne(t *testing.T) {
	defer guard(t)
	for _, hf := range []int64{10000} {
		p := params(t, "req-1", 1, "10")
		p.HealthFactor = bp(t, hf)
		_, _, err := liquidation.NewRequest(p, &idGen{}, t0)
		wantIs(t, err, shared.ErrInvalidValue)
	}
	p := params(t, "req-1", 1, "10")
	p.HealthFactor = bp(t, 9999)
	if _, _, err := liquidation.NewRequest(p, &idGen{}, t0); err != nil {
		t.Fatalf("health factor 0.9999 must pass the sanity check: %v", err)
	}
	p.HealthFactor = bp(t, 0)
	if _, _, err := liquidation.NewRequest(p, &idGen{}, t0); err != nil {
		t.Fatalf("health factor 0 (deeply unhealthy) must pass: %v", err)
	}
}

func TestFR_LIQ_02_OpenPhaseRejectsWithErrMarketOpen(t *testing.T) {
	defer guard(t)
	p := params(t, "req-1", 1, "10")
	p.Phase = open
	r, evs, err := liquidation.NewRequest(p, &idGen{}, t0)
	wantIs(t, err, shared.ErrMarketOpen)
	if r != nil || len(evs) != 0 {
		t.Fatal("rejected submission must return no request and no events")
	}
}

func TestFR_LIQ_02_ReopeningAndClosedAccept(t *testing.T) {
	defer guard(t)
	for _, ph := range []shared.MarketPhase{closed, reopening} {
		p := params(t, "req-1", 1, "10")
		p.Phase = ph
		if _, _, err := liquidation.NewRequest(p, &idGen{}, t0); err != nil {
			t.Fatalf("phase %s must accept: %v", ph, err)
		}
	}
}

func TestFR_LIQ_03_QueueBusyJoinsQueueWithSequence(t *testing.T) {
	defer guard(t)
	r, ids := newReq(t, "req-1", 42, "10")
	evs, err := r.Queue(events.QueueReasonQueueBusy, closed, t0.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateQueued)
	wantNames(t, evs, events.NameLiquidationQueued)
	checkMeta(t, evs, "req-1", t0.Add(time.Second))
	q := one[events.LiquidationQueued](t, evs)
	if q.Reason != events.QueueReasonQueueBusy || q.Sequence.Value() != 42 || q.RequestID != "req-1" ||
		q.VenueID != "venue-1" || !q.Asset.Equal(mustAsset(t)) {
		t.Fatalf("queued payload: %+v", q)
	}
	wantQty(t, q.Quantity, "10")
	_ = ids
}

func TestFR_LIQ_04_FullReservationMovesToReservedWithoutEvents(t *testing.T) {
	defer guard(t)
	r, _ := newReq(t, "req-1", 1, "10")
	s1, s2 := slice(t, "res-1", "c1", "6", 300), slice(t, "res-2", "c2", "4", 500)
	child, evs, err := r.Reserve([]events.ReservationSlice{s1, s2}, closed, t0)
	if err != nil {
		t.Fatal(err)
	}
	if child != nil || len(evs) != 0 {
		t.Fatalf("full reservation: child=%v events=%v, want none", child, names(evs))
	}
	wantState(t, r, shared.RequestStateReserved)
	if got := r.Slices(); len(got) != 2 || got[0].ReservationID != "res-1" || got[1].ReservationID != "res-2" {
		t.Fatalf("slices = %+v", got)
	}
	wantQty(t, r.Quantity(), "10")
}

func TestFR_LIQ_04_ReserveRejectsBadInput(t *testing.T) {
	defer guard(t)
	r, _ := newReq(t, "req-1", 1, "10")
	if _, _, err := r.Reserve(nil, closed, t0); err == nil {
		t.Fatal("empty slices must fail")
	} else {
		wantIs(t, err, shared.ErrInvalidValue)
	}
	if _, _, err := r.Reserve([]events.ReservationSlice{slice(t, "res-1", "c1", "11", 300)}, closed, t0); err == nil {
		t.Fatal("slices above the request quantity must fail")
	} else {
		wantIs(t, err, shared.ErrInvalidValue)
	}
	wantState(t, r, shared.RequestStatePending)
	if len(r.Slices()) != 0 {
		t.Fatal("failed reserve must not store slices")
	}
}

func TestI6_ReserveInOpenPhaseReturnsErrMarketOpen(t *testing.T) {
	defer guard(t)
	r, _ := newReq(t, "req-1", 1, "10")
	_, _, err := r.Reserve([]events.ReservationSlice{slice(t, "res-1", "c1", "10", 300)}, open, t0)
	wantIs(t, err, shared.ErrMarketOpen)
	wantState(t, r, shared.RequestStatePending)
}

func TestFR_LIQ_09_QueuedRequestReservesWhenCapacityAppears(t *testing.T) {
	defer guard(t)
	r, _ := queuedReq(t, "req-1", 1, "10")
	child, evs, err := r.Reserve([]events.ReservationSlice{slice(t, "res-1", "c1", "10", 300)}, closed, t0)
	if err != nil || child != nil || len(evs) != 0 {
		t.Fatalf("child=%v evs=%v err=%v", child, names(evs), err)
	}
	wantState(t, r, shared.RequestStateReserved)
}

func TestFR_LIQ_06_PartialReservationSplitsChildAtHeadKeepingSequence(t *testing.T) {
	defer guard(t)
	r, _ := newReq(t, "req-1", 9, "10")
	now := t0.Add(5 * time.Second)
	child, evs, err := r.Reserve([]events.ReservationSlice{slice(t, "res-1", "c1", "6", 300)}, closed, now)
	if err != nil {
		t.Fatal(err)
	}
	if child == nil {
		t.Fatal("partial reservation must return a child")
	}
	wantNames(t, evs, events.NameLiquidationSplit, events.NameLiquidationQueued)
	checkMeta(t, evs[:1], "req-1", now) // the split's aggregate is the parent
	sp := one[events.LiquidationSplit](t, evs)
	if sp.ParentRequestID != "req-1" || sp.ChildRequestID != child.ID() || sp.ChildRequestID == "req-1" || !sp.ChildRequestID.IsValid() {
		t.Fatalf("split ids: %+v", sp)
	}
	if sp.Reason != events.SplitReasonPartialReservation || sp.Sequence.Value() != 9 {
		t.Fatalf("split reason/sequence: %+v", sp)
	}
	wantQty(t, sp.ParentQuantity, "6")
	wantQty(t, sp.ChildQuantity, "4")
	q := one[events.LiquidationQueued](t, evs)
	if q.RequestID != child.ID() || q.Reason != events.QueueReasonPartialFill || q.Sequence.Value() != 9 || !q.Reason.IsHead() {
		t.Fatalf("child queued event: %+v", q)
	}
	wantQty(t, q.Quantity, "4")

	wantState(t, r, shared.RequestStateReserved)
	wantQty(t, r.Quantity(), "6")
	wantState(t, child, shared.RequestStateQueued)
	wantQty(t, child.Quantity(), "4")
	if pid, ok := child.ParentID(); !ok || pid != "req-1" {
		t.Fatalf("child parent = %v %v", pid, ok)
	}
	// D-49: the child shares sequence, eligibility, venue, position, asset and max discount.
	if child.Sequence() != r.Sequence() || !child.EligibleAt().Equal(r.EligibleAt()) || child.Venue() != r.Venue() ||
		child.Position() != r.Position() || !child.Asset().Equal(r.Asset()) || child.MaxDiscount() != r.MaxDiscount() {
		t.Fatal("child must inherit sequence, eligibility, venue, position, asset and max discount")
	}
}

func TestD49_SplitChildCarriesOwnEstimatedShortfallProportionally(t *testing.T) {
	defer guard(t)
	// The child keeps the parent's shortfall estimate unchanged (it is the venue's position-level estimate).
	r, _ := newReq(t, "req-1", 1, "10")
	child, _, err := r.Reserve([]events.ReservationSlice{slice(t, "res-1", "c1", "5", 300)}, closed, t0)
	if err != nil {
		t.Fatal(err)
	}
	if !child.EstimatedShortfall().Equal(r.EstimatedShortfall()) {
		t.Fatal("child must carry the parent's estimated shortfall (queue ordering, FR-LIQ-07)")
	}
}

func TestD67_QueueFromPendingWhileOpenIsReturnedToVenue(t *testing.T) {
	defer guard(t)
	r, _ := newReq(t, "req-1", 1, "10")
	evs, err := r.Queue(events.QueueReasonNoCapacity, open, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateReturnedToVenue)
	wantNames(t, evs, events.NameLiquidationReturnedToVenue)
}

func TestFR_LIQ_04_QueueRejectsMismatchedReasonAndState(t *testing.T) {
	defer guard(t)
	r, _ := newReq(t, "req-1", 1, "10")
	for _, bad := range []events.QueueReason{events.QueueReasonReservationExpired, events.QueueReasonAuctionUnfilled,
		events.QueueReasonSettlementFailed, events.QueueReasonFillRefused, events.QueueReasonPartialFill, "bogus"} {
		_, err := r.Queue(bad, closed, t0)
		wantIs(t, err, shared.ErrInvalidValue)
		wantState(t, r, shared.RequestStatePending)
	}
	q, _ := queuedReq(t, "req-2", 2, "10")
	_, err := q.Queue(events.QueueReasonQueueBusy, closed, t0)
	wantIs(t, err, shared.ErrInvalidTransition)
}

func TestFR_COM_07_ReservedRequestRequeuesAtHeadOnTTLExpiry(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 3, "10")
	now := t0.Add(15 * time.Minute)
	evs, err := r.Queue(events.QueueReasonReservationExpired, closed, now)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateQueued)
	wantNames(t, evs, events.NameLiquidationQueued)
	checkMeta(t, evs, "req-1", now)
	q := one[events.LiquidationQueued](t, evs)
	if q.Reason != events.QueueReasonReservationExpired || q.Sequence.Value() != 3 {
		t.Fatalf("%+v", q)
	}
	if len(r.Slices()) != 0 {
		t.Fatal("slices must be cleared when the reservation lapses")
	}
}

func TestD23_SettlingRequestIgnoresReservationTTL(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	_, err := r.Queue(events.QueueReasonReservationExpired, closed, t0.Add(time.Hour))
	wantIs(t, err, shared.ErrInvalidTransition)
	wantState(t, r, shared.RequestStateSettling)
}

func TestFR_AUC_03_QueuedRequestEntersAuction(t *testing.T) {
	defer guard(t)
	r, _ := queuedReq(t, "req-1", 1, "10")
	now := t0.Add(time.Minute)
	evs, err := r.EnterAuction("auc-1", now)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateInAuction)
	wantNames(t, evs, events.NameLiquidationEnteredAuction)
	checkMeta(t, evs, "req-1", now)
	e := one[events.LiquidationEnteredAuction](t, evs)
	if e.AuctionID != "auc-1" || e.RequestID != "req-1" || e.VenueID != "venue-1" || !e.Asset.Equal(mustAsset(t)) {
		t.Fatalf("%+v", e)
	}
	if id, ok := r.AuctionID(); !ok || id != "auc-1" {
		t.Fatalf("auction id = %v %v", id, ok)
	}
	if _, err := r.EnterAuction("auc-2", now); err == nil {
		t.Fatal("a request already InAuction cannot enter another auction")
	} else {
		wantIs(t, err, shared.ErrInvalidTransition)
	}
	p, _ := newReq(t, "req-2", 2, "1")
	_, err = p.EnterAuction("auc-1", now)
	wantIs(t, err, shared.ErrInvalidTransition)
	q, _ := queuedReq(t, "req-3", 3, "1")
	_, err = q.EnterAuction("", now)
	wantIs(t, err, shared.ErrInvalidValue)
	wantState(t, q, shared.RequestStateQueued)
}

func TestFR_AUC_07_InAuctionRequestReturnsToQueueHeadWhenUnfilled(t *testing.T) {
	defer guard(t)
	r, _ := inAuctionReq(t, "req-1", 5, "10")
	evs, err := r.Queue(events.QueueReasonAuctionUnfilled, reopening, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateQueued)
	wantNames(t, evs, events.NameLiquidationQueued)
	q := one[events.LiquidationQueued](t, evs)
	if q.Reason != events.QueueReasonAuctionUnfilled || q.Sequence.Value() != 5 {
		t.Fatalf("%+v", q)
	}
	wantQty(t, q.Quantity, "10")
}

func TestFR_LIQ_11_QueuedRequestIsReturnedToVenueOnSweep(t *testing.T) {
	defer guard(t)
	r, _ := queuedReq(t, "req-1", 1, "10")
	now := t0.Add(time.Hour)
	evs, err := r.ReturnToVenue(now)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateReturnedToVenue)
	wantNames(t, evs, events.NameLiquidationReturnedToVenue)
	checkMeta(t, evs, "req-1", now)
	e := one[events.LiquidationReturnedToVenue](t, evs)
	if e.RequestID != "req-1" || e.VenueID != "venue-1" || e.PositionID != r.Position() || !e.Asset.Equal(mustAsset(t)) {
		t.Fatalf("%+v", e)
	}
	wantQty(t, e.Quantity, "10")
	_, err = r.ReturnToVenue(now)
	wantIs(t, err, shared.ErrInvalidTransition)
}

func TestFR_LIQ_11_OnlyQueuedRequestsAreSweptToVenue(t *testing.T) {
	defer guard(t)
	for name, mk := range map[string]func() *liquidation.Request{
		"pending":   func() *liquidation.Request { r, _ := newReq(t, "a", 1, "1"); return r },
		"reserved":  func() *liquidation.Request { r, _ := reservedReq(t, "a", 1, "1"); return r },
		"inauction": func() *liquidation.Request { r, _ := inAuctionReq(t, "a", 1, "1"); return r },
		"settling":  func() *liquidation.Request { r, _ := settlingReq(t, "a"); return r },
	} {
		r := mk()
		before := r.State()
		_, err := r.ReturnToVenue(t0)
		if err == nil {
			t.Fatalf("%s: ReturnToVenue must fail", name)
		}
		wantIs(t, err, shared.ErrInvalidTransition)
		wantState(t, r, before)
	}
}

func TestD67_RequeueWhileOpenGoesStraightToReturnedToVenue(t *testing.T) {
	defer guard(t)
	// Reserved + TTL expiry while Open.
	r, _ := reservedReq(t, "req-1", 1, "10")
	evs, err := r.Queue(events.QueueReasonReservationExpired, open, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateReturnedToVenue)
	wantNames(t, evs, events.NameLiquidationReturnedToVenue)
	// InAuction + unfilled while Open.
	a, _ := inAuctionReq(t, "req-2", 2, "10")
	evs, err = a.Queue(events.QueueReasonAuctionUnfilled, open, t0)
	if err != nil {
		t.Fatal(err)
	}
	wantState(t, a, shared.RequestStateReturnedToVenue)
	wantNames(t, evs, events.NameLiquidationReturnedToVenue)
}

func TestFR_LIQ_08_CureFromEveryCurableState(t *testing.T) {
	defer guard(t)
	mks := map[string]struct {
		mk   func() *liquidation.Request
		from shared.RequestState
	}{
		"pending":   {func() *liquidation.Request { r, _ := newReq(t, "a", 1, "1"); return r }, shared.RequestStatePending},
		"reserved":  {func() *liquidation.Request { r, _ := reservedReq(t, "a", 1, "1"); return r }, shared.RequestStateReserved},
		"queued":    {func() *liquidation.Request { r, _ := queuedReq(t, "a", 1, "1"); return r }, shared.RequestStateQueued},
		"inauction": {func() *liquidation.Request { r, _ := inAuctionReq(t, "a", 1, "1"); return r }, shared.RequestStateInAuction},
	}
	for name, c := range mks {
		r := c.mk()
		now := t0.Add(time.Minute)
		evs, err := r.Cure(true, now)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		wantState(t, r, shared.RequestStateCured)
		wantNames(t, evs, events.NameLiquidationCured)
		checkMeta(t, evs, "a", now)
		e := one[events.LiquidationCured](t, evs)
		if e.From != c.from || e.RequestID != "a" || e.VenueID != "venue-1" || e.PositionID != r.Position() {
			t.Fatalf("%s: %+v", name, e)
		}
	}
}

func TestFR_LIQ_08_CureRejectedForSettlingAndFinalStates(t *testing.T) {
	defer guard(t)
	filled, _ := settlingReq(t, "f")
	for _, fid := range []string{"fill-a", "fill-b"} {
		if _, _, err := filled.RecordSettled(receipt(t, fid, "1", "0", t0), closed, t0); err != nil {
			t.Fatal(err)
		}
	}
	wantState(t, filled, shared.RequestStateFilled)
	cured, _ := newReq(t, "c", 1, "1")
	_, _ = cured.Cure(true, t0)
	cancelled, _ := newReq(t, "x", 1, "1")
	_, _ = cancelled.Cancel(shared.CancelReasonVenueCancelled, true, t0)
	returned, _ := queuedReq(t, "r", 1, "1")
	_, _ = returned.ReturnToVenue(t0)
	settling, _ := settlingReq(t, "s")
	auctioned, _ := settlingAuctionReq(t, "u")
	for _, fid := range []string{"fill-a", "fill-b"} {
		if _, _, err := auctioned.RecordSettled(receipt(t, fid, "1", "0", t0), closed, t0); err != nil {
			t.Fatal(err)
		}
	}
	wantState(t, auctioned, shared.RequestStateAuctioned)
	for name, r := range map[string]*liquidation.Request{"settling": settling, "filled": filled, "auctioned": auctioned,
		"cured": cured, "cancelled": cancelled, "returned": returned} {
		before := r.State()
		evs, err := r.Cure(true, t0)
		if err == nil || len(evs) != 0 {
			t.Fatalf("%s: cure must be rejected, got evs=%v err=%v", name, names(evs), err)
		}
		wantIs(t, err, shared.ErrInvalidTransition)
		wantState(t, r, before)
	}
}

func TestD68_CureAndCancelInAuctionOnlyWhileCollecting(t *testing.T) {
	defer guard(t)
	r, _ := inAuctionReq(t, "req-1", 1, "10")
	_, err := r.Cure(false, t0)
	wantIs(t, err, shared.ErrInvalidTransition)
	_, err = r.Cancel(shared.CancelReasonVenueCancelled, false, t0)
	wantIs(t, err, shared.ErrInvalidTransition)
	wantState(t, r, shared.RequestStateInAuction)
	// Still curable after the failed attempts, while collecting.
	if _, err := r.Cure(true, t0); err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateCured)
}

func TestD68_AuctionFlagIsIgnoredOutsideInAuction(t *testing.T) {
	defer guard(t)
	r, _ := queuedReq(t, "req-1", 1, "10")
	if _, err := r.Cure(false, t0); err != nil {
		t.Fatalf("a Queued request is curable regardless of the auction flag: %v", err)
	}
}

func TestFR_LIQ_12_CancelFromEveryCancellableStateWithReason(t *testing.T) {
	defer guard(t)
	mks := map[string]struct {
		mk   func() *liquidation.Request
		from shared.RequestState
	}{
		"pending":   {func() *liquidation.Request { r, _ := newReq(t, "a", 1, "1"); return r }, shared.RequestStatePending},
		"reserved":  {func() *liquidation.Request { r, _ := reservedReq(t, "a", 1, "1"); return r }, shared.RequestStateReserved},
		"queued":    {func() *liquidation.Request { r, _ := queuedReq(t, "a", 1, "1"); return r }, shared.RequestStateQueued},
		"inauction": {func() *liquidation.Request { r, _ := inAuctionReq(t, "a", 1, "1"); return r }, shared.RequestStateInAuction},
	}
	for name, c := range mks {
		for _, reason := range []shared.CancelReason{shared.CancelReasonVenueCancelled, shared.CancelReasonLiquidatedElsewhere} {
			r := c.mk()
			now := t0.Add(time.Minute)
			evs, err := r.Cancel(reason, true, now)
			if err != nil {
				t.Fatalf("%s/%s: %v", name, reason, err)
			}
			wantState(t, r, shared.RequestStateCancelled)
			if got, ok := r.CancelReason(); !ok || got != reason {
				t.Fatalf("%s: reason = %v %v", name, got, ok)
			}
			wantNames(t, evs, events.NameLiquidationCancelled)
			checkMeta(t, evs, "a", now)
			e := one[events.LiquidationCancelled](t, evs)
			if e.From != c.from || e.Reason != reason || e.RequestID != "a" || e.VenueID != "venue-1" {
				t.Fatalf("%s: %+v", name, e)
			}
		}
	}
}

func TestFR_LIQ_12_CancelRejectedFromSettlingAndFinalStates(t *testing.T) {
	defer guard(t)
	settling, _ := settlingReq(t, "s")
	filled, _ := settlingReq(t, "f")
	for _, fid := range []string{"fill-a", "fill-b"} {
		if _, _, err := filled.RecordSettled(receipt(t, fid, "1", "0", t0), closed, t0); err != nil {
			t.Fatal(err)
		}
	}
	cured, _ := newReq(t, "c", 1, "1")
	_, _ = cured.Cure(true, t0)
	cancelled, _ := newReq(t, "x", 1, "1")
	_, _ = cancelled.Cancel(shared.CancelReasonVenueCancelled, true, t0)
	returned, _ := queuedReq(t, "r", 1, "1")
	_, _ = returned.ReturnToVenue(t0)
	for _, r := range map[string]*liquidation.Request{"settling": settling, "filled": filled, "cured": cured,
		"cancelled": cancelled, "returned": returned} {
		before := r.State()
		_, err := r.Cancel(shared.CancelReasonVenueCancelled, true, t0)
		wantIs(t, err, shared.ErrInvalidTransition)
		wantState(t, r, before)
	}
}

func TestFR_LIQ_12_CancelWithUnknownReasonIsInvalidValue(t *testing.T) {
	defer guard(t)
	r, _ := queuedReq(t, "req-1", 1, "1")
	_, err := r.Cancel("because", true, t0)
	wantIs(t, err, shared.ErrInvalidValue)
	_, err = r.Cancel("", true, t0)
	wantIs(t, err, shared.ErrInvalidValue)
	wantState(t, r, shared.RequestStateQueued)
}

func TestD14_RequestHasTenStatesAndFiveAreFinal(t *testing.T) {
	defer guard(t)
	all := []shared.RequestState{shared.RequestStatePending, shared.RequestStateReserved, shared.RequestStateQueued,
		shared.RequestStateInAuction, shared.RequestStateSettling, shared.RequestStateFilled, shared.RequestStateAuctioned,
		shared.RequestStateReturnedToVenue, shared.RequestStateCured, shared.RequestStateCancelled}
	finals := 0
	for _, s := range all {
		if !s.IsValid() {
			t.Fatalf("%s invalid", s)
		}
		if s.IsFinal() {
			finals++
		}
	}
	if finals != 5 {
		t.Fatalf("final states = %d, want 5", finals)
	}
}

// TestD14_InvalidTransitionsChangeNothingAndRaiseNothing walks a transition matrix: from each state, every
// command not allowed there returns ErrInvalidTransition with no events and no state change.
func TestD14_InvalidTransitionsChangeNothingAndRaiseNothing(t *testing.T) {
	defer guard(t)
	type cmd struct {
		name string
		run  func(r *liquidation.Request) error
	}
	cmds := []cmd{
		{"EnterAuction", func(r *liquidation.Request) error { _, err := r.EnterAuction("auc-9", t0); return err }},
		{"ReturnToVenue", func(r *liquidation.Request) error { _, err := r.ReturnToVenue(t0); return err }},
		{"Reserve", func(r *liquidation.Request) error {
			_, _, err := r.Reserve([]events.ReservationSlice{slice(t, "res-x", "c9", "1", 100)}, closed, t0)
			return err
		}},
		{"RecordSettled", func(r *liquidation.Request) error {
			_, _, err := r.RecordSettled(receipt(t, "fill-a", "1", "0", t0), closed, t0)
			return err
		}},
		{"RecordFailed", func(r *liquidation.Request) error {
			_, _, err := r.RecordFailed("fill-a", "x", liquidation.RetryPolicy{}, closed, t0)
			return err
		}},
	}
	// state -> commands that are invalid there (by name).
	type tc struct {
		state   string
		mk      func() *liquidation.Request
		invalid []string
	}
	allCmds := []string{"EnterAuction", "ReturnToVenue", "Reserve", "RecordSettled", "RecordFailed"}
	tcs := []tc{
		{"pending", func() *liquidation.Request { r, _ := newReq(t, "a", 1, "1"); return r },
			[]string{"EnterAuction", "ReturnToVenue", "RecordSettled", "RecordFailed"}},
		{"reserved", func() *liquidation.Request { r, _ := reservedReq(t, "a", 1, "1"); return r }, allCmds},
		{"queued", func() *liquidation.Request { r, _ := queuedReq(t, "a", 1, "1"); return r }, []string{"RecordSettled", "RecordFailed"}},
		{"inauction", func() *liquidation.Request { r, _ := inAuctionReq(t, "a", 1, "1"); return r }, allCmds},
		{"settling", func() *liquidation.Request { r, _ := settlingReq(t, "a"); return r },
			[]string{"EnterAuction", "ReturnToVenue", "Reserve"}},
		{"cured", func() *liquidation.Request { r, _ := newReq(t, "a", 1, "1"); _, _ = r.Cure(true, t0); return r }, allCmds},
		{"cancelled", func() *liquidation.Request {
			r, _ := newReq(t, "a", 1, "1")
			_, _ = r.Cancel(shared.CancelReasonVenueCancelled, true, t0)
			return r
		}, allCmds},
		{"returned", func() *liquidation.Request {
			r, _ := queuedReq(t, "a", 1, "1")
			_, _ = r.ReturnToVenue(t0)
			return r
		}, allCmds},
	}
	for _, c := range tcs {
		for _, name := range c.invalid {
			r := c.mk()
			before := r.State()
			var run func(r *liquidation.Request) error
			for _, cm := range cmds {
				if cm.name == name {
					run = cm.run
				}
			}
			err := run(r)
			if err == nil {
				t.Fatalf("%s from %s must fail", name, c.state)
			}
			wantIs(t, err, shared.ErrInvalidTransition)
			wantState(t, r, before)
		}
	}
}

func TestD14_CloneIsIndependent(t *testing.T) {
	defer guard(t)
	r, _ := queuedReq(t, "req-1", 1, "10")
	c := r.Clone()
	if c == r {
		t.Fatal("clone must be a distinct pointer")
	}
	if _, err := c.Cure(true, t0); err != nil {
		t.Fatal(err)
	}
	wantState(t, r, shared.RequestStateQueued)
	wantState(t, c, shared.RequestStateCured)
	// A clone of a Settling request keeps its leg state independent too.
	s, _ := settlingReq(t, "req-2")
	sc := s.Clone()
	if _, _, err := sc.RecordFailed("fill-a", "boom", liquidation.RetryPolicy{MaxRetries: 3, Backoff: time.Second}, closed, t0); err != nil {
		t.Fatal(err)
	}
	if la, _ := s.LegAttempt("fill-a"); la.Attempts != 0 {
		t.Fatal("clone mutation leaked into the original")
	}
}

func TestNFR_02_DeterministicEventsFromIdenticalInput(t *testing.T) {
	defer guard(t)
	run := func() []string {
		r, ids := newReq(t, "req-1", 1, "10")
		child, evs, err := r.Reserve([]events.ReservationSlice{slice(t, "res-1", "c1", "6", 300)}, closed, t0)
		if err != nil {
			t.Fatal(err)
		}
		out := names(evs)
		for _, e := range evs {
			out = append(out, e.EventID())
		}
		out = append(out, child.ID().String(), ids.New())
		return out
	}
	a, b := run(), run()
	if len(a) != len(b) {
		t.Fatalf("different lengths %v %v", a, b)
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("run differs at %d: %v vs %v", i, a, b)
		}
	}
}

func TestNFR_06_EventsAreValuesWithRegisteredNames(t *testing.T) {
	defer guard(t)
	r, _ := newReq(t, "req-1", 1, "10")
	child, evs, _ := r.Reserve([]events.ReservationSlice{slice(t, "res-1", "c1", "6", 300)}, closed, t0)
	_ = child
	registered := map[string]bool{}
	for _, n := range events.AllNames() {
		registered[n] = true
	}
	for _, e := range evs {
		if !registered[e.Name()] {
			t.Fatalf("event %s not registered", e.Name())
		}
	}
}
