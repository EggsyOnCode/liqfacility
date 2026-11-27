package liquidation_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// weekend returns a rig on Saturday noon with one active commitment of 10 TSLAx
// at 300 bp from prov-1 and a healthy position pos-1 (collateral 100, debt 5000,
// LTV 50% at the reference price 100).
func weekend(t *testing.T, opts ...apptest.Option) (*apptest.Rig, shared.ProviderID) {
	t.Helper()
	r := apptest.NewRig(t, opts...)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	return r, p
}

// noCapacity returns a rig on Saturday noon with no commitments and positions pos-1..pos-4.
func noCapacity(t *testing.T, opts ...apptest.Option) *apptest.Rig {
	t.Helper()
	r := apptest.NewRig(t, opts...)
	r.GoClosed()
	for _, p := range []string{"pos-1", "pos-2", "pos-3", "pos-4"} {
		r.Position(apptest.Venue1, p, "100", "5000", 8500)
	}
	return r
}

func TestFR_LIQ_01_SubmitReturnsRequestWithSequenceAndRaisesLiquidationRequested(t *testing.T) {
	r := noCapacity(t)
	cmd := r.SubmitCmd("k1", apptest.Venue1, "pos-1", "7.5", 400)
	cmd.EstimatedShortfall = apptest.M(t, "123.45")
	cmd.EligibleAt = r.Now().Add(-time.Minute)
	id, err := r.F.Liquidation.Submit(r.Ctx, cmd)
	apptest.NoErr(t, err)
	if !id.IsValid() {
		t.Fatal("request ID must be valid")
	}
	evs := apptest.Of[events.LiquidationRequested](r)
	if len(evs) != 1 {
		t.Fatalf("LiquidationRequested events = %d, want 1", len(evs))
	}
	e := evs[0]
	if e.RequestID != id || e.VenueID != apptest.Venue1 || e.PositionID != "pos-1" || e.Asset != r.Asset || !e.Sequence.IsValid() {
		t.Fatalf("event = %+v", e)
	}
	apptest.WantQty(t, "event quantity", e.Quantity, "7.5")
	apptest.WantMoney(t, "event shortfall estimate", e.EstimatedShortfall, "123.45")
	if e.MaxDiscount != apptest.BP(t, 400) || e.HealthFactor != apptest.BP(t, 9000) || !e.EligibleAt.Equal(cmd.EligibleAt) {
		t.Fatalf("event fields = %+v", e)
	}
	v := r.Status(id)
	if v.RequestID != id || v.VenueID != apptest.Venue1 || v.PositionID != "pos-1" || v.Asset != r.Asset {
		t.Fatalf("view identity = %+v", v)
	}
	apptest.WantQty(t, "view quantity", v.Quantity, "7.5")
	apptest.WantQty(t, "view filled quantity (D-62)", v.FilledQuantity, "0")
	apptest.WantMoney(t, "view shortfall (D-62)", v.Shortfall, "0")
	if v.MaxDiscount != apptest.BP(t, 400) || !v.EligibleAt.Equal(cmd.EligibleAt) || v.Sequence != e.Sequence {
		t.Fatalf("view = %+v", v)
	}
	if v.ParentRequestID != "" || len(v.FillIDs) != 0 || v.CancelReason != "" || !v.UpdatedAt.Equal(r.Now()) {
		t.Fatalf("view = %+v", v)
	}
}

func TestFR_LIQ_03_SequenceNumbersAreGlobalAndIncreasing(t *testing.T) {
	r := noCapacity(t, apptest.WithSecondAsset())
	r.PositionOn(r.Asset2, apptest.Venue2, "pos-9", "100", "5000", 8500)
	a := r.MustSubmit(apptest.Venue1, "pos-1", "1", 500)
	cmd := r.SubmitCmd("k-nvda", apptest.Venue2, "pos-9", "1", 500)
	cmd.Asset = r.Asset2
	r.Price(r.Asset2, "100")
	b, err := r.F.Liquidation.Submit(r.Ctx, cmd)
	apptest.NoErr(t, err)
	c := r.MustSubmit(apptest.Venue1, "pos-2", "1", 500)
	sa, sb, sc := r.Status(a).Sequence, r.Status(b).Sequence, r.Status(c).Sequence
	if !(sa.Cmp(sb) < 0 && sb.Cmp(sc) < 0) {
		t.Fatalf("sequences %d %d %d are not strictly increasing across assets", sa.Value(), sb.Value(), sc.Value())
	}
}

func TestFR_LIQ_01_SubmitValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(c *app.SubmitLiquidation, r *apptest.Rig)
		want   error
	}{
		{"zero quantity", func(c *app.SubmitLiquidation, _ *apptest.Rig) { c.Quantity = shared.ZeroQuantity() }, shared.ErrInvalidValue},
		{"health factor 1.0 is not liquidatable (D-27)", func(c *app.SubmitLiquidation, r *apptest.Rig) { c.HealthFactor = apptest.BP(r.TB, 10000) }, shared.ErrInvalidValue},
		{"discount above the default market cap", func(c *app.SubmitLiquidation, r *apptest.Rig) { c.MaxDiscount = apptest.BP(r.TB, 5001) }, shared.ErrInvalidValue},
		{"blank key", func(c *app.SubmitLiquidation, _ *apptest.Rig) { c.IdempotencyKey = "" }, shared.ErrInvalidValue},
		{"blank venue", func(c *app.SubmitLiquidation, _ *apptest.Rig) { c.VenueID = "" }, shared.ErrInvalidValue},
		{"blank position", func(c *app.SubmitLiquidation, _ *apptest.Rig) { c.PositionID = "" }, shared.ErrInvalidValue},
		{"zero eligibility time", func(c *app.SubmitLiquidation, _ *apptest.Rig) { c.EligibleAt = time.Time{} }, shared.ErrInvalidValue},
		{"unknown asset", func(c *app.SubmitLiquidation, r *apptest.Rig) { c.Asset = apptest.MustAsset(r.TB, "AAPLx") }, shared.ErrNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := noCapacity(t)
			cmd := r.SubmitCmd("k1", apptest.Venue1, "pos-1", "1", 500)
			tc.mutate(&cmd, r)
			mark := r.Mark()
			_, err := r.F.Liquidation.Submit(r.Ctx, cmd)
			apptest.WantErr(t, err, tc.want)
			r.WantNone(mark, events.NameLiquidationRequested)
		})
	}
}

func TestFR_LIQ_14_SubmitDiscountCapComesFromTheVenueMarketOrTheDefault(t *testing.T) {
	r := noCapacity(t, apptest.WithConfig(func(c *facility.Config) {
		c.DiscountCapBPByMarket = map[string]int{apptest.Venue2: 1000}
	}))
	r.Position(apptest.Venue2, "pos-v2", "100", "5000", 8500)
	_, err := r.Submit(apptest.Venue2, "pos-v2", "1", 1001)
	apptest.WantErr(t, err, shared.ErrInvalidValue)
	if _, err := r.Submit(apptest.Venue2, "pos-v2", "1", 1000); err != nil {
		t.Fatalf("a discount equal to the market cap is accepted: %v", err)
	}
	if _, err := r.Submit(apptest.Venue1, "pos-1", "1", 5000); err != nil {
		t.Fatalf("venue-1 has no entry and uses the default cap of 5000: %v", err)
	}
}

func TestFR_LIQ_02_SubmitWhileMarketOpenIsRejectedWithErrMarketOpen(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	r.Tick() // Friday 15:00Z: the market is Open and the scheduler publishes it
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	mark := r.Mark()
	_, err := r.Submit(apptest.Venue1, "pos-1", "1", 500)
	apptest.WantErr(t, err, shared.ErrMarketOpen)
	r.WantNone(mark, events.NameLiquidationRequested, events.NameCapacityReserved)
	if n := len(r.Settle.Of(apptest.KindExecute)); n != 0 {
		t.Fatalf("Execute calls = %d", n)
	}
}

func TestD67_SubmitReadsThePhaseTheSchedulerPublishedNotTheCalendar(t *testing.T) {
	r := apptest.NewRig(t)
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.Tick()              // Open is published at Friday 15:00Z
	r.At(apptest.Sat1200) // the calendar says Closed now, but no tick has applied it
	r.Price(r.Asset, "100")
	_, err := r.Submit(apptest.Venue1, "pos-1", "1", 500)
	apptest.WantErr(t, err, shared.ErrMarketOpen)
	r.Tick() // the tick applies Open to Closed
	if _, err := r.Submit(apptest.Venue1, "pos-1", "1", 500); err != nil {
		t.Fatalf("after the tick the phase is Closed and requests are accepted: %v", err)
	}
}

func TestD67_SubmitBeforeAnyPhaseIsPublishedIsRejectedAsOpen(t *testing.T) {
	r := apptest.NewRig(t)
	r.At(apptest.Sat1200)
	r.Price(r.Asset, "100")
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	_, err := r.Submit(apptest.Venue1, "pos-1", "1", 500)
	apptest.WantErr(t, err, shared.ErrMarketOpen)
}

func TestFR_LIQ_02_SubmitIsAcceptedInTheReopeningPhase(t *testing.T) {
	r := noCapacity(t)
	r.TickAt(apptest.SunReopen) // no queue, so no auction opens, but the phase is Reopening
	if _, err := r.Submit(apptest.Venue1, "pos-1", "1", 500); err != nil {
		t.Fatalf("Reopening accepts requests (D-07): %v", err)
	}
}

func TestFR_LIQ_03_RequestWithEmptyQueueAndNoCapacityIsQueuedAtTheTail(t *testing.T) {
	r := noCapacity(t)
	mark := r.Mark()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "5", 500)
	r.WantState(id, shared.RequestStateQueued)
	r.WantSubsequence(mark, events.NameLiquidationRequested, events.NameCapacityExhausted, events.NameLiquidationQueued)
	q := apptest.Of[events.LiquidationQueued](r)
	if len(q) != 1 || q[0].RequestID != id || q[0].Reason != events.QueueReasonNoCapacity {
		t.Fatalf("LiquidationQueued = %+v, want reason no_capacity", q)
	}
}

func TestFR_LIQ_03_NewRequestJoinsTheQueueTailWhenTheQueueIsNonEmpty(t *testing.T) {
	r := noCapacity(t)
	a := r.MustSubmit(apptest.Venue1, "pos-1", "5", 500)
	b := r.MustSubmit(apptest.Venue1, "pos-2", "5", 500)
	r.WantState(a, shared.RequestStateQueued)
	r.WantState(b, shared.RequestStateQueued)
	q := apptest.Of[events.LiquidationQueued](r)
	if len(q) != 2 || q[1].RequestID != b || q[1].Reason != events.QueueReasonQueueBusy {
		t.Fatalf("second request must queue as queue_busy: %+v", q)
	}
	if r.Count(events.NameCapacityReserved) != 0 {
		t.Fatal("a request behind a non-empty queue never attempts a reservation (FR-LIQ-03)")
	}
}

func TestFR_LIQ_04_EmptyQueueAttemptsReservationAtOnce(t *testing.T) {
	r, p := weekend(t)
	r.StalePrice() // keep the request Reserved so the reservation is observable
	mark := r.Mark()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "4", 500)
	r.WantState(id, shared.RequestStateReserved)
	r.WantSubsequence(mark, events.NameLiquidationRequested, events.NameCapacityReserved)
	res := apptest.Of[events.CapacityReserved](r)
	if len(res) != 1 || res[0].RequestID != id {
		t.Fatalf("CapacityReserved = %+v", res)
	}
	apptest.WantQty(t, "reserved", res[0].Quantity, "4")
	if res[0].AverageDiscount != apptest.BP(t, 300) || len(res[0].Slices) != 1 || res[0].Slices[0].ProviderID != p {
		t.Fatalf("reservation = %+v", res[0])
	}
	if !res[0].ExpiresAt.Equal(r.Now().Add(15 * time.Minute)) {
		t.Fatalf("reservation expires at %v, want now + 15m", res[0].ExpiresAt)
	}
}

func TestFR_COM_06_ReservationDrawsLowestDiscountFirstAcrossProviders(t *testing.T) {
	r := apptest.NewRig(t)
	p1 := r.Provider(apptest.Prov1, "100000")
	p2 := r.Provider(apptest.Prov2, "100000")
	r.Commit(p1, "4", 500)
	r.Commit(p2, "4", 100)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.StalePrice()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "6", 600)
	r.WantState(id, shared.RequestStateReserved)
	res := apptest.Of[events.CapacityReserved](r)
	if len(res) != 1 || len(res[0].Slices) != 2 {
		t.Fatalf("reservation = %+v, want two slices", res)
	}
	if res[0].Slices[0].ProviderID != p2 || res[0].Slices[0].Discount != apptest.BP(t, 100) {
		t.Fatalf("first slice must be the 100 bp commitment: %+v", res[0].Slices)
	}
	apptest.WantQty(t, "first slice", res[0].Slices[0].Quantity, "4")
	apptest.WantQty(t, "second slice", res[0].Slices[1].Quantity, "2")
	// (4 x 100 + 2 x 500) / 6 = 233.33 bp, rounded down (D-L2-01)
	if res[0].AverageDiscount != apptest.BP(t, 233) {
		t.Fatalf("average discount = %v, want 233", res[0].AverageDiscount)
	}
}

func TestFR_COM_06_EqualDiscountsGoToTheEarliestPostedCommitment(t *testing.T) {
	r := apptest.NewRig(t)
	p1 := r.Provider(apptest.Prov1, "100000")
	p2 := r.Provider(apptest.Prov2, "100000")
	r.Commit(p1, "4", 300)
	r.At(r.Now().Add(time.Minute))
	r.Price(r.Asset, "100")
	r.Commit(p2, "4", 300)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.StalePrice()
	r.MustSubmit(apptest.Venue1, "pos-1", "3", 600)
	res := apptest.Of[events.CapacityReserved](r)
	if len(res) != 1 || len(res[0].Slices) != 1 || res[0].Slices[0].ProviderID != p1 {
		t.Fatalf("reservation = %+v, want the earliest posted commitment (I4)", res)
	}
}

func TestFR_LIQ_06_PartialReservationSplitsTheRemainderIntoAChildAtTheQueueHead(t *testing.T) {
	r, _ := weekend(t) // capacity 10
	r.StalePrice()
	mark := r.Mark()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "16", 500)
	parent := r.Status(id)
	apptest.WantQty(t, "parent keeps the reserved part", parent.Quantity, "10")
	r.WantState(id, shared.RequestStateReserved)
	r.WantSubsequence(mark, events.NameLiquidationRequested, events.NameLiquidationSplit, events.NameLiquidationQueued)
	if r.Count(events.NameCapacityExhausted) != 1 || r.Count(events.NameCapacityReserved) != 1 {
		t.Fatalf("want one CapacityReserved and one CapacityExhausted, got %v", r.Names())
	}
	sp := apptest.Of[events.LiquidationSplit](r)
	if len(sp) != 1 || sp[0].ParentRequestID != id || sp[0].Reason != events.SplitReasonPartialReservation {
		t.Fatalf("split = %+v", sp)
	}
	apptest.WantQty(t, "child quantity", sp[0].ChildQuantity, "6")
	apptest.WantQty(t, "parent quantity", sp[0].ParentQuantity, "10")
	child := r.Status(sp[0].ChildRequestID)
	if child.ParentRequestID != id || child.State != shared.RequestStateQueued || child.Sequence != parent.Sequence {
		t.Fatalf("child = %+v, parent sequence %v", child, parent.Sequence)
	}
	if !child.EligibleAt.Equal(parent.EligibleAt) || child.VenueID != parent.VenueID || child.PositionID != parent.PositionID || child.MaxDiscount != parent.MaxDiscount {
		t.Fatalf("child must copy eligibility, venue, position and max discount: %+v", child)
	}
	q := apptest.Of[events.LiquidationQueued](r)
	if len(q) != 1 || q[0].RequestID != child.RequestID || q[0].Reason != events.QueueReasonPartialFill {
		t.Fatalf("LiquidationQueued = %+v, want the child with reason partial_fill", q)
	}
	if r.VenuePosition(apptest.Venue1, "pos-1").Queued != true {
		t.Fatal("the queued child must mark the position (FR-LIQ-10, D-65)")
	}
}

func TestFR_LIQ_15_FindByPositionListsParentAndChildOldestFirst(t *testing.T) {
	r, _ := weekend(t)
	r.StalePrice()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "16", 500)
	views, err := r.F.Liquidation.FindByPosition(r.Ctx, apptest.Venue1, "pos-1")
	apptest.NoErr(t, err)
	if len(views) != 2 || views[0].RequestID != id || views[1].ParentRequestID != id {
		t.Fatalf("views = %+v", views)
	}
	none, err := r.F.Liquidation.FindByPosition(r.Ctx, apptest.Venue1, "nope")
	apptest.NoErr(t, err)
	if none == nil || len(none) != 0 {
		t.Fatalf("an unknown position gives an empty, non-nil list: %#v", none)
	}
	other, err := r.F.Liquidation.FindByPosition(r.Ctx, apptest.Venue2, "pos-1")
	apptest.NoErr(t, err)
	if len(other) != 0 {
		t.Fatalf("another venue must not see requests of pos-1: %+v", other)
	}
}

func TestFR_LIQ_01_StatusOfUnknownRequestIsNotFound(t *testing.T) {
	r := noCapacity(t)
	_, err := r.F.Liquidation.Status(r.Ctx, "nope")
	apptest.WantErr(t, err, shared.ErrNotFound)
}

func TestFR_LIQ_07_ShortfallTiebreakOrdersTheQueueWithinOneSlotWhenEnabled(t *testing.T) {
	for _, on := range []bool{false, true} {
		name := map[bool]string{false: "off", true: "on"}[on]
		t.Run(name, func(t *testing.T) {
			r := noCapacity(t, apptest.WithConfig(func(c *facility.Config) { c.ShortfallTiebreak = on }))
			p := r.Provider(apptest.Prov1, "100000")
			slot := r.Now()
			a := r.SubmitCmd("ka", apptest.Venue1, "pos-1", "5", 500)
			a.EligibleAt, a.EstimatedShortfall = slot, apptest.M(t, "10")
			b := r.SubmitCmd("kb", apptest.Venue1, "pos-2", "5", 500)
			b.EligibleAt, b.EstimatedShortfall = slot.Add(30*time.Second), apptest.M(t, "900")
			ida, err := r.F.Liquidation.Submit(r.Ctx, a)
			apptest.NoErr(t, err)
			idb, err := r.F.Liquidation.Submit(r.Ctx, b)
			apptest.NoErr(t, err)
			start := r.Now().Add(time.Hour)
			r.CommitFrom(p, "5", 300, start)
			r.TickAt(start)
			first, second := ida, idb
			if on {
				first, second = idb, ida // larger shortfall first inside the 60s slot
			}
			if r.State(first) == shared.RequestStateQueued {
				t.Fatalf("tiebreak %s: %s should have been served first", name, first)
			}
			r.WantState(second, shared.RequestStateQueued)
		})
	}
}

func TestI5_QueueDrainsInEligibilityThenSequenceOrder(t *testing.T) {
	r := noCapacity(t)
	p := r.Provider(apptest.Prov1, "100000")
	t0 := r.Now()
	late := r.SubmitCmd("k-late", apptest.Venue1, "pos-1", "4", 500)
	late.EligibleAt = t0.Add(10 * time.Minute)
	early := r.SubmitCmd("k-early", apptest.Venue1, "pos-2", "4", 500)
	early.EligibleAt = t0.Add(-10 * time.Minute)
	tie1 := r.SubmitCmd("k-tie1", apptest.Venue1, "pos-3", "4", 500)
	tie1.EligibleAt = t0
	tie2 := r.SubmitCmd("k-tie2", apptest.Venue1, "pos-4", "4", 500)
	tie2.EligibleAt = t0
	var ids []shared.RequestID
	for _, c := range []app.SubmitLiquidation{late, early, tie1, tie2} {
		id, err := r.F.Liquidation.Submit(r.Ctx, c)
		apptest.NoErr(t, err)
		ids = append(ids, id)
	}
	lateID, earlyID, tie1ID, tie2ID := ids[0], ids[1], ids[2], ids[3]
	start := r.Now().Add(time.Hour)
	r.CommitFrom(p, "100", 300, start)
	mark := r.Mark()
	r.TickAt(start)
	var order []shared.RequestID
	for _, e := range apptest.Of[events.CapacityReserved](r) {
		order = append(order, e.RequestID)
	}
	want := []shared.RequestID{earlyID, tie1ID, tie2ID, lateID}
	if len(order) != 4 {
		t.Fatalf("reservations = %v (events since %d: %v)", order, mark, r.Names()[mark:])
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("drain order = %v, want %v (eligibility time, then sequence)", order, want)
		}
	}
}

func TestFR_LIQ_09_NewCapacityDrainsTheQueueFromTheHead(t *testing.T) {
	r := noCapacity(t)
	p := r.Provider(apptest.Prov1, "100000")
	a := r.MustSubmit(apptest.Venue1, "pos-1", "6", 500)
	b := r.MustSubmit(apptest.Venue1, "pos-2", "6", 500)
	c := r.MustSubmit(apptest.Venue1, "pos-3", "6", 500)
	start := r.Now().Add(time.Hour)
	r.CommitFrom(p, "10", 300, start)
	r.WantState(a, shared.RequestStateQueued) // a Posted commitment is not capacity yet
	r.TickAt(start)
	if got := r.State(a); got == shared.RequestStateQueued {
		t.Fatalf("a should have been served first, state %s", got)
	}
	// b is served partially: 4 reserved, a child of 2 stays at the head, c behind it
	sp := apptest.Of[events.LiquidationSplit](r)
	if len(sp) != 1 || sp[0].ParentRequestID != b {
		t.Fatalf("splits = %+v, want one split of b", sp)
	}
	apptest.WantQty(t, "b keeps", r.Status(b).Quantity, "4")
	apptest.WantQty(t, "child", sp[0].ChildQuantity, "2")
	r.WantState(c, shared.RequestStateQueued)
	r.WantState(sp[0].ChildRequestID, shared.RequestStateQueued)
}

func TestFR_LIQ_09_ReleasedReservationDrainsTheQueue(t *testing.T) {
	r, _ := weekend(t)
	r.Position(apptest.Venue1, "pos-2", "100", "5000", 8500)
	r.StalePrice()
	a := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500) // takes all capacity, stays Reserved
	b := r.MustSubmit(apptest.Venue1, "pos-2", "10", 500) // queues behind: no capacity
	r.WantState(a, shared.RequestStateReserved)
	r.WantState(b, shared.RequestStateQueued)
	err := r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "cure-a", VenueID: apptest.Venue1, RequestID: a})
	apptest.NoErr(t, err)
	if got := r.State(b); got != shared.RequestStateReserved {
		t.Fatalf("b = %s, want Reserved: the released capacity drains the queue (FR-LIQ-09)", got)
	}
}
