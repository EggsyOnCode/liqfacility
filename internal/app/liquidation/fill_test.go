package liquidation_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func TestFR_LIQ_05_FreshPriceFillsAtTheDiscountedPriceThroughSettling(t *testing.T) {
	r, p := weekend(t)
	mark := r.Mark()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.WantState(id, shared.RequestStateSettling)
	r.WantSubsequence(mark, events.NameLiquidationRequested, events.NameCapacityReserved, events.NameLiquidationSettling)
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 || st[0].RequestID != id || len(st[0].Legs) != 1 {
		t.Fatalf("LiquidationSettling = %+v", st)
	}
	leg := st[0].Legs[0]
	apptest.WantPrice(t, "leg price (100 less 300 bp)", leg.Price, "97")
	apptest.WantQty(t, "leg quantity", leg.Quantity, "10")
	if leg.RequestID != id || !leg.FillID.IsValid() || leg.ProviderID != p || leg.ReservationID == "" || leg.CommitmentID == "" {
		t.Fatalf("leg = %+v", leg)
	}
	apptest.WantPrice(t, "reference price", st[0].ReferencePrice, "100")
	if st[0].Underwater || st[0].DebtCapped {
		t.Fatalf("healthy fill flagged: %+v", st[0])
	}
	if n := len(r.Executes()); n != 0 {
		t.Fatalf("Execute calls before the tick = %d: the first attempt is the Scheduler's (D-61)", n)
	}
	r.Tick()
	r.WantState(id, shared.RequestStateFilled)
	ex := r.Executes()
	if len(ex) != 1 {
		t.Fatalf("Execute calls = %d, want 1", len(ex))
	}
	if ex[0].InsideTx {
		t.Fatal("Settlement.Execute ran inside a transaction (D-61: outside any Tx)")
	}
	ins := ex[0].Instruction
	if ins.FillID != leg.FillID || ins.VenueID != apptest.Venue1 || ins.PositionID != "pos-1" || ins.Asset != r.Asset || ins.ProviderID != p {
		t.Fatalf("instruction = %+v", ins)
	}
	if ins.Lock.Purpose != events.LockPurposeCommitment || ins.Lock.ID != leg.CommitmentID.String() {
		t.Fatalf("instruction lock = %+v, want the commitment lock (D-55)", ins.Lock)
	}
	apptest.WantQty(t, "instruction quantity", ins.Quantity, "10")
	apptest.WantPrice(t, "instruction price", ins.Price, "97")
	apptest.WantMoney(t, "instruction proceeds", ins.Proceeds, "970")
	apptest.WantPrice(t, "instruction reference price", ins.ReferencePrice, "100")
	if ins.MaxDiscount != apptest.BP(t, 500) {
		t.Fatalf("instruction max discount = %v", ins.MaxDiscount)
	}
	v := r.Status(id)
	apptest.WantQty(t, "filled quantity", v.FilledQuantity, "10")
	if len(v.FillIDs) != 1 || v.FillIDs[0] != leg.FillID {
		t.Fatalf("fill IDs = %v", v.FillIDs)
	}
	filled := apptest.Of[events.LiquidationFilled](r)
	if len(filled) != 1 || filled[0].RequestID != id {
		t.Fatalf("LiquidationFilled = %+v", filled)
	}
	apptest.WantMoney(t, "proceeds", filled[0].Proceeds, "970")
	apptest.WantMoney(t, "shortfall", filled[0].Shortfall, "0")
	r.WantSubsequence(mark, events.NameLiquidationSettling, events.NameReservationConsumed, events.NameLiquidationFilled)
}

func TestI7_FillConservesTokensAndStablecoins(t *testing.T) {
	r, p := weekend(t)
	r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.Tick()
	if got := r.Ledger.CollateralOf(p, r.Asset); !got.Equal(apptest.Q(t, "10")) {
		t.Fatalf("provider received %s tokens, want 10", got)
	}
	apptest.WantMoney(t, "venue received", r.Ledger.VenueReceived(apptest.Venue1), "970")
	pos := r.VenuePosition(apptest.Venue1, "pos-1")
	apptest.WantQty(t, "venue collateral", pos.Collateral, "90")
	apptest.WantMoney(t, "venue debt", pos.Debt, "4030")
	apptest.WantMoney(t, "provider escrow", r.Balance(p).Total, "99030")
}

func TestFR_LIQ_10_EveryStateChangeIsReportedToTheVenue(t *testing.T) {
	r, _ := weekend(t)
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.Tick()
	ns := r.Notifications(id)
	if len(ns) < 3 {
		t.Fatalf("notifications = %+v", ns)
	}
	if ns[0].From != shared.RequestStatePending && ns[0].From != "" {
		t.Fatalf("first notification starts at %q, want pending", ns[0].From)
	}
	seen := map[shared.RequestState]bool{}
	for i, n := range ns {
		if n.PositionID != "pos-1" || n.Asset != r.Asset || n.At.IsZero() || n.To == n.From {
			t.Fatalf("notification %d = %+v", i, n)
		}
		if i > 0 && n.From != ns[i-1].To {
			t.Fatalf("notification chain broken at %d: %+v then %+v", i, ns[i-1], n)
		}
		seen[n.To] = true
	}
	for _, s := range []shared.RequestState{shared.RequestStateReserved, shared.RequestStateSettling, shared.RequestStateFilled} {
		if !seen[s] {
			t.Fatalf("no notification to %s: %+v", s, ns)
		}
	}
	last := ns[len(ns)-1]
	apptest.WantQty(t, "last notification quantity", last.Quantity, "10")
	apptest.WantMoney(t, "last notification shortfall (D-53, D-62)", last.Shortfall, "0")
}

func TestFR_LIQ_05_StalePriceKeepsTheRequestReservedUntilAFreshPrice(t *testing.T) {
	r, _ := weekend(t)
	r.StalePrice()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.WantState(id, shared.RequestStateReserved)
	r.Tick()
	r.WantState(id, shared.RequestStateReserved)
	if r.Count(events.NameLiquidationSettling) != 0 {
		t.Fatal("no fill may be decided on a stale price")
	}
	r.Price(r.Asset, "100") // fresh now
	r.Tick()
	r.WantState(id, shared.RequestStateFilled) // decided, and first attempted, in the same tick
}

func TestFR_LIQ_05_PriceExactlyAtTheStalenessLimitFills(t *testing.T) {
	r, _ := weekend(t)
	r.PriceAt(r.Asset, "100", r.Now().Add(-60*time.Second))
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.WantState(id, shared.RequestStateSettling)
}

func TestFR_LIQ_05_DiscountAboveTheRequestMaximumStaysReservedUntilTheTTLExpires(t *testing.T) {
	r, _ := weekend(t) // the commitment discount is 300 bp
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 200)
	r.WantState(id, shared.RequestStateReserved)
	if r.Count(events.NameLiquidationSettling) != 0 || len(r.Executes()) != 0 {
		t.Fatal("a fill above the request's maximum discount must not be decided")
	}
	mark := r.Mark()
	r.TickAt(r.Now().Add(15*time.Minute + time.Second))
	r.WantSubsequence(mark, events.NameReservationReleased, events.NameLiquidationQueued)
	rel := apptest.Of[events.ReservationReleased](r)
	if len(rel) == 0 || rel[0].Reason != events.ReleaseReasonTTLExpired || rel[0].RequestID != id {
		t.Fatalf("releases = %+v, want ttl_expired for the request", rel)
	}
}

func TestFR_COM_07_ExpiredReservationReturnsTheRequestToTheHeadOfTheQueue(t *testing.T) {
	r, _ := weekend(t)
	r.Position(apptest.Venue1, "pos-2", "100", "5000", 8500)
	r.StalePrice()
	a := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500) // Reserved, cannot fill on a stale price
	b := r.MustSubmit(apptest.Venue1, "pos-2", "3", 500)  // Queued behind (no capacity left)
	r.WantState(a, shared.RequestStateReserved)
	r.WantState(b, shared.RequestStateQueued)
	r.At(r.Now().Add(15*time.Minute + time.Second))
	r.StalePrice()
	r.Tick()
	found := false
	for _, e := range apptest.Of[events.LiquidationQueued](r) {
		found = found || (e.RequestID == a && e.Reason == events.QueueReasonReservationExpired)
	}
	if !found {
		t.Fatalf("a must be requeued with reservation_expired; events %v", r.Names())
	}
	// a is at the head with its original sequence: b is never served before it
	r.WantState(b, shared.RequestStateQueued)
	if got := r.State(a); got != shared.RequestStateQueued && got != shared.RequestStateReserved {
		t.Fatalf("a = %s", got)
	}
}

func TestFR_COM_07_SettlingReservationIgnoresTheTTL(t *testing.T) {
	r, _ := weekend(t)
	r.Settle.FailAllExecute() // settlement keeps failing, so the request stays Settling
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.Tick()
	r.At(r.Now().Add(time.Second)) // inside the retry backoff
	r.PriceAt(r.Asset, "100", r.Now())
	mark := r.Mark()
	r.Tick()
	r.WantState(id, shared.RequestStateSettling)
	r.WantNone(mark, events.NameReservationReleased)
}

func TestFR_LIQ_14_RefusedFillIsNotSettledAndGoesBackToTheQueue(t *testing.T) {
	r, _ := weekend(t)
	// debt 9800 on collateral worth 10 000: LTV 98%; a 3% discount is not below 1 - LTV = 2%
	r.Position(apptest.Venue1, "pos-risky", "100", "9800", 9900)
	mark := r.Mark()
	id := r.MustSubmit(apptest.Venue1, "pos-risky", "10", 500)
	r.WantSubsequence(mark, events.NameCapacityReserved, events.NameFillRefused)
	ref := apptest.Of[events.FillRefused](r)
	if len(ref) != 1 || ref[0].RequestID != id || len(ref[0].RefusedLegs) != 1 {
		t.Fatalf("FillRefused = %+v", ref)
	}
	apptest.WantPrice(t, "refused at reference price", ref[0].ReferencePrice, "100")
	apptest.WantQty(t, "refused quantity", ref[0].RefusedQuantity, "10")
	if r.Count(events.NameLiquidationSettling) != 0 {
		t.Fatal("a refused fill never reaches Settling")
	}
	rel := apptest.Of[events.ReservationReleased](r)
	if len(rel) == 0 || rel[0].Reason != events.ReleaseReasonFillRefused {
		t.Fatalf("releases = %+v, want fill_refused (D-59)", rel)
	}
	q := apptest.Of[events.LiquidationQueued](r)
	if len(q) == 0 || q[0].Reason != events.QueueReasonFillRefused || q[0].RequestID != id {
		t.Fatalf("queued = %+v, want fill_refused for the same request", q)
	}
	r.Tick()
	if n := len(r.Executes()); n != 0 {
		t.Fatalf("Execute calls = %d for a refused fill", n)
	}
	if got := r.State(id); got != shared.RequestStateQueued && got != shared.RequestStateReserved {
		t.Fatalf("state = %s, want Queued or Reserved again", got)
	}
}

func TestD59_RefusedFillIsNotRetriedBeforeANewerPriceObservation(t *testing.T) {
	r, _ := weekend(t)
	r.Position(apptest.Venue1, "pos-risky", "100", "9800", 9900)
	r.MustSubmit(apptest.Venue1, "pos-risky", "10", 500)
	if r.Count(events.NameFillRefused) != 1 {
		t.Fatalf("want one refusal, got %v", r.Names())
	}
	for i := 0; i < 3; i++ {
		r.At(r.Now().Add(time.Second))
		r.PriceAt(r.Asset, "100", r.Now().Add(-30*time.Second)) // observed before the refusal, so not a newer observation
		r.Tick()
	}
	if got := r.Count(events.NameFillRefused); got != 1 {
		t.Fatalf("FillRefused count = %d, want 1: no loop inside one reference price", got)
	}
}

func TestD59_RefusedFillSucceedsOnceThePriceRecoversTheHealth(t *testing.T) {
	r, _ := weekend(t)
	r.Position(apptest.Venue1, "pos-risky", "100", "9800", 9900)
	id := r.MustSubmit(apptest.Venue1, "pos-risky", "10", 500)
	r.At(r.Now().Add(10 * time.Second))
	r.Price(r.Asset, "120") // LTV falls to 81.7%, a 3% discount is now healthy
	r.Tick()
	r.SettleAll(1)
	r.WantState(id, shared.RequestStateFilled)
}

func TestD27_UnderwaterPositionIsStillFilledAndTheShortfallIsRecorded(t *testing.T) {
	r, _ := weekend(t)
	// collateral 10 worth 1000 against debt 1200: LTV 120%
	r.Position(apptest.Venue1, "pos-uw", "10", "1200", 9000)
	id := r.MustSubmit(apptest.Venue1, "pos-uw", "10", 500)
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 || !st[0].Underwater {
		t.Fatalf("LiquidationSettling = %+v, want Underwater", st)
	}
	if !st[0].ExpectedShortfall.IsValid() || st[0].ExpectedShortfall.Sign() <= 0 {
		t.Fatalf("expected shortfall = %s, want positive for an underwater fill", st[0].ExpectedShortfall)
	}
	r.Tick()
	r.WantState(id, shared.RequestStateFilled)
	// 10 x 97 = 970 paid; the last collateral left, so 1200 - 970 = 230 is bad debt (D-53)
	v := r.Status(id)
	apptest.WantMoney(t, "view shortfall", v.Shortfall, "230")
	filled := apptest.Of[events.LiquidationFilled](r)
	apptest.WantMoney(t, "event shortfall", filled[0].Shortfall, "230")
	apptest.WantMoney(t, "venue bad debt", r.Venue.BadDebt(apptest.Venue1, "pos-uw"), "230")
	ns := r.Notifications(id)
	apptest.WantMoney(t, "notified shortfall", ns[len(ns)-1].Shortfall, "230")
}

func TestD28_DebtCapSizesLegsAndLeavesNoChildAndNoRequeue(t *testing.T) {
	r, _ := weekend(t)
	r.Position(apptest.Venue1, "pos-small", "100", "500", 8500) // debt 500: 10 tokens at 97 would pay 970
	mark := r.Mark()
	id := r.MustSubmit(apptest.Venue1, "pos-small", "10", 500)
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 || !st[0].DebtCapped {
		t.Fatalf("LiquidationSettling = %+v, want DebtCapped", st)
	}
	apptest.WantQty(t, "leg quantity = 500 / 97 rounded down", st[0].Legs[0].Quantity, "5.154639175257731958")
	apptest.WantQty(t, "unsold quantity", st[0].UnsoldQuantity, "4.845360824742268042")
	r.WantNone(mark, events.NameLiquidationSplit, events.NameLiquidationQueued)
	rel := apptest.Of[events.ReservationReleased](r)
	if len(rel) != 1 || rel[0].Reason != events.ReleaseReasonDebtCapped {
		t.Fatalf("releases = %+v, want the unused part released as debt_capped", rel)
	}
	apptest.WantQty(t, "request quantity becomes the sum of its legs", r.Status(id).Quantity, "5.154639175257731958")
	r.Tick()
	r.WantState(id, shared.RequestStateFilled)
	cur, err := r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, r.Now())
	apptest.NoErr(t, err)
	apptest.WantQty(t, "unused capacity is back", cur.Tiers[0].Cumulative, "4.845360824742268042")
}

func TestD70_UnderwaterFillSkipsTheRequestMaximumDiscountCheck(t *testing.T) {
	r, _ := weekend(t)
	r.Position(apptest.Venue1, "pos-uw", "10", "1200", 9000)
	r.MustSubmit(apptest.Venue1, "pos-uw", "10", 200) // the 300 bp commitment is above the venue's 200 bp maximum
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 || !st[0].Underwater {
		t.Fatalf("an underwater fill is allowed above the maximum to cap the loss: %+v", st)
	}
}

func TestFR_ESC_05_LostReceiptIsNeverSettledTwice(t *testing.T) {
	r, p := weekend(t)
	r.Settle.LoseReceipts(1)
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.Tick() // the ledger settled, the receipt was lost
	r.WantState(id, shared.RequestStateSettling)
	r.At(r.Now().Add(2 * time.Second))
	r.Price(r.Asset, "100")
	r.Tick()
	r.WantState(id, shared.RequestStateFilled)
	if got := len(r.Executes()); got != 1 {
		t.Fatalf("Execute calls = %d, want 1: the retry asks FillSettled first (D-23)", got)
	}
	if len(r.Settle.Of(apptest.KindFillSettle)) < 2 {
		t.Fatal("FillSettled must be asked before every attempt")
	}
	apptest.WantMoney(t, "provider escrow debited once", r.Balance(p).Total, "99030")
	apptest.WantQty(t, "venue collateral reduced once", r.VenuePosition(apptest.Venue1, "pos-1").Collateral, "90")
}

func TestD61_FillSettledIsAskedBeforeEveryExecute(t *testing.T) {
	r, _ := weekend(t)
	r.Settle.FailExecute(2)
	r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.SettleAll(3)
	calls := r.Settle.Calls()
	for i, c := range calls {
		if c.Kind != apptest.KindExecute {
			continue
		}
		if i == 0 || calls[i-1].Kind != apptest.KindFillSettle || calls[i-1].Fill != c.Fill {
			t.Fatalf("Execute at call %d of fill %s is not preceded by FillSettled of the same fill", i, c.Fill)
		}
	}
}

func TestFR_LIQ_13_FailedAttemptsAreRetriedOnTicksSpacedByTheBackoff(t *testing.T) {
	r, _ := weekend(t)
	r.Settle.FailExecute(2)
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.Tick() // attempt 1 fails
	if n := len(r.Executes()); n != 1 {
		t.Fatalf("attempts = %d, want 1", n)
	}
	r.At(r.Now().Add(time.Second))
	r.PriceAt(r.Asset, "100", r.Now())
	r.Tick() // inside the backoff: no attempt
	if n := len(r.Executes()); n != 1 {
		t.Fatalf("attempts = %d inside the backoff, want 1", n)
	}
	r.At(r.Now().Add(time.Second))
	r.PriceAt(r.Asset, "100", r.Now())
	r.Tick() // attempt 2 fails
	r.At(r.Now().Add(2 * time.Second))
	r.PriceAt(r.Asset, "100", r.Now())
	r.Tick() // attempt 3 succeeds
	if n := len(r.Executes()); n != 3 {
		t.Fatalf("attempts = %d, want 3", n)
	}
	r.WantState(id, shared.RequestStateFilled)
	r.WantNone(0, events.NameSettlementFailed)
}

func TestD61_RunDueRespectsTheNextAttemptInstant(t *testing.T) {
	r, _ := weekend(t)
	r.Settle.FailExecute(1)
	r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	apptest.NoErr(t, r.F.Settlement.RunDue(r.Ctx, r.Now()))
	if n := len(r.Executes()); n != 1 {
		t.Fatalf("attempts = %d, want 1", n)
	}
	apptest.NoErr(t, r.F.Settlement.RunDue(r.Ctx, r.Now().Add(1999*time.Millisecond)))
	if n := len(r.Executes()); n != 1 {
		t.Fatalf("attempts = %d before the backoff elapsed, want 1", n)
	}
	r.At(r.Now().Add(2 * time.Second))
	apptest.NoErr(t, r.F.Settlement.RunDue(r.Ctx, r.Now()))
	if n := len(r.Executes()); n != 2 {
		t.Fatalf("attempts = %d at the backoff, want 2", n)
	}
}

func TestFR_LIQ_13_AfterMaxRetriesTheRequestIsRequeuedAndSettlementFailedIsRaised(t *testing.T) {
	r, _ := weekend(t)
	r.Settle.FailAllExecute()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.SettleAll(3) // 1 + 3 attempts at 0, 2, 4, 6 seconds
	if n := len(r.Executes()); n != 4 {
		t.Fatalf("attempts = %d, want 1 + MaxRetries = 4", n)
	}
	sf := apptest.Of[events.SettlementFailed](r)
	if len(sf) != 1 || sf[0].RequestID != id || sf[0].RequeuedRequestID != id || sf[0].Attempts != 4 || len(sf[0].SettledFillIDs) != 0 || len(sf[0].FailedFillIDs) != 1 {
		t.Fatalf("SettlementFailed = %+v", sf)
	}
	if sf[0].LastError == "" {
		t.Fatal("LastError must carry the settlement error text")
	}
	apptest.WantQty(t, "requeued quantity", sf[0].RequeuedQuantity, "10")
	rel := apptest.Of[events.ReservationReleased](r)
	found := false
	for _, e := range rel {
		found = found || e.Reason == events.ReleaseReasonSettlementFailed
	}
	if !found {
		t.Fatalf("releases = %+v, want settlement_failed", rel)
	}
	q := apptest.Of[events.LiquidationQueued](r)
	if len(q) == 0 || q[len(q)-1].Reason != events.QueueReasonSettlementFailed || q[len(q)-1].RequestID != id {
		t.Fatalf("queued = %+v, want settlement_failed for the same request at the head", q)
	}
	if got := r.Status(id).Sequence; !got.IsValid() {
		t.Fatal("the request keeps its sequence")
	}
	if r.Count(events.NameLiquidationFilled) != 0 {
		t.Fatal("a failed settlement is never Filled")
	}
}

func TestD49_SettlementIsPerLegAndFailedLegsSplitIntoAChild(t *testing.T) {
	r := apptest.NewRig(t)
	p1 := r.Provider(apptest.Prov1, "100000")
	p2 := r.Provider(apptest.Prov2, "100000")
	r.Commit(p1, "4", 300)
	r.Commit(p2, "6", 500)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 600)
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 || len(st[0].Legs) != 2 {
		t.Fatalf("settling = %+v, want two legs (one per provider)", st)
	}
	if st[0].Legs[0].FillID == st[0].Legs[1].FillID {
		t.Fatal("each leg has its own fill ID")
	}
	r.Settle.FailExecuteIf(func(ins ports.SettlementInstruction) bool { return ins.ProviderID == p2 })
	r.SettleAll(3)
	if n := len(r.Executes()); n != 5 {
		t.Fatalf("Execute calls = %d, want 1 (settled leg) + 4 (failing leg)", n)
	}
	sf := apptest.Of[events.SettlementFailed](r)
	if len(sf) != 1 || len(sf[0].SettledFillIDs) != 1 || len(sf[0].FailedFillIDs) != 1 || sf[0].RequeuedRequestID == id {
		t.Fatalf("SettlementFailed = %+v", sf)
	}
	apptest.WantQty(t, "requeued quantity", sf[0].RequeuedQuantity, "6")
	parent := r.Status(id)
	apptest.WantQty(t, "parent keeps the settled quantity", parent.Quantity, "4")
	apptest.WantQty(t, "parent filled", parent.FilledQuantity, "4")
	r.WantState(id, shared.RequestStateFilled)
	child := r.Status(sf[0].RequeuedRequestID)
	if child.ParentRequestID != id || child.Sequence != parent.Sequence || child.State.IsFinal() {
		t.Fatalf("child = %+v", child)
	}
	apptest.WantQty(t, "child quantity", child.Quantity, "6")
	sp := apptest.Of[events.LiquidationSplit](r)
	if len(sp) != 1 || sp[0].Reason != events.SplitReasonSettlementFailed {
		t.Fatalf("splits = %+v", sp)
	}
}

func TestD61_SettlingRequestsResumeAfterARestart(t *testing.T) {
	r, _ := weekend(t)
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.WantState(id, shared.RequestStateSettling)
	r.Restart() // a new process over the same persisted state
	r.Tick()
	r.WantState(id, shared.RequestStateFilled)
}

func TestD61_RunDueOrdersLegsByEligibilityThenSequenceThenFillID(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "100", 300)
	r.GoClosed()
	for _, pos := range []string{"pos-1", "pos-2", "pos-3"} {
		r.Position(apptest.Venue1, pos, "100", "5000", 8500)
	}
	r.Settle.FailAllExecute() // the attempts fail, so only their order is observed
	now := r.Now()
	mk := func(key, pos string, eligible time.Time) shared.RequestID {
		c := r.SubmitCmd(key, apptest.Venue1, pos, "1", 500)
		c.EligibleAt = eligible
		id, err := r.F.Liquidation.Submit(r.Ctx, c)
		apptest.NoErr(t, err)
		return id
	}
	a := mk("ka", "pos-1", now)                 // sequence 1, eligible now
	b := mk("kb", "pos-2", now.Add(-time.Hour)) // sequence 2, eligible earlier
	c := mk("kc", "pos-3", now)                 // sequence 3, same eligibility as a
	apptest.NoErr(t, r.F.Settlement.RunDue(r.Ctx, r.Now()))
	ex := r.Executes()
	if len(ex) != 3 {
		t.Fatalf("attempts = %d, want 3", len(ex))
	}
	want := []shared.PositionID{r.Status(b).PositionID, r.Status(a).PositionID, r.Status(c).PositionID}
	for i := range want {
		if ex[i].Instruction.PositionID != want[i] {
			t.Fatalf("attempt %d on %s, want %s: order is (eligibility time, sequence, fill ID)", i, ex[i].Instruction.PositionID, want[i])
		}
	}
}

func TestFR_LIQ_08_CureQueuedRemovesItFromTheQueueAndClearsTheMark(t *testing.T) {
	r := noCapacity(t)
	id := r.MustSubmit(apptest.Venue1, "pos-1", "5", 500)
	if !r.VenuePosition(apptest.Venue1, "pos-1").Queued {
		t.Fatal("a queued request marks its position (FR-LIQ-10)")
	}
	mark := r.Mark()
	err := r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "c1", VenueID: apptest.Venue1, RequestID: id})
	apptest.NoErr(t, err)
	r.WantState(id, shared.RequestStateCured)
	r.WantSubsequence(mark, events.NameLiquidationCured)
	cured := apptest.Of[events.LiquidationCured](r)
	if len(cured) != 1 || cured[0].From != shared.RequestStateQueued || cured[0].RequestID != id {
		t.Fatalf("LiquidationCured = %+v", cured)
	}
	if r.VenuePosition(apptest.Venue1, "pos-1").Queued {
		t.Fatal("the mark must be cleared when no live request of the position is left (D-65)")
	}
	ns := r.Notifications(id)
	if ns[len(ns)-1].To != shared.RequestStateCured {
		t.Fatalf("notifications = %+v", ns)
	}
	// the queue no longer holds it: capacity arriving later does not touch it
	p := r.Provider(apptest.Prov1, "100000")
	start := r.Now().Add(time.Hour)
	r.CommitFrom(p, "10", 300, start)
	r.TickAt(start)
	r.WantState(id, shared.RequestStateCured)
}

func TestFR_LIQ_08_CureReservedReleasesTheReservation(t *testing.T) {
	r, _ := weekend(t)
	r.StalePrice()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.WantState(id, shared.RequestStateReserved)
	mark := r.Mark()
	apptest.NoErr(t, r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "c1", VenueID: apptest.Venue1, RequestID: id}))
	r.WantState(id, shared.RequestStateCured)
	r.WantSubsequence(mark, events.NameLiquidationCured, events.NameReservationReleased)
	rel := apptest.Of[events.ReservationReleased](r)
	if len(rel) != 1 || rel[0].Reason != events.ReleaseReasonCured {
		t.Fatalf("releases = %+v", rel)
	}
	cur, err := r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, r.Now())
	apptest.NoErr(t, err)
	apptest.WantQty(t, "capacity restored", cur.Tiers[0].Cumulative, "10")
}

func TestFR_LIQ_08_CureInSettlingOrFinalStateIsInvalidTransition(t *testing.T) {
	r, _ := weekend(t)
	r.Settle.FailAllExecute()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.WantState(id, shared.RequestStateSettling)
	mark := r.Mark()
	err := r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "c1", VenueID: apptest.Venue1, RequestID: id})
	apptest.WantErr(t, err, shared.ErrInvalidTransition)
	r.WantNone(mark, events.NameLiquidationCured)
	r.WantState(id, shared.RequestStateSettling)

	r2, _ := weekend(t)
	id2 := r2.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r2.Tick()
	r2.WantState(id2, shared.RequestStateFilled)
	err = r2.F.Liquidation.Cure(r2.Ctx, app.CureLiquidation{IdempotencyKey: "c2", VenueID: apptest.Venue1, RequestID: id2})
	apptest.WantErr(t, err, shared.ErrInvalidTransition)

	r3 := noCapacity(t)
	id3 := r3.MustSubmit(apptest.Venue1, "pos-1", "5", 500)
	apptest.NoErr(t, r3.F.Liquidation.Cure(r3.Ctx, app.CureLiquidation{IdempotencyKey: "c3", VenueID: apptest.Venue1, RequestID: id3}))
	err = r3.F.Liquidation.Cure(r3.Ctx, app.CureLiquidation{IdempotencyKey: "c4", VenueID: apptest.Venue1, RequestID: id3})
	apptest.WantErr(t, err, shared.ErrInvalidTransition)
}

func TestD66_CureAndCancelOfAnotherVenuesRequestIsNotFound(t *testing.T) {
	r := noCapacity(t)
	id := r.MustSubmit(apptest.Venue1, "pos-1", "5", 500)
	err := r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "c1", VenueID: apptest.Venue2, RequestID: id})
	apptest.WantErr(t, err, shared.ErrNotFound)
	err = r.F.Liquidation.Cancel(r.Ctx, app.CancelLiquidation{IdempotencyKey: "c2", VenueID: apptest.Venue2, RequestID: id, Reason: shared.CancelReasonVenueCancelled})
	apptest.WantErr(t, err, shared.ErrNotFound)
	unknown := r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "c3", VenueID: apptest.Venue2, RequestID: "nope"})
	apptest.WantErr(t, unknown, shared.ErrNotFound)
	r.WantState(id, shared.RequestStateQueued)
}

func TestFR_LIQ_12_CancelRecordsTheReasonFromEachAllowedState(t *testing.T) {
	for _, reason := range []shared.CancelReason{shared.CancelReasonVenueCancelled, shared.CancelReasonLiquidatedElsewhere} {
		t.Run("queued/"+reason.String(), func(t *testing.T) {
			r := noCapacity(t)
			id := r.MustSubmit(apptest.Venue1, "pos-1", "5", 500)
			mark := r.Mark()
			apptest.NoErr(t, r.F.Liquidation.Cancel(r.Ctx, app.CancelLiquidation{IdempotencyKey: "x", VenueID: apptest.Venue1, RequestID: id, Reason: reason}))
			r.WantState(id, shared.RequestStateCancelled)
			if got := r.Status(id).CancelReason; got != reason {
				t.Fatalf("cancel reason = %q, want %q", got, reason)
			}
			ev := apptest.Of[events.LiquidationCancelled](r)
			if len(ev) != 1 || ev[0].Reason != reason || ev[0].From != shared.RequestStateQueued {
				t.Fatalf("LiquidationCancelled = %+v", ev)
			}
			r.WantSubsequence(mark, events.NameLiquidationCancelled)
			if r.VenuePosition(apptest.Venue1, "pos-1").Queued {
				t.Fatal("mark must be cleared")
			}
		})
		t.Run("reserved/"+reason.String(), func(t *testing.T) {
			r, _ := weekend(t)
			r.StalePrice()
			id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
			apptest.NoErr(t, r.F.Liquidation.Cancel(r.Ctx, app.CancelLiquidation{IdempotencyKey: "x", VenueID: apptest.Venue1, RequestID: id, Reason: reason}))
			r.WantState(id, shared.RequestStateCancelled)
			rel := apptest.Of[events.ReservationReleased](r)
			if len(rel) != 1 || rel[0].Reason != events.ReleaseReasonCancelled {
				t.Fatalf("releases = %+v", rel)
			}
		})
	}
}

func TestFR_LIQ_12_CancelRejectedFromSettlingAndFinalStatesAndForBadReasons(t *testing.T) {
	r, _ := weekend(t)
	r.Settle.FailAllExecute()
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	err := r.F.Liquidation.Cancel(r.Ctx, app.CancelLiquidation{IdempotencyKey: "x1", VenueID: apptest.Venue1, RequestID: id, Reason: shared.CancelReasonVenueCancelled})
	apptest.WantErr(t, err, shared.ErrInvalidTransition)
	err = r.F.Liquidation.Cancel(r.Ctx, app.CancelLiquidation{IdempotencyKey: "x2", VenueID: apptest.Venue1, RequestID: id, Reason: "because"})
	apptest.WantErr(t, err, shared.ErrInvalidValue)
	err = r.F.Liquidation.Cancel(r.Ctx, app.CancelLiquidation{IdempotencyKey: "x3", VenueID: apptest.Venue1, RequestID: "nope", Reason: shared.CancelReasonVenueCancelled})
	apptest.WantErr(t, err, shared.ErrNotFound)

	r2 := noCapacity(t)
	id2 := r2.MustSubmit(apptest.Venue1, "pos-1", "5", 500)
	apptest.NoErr(t, r2.F.Liquidation.Cure(r2.Ctx, app.CureLiquidation{IdempotencyKey: "c", VenueID: apptest.Venue1, RequestID: id2}))
	err = r2.F.Liquidation.Cancel(r2.Ctx, app.CancelLiquidation{IdempotencyKey: "x4", VenueID: apptest.Venue1, RequestID: id2, Reason: shared.CancelReasonVenueCancelled})
	apptest.WantErr(t, err, shared.ErrInvalidTransition)
}

func TestD65_QueueMarkIsRefreshedNotClearedWhileASiblingRequestIsLive(t *testing.T) {
	r := noCapacity(t)
	a := r.MustSubmit(apptest.Venue1, "pos-1", "5", 500)
	b := r.MustSubmit(apptest.Venue1, "pos-1", "5", 500) // a second request of the same position
	apptest.NoErr(t, r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "ca", VenueID: apptest.Venue1, RequestID: a}))
	if !r.VenuePosition(apptest.Venue1, "pos-1").Queued {
		t.Fatal("b is still queued: the mark stays (D-65)")
	}
	apptest.NoErr(t, r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "cb", VenueID: apptest.Venue1, RequestID: b}))
	if r.VenuePosition(apptest.Venue1, "pos-1").Queued {
		t.Fatal("no live request is left: the mark is cleared")
	}
}

func TestD65_FilledParentWithAQueuedChildKeepsTheMark(t *testing.T) {
	r, _ := weekend(t)
	id := r.MustSubmit(apptest.Venue1, "pos-1", "16", 500) // 10 reserved, child of 6 queued
	r.Tick()
	r.WantState(id, shared.RequestStateFilled)
	if !r.VenuePosition(apptest.Venue1, "pos-1").Queued {
		t.Fatal("a Filled parent with a Queued child keeps the mark (D-65)")
	}
}

func TestD25_QueueMarkLapsesWithoutRefreshAndTicksKeepItAlive(t *testing.T) {
	r := noCapacity(t)
	r.MustSubmit(apptest.Venue1, "pos-1", "5", 500)
	for i := 1; i <= 30; i++ { // 30 minutes of one-minute ticks, six times the 5 minute margin
		r.TickAt(r.Now().Add(time.Minute))
		if !r.VenuePosition(apptest.Venue1, "pos-1").Queued {
			t.Fatalf("mark lapsed at minute %d although the scheduler ticks every minute (D-65)", i)
		}
	}
	r.At(r.Now().Add(5*time.Minute + time.Second)) // the scheduler stops
	if r.VenuePosition(apptest.Venue1, "pos-1").Queued {
		t.Fatal("without refresh the mark must lapse after the validUntil margin")
	}
}

func TestFR_ESC_05_RepeatedTicksNeverSettleAFillTwice(t *testing.T) {
	r, _ := weekend(t)
	r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.Tick()
	r.Tick()
	r.Tick()
	if n := len(r.Executes()); n != 1 {
		t.Fatalf("Execute calls = %d after repeated ticks, want 1", n)
	}
	if r.Count(events.NameLiquidationFilled) != 1 {
		t.Fatalf("LiquidationFilled count = %d", r.Count(events.NameLiquidationFilled))
	}
}

func TestFR_ESC_03_EachLegProducesOneSettlementInstructionAndConservesValue(t *testing.T) {
	r := apptest.NewRig(t)
	p1 := r.Provider(apptest.Prov1, "100000")
	p2 := r.Provider(apptest.Prov2, "100000")
	r.Commit(p1, "4", 300)
	r.Commit(p2, "6", 500)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	id := r.MustSubmit(apptest.Venue1, "pos-1", "10", 600)
	r.Tick()
	r.WantState(id, shared.RequestStateFilled)
	ex := r.Executes()
	if len(ex) != 2 {
		t.Fatalf("Execute calls = %d, want one instruction per leg", len(ex))
	}
	byProvider := map[shared.ProviderID]ports.SettlementInstruction{}
	for _, c := range ex {
		byProvider[c.Instruction.ProviderID] = c.Instruction
	}
	a, b := byProvider[p1], byProvider[p2]
	if a.FillID == b.FillID || !a.FillID.IsValid() || !b.FillID.IsValid() {
		t.Fatalf("fill IDs %q %q must be distinct and valid", a.FillID, b.FillID)
	}
	apptest.WantQty(t, "leg 1 quantity", a.Quantity, "4")
	apptest.WantPrice(t, "leg 1 price", a.Price, "97")
	apptest.WantMoney(t, "leg 1 proceeds", a.Proceeds, "388")
	apptest.WantQty(t, "leg 2 quantity", b.Quantity, "6")
	apptest.WantPrice(t, "leg 2 price", b.Price, "95")
	apptest.WantMoney(t, "leg 2 proceeds", b.Proceeds, "570")
	// I7: 10 tokens left the position, 958 reached the venue
	apptest.WantMoney(t, "venue received", r.Ledger.VenueReceived(apptest.Venue1), "958")
	apptest.WantQty(t, "venue collateral", r.VenuePosition(apptest.Venue1, "pos-1").Collateral, "90")
}
