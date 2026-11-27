package liquidation_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

var policy = liquidation.RetryPolicy{MaxRetries: 2, Backoff: 30 * time.Second}

func fids(ids []shared.FillID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

func TestD61_FirstAttemptDueAtDecisionInstantAndAscendingByFillID(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	if got := r.DueLegs(t0.Add(-time.Nanosecond)); len(got) != 0 {
		t.Fatalf("nothing is due before the decision instant: %v", got)
	}
	got := fids(r.DueLegs(t0))
	if len(got) != 2 || got[0] != "fill-a" || got[1] != "fill-b" {
		t.Fatalf("due legs = %v", got)
	}
	// Ordering is by fill ID regardless of leg order.
	q, _ := reservedReq(t, "req-2", 2, "10")
	d := decision(t, "", commitLeg(t, "req-2", "fill-z", "5", "95"), commitLeg(t, "req-2", "fill-m", "5", "95"))
	_, _, _ = q.DecideFill(d, t0)
	got = fids(q.DueLegs(t0))
	if len(got) != 2 || got[0] != "fill-m" || got[1] != "fill-z" {
		t.Fatalf("due legs = %v", got)
	}
}

func TestD61_DueLegsEmptyUnlessSettling(t *testing.T) {
	defer guard(t)
	r, _ := reservedReq(t, "req-1", 1, "10")
	if len(r.DueLegs(t0.Add(time.Hour))) != 0 {
		t.Fatal("a Reserved request has no due legs")
	}
	q, _ := queuedReq(t, "req-2", 1, "10")
	if len(q.DueLegs(t0.Add(time.Hour))) != 0 {
		t.Fatal("a Queued request has no due legs")
	}
}

func TestD61_FailedAttemptSchedulesNextAttemptOneBackoffLater(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	t1 := t0.Add(5 * time.Second)
	child, evs, err := r.RecordFailed("fill-a", "rpc down", policy, closed, t1)
	if err != nil || child != nil || len(evs) != 0 {
		t.Fatalf("child=%v evs=%v err=%v", child, names(evs), err)
	}
	la, _ := r.LegAttempt("fill-a")
	if la.State != liquidation.LegStatePending || la.Attempts != 1 || !la.NextAttemptAt.Equal(t1.Add(30*time.Second)) {
		t.Fatalf("%+v", la)
	}
	// Not due until the backoff has elapsed; the other leg is untouched and still due.
	due := fids(r.DueLegs(t1.Add(29 * time.Second)))
	if len(due) != 1 || due[0] != "fill-b" {
		t.Fatalf("due at +29s = %v", due)
	}
	due = fids(r.DueLegs(t1.Add(30 * time.Second)))
	if len(due) != 2 {
		t.Fatalf("due at +30s = %v", due)
	}
	// The second failure is spaced from its own instant.
	t2 := t1.Add(31 * time.Second)
	_, _, _ = r.RecordFailed("fill-a", "rpc down", policy, closed, t2)
	la, _ = r.LegAttempt("fill-a")
	if la.Attempts != 2 || !la.NextAttemptAt.Equal(t2.Add(30*time.Second)) {
		t.Fatalf("%+v", la)
	}
	wantState(t, r, shared.RequestStateSettling)
}

func TestD61_RetryThenSuccessSettlesAndCountsAttempts(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	_, _, _ = r.RecordFailed("fill-a", "x", policy, closed, t0)
	_, _, _ = r.RecordSettled(receipt(t, "fill-a", "570", "0", t0), closed, t0.Add(31*time.Second))
	la, _ := r.LegAttempt("fill-a")
	if la.State != liquidation.LegStateSettled || la.Attempts != 2 {
		t.Fatalf("%+v", la)
	}
	for _, id := range r.DueLegs(t0.Add(time.Hour)) {
		if id == "fill-a" {
			t.Fatal("a settled leg is never due again")
		}
	}
}

func TestD61_ZeroRetriesMeansFirstFailureIsFinal(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	p := liquidation.RetryPolicy{MaxRetries: 0, Backoff: time.Second}
	_, _, _ = r.RecordFailed("fill-a", "e1", p, closed, t0)
	la, _ := r.LegAttempt("fill-a")
	if la.State != liquidation.LegStateFailed || la.Attempts != 1 {
		t.Fatalf("%+v", la)
	}
	if got := fids(r.DueLegs(t0.Add(time.Hour))); len(got) != 1 || got[0] != "fill-b" {
		t.Fatalf("failed leg must not be due: %v", got)
	}
}

func failAll(t *testing.T, r *liquidation.Request, p liquidation.RetryPolicy, phase shared.MarketPhase, ids ...string) (*liquidation.Request, []events.Event) {
	t.Helper()
	var child *liquidation.Request
	var all []events.Event
	for _, id := range ids {
		for i := 0; i <= p.MaxRetries; i++ {
			c, evs, err := r.RecordFailed(shared.FillID(id), "boom-"+id, p, phase, t0.Add(time.Duration(i+1)*time.Minute))
			if err != nil {
				t.Fatalf("RecordFailed %s #%d: %v", id, i+1, err)
			}
			if c != nil {
				child = c
			}
			all = append(all, evs...)
		}
	}
	return child, all
}

func TestFR_LIQ_13_AllLegsFailedAfterNRetriesRequeuesAtHeadWithSettlementFailed(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	child, evs := failAll(t, r, policy, closed, "fill-a", "fill-b")
	if child != nil {
		t.Fatal("no leg settled: the request itself is requeued, no child")
	}
	wantState(t, r, shared.RequestStateQueued)
	wantNames(t, evs, events.NameSettlementFailed, events.NameLiquidationQueued)
	sf := one[events.SettlementFailed](t, evs)
	if sf.RequestID != "req-1" || sf.RequeuedRequestID != "req-1" || sf.Attempts != 3 || len(sf.SettledFillIDs) != 0 ||
		len(sf.FailedFillIDs) != 2 || sf.FailedFillIDs[0] != "fill-a" || sf.FailedFillIDs[1] != "fill-b" ||
		sf.LastError == "" || sf.VenueID != "venue-1" || !sf.Asset.Equal(mustAsset(t)) {
		t.Fatalf("%+v", sf)
	}
	wantQty(t, sf.RequeuedQuantity, "10")
	q := one[events.LiquidationQueued](t, evs)
	if q.Reason != events.QueueReasonSettlementFailed || q.Sequence.Value() != 1 || q.RequestID != "req-1" {
		t.Fatalf("%+v", q)
	}
	wantQty(t, q.Quantity, "10")
	wantQty(t, r.Quantity(), "10")
	checkMeta(t, evs[len(evs)-2:], "req-1", t0.Add(3*time.Minute))
	if len(r.Legs()) != 0 {
		t.Fatal("a requeued request keeps no legs")
	}
}

func TestFR_LIQ_13_NoSettlementFailedBeforeLastRetryOfLastLeg(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	for i := 0; i < 3; i++ { // leg a exhausted
		_, evs, _ := r.RecordFailed("fill-a", "x", policy, closed, t0.Add(time.Duration(i)*time.Minute))
		if len(evs) != 0 {
			t.Fatalf("leg b is still pending: no events yet, got %v", names(evs))
		}
	}
	wantState(t, r, shared.RequestStateSettling)
	for i := 0; i < 2; i++ {
		_, evs, _ := r.RecordFailed("fill-b", "x", policy, closed, t0.Add(time.Duration(10+i)*time.Minute))
		if len(evs) != 0 {
			t.Fatal("not final yet")
		}
	}
	_, evs, _ := r.RecordFailed("fill-b", "last", policy, closed, t0.Add(20*time.Minute))
	one[events.SettlementFailed](t, evs)
	if one[events.SettlementFailed](t, evs).LastError != "last" {
		t.Fatal("LastError must be the last settlement error")
	}
}

func TestD49_MixedOutcomeSplitsFailedQuantityIntoChildAndFillsParent(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1") // a: 6 @ 95, b: 4 @ 90
	_, _, err := r.RecordSettled(receipt(t, "fill-a", "570", "1.5", t0), closed, t0)
	if err != nil {
		t.Fatal(err)
	}
	var child *liquidation.Request
	var evs []events.Event
	for i := 0; i < 3; i++ {
		c, e, err := r.RecordFailed("fill-b", "revert", policy, closed, t0.Add(time.Duration(i+1)*time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if c != nil {
			child, evs = c, e
		}
	}
	if child == nil {
		t.Fatal("mixed outcome returns the child on resolution")
	}
	wantNames(t, evs, events.NameSettlementFailed, events.NameLiquidationSplit, events.NameLiquidationFilled, events.NameLiquidationQueued)
	sf := one[events.SettlementFailed](t, evs)
	if sf.RequeuedRequestID != child.ID() || len(sf.SettledFillIDs) != 1 || sf.SettledFillIDs[0] != "fill-a" ||
		len(sf.FailedFillIDs) != 1 || sf.FailedFillIDs[0] != "fill-b" || sf.Attempts != 3 {
		t.Fatalf("%+v", sf)
	}
	wantQty(t, sf.RequeuedQuantity, "4")
	sp := one[events.LiquidationSplit](t, evs)
	if sp.Reason != events.SplitReasonSettlementFailed || sp.ParentRequestID != "req-1" || sp.ChildRequestID != child.ID() {
		t.Fatalf("%+v", sp)
	}
	wantQty(t, sp.ParentQuantity, "6")
	wantQty(t, sp.ChildQuantity, "4")
	f := one[events.LiquidationFilled](t, evs)
	if len(f.Legs) != 1 || f.Legs[0].FillID != "fill-a" || !f.Proceeds.Equal(usd(t, "570")) || !f.Shortfall.Equal(usd(t, "1.5")) {
		t.Fatalf("%+v", f)
	}
	q := one[events.LiquidationQueued](t, evs)
	if q.RequestID != child.ID() || q.Reason != events.QueueReasonSettlementFailed || q.Sequence.Value() != 1 {
		t.Fatalf("%+v", q)
	}
	wantState(t, r, shared.RequestStateFilled)
	wantQty(t, r.Quantity(), "6")
	if got := r.Legs(); len(got) != 1 || got[0].FillID != "fill-a" {
		t.Fatalf("parent keeps only settled legs: %+v", got)
	}
	wantState(t, child, shared.RequestStateQueued)
	wantQty(t, child.Quantity(), "4")
	if pid, ok := child.ParentID(); !ok || pid != "req-1" || child.Sequence() != r.Sequence() ||
		!child.EligibleAt().Equal(r.EligibleAt()) || child.Position() != r.Position() {
		t.Fatal("child lineage wrong")
	}
}

func TestD49_MixedOutcomeOnAuctionLegsEndsAuctioned(t *testing.T) {
	defer guard(t)
	r, _ := settlingAuctionReq(t, "req-1")
	_, _, _ = r.RecordSettled(receipt(t, "fill-b", "380", "0", t0), closed, t0)
	var evs []events.Event
	var child *liquidation.Request
	for i := 0; i < 3; i++ {
		c, e, _ := r.RecordFailed("fill-a", "x", policy, closed, t0.Add(time.Duration(i+1)*time.Minute))
		if c != nil {
			child, evs = c, e
		}
	}
	wantState(t, r, shared.RequestStateAuctioned)
	au := one[events.LiquidationAuctioned](t, evs)
	if au.AuctionID != "auc-1" || len(au.Legs) != 1 || au.Legs[0].FillID != "fill-b" {
		t.Fatalf("%+v", au)
	}
	wantQty(t, child.Quantity(), "6")
}

func TestD67_SettlementFailureWhileOpenReturnsRequeuedQuantityToVenue(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	child, evs := failAll(t, r, policy, open, "fill-a", "fill-b")
	if child != nil {
		t.Fatal("no child")
	}
	wantState(t, r, shared.RequestStateReturnedToVenue)
	wantNames(t, evs, events.NameSettlementFailed, events.NameLiquidationReturnedToVenue)
	rt := one[events.LiquidationReturnedToVenue](t, evs)
	wantQty(t, rt.Quantity, "10")
}

func TestD67_MixedSettlementFailureWhileOpenReturnsChildToVenue(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	_, _, _ = r.RecordSettled(receipt(t, "fill-a", "570", "0", t0), closed, t0)
	var child *liquidation.Request
	var evs []events.Event
	for i := 0; i < 3; i++ {
		c, e, _ := r.RecordFailed("fill-b", "x", policy, open, t0.Add(time.Duration(i+1)*time.Minute))
		if c != nil {
			child, evs = c, e
		}
	}
	wantState(t, r, shared.RequestStateFilled)
	wantState(t, child, shared.RequestStateReturnedToVenue)
	if has[events.LiquidationQueued](evs) || !has[events.LiquidationReturnedToVenue](evs) {
		t.Fatalf("events = %v", names(evs))
	}
	rt := one[events.LiquidationReturnedToVenue](t, evs)
	if rt.RequestID != child.ID() {
		t.Fatalf("the child is the returned request: %+v", rt)
	}
	wantQty(t, rt.Quantity, "4")
}

func TestD23_RequeuedAfterSettlementFailureCanReserveAgainKeepingSequence(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	failAll(t, r, policy, closed, "fill-a", "fill-b")
	child, evs, err := r.Reserve([]events.ReservationSlice{slice(t, "res-9", "c1", "10", 400)}, closed, t0.Add(time.Hour))
	if err != nil || child != nil || len(evs) != 0 {
		t.Fatalf("child=%v evs=%v err=%v", child, names(evs), err)
	}
	wantState(t, r, shared.RequestStateReserved)
	if r.Sequence().Value() != 1 {
		t.Fatal("sequence must be kept across requeues (I5)")
	}
}

func TestD61_AttemptStateSurvivesClone(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	_, _, _ = r.RecordFailed("fill-a", "x", policy, closed, t0)
	c := r.Clone()
	la, ok := c.LegAttempt("fill-a")
	if !ok || la.Attempts != 1 || !la.NextAttemptAt.Equal(t0.Add(30*time.Second)) {
		t.Fatalf("persisted attempt state lost on clone: %+v", la)
	}
	if got := fids(c.DueLegs(t0.Add(30 * time.Second))); len(got) != 2 {
		t.Fatalf("%v", got)
	}
}

func TestD14_LegAttemptUnknownFill(t *testing.T) {
	defer guard(t)
	r, _ := settlingReq(t, "req-1")
	if _, ok := r.LegAttempt("nope"); ok {
		t.Fatal("unknown fill must report false")
	}
	q, _ := queuedReq(t, "req-2", 2, "1")
	if _, ok := q.LegAttempt("fill-a"); ok {
		t.Fatal("a queued request has no legs")
	}
}
