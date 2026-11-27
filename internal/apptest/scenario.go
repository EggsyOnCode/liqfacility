package apptest

import (
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// The scenarios below drive the services through the flows of the SRS and ignore
// every error, so that they can run with a port call failed (SweepFaults) and
// still reach the code that follows. They never call the rig helpers that fail
// the test.

func tickAt(r *Rig, at time.Time) {
	r.At(at)
	for _, a := range []shared.AssetID{r.Asset, r.Asset2} {
		r.Price(a, "100")
	}
	_ = r.TickErr()
}

func register(r *Rig, id, deposit string) shared.ProviderID {
	p, _ := r.F.Capacity.RegisterProvider(r.Ctx, app.RegisterProvider{IdempotencyKey: "reg-" + id, DisplayName: "Provider " + id, SettlementAddress: "0xaddr-" + id})
	_ = r.F.Escrow.Deposit(r.Ctx, app.Deposit{IdempotencyKey: "dep-" + id, ProviderID: p, Amount: M(r.TB, deposit)})
	return p
}

func commit(r *Rig, key string, p shared.ProviderID, qty string, bp int64) shared.CommitmentID {
	id, _ := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd(key, p, r.Asset, qty, bp))
	return id
}

func submit(r *Rig, key, venue, pos, qty string, maxBP int64) shared.RequestID {
	id, _ := r.F.Liquidation.Submit(r.Ctx, r.SubmitCmd(key, venue, pos, qty, maxBP))
	return id
}

func bid(r *Rig, key string, p shared.ProviderID, limit, qty string) shared.BidID {
	id, _ := r.F.Auction.PlaceBid(r.Ctx, app.PlaceBid{IdempotencyKey: key, ProviderID: p, Asset: r.Asset, LimitPrice: P(r.TB, limit), Quantity: Q(r.TB, qty)})
	return id
}

func settleTicks(r *Rig, n int) {
	for i := 0; i < n; i++ {
		r.At(r.Now().Add(2 * time.Second))
		r.Price(r.Asset, "100")
		_ = r.TickErr()
	}
}

func queries(r *Rig, id shared.RequestID, venue, pos string) {
	_, _ = r.F.Liquidation.Status(r.Ctx, id)
	_, _ = r.F.Liquidation.FindByPosition(r.Ctx, shared.VenueID(venue), shared.PositionID(pos))
	_, _ = r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, r.Now())
	_, _ = r.F.Escrow.Reconcile(r.Ctx)
	_, _ = r.F.Auction.Indicative(r.Ctx, r.Asset)
}

// Weekend runs the flows of a stress weekend: capacity, reservations, partial
// fills, cure and cancel, the Sunday and Monday auctions, the return to the
// venue, expiry, stale prices, refused and debt-capped fills, settlement
// failures and a restart.
func Weekend(mk func() *Rig) {
	weekendFlow(mk())
	staleFlow(mk())
	healthFlow(mk())
	settlementFlow(mk())
	auctionFlow(mk())
	windowEndFlow(mk())
}

func weekendFlow(r *Rig) {
	p1, p2, liq := register(r, Prov1, "100000"), register(r, Prov2, "100000"), register(r, Liq1, "10000")
	_ = register(r, Prov1, "100000") // repeated commands
	commit(r, "c1", p1, "4", 300)
	commit(r, "c2", p2, "6", 500)
	commit(r, "c1", p1, "4", 300)
	late := commit(r, "c3", p1, "2", 100)
	_ = r.F.Capacity.CancelCommitment(r.Ctx, app.CancelCommitment{IdempotencyKey: "cancel", ProviderID: p1, Asset: r.Asset, CommitmentID: late})
	_ = r.F.Escrow.Withdraw(r.Ctx, app.Withdraw{IdempotencyKey: "w", ProviderID: p1, Amount: M(r.TB, "10")})
	_, _ = r.F.Escrow.Balance(r.Ctx, p1)
	_ = r.TickErr()
	tickAt(r, Sat1200)
	for _, pos := range []string{"pos-1", "pos-2", "pos-3", "pos-4"} {
		r.Position(Venue1, pos, "100", "5000", 8500)
	}
	a := submit(r, "a", Venue1, "pos-1", "6", 600)
	b := submit(r, "b", Venue1, "pos-2", "8", 600)
	submit(r, "c", Venue1, "pos-3", "5", 600)
	d := submit(r, "d", Venue1, "pos-4", "3", 600)
	_ = r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "cure-d", VenueID: Venue1, RequestID: d})
	_ = r.F.Liquidation.Cancel(r.Ctx, app.CancelLiquidation{IdempotencyKey: "cancel-x", VenueID: Venue1, RequestID: "nope", Reason: shared.CancelReasonVenueCancelled})
	settleTicks(r, 2)
	queries(r, a, Venue1, "pos-1")
	queries(r, b, Venue1, "pos-2")
	tickAt(r, SunReopen)
	r.At(SunReopen.Add(time.Minute))
	bid(r, "bid", liq, "98", "5")
	_, _ = r.F.Auction.Indicative(r.Ctx, r.Asset)
	tickAt(r, SunReopen.Add(2*time.Minute))
	tickAt(r, SunReopenEnd)
	settleTicks(r, 2)
	r.Restart()
	tickAt(r, MonOpen)
	tickAt(r, MonOpenEnd)
	submit(r, "late", Venue1, "pos-4", "1", 500)
	tickAt(r, MonOpenEnd.Add(time.Hour))
	queries(r, a, Venue1, "pos-1")
}

func staleFlow(r *Rig) {
	p := register(r, Prov1, "100000")
	commit(r, "c1", p, "10", 300)
	tickAt(r, Sat1200)
	r.Position(Venue1, "pos-1", "100", "5000", 8500)
	r.Position(Venue1, "pos-2", "100", "5000", 8500)
	r.Position(Venue1, "pos-3", "100", "5000", 8500)
	r.StalePrice()
	a := submit(r, "a", Venue1, "pos-1", "10", 500)
	submit(r, "b", Venue1, "pos-2", "3", 500)
	_ = r.TickErr()
	_ = r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "cure", VenueID: Venue1, RequestID: a})
	r.StalePrice()
	submit(r, "c", Venue1, "pos-3", "10", 200)
	r.At(r.Now().Add(15*time.Minute + time.Second))
	r.StalePrice()
	_ = r.TickErr()
	r.Price(r.Asset, "100")
	_ = r.TickErr()
	settleTicks(r, 2)
	// a request submitted while the phase is Open, and one with an unknown position
	r.At(MonOpenEnd.Add(time.Minute))
	r.Price(r.Asset, "100")
	_ = r.TickErr()
	submit(r, "open", Venue1, "pos-1", "1", 500)
	_ = r.F.Liquidation.Cancel(r.Ctx, app.CancelLiquidation{IdempotencyKey: "cc", VenueID: Venue1, RequestID: a, Reason: shared.CancelReasonLiquidatedElsewhere})
}

func healthFlow(r *Rig) {
	p := register(r, Prov1, "100000")
	commit(r, "c1", p, "30", 300)
	tickAt(r, Sat1200)
	r.Position(Venue1, "risky", "100", "9800", 9900)
	r.Position(Venue1, "under", "10", "1200", 9000)
	r.Position(Venue1, "small", "100", "500", 8500)
	submit(r, "risky", Venue1, "risky", "10", 500)
	submit(r, "under", Venue1, "under", "10", 200)
	submit(r, "small", Venue1, "small", "10", 500)
	r.At(r.Now().Add(10 * time.Second))
	r.Price(r.Asset, "120")
	_ = r.TickErr()
	settleTicks(r, 3)
}

func settlementFlow(r *Rig) {
	p1, p2 := register(r, Prov1, "100000"), register(r, Prov2, "100000")
	commit(r, "c1", p1, "4", 300)
	commit(r, "c2", p2, "6", 500)
	tickAt(r, Sat1200)
	r.Position(Venue1, "pos-1", "100", "5000", 8500)
	r.Position(Venue1, "pos-2", "100", "5000", 8500)
	r.Settle.FailExecuteIf(func(ins ports.SettlementInstruction) bool { return ins.ProviderID == p2 })
	submit(r, "a", Venue1, "pos-1", "10", 600)
	settleTicks(r, 6)
	r.Settle.ClearFailures()
	r.Settle.LoseReceipts(1)
	submit(r, "b", Venue1, "pos-2", "2", 600)
	settleTicks(r, 3)
	r.Settle.FailAllExecute()
	settleTicks(r, 6)
}

func auctionFlow(r *Rig) {
	liq, prov := register(r, Liq1, "10000"), register(r, Prov2, "10000")
	tickAt(r, Sat1200)
	r.Position(Venue1, "pos-1", "100", "5000", 8500)
	r.Position(Venue1, "pos-2", "100", "5000", 8500)
	r.Position(Venue1, "pos-3", "100", "5000", 8500)
	r.Position(Venue1, "pos-4", "100", "5000", 8500)
	r.Position(Venue1, "risky", "100", "9800", 9900)
	a := submit(r, "a", Venue1, "pos-1", "10", 500)
	b := submit(r, "b", Venue1, "pos-2", "4", 500)
	c := submit(r, "c", Venue1, "pos-3", "4", 500)
	d := submit(r, "d", Venue1, "pos-4", "3", 500)
	submit(r, "r", Venue1, "risky", "5", 500)
	tickAt(r, SunReopen)
	r.At(SunReopen.Add(time.Minute))
	queries(r, a, Venue1, "pos-1")
	bid(r, "b1", liq, "98", "12")
	bid(r, "b2", prov, "96", "5")
	bid(r, "b3", prov, "94", "5")
	bid(r, "b4", "ghost", "94", "5")
	_ = r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "cure-d", VenueID: Venue1, RequestID: d})
	_ = r.F.Liquidation.Cancel(r.Ctx, app.CancelLiquidation{IdempotencyKey: "cancel-c", VenueID: Venue1, RequestID: c, Reason: shared.CancelReasonVenueCancelled})
	tickAt(r, SunReopen.Add(5*time.Minute))
	tickAt(r, SunReopenEnd)
	settleTicks(r, 3)
	r.At(MonOpen.Add(time.Minute))
	tickAt(r, MonOpen)
	bid(r, "b5", liq, "98", "1")
	tickAt(r, MonOpenEnd)
	queries(r, a, Venue1, "pos-1")
	_ = fmt.Sprint(a, b, c, d)
}

func windowEndFlow(r *Rig) {
	p := register(r, Prov1, "100000")
	commit(r, "c1", p, "10", 300)
	tickAt(r, Sat1200)
	r.Position(Venue1, "pos-1", "100", "5000", 8500)
	r.Settle.FailAllExecute()
	tickAt(r, WindowEnd.Add(-5*time.Second))
	submit(r, "a", Venue1, "pos-1", "10", 500)
	for _, s := range []time.Duration{-3 * time.Second, -time.Second, 0, time.Second, 2 * time.Second} {
		tickAt(r, WindowEnd.Add(s))
	}
}
