package auction_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

var errBoom = errors.New("boom: injected after the lock")

type scene struct {
	r    *apptest.Rig
	liq  shared.ProviderID
	prov shared.ProviderID
	req  shared.RequestID
}

// queuedWeekend is Saturday with no capacity, one queued request of 10 TSLAx
// (maximum discount 500 bp, floor 95 at the reference price 100) and two
// bidders with 10 000 of escrow each. The scheduler has not reached Sunday 20:00.
func queuedWeekend(t *testing.T) *scene {
	t.Helper()
	r := apptest.NewRig(t, apptest.WithSecondAsset())
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.Position(apptest.Venue1, "pos-risky", "100", "9800", 9900)
	s := &scene{r: r}
	s.liq = r.Provider(apptest.Liq1, "10000")
	s.prov = r.Provider(apptest.Prov2, "10000")
	s.req = r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.WantState(s.req, shared.RequestStateQueued)
	return s
}

// open ticks to Sunday 20:00 New York: the auction of TSLAx opens.
func (s *scene) open() {
	s.r.TickAt(apptest.SunReopen)
}

func (s *scene) bid(p shared.ProviderID, limit, qty string) (shared.BidID, error) {
	return s.r.F.Auction.PlaceBid(s.r.Ctx, app.PlaceBid{
		IdempotencyKey: fmt.Sprintf("bid-%s-%s-%s-%d", p, limit, qty, s.r.UoW.Calls()), ProviderID: p, Asset: s.r.Asset,
		LimitPrice: apptest.P(s.r.TB, limit), Quantity: apptest.Q(s.r.TB, qty),
	})
}

func (s *scene) mustBid(p shared.ProviderID, limit, qty string) shared.BidID {
	s.r.TB.Helper()
	id, err := s.bid(p, limit, qty)
	if err != nil {
		s.r.TB.Fatalf("PlaceBid(%s,%s,%s): %v", p, limit, qty, err)
	}
	return id
}

func TestFR_AUC_01_AuctionOpensAtTheReopeningEventOnlyForAssetsWithAQueue(t *testing.T) {
	s := queuedWeekend(t) // NVDAx has an empty queue
	r := s.r
	r.TickAt(apptest.SunReopen.Add(-time.Second))
	if r.Count(events.NameAuctionOpened) != 0 {
		t.Fatal("no auction before the reopening event")
	}
	mark := r.Mark()
	r.TickAt(apptest.SunReopen)
	r.WantSubsequence(mark, events.NameMarketPhaseChanged, events.NameAuctionOpened, events.NameLiquidationEnteredAuction)
	op := apptest.Of[events.AuctionOpened](r)
	if len(op) != 1 || op[0].Asset != r.Asset {
		t.Fatalf("AuctionOpened = %+v, want exactly one, for TSLAx", op)
	}
	apptest.WantPrice(t, "reference price at open", op[0].ReferencePrice, "100")
	if !op[0].CollectUntil.Equal(apptest.SunReopen.Add(15*time.Minute)) || !op[0].OccurredAt().Equal(apptest.SunReopen) {
		t.Fatalf("auction opened %v collecting until %v", op[0].OccurredAt(), op[0].CollectUntil)
	}
	r.WantState(s.req, shared.RequestStateInAuction)
	ent := apptest.Of[events.LiquidationEnteredAuction](r)
	if len(ent) != 1 || ent[0].RequestID != s.req || ent[0].AuctionID != op[0].AuctionID {
		t.Fatalf("LiquidationEnteredAuction = %+v", ent)
	}
	if !r.VenuePosition(apptest.Venue1, "pos-1").Queued {
		t.Fatal("a request in the auction is still live: its position stays marked (D-65)")
	}
}

func TestFR_AUC_03_SellSideIsTheQueueSnapshotAtAuctionOpen(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	r.Position(apptest.Venue1, "pos-2", "100", "5000", 8500)
	second := r.MustSubmit(apptest.Venue1, "pos-2", "3", 300)
	s.open()
	op := apptest.Of[events.AuctionOpened](r)
	if len(op) != 1 || len(op[0].Orders) != 2 {
		t.Fatalf("AuctionOpened = %+v", op)
	}
	o1, o2 := op[0].Orders[0], op[0].Orders[1]
	if o1.RequestID != s.req || o2.RequestID != second {
		t.Fatalf("orders are in queue order: %+v", op[0].Orders)
	}
	apptest.WantQty(t, "order 1 quantity", o1.Quantity, "10")
	apptest.WantPrice(t, "floor 1 = reference x (1 - 5%)", o1.Floor, "95")
	apptest.WantQty(t, "order 2 quantity", o2.Quantity, "3")
	apptest.WantPrice(t, "floor 2 = reference x (1 - 3%)", o2.Floor, "97")
	// requests submitted after the open are not part of the snapshot
	r.Position(apptest.Venue1, "pos-3", "100", "5000", 8500)
	late := r.MustSubmit(apptest.Venue1, "pos-3", "1", 500)
	if got := r.State(late); got != shared.RequestStateQueued {
		t.Fatalf("a request submitted during the auction waits in the queue, state %s", got)
	}
	if len(apptest.Of[events.AuctionOpened](r)[0].Orders) != 2 {
		t.Fatal("the snapshot is fixed at open")
	}
}

func TestFR_AUC_03_FloorRoundsUpInTheFacilitysFavour(t *testing.T) {
	r := apptest.NewRig(t)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.Price(r.Asset, "33.333333")
	r.MustSubmit(apptest.Venue1, "pos-1", "3", 333)
	r.TickAt(apptest.SunReopen)
	op := apptest.Of[events.AuctionOpened](r)
	if len(op) != 1 {
		t.Fatalf("AuctionOpened = %+v", op)
	}
	// 33.333333 x 0.9667 = 32.2233330111, rounded up to the 6th decimal
	apptest.WantPrice(t, "floor rounded up", op[0].Orders[0].Floor, "32.223334")
}

func TestFR_AUC_02_IndicativeIsComputedOnReadAtTheLatestIntervalBoundary(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	if _, err := r.F.Auction.Indicative(r.Ctx, r.Asset); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("no open auction: error = %v, want ErrNotFound", err)
	}
	s.open()
	op := apptest.Of[events.AuctionOpened](r)[0]
	v, err := r.F.Auction.Indicative(r.Ctx, r.Asset)
	apptest.NoErr(t, err)
	if v.AuctionID != op.AuctionID || v.Asset != r.Asset || !v.CollectUntil.Equal(op.CollectUntil) {
		t.Fatalf("view = %+v", v)
	}
	if v.State != shared.AuctionStateCollecting && v.State != shared.AuctionStateScheduled {
		t.Fatalf("state = %s", v.State)
	}
	apptest.WantPrice(t, "reference price", v.ReferencePrice, "100")
	if v.HasIndicative || !v.PublishedAt.Equal(apptest.SunReopen) {
		t.Fatalf("no bids yet: %+v", v)
	}
	apptest.WantQty(t, "volume without an indicative (D-62)", v.IndicativeVolume, "0")

	r.At(apptest.SunReopen.Add(45 * time.Second))
	s.mustBid(s.liq, "98", "5")
	v, err = r.F.Auction.Indicative(r.Ctx, r.Asset)
	apptest.NoErr(t, err)
	if v.HasIndicative || !v.PublishedAt.Equal(apptest.SunReopen.Add(30*time.Second)) {
		t.Fatalf("a bid after the 30s boundary is not in the view yet: %+v", v)
	}
	r.At(apptest.SunReopen.Add(61 * time.Second))
	v, err = r.F.Auction.Indicative(r.Ctx, r.Asset)
	apptest.NoErr(t, err)
	if !v.HasIndicative || !v.PublishedAt.Equal(apptest.SunReopen.Add(time.Minute)) {
		t.Fatalf("view = %+v, want the bid included at the 60s boundary", v)
	}
	apptest.WantPrice(t, "indicative price", v.IndicativePrice, "98")
	apptest.WantQty(t, "indicative volume", v.IndicativeVolume, "5")
	// equal state and clock give equal views, and the view is stable inside an interval (D-66, NFR-02)
	again, err := r.F.Auction.Indicative(r.Ctx, r.Asset)
	apptest.NoErr(t, err)
	r.At(apptest.SunReopen.Add(89 * time.Second))
	later, err := r.F.Auction.Indicative(r.Ctx, r.Asset)
	apptest.NoErr(t, err)
	if again.PublishedAt != v.PublishedAt || later.PublishedAt != v.PublishedAt || !later.IndicativePrice.Equal(v.IndicativePrice) || !later.IndicativeVolume.Equal(v.IndicativeVolume) {
		t.Fatalf("views differ inside one interval: %+v %+v %+v", v, again, later)
	}
}

func TestFR_AUC_04_PlaceBidLocksFullBackingBeforeItIsRecorded(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	r.At(apptest.SunReopen.Add(10 * time.Second))
	before := r.Mark()
	id := s.mustBid(s.liq, "98", "10")
	if !id.IsValid() {
		t.Fatal("bid ID must be valid")
	}
	locks := r.Settle.Of(apptest.KindLock)
	last := locks[len(locks)-1]
	if last.Ref.Purpose != events.LockPurposeBid || last.Ref.ID != id.String() || last.Provider != s.liq || last.InsideTx {
		t.Fatalf("lock = %+v, want a bid lock for the bid outside any Tx", last)
	}
	apptest.WantMoney(t, "lock amount = limit x quantity", last.Amount, "980")
	apptest.WantMoney(t, "provider locked", r.Balance(s.liq).Locked, "980")
	apptest.WantMoney(t, "provider free", r.Balance(s.liq).Free, "9020")
	placed := apptest.Of[events.BidPlaced](r)
	if len(placed) != 1 || placed[0].BidID != id || placed[0].ProviderID != s.liq {
		t.Fatalf("BidPlaced = %+v", placed)
	}
	apptest.WantPrice(t, "event limit", placed[0].LimitPrice, "98")
	apptest.WantQty(t, "event quantity", placed[0].Quantity, "10")
	if idx := r.Index(events.NameBidPlaced, before); idx < last.Events {
		t.Fatalf("BidPlaced at %d before the lock was made with %d events logged", idx, last.Events)
	}
}

func TestFR_AUC_04_PlaceBidRejectionsLeaveNothingLocked(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	r.At(apptest.SunReopen.Add(10 * time.Second))
	zero := shared.ZeroQuantity()
	cases := []struct {
		name string
		cmd  app.PlaceBid
		want error
	}{
		{"not backed by free escrow", app.PlaceBid{IdempotencyKey: "a", ProviderID: s.liq, Asset: r.Asset, LimitPrice: apptest.P(t, "100"), Quantity: apptest.Q(t, "100.01")}, shared.ErrInsufficientEscrow},
		{"unregistered bidder", app.PlaceBid{IdempotencyKey: "b", ProviderID: "ghost", Asset: r.Asset, LimitPrice: apptest.P(t, "98"), Quantity: apptest.Q(t, "1")}, shared.ErrNotFound},
		{"zero quantity", app.PlaceBid{IdempotencyKey: "c", ProviderID: s.liq, Asset: r.Asset, LimitPrice: apptest.P(t, "98"), Quantity: zero}, shared.ErrInvalidValue},
		{"blank key", app.PlaceBid{IdempotencyKey: "", ProviderID: s.liq, Asset: r.Asset, LimitPrice: apptest.P(t, "98"), Quantity: apptest.Q(t, "1")}, shared.ErrInvalidValue},
		{"asset with no open auction", app.PlaceBid{IdempotencyKey: "d", ProviderID: s.liq, Asset: r.Asset2, LimitPrice: apptest.P(t, "98"), Quantity: apptest.Q(t, "1")}, shared.ErrNotFound},
		{"unknown asset", app.PlaceBid{IdempotencyKey: "e", ProviderID: s.liq, Asset: apptest.MustAsset(t, "AAPLx"), LimitPrice: apptest.P(t, "98"), Quantity: apptest.Q(t, "1")}, shared.ErrNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mark := r.Mark()
			_, err := r.F.Auction.PlaceBid(r.Ctx, tc.cmd)
			apptest.WantErr(t, err, tc.want)
			r.WantNone(mark, events.NameBidPlaced)
			apptest.WantMoney(t, "locked", r.Balance(s.liq).Locked, "0")
			bal, berr := r.Settle.Balances(r.Ctx, s.liq)
			apptest.NoErr(t, berr)
			apptest.WantMoney(t, "settlement locked", bal.Locked, "0")
		})
	}
}

func TestFR_AUC_04_BidAtOrAfterTheCutoffIsRejected(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	r.At(apptest.SunReopenEnd) // the cutoff instant, before the scheduler clears
	_, err := s.bid(s.liq, "98", "1")
	apptest.WantErr(t, err, shared.ErrInvalidTransition)
	apptest.WantMoney(t, "no lock remains", r.Balance(s.liq).Locked, "0")
	bal, berr := r.Settle.Balances(r.Ctx, s.liq)
	apptest.NoErr(t, berr)
	apptest.WantMoney(t, "no settlement lock remains", bal.Locked, "0")
}

func TestFR_ESC_02_FailedBidAfterTheLockUnlocksIt(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	r.At(apptest.SunReopen.Add(10 * time.Second))
	r.Settle.OnLock(func(ports.LockRef) { r.UoW.FailNext(errBoom) })
	mark := r.Mark()
	_, err := s.bid(s.liq, "98", "10")
	if !errors.Is(err, errBoom) {
		t.Fatalf("error = %v, want the injected failure", err)
	}
	locks, unlocks := r.Settle.Of(apptest.KindLock), r.Settle.Of(apptest.KindUnlock)
	if len(unlocks) != 1 || unlocks[0].Ref != locks[len(locks)-1].Ref {
		t.Fatalf("locks %+v unlocks %+v", locks, unlocks)
	}
	r.WantNone(mark, events.NameBidPlaced)
	apptest.WantMoney(t, "locked", r.Balance(s.liq).Locked, "0")
}

func TestFR_AUC_06_ClearAllocatesAtOneUniformPriceAndSettlesTheFill(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	r.At(apptest.SunReopen.Add(time.Minute))
	b1 := s.mustBid(s.liq, "98", "10")
	b2 := s.mustBid(s.prov, "96", "5")
	mark := r.Mark()
	r.TickAt(apptest.SunReopenEnd)

	cl := apptest.Of[events.AuctionCleared](r)
	if len(cl) != 1 {
		t.Fatalf("AuctionCleared = %+v", cl)
	}
	c := cl[0]
	if c.Outcome != events.AuctionOutcomeCleared {
		t.Fatalf("outcome = %s", c.Outcome)
	}
	// supply 10 from price 95, demand 10 up to 98 and 15 up to 96: the best plateau is (96, 98], nearest the reference is 98
	apptest.WantPrice(t, "clearing price", c.ClearingPrice, "98")
	apptest.WantQty(t, "executed", c.ExecutedQuantity, "10")
	if len(c.Fills) != 1 || c.Fills[0].BidID != b1 || c.Fills[0].RequestID != s.req || len(c.Unfilled) != 0 {
		t.Fatalf("fills/unfilled = %+v / %+v", c.Fills, c.Unfilled)
	}
	apptest.WantPrice(t, "fill price (I8)", c.Fills[0].Price, "98")
	if len(c.Bids) != 2 || c.Bids[0].BidID != b1 || c.Bids[1].BidID != b2 {
		t.Fatalf("bid outcomes = %+v, want arrival order", c.Bids)
	}
	apptest.WantQty(t, "winning bid filled", c.Bids[0].FilledQuantity, "10")
	apptest.WantQty(t, "losing bid filled (D-56)", c.Bids[1].FilledQuantity, "0")

	r.WantState(s.req, shared.RequestStateAuctioned)
	au := apptest.Of[events.LiquidationAuctioned](r)
	if len(au) != 1 || au[0].RequestID != s.req || au[0].AuctionID != c.AuctionID {
		t.Fatalf("LiquidationAuctioned = %+v", au)
	}
	apptest.WantMoney(t, "proceeds", au[0].Proceeds, "980")
	ex := r.Executes()
	if len(ex) != 1 {
		t.Fatalf("Execute calls = %d, want 1", len(ex))
	}
	ins := ex[0].Instruction
	apptest.WantPrice(t, "instruction price", ins.Price, "98")
	apptest.WantQty(t, "instruction quantity", ins.Quantity, "10")
	apptest.WantMoney(t, "instruction proceeds", ins.Proceeds, "980")
	if ins.ProviderID != s.liq || ins.Lock.Purpose != events.LockPurposeBid || ins.Lock.ID != b1.String() || ins.FillID != c.Fills[0].FillID {
		t.Fatalf("instruction = %+v, want the winning bid's lock (D-55)", ins)
	}
	if ex[0].InsideTx {
		t.Fatal("Execute inside a Tx")
	}
	if got := r.Ledger.CollateralOf(s.liq, r.Asset); !got.Equal(apptest.Q(t, "10")) {
		t.Fatalf("liquidator received %s tokens", got)
	}
	apptest.WantMoney(t, "venue received", r.Ledger.VenueReceived(apptest.Venue1), "980")
	// the clear is handled before the phase moves on at the same instant (D-67 order)
	iClear := r.Index(events.NameAuctionCleared, mark)
	iPhase := r.Index(events.NameMarketPhaseChanged, mark)
	if iClear < 0 || iPhase < 0 || iClear > iPhase {
		t.Fatalf("AuctionCleared at %d, MarketPhaseChanged at %d: the clear comes first (D-67)", iClear, iPhase)
	}
}

func TestD56_LosingBidIsUnlockedAtOnceAndWinningBidAfterItsLegSettled(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	r.At(apptest.SunReopen.Add(time.Minute))
	b1 := s.mustBid(s.liq, "98", "10")
	b2 := s.mustBid(s.prov, "96", "5")
	r.TickAt(apptest.SunReopenEnd)
	calls := r.Settle.Calls()
	idx := func(kind string, id shared.BidID) int {
		for i, c := range calls {
			if c.Kind == kind && (kind != apptest.KindUnlock || c.Ref.ID == id.String()) {
				return i
			}
		}
		return -1
	}
	loser, winner, execute := idx(apptest.KindUnlock, b2), idx(apptest.KindUnlock, b1), idx(apptest.KindExecute, "")
	if loser < 0 || winner < 0 || execute < 0 {
		t.Fatalf("calls = %+v: both bid locks must be released", calls)
	}
	if winner < execute {
		t.Fatal("the winning bid's lock is released only after its leg settled")
	}
	apptest.WantMoney(t, "winner locked", r.Balance(s.liq).Locked, "0")
	apptest.WantMoney(t, "loser locked", r.Balance(s.prov).Locked, "0")
	apptest.WantMoney(t, "winner paid 980", r.Balance(s.liq).Total, "9020")
	apptest.WantMoney(t, "loser kept everything", r.Balance(s.prov).Total, "10000")
	rep, err := r.F.Escrow.Reconcile(r.Ctx)
	apptest.NoErr(t, err)
	if len(rep.Breaks) != 0 {
		t.Fatalf("ledger and settlement disagree: %+v", rep.Breaks)
	}
}

func TestFR_AUC_07_PartialAuctionFillSplitsTheRemainderToTheQueueHead(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	r.At(apptest.SunReopen.Add(time.Minute))
	s.mustBid(s.liq, "98", "6")
	mark := r.Mark()
	r.TickAt(apptest.SunReopenEnd)
	cl := apptest.Of[events.AuctionCleared](r)[0]
	apptest.WantQty(t, "executed", cl.ExecutedQuantity, "6")
	if len(cl.Unfilled) != 1 || cl.Unfilled[0].RequestID != s.req {
		t.Fatalf("unfilled = %+v", cl.Unfilled)
	}
	apptest.WantQty(t, "unfilled remainder", cl.Unfilled[0].Quantity, "4")
	sp := apptest.Of[events.LiquidationSplit](r)
	if len(sp) != 1 || sp[0].Reason != events.SplitReasonPartialAuctionFill || sp[0].ParentRequestID != s.req {
		t.Fatalf("splits = %+v", sp)
	}
	parent, child := r.Status(s.req), r.Status(sp[0].ChildRequestID)
	r.WantState(s.req, shared.RequestStateAuctioned)
	apptest.WantQty(t, "parent quantity", parent.Quantity, "6")
	apptest.WantQty(t, "parent filled", parent.FilledQuantity, "6")
	if child.State != shared.RequestStateQueued || child.Sequence != parent.Sequence {
		t.Fatalf("child = %+v", child)
	}
	apptest.WantQty(t, "child quantity", child.Quantity, "4")
	q := apptest.Of[events.LiquidationQueued](r)
	if q[len(q)-1].Reason != events.QueueReasonAuctionUnfilled || q[len(q)-1].RequestID != child.RequestID {
		t.Fatalf("queued = %+v", q)
	}
	r.WantSubsequence(mark, events.NameAuctionCleared, events.NameLiquidationSplit, events.NameLiquidationQueued)
}

func TestFR_AUC_08_NoBidsClosesWithZeroFillsAndRequeuesTheOrder(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	mark := r.Mark()
	r.TickAt(apptest.SunReopenEnd)
	cl := apptest.Of[events.AuctionCleared](r)
	if len(cl) != 1 || cl[0].Outcome != events.AuctionOutcomeNoBids {
		t.Fatalf("AuctionCleared = %+v", cl)
	}
	if cl[0].ClearingPrice.IsValid() || len(cl[0].Fills) != 0 || len(cl[0].Bids) != 0 {
		t.Fatalf("a no-fill clear has no price and no fills: %+v", cl[0])
	}
	apptest.WantQty(t, "executed (D-62)", cl[0].ExecutedQuantity, "0")
	if len(cl[0].Unfilled) != 1 || cl[0].Unfilled[0].RequestID != s.req {
		t.Fatalf("unfilled = %+v", cl[0].Unfilled)
	}
	r.WantState(s.req, shared.RequestStateQueued) // the Sunday auction ends in Closed: FR-AUC-07 requeue
	q := apptest.Of[events.LiquidationQueued](r)
	if q[len(q)-1].Reason != events.QueueReasonAuctionUnfilled {
		t.Fatalf("queued = %+v", q)
	}
	r.WantNone(mark, events.NameLiquidationReturnedToVenue)
	_, err := r.F.Auction.Indicative(r.Ctx, r.Asset)
	apptest.WantErr(t, err, shared.ErrNotFound)
}

func TestFR_AUC_08_BidsBelowEveryFloorRecordNoCrossingAndReleaseTheLock(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	r.At(apptest.SunReopen.Add(time.Minute))
	b := s.mustBid(s.liq, "94", "10") // the floor is 95
	r.TickAt(apptest.SunReopenEnd)
	cl := apptest.Of[events.AuctionCleared](r)[0]
	if cl.Outcome != events.AuctionOutcomeNoCrossing || len(cl.Fills) != 0 || len(cl.Bids) != 1 || cl.Bids[0].BidID != b {
		t.Fatalf("AuctionCleared = %+v", cl)
	}
	apptest.WantMoney(t, "lock released at once", r.Balance(s.liq).Locked, "0")
	if len(r.Executes()) != 0 {
		t.Fatal("nothing settles without a fill")
	}
}

func TestFR_AUC_03_CuredRequestIsWithdrawnFromACollectingAuction(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	r.Position(apptest.Venue1, "pos-2", "100", "5000", 8500)
	other := r.MustSubmit(apptest.Venue1, "pos-2", "4", 500)
	s.open()
	mark := r.Mark()
	err := r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "c1", VenueID: apptest.Venue1, RequestID: s.req})
	apptest.NoErr(t, err)
	r.WantState(s.req, shared.RequestStateCured)
	r.WantSubsequence(mark, events.NameLiquidationCured, events.NameAuctionOrderWithdrawn)
	w := apptest.Of[events.AuctionOrderWithdrawn](r)
	if len(w) != 1 || w[0].RequestID != s.req || w[0].Reason != events.WithdrawReasonCured {
		t.Fatalf("withdrawn = %+v", w)
	}
	apptest.WantQty(t, "withdrawn quantity", w[0].Quantity, "10")
	r.At(apptest.SunReopen.Add(time.Minute))
	s.mustBid(s.liq, "98", "4")
	r.TickAt(apptest.SunReopenEnd)
	cl := apptest.Of[events.AuctionCleared](r)[0]
	if len(cl.Fills) != 1 || cl.Fills[0].RequestID != other {
		t.Fatalf("only the remaining order clears: %+v", cl.Fills)
	}
	r.WantState(s.req, shared.RequestStateCured)
	r.WantState(other, shared.RequestStateAuctioned)
}

func TestFR_AUC_03_CancelledRequestIsWithdrawnAndAnEmptyAuctionRecordsNoOrders(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	apptest.NoErr(t, r.F.Liquidation.Cancel(r.Ctx, app.CancelLiquidation{IdempotencyKey: "x", VenueID: apptest.Venue1, RequestID: s.req, Reason: shared.CancelReasonLiquidatedElsewhere}))
	r.WantState(s.req, shared.RequestStateCancelled)
	w := apptest.Of[events.AuctionOrderWithdrawn](r)
	if len(w) != 1 || w[0].Reason != events.WithdrawReasonCancelled {
		t.Fatalf("withdrawn = %+v", w)
	}
	r.At(apptest.SunReopen.Add(time.Minute))
	s.mustBid(s.liq, "98", "10")
	r.TickAt(apptest.SunReopenEnd)
	cl := apptest.Of[events.AuctionCleared](r)[0]
	if cl.Outcome != events.AuctionOutcomeNoOrders || len(cl.Fills) != 0 {
		t.Fatalf("AuctionCleared = %+v, want no_orders", cl)
	}
	apptest.WantMoney(t, "bid lock released", r.Balance(s.liq).Locked, "0")
}

func TestFR_LIQ_14_AuctionFillRefusedByTheHealthCheckRequeuesAndReleasesTheBidLock(t *testing.T) {
	r := apptest.NewRig(t)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-risky", "100", "9800", 9900) // LTV 98%: a 2% discount is not below 1 - LTV
	liq := r.Provider(apptest.Liq1, "10000")
	req := r.MustSubmit(apptest.Venue1, "pos-risky", "10", 500)
	r.TickAt(apptest.SunReopen)
	r.At(apptest.SunReopen.Add(time.Minute))
	b, err := r.F.Auction.PlaceBid(r.Ctx, app.PlaceBid{IdempotencyKey: "b", ProviderID: liq, Asset: r.Asset, LimitPrice: apptest.P(t, "98"), Quantity: apptest.Q(t, "10")})
	apptest.NoErr(t, err)
	r.TickAt(apptest.SunReopenEnd)
	fr := apptest.Of[events.FillRefused](r)
	if len(fr) != 1 || fr[0].RequestID != req || fr[0].AuctionID == "" || len(fr[0].RefusedLegs) != 1 {
		t.Fatalf("FillRefused = %+v", fr)
	}
	apptest.WantPrice(t, "reference price at the decision (D-69)", fr[0].ReferencePrice, "100")
	if len(r.Executes()) != 0 || r.Count(events.NameLiquidationSettling) != 0 {
		t.Fatal("a refused auction fill is never settled")
	}
	r.WantState(req, shared.RequestStateQueued)
	var unlocked bool
	for _, c := range r.Settle.Of(apptest.KindUnlock) {
		unlocked = unlocked || c.Ref.ID == b.String()
	}
	if !unlocked {
		t.Fatal("the bid lock of a refused leg is released (D-59)")
	}
	apptest.WantMoney(t, "locked", r.Balance(liq).Locked, "0")
}

func TestD69_AuctionFillHealthUsesThePriceAtTheDecisionNotAtTheOpen(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open() // reference price 100 at the open fixes the floors
	r.At(apptest.SunReopen.Add(time.Minute))
	s.mustBid(s.liq, "98", "10")
	r.At(apptest.SunReopenEnd)
	r.Price(r.Asset, "50") // the reference price crashed during the auction
	r.Tick()
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 {
		t.Fatalf("LiquidationSettling = %+v", st)
	}
	apptest.WantPrice(t, "reference price of the decision", st[0].ReferencePrice, "50")
	if !st[0].Underwater {
		t.Fatalf("debt 5000 against 100 x 50 = 5000 of collateral is LTV 100%%: underwater, still filled: %+v", st[0])
	}
}

func TestFR_AUC_01_NoAuctionOpensForAQueueThatIsEmptyAtTheEvent(t *testing.T) {
	r := apptest.NewRig(t)
	r.GoClosed()
	r.TickAt(apptest.SunReopen)
	if r.Count(events.NameAuctionOpened) != 0 {
		t.Fatal("no queue, no auction")
	}
	_, err := r.F.Auction.PlaceBid(r.Ctx, app.PlaceBid{IdempotencyKey: "b", ProviderID: "x", Asset: r.Asset, LimitPrice: apptest.P(t, "1"), Quantity: apptest.Q(t, "1")})
	if err == nil {
		t.Fatal("a bid with no open auction must fail")
	}
}

func TestFR_AUC_04_RegisteredLiquidatorWithNoCommitmentsMayBid(t *testing.T) {
	s := queuedWeekend(t)
	s.open()
	s.r.At(apptest.SunReopen.Add(time.Second))
	if _, err := s.bid(s.liq, "98", "1"); err != nil {
		t.Fatalf("a registered liquidator may bid (D-19): %v", err)
	}
}

func TestFR_AUC_05_ClearingPriceMaximisesExecutedQuantityBeforeAnythingElse(t *testing.T) {
	s := queuedWeekend(t)
	r := s.r
	s.open()
	r.At(apptest.SunReopen.Add(time.Minute))
	high := s.mustBid(s.liq, "99", "3")
	s.mustBid(s.prov, "94", "10") // below the floor of 95: it never executes
	r.TickAt(apptest.SunReopenEnd)
	cl := apptest.Of[events.AuctionCleared](r)[0]
	apptest.WantQty(t, "executed", cl.ExecutedQuantity, "3")
	apptest.WantPrice(t, "price: among the tied prices the one closest to the reference", cl.ClearingPrice, "99")
	if len(cl.Fills) != 1 || cl.Fills[0].BidID != high {
		t.Fatalf("fills = %+v", cl.Fills)
	}
	apptest.WantMoney(t, "the sub-floor bid keeps its escrow", r.Balance(s.prov).Locked, "0")
}
