package simvenue_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/simledger"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/simvenue"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
	"github.com/EggsyOnCode/liqfacility/internal/ports/porttest"
)

var (
	ctx = context.Background()
	t0  = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
)

const (
	vRef = shared.VenueID("venue-ref")
	posA = shared.PositionID("0x00000000000000000000000000000000000000aa")
	posB = shared.PositionID("0x00000000000000000000000000000000000000bb")
	prov = shared.ProviderID("prov-1")
)

func asset(t testing.TB, symbol string) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID(symbol, "base", "0x"+symbol)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func money(t testing.TB, s string) shared.Money {
	t.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func qty(t testing.TB, s string) shared.Quantity {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func price(t testing.TB, s string) shared.Price {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func bp(t testing.TB, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestD22_Contract_SimvenuePassesTheSharedVenueGatewaySuite(t *testing.T) {
	porttest.RunVenueGatewaySuite(t, func(t *testing.T) porttest.VenueHarness {
		clk := fakeclock.New(t0)
		v := simvenue.New(clk)
		return porttest.VenueHarness{
			Gateway: v,
			OpenPosition: func(t *testing.T, venue shared.VenueID, pos shared.PositionID, a shared.AssetID, c shared.Quantity, d shared.Money, lltv shared.BasisPoints) {
				t.Helper()
				if err := v.OpenPosition(venue, pos, a, c, d, lltv); err != nil {
					t.Fatal(err)
				}
			},
			SetNow:      func(at time.Time) { clk.Set(at) },
			OraclePhase: v.OraclePhase,
			Notifications: func() []porttest.Notified {
				var out []porttest.Notified
				for _, n := range v.Notifications() {
					out = append(out, porttest.Notified{Venue: n.Venue, Change: n.Change})
				}
				return out
			},
		}
	})
}

// settlementPair is a simledger wrapped by the venue's settlement hook.
type settlementPair struct {
	clk    *fakeclock.Clock
	ledger *simledger.Ledger
	venue  *simvenue.Venue
	hooked ports.Settlement
}

func newPair(t testing.TB) *settlementPair {
	t.Helper()
	clk := fakeclock.New(t0)
	l := simledger.New(clk)
	v := simvenue.New(clk)
	l.SetOraclePrice(asset(t, "TSLAx"), price(t, "100"))
	if err := l.RegisterProvider(ctx, prov, "0xA1"); err != nil {
		t.Fatal(err)
	}
	return &settlementPair{clk: clk, ledger: l, venue: v, hooked: v.WithSettlement(l)}
}

// open registers the position in the venue AND in the ledger, as a scenario does.
func (p *settlementPair) open(t testing.TB, pos shared.PositionID, collateral, debt string) {
	t.Helper()
	a := asset(t, "TSLAx")
	if err := p.venue.OpenPosition(vRef, pos, a, qty(t, collateral), money(t, debt), bp(t, 8600)); err != nil {
		t.Fatal(err)
	}
	if err := p.ledger.OpenPosition(vRef, pos, a, qty(t, collateral), money(t, debt)); err != nil {
		t.Fatal(err)
	}
}

func (p *settlementPair) fund(t testing.TB, deposit, lock string) {
	t.Helper()
	if _, err := p.hooked.Deposit(ctx, prov, money(t, deposit)); err != nil {
		t.Fatal(err)
	}
	if _, err := p.hooked.Lock(ctx, ports.LockRef{Purpose: events.LockPurposeCommitment, ID: "c-1"}, prov, money(t, lock)); err != nil {
		t.Fatal(err)
	}
}

func (p *settlementPair) instr(t testing.TB, pos shared.PositionID, fill, q, pr, proceeds string) ports.SettlementInstruction {
	t.Helper()
	return ports.SettlementInstruction{
		FillID: shared.FillID(fill), VenueID: vRef, PositionID: pos, Asset: asset(t, "TSLAx"), ProviderID: prov,
		Lock: ports.LockRef{Purpose: events.LockPurposeCommitment, ID: "c-1"}, Quantity: qty(t, q), Price: price(t, pr),
		Proceeds: money(t, proceeds), ReferencePrice: price(t, "100"), MaxDiscount: bp(t, 500),
	}
}

func (p *settlementPair) view(t testing.TB, pos shared.PositionID) ports.PositionView {
	t.Helper()
	v, err := p.venue.Position(ctx, vRef, pos)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// wantConsistent checks the venue's position against the ledger's own record of it, field by field (I7).
func (p *settlementPair) wantConsistent(t testing.TB, pos shared.PositionID) {
	t.Helper()
	st, ok := p.ledger.Position(vRef, pos)
	if !ok {
		t.Fatalf("ledger has no position %s", pos)
	}
	v := p.view(t, pos)
	if !v.Collateral.Equal(st.Collateral) || !v.Debt.Equal(st.Debt) {
		t.Fatalf("venue position %s/%s, ledger position %s/%s", v.Collateral, v.Debt, st.Collateral, st.Debt)
	}
	if !p.venue.BadDebt(vRef, pos).Equal(st.BadDebt) {
		t.Fatalf("venue bad debt %s, ledger bad debt %s", p.venue.BadDebt(vRef, pos), st.BadDebt)
	}
}

// TestD22_Contract_SimvenueSettlementHookPassesTheSharedSettlementSuite runs the Settlement suite against simledger
// behind the venue hook, reading the position from the VENUE: the hook must not change any Settlement behaviour.
func TestD22_Contract_SimvenueSettlementHookPassesTheSharedSettlementSuite(t *testing.T) {
	porttest.RunSettlementSuite(t, func(t *testing.T) porttest.SettlementHarness {
		p := newPair(t)
		// The suite registers the provider itself; the pair registered one already, which is idempotent.
		return porttest.SettlementHarness{
			Settlement: p.hooked,
			SetOracle:  p.ledger.SetOraclePrice,
			OpenPosition: func(t *testing.T, venue shared.VenueID, pos shared.PositionID, a shared.AssetID, c shared.Quantity, d shared.Money) {
				t.Helper()
				if err := p.venue.OpenPosition(venue, pos, a, c, d, bp(t, 8600)); err != nil {
					t.Fatal(err)
				}
				if err := p.ledger.OpenPosition(venue, pos, a, c, d); err != nil {
					t.Fatal(err)
				}
			},
			Now:           p.clk.Now,
			CollateralOf:  p.ledger.CollateralOf,
			VenueReceived: p.ledger.VenueReceived,
			PositionOf: func(venue shared.VenueID, pos shared.PositionID) (shared.Quantity, shared.Money, bool) {
				v, err := p.venue.Position(ctx, venue, pos)
				if err != nil {
					return shared.Quantity{}, shared.Money{}, false
				}
				return v.Collateral, v.Debt, true
			},
		}
	})
}

// TestI7_SimvenueFillMovesPositionCollateralAndDebtLikeTheLedger.
func TestI7_SimvenueFillMovesPositionCollateralAndDebtLikeTheLedger(t *testing.T) {
	defer porttest.Guard(t)
	p := newPair(t)
	p.open(t, posA, "200", "20000")
	p.fund(t, "10000", "5000")
	rc, err := p.hooked.Execute(ctx, p.instr(t, posA, "f-1", "10", "97", "970"))
	if err != nil {
		t.Fatal(err)
	}
	v := p.view(t, posA)
	if !v.Collateral.Equal(qty(t, "190")) || !v.Debt.Equal(money(t, "19030")) {
		t.Fatalf("venue position after the fill: %s collateral, %s debt", v.Collateral, v.Debt)
	}
	if !rc.BadDebt.IsZero() || !p.venue.BadDebt(vRef, posA).IsZero() {
		t.Fatalf("bad debt receipt %s, venue %s, want zero", rc.BadDebt, p.venue.BadDebt(vRef, posA))
	}
	// Tokens leaving the position equal tokens credited to the provider; debt repaid equals the venue's proceeds.
	out, _ := qty(t, "200").Sub(v.Collateral)
	if !out.Equal(p.ledger.CollateralOf(prov, asset(t, "TSLAx"))) {
		t.Fatalf("tokens out of the position %s, credited to the provider %s", out, p.ledger.CollateralOf(prov, asset(t, "TSLAx")))
	}
	repaid, _ := money(t, "20000").Sub(v.Debt)
	if !repaid.Equal(p.ledger.VenueReceived(vRef)) {
		t.Fatalf("debt repaid %s, stablecoins credited to the venue %s", repaid, p.ledger.VenueReceived(vRef))
	}
	p.wantConsistent(t, posA)
}

func TestI7_SimvenueReplayedFillIDDoesNotMoveThePositionAgain(t *testing.T) {
	defer porttest.Guard(t)
	p := newPair(t)
	p.open(t, posA, "200", "20000")
	p.fund(t, "10000", "5000")
	in := p.instr(t, posA, "f-1", "10", "97", "970")
	for i := 0; i < 3; i++ {
		rc, err := p.hooked.Execute(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		if rc.AlreadySettled != (i > 0) {
			t.Fatalf("call %d: AlreadySettled = %v", i, rc.AlreadySettled)
		}
	}
	if v := p.view(t, posA); !v.Collateral.Equal(qty(t, "190")) || !v.Debt.Equal(money(t, "19030")) {
		t.Fatalf("position after replays: %s collateral, %s debt", v.Collateral, v.Debt)
	}
	p.wantConsistent(t, posA)
}

func TestI7_SimvenueFailedExecuteLeavesThePositionUntouched(t *testing.T) {
	defer porttest.Guard(t)
	p := newPair(t)
	p.open(t, posA, "200", "20000")
	p.fund(t, "10000", "500") // the lock cannot cover 970
	_, err := p.hooked.Execute(ctx, p.instr(t, posA, "f-1", "10", "97", "970"))
	if !errors.Is(err, shared.ErrInsufficientEscrow) {
		t.Fatalf("Execute = %v, want ErrInsufficientEscrow", err)
	}
	if v := p.view(t, posA); !v.Collateral.Equal(qty(t, "200")) || !v.Debt.Equal(money(t, "20000")) {
		t.Fatalf("position moved by a failed fill: %s collateral, %s debt", v.Collateral, v.Debt)
	}
	_, err = p.hooked.Execute(ctx, p.instr(t, posA, "f-2", "10", "90", "900")) // below the oracle floor
	if err == nil {
		t.Fatal("floor violation was settled")
	}
	if v := p.view(t, posA); !v.Collateral.Equal(qty(t, "200")) {
		t.Fatalf("position moved by a rejected fill: %s collateral", v.Collateral)
	}
}

func TestD53_SimvenueUnderwaterFullFillWritesOffTheDebtAndMatchesTheReceipt(t *testing.T) {
	defer porttest.Guard(t)
	p := newPair(t)
	p.open(t, posA, "10", "2000")
	p.fund(t, "10000", "5000")
	rc, err := p.hooked.Execute(ctx, p.instr(t, posA, "f-1", "10", "97", "970"))
	if err != nil {
		t.Fatal(err)
	}
	if !rc.BadDebt.Equal(money(t, "1030")) {
		t.Fatalf("receipt BadDebt = %s, want 1030", rc.BadDebt)
	}
	if v := p.view(t, posA); !v.Collateral.IsZero() || !v.Debt.IsZero() {
		t.Fatalf("position after the write-off: %s collateral, %s debt", v.Collateral, v.Debt)
	}
	if got := p.venue.BadDebt(vRef, posA); !got.Equal(money(t, "1030")) {
		t.Fatalf("venue BadDebt = %s, want 1030 (the receipt's)", got)
	}
	p.wantConsistent(t, posA)
}

func TestD22_SimvenueHookLeavesPositionsUnknownToTheVenueAlone(t *testing.T) {
	defer porttest.Guard(t)
	p := newPair(t)
	if err := p.ledger.OpenPosition(vRef, posB, asset(t, "TSLAx"), qty(t, "50"), money(t, "5000")); err != nil { // ledger only
		t.Fatal(err)
	}
	p.fund(t, "10000", "5000")
	if _, err := p.hooked.Execute(ctx, p.instr(t, posB, "f-1", "10", "97", "970")); err != nil {
		t.Fatalf("Execute on a ledger-only position: %v", err)
	}
	if _, err := p.venue.Position(ctx, vRef, posB); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("the hook created a venue position: %v", err)
	}
}

func TestD22_SimvenueHookForwardsEverySettlementCallToTheInnerLayer(t *testing.T) {
	defer porttest.Guard(t)
	p := newPair(t)
	if _, err := p.hooked.Deposit(ctx, prov, money(t, "700")); err != nil {
		t.Fatal(err)
	}
	b, err := p.ledger.Balances(ctx, prov)
	if err != nil || !b.Total.Equal(money(t, "700")) {
		t.Fatalf("inner ledger balances %+v, %v after a Deposit through the hook", b, err)
	}
	if err := p.hooked.RegisterProvider(ctx, prov, "0xB2"); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("RegisterProvider with another address = %v, want the inner layer's ErrConflict", err)
	}
}

// TestD47_SimvenueOpenPositionValidatesAndRejectsDuplicates.
func TestD47_SimvenueOpenPositionValidatesAndRejectsDuplicates(t *testing.T) {
	defer porttest.Guard(t)
	v := simvenue.New(fakeclock.New(t0))
	a := asset(t, "TSLAx")
	if err := v.OpenPosition(vRef, posA, a, qty(t, "10"), money(t, "100"), bp(t, 8600)); err != nil {
		t.Fatal(err)
	}
	if err := v.OpenPosition(vRef, posA, a, qty(t, "10"), money(t, "100"), bp(t, 8600)); !errors.Is(err, shared.ErrConflict) {
		t.Errorf("duplicate position: %v, want ErrConflict", err)
	}
	for name, err := range map[string]error{
		"empty venue":    v.OpenPosition("", posB, a, qty(t, "10"), money(t, "100"), bp(t, 8600)),
		"empty position": v.OpenPosition(vRef, "", a, qty(t, "10"), money(t, "100"), bp(t, 8600)),
		"invalid asset":  v.OpenPosition(vRef, posB, shared.AssetID{}, qty(t, "10"), money(t, "100"), bp(t, 8600)),
		"unset quantity": v.OpenPosition(vRef, posB, a, shared.Quantity{}, money(t, "100"), bp(t, 8600)),
		"unset debt":     v.OpenPosition(vRef, posB, a, qty(t, "10"), shared.Money{}, bp(t, 8600)),
	} {
		if !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: %v, want ErrInvalidValue", name, err)
		}
	}
	if _, err := v.Position(ctx, vRef, posB); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a rejected OpenPosition created a position: %v", err)
	}
}

// TestFR_VEN_02_SimvenuePublicationsAreRecordedInOrderWithThePublishInstant.
func TestFR_VEN_02_SimvenuePublicationsAreRecordedInOrderWithThePublishInstant(t *testing.T) {
	defer porttest.Guard(t)
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a, b := asset(t, "TSLAx"), asset(t, "NVDAx")
	steps := []struct {
		asset shared.AssetID
		phase shared.MarketPhase
		until time.Time
		at    time.Time
	}{
		{a, shared.MarketPhaseClosed, t0.Add(8 * time.Hour), t0},
		{b, shared.MarketPhaseClosed, t0.Add(9 * time.Hour), t0.Add(time.Minute)},
		{a, shared.MarketPhaseReopening, t0.Add(10 * time.Hour), t0.Add(2 * time.Minute)},
	}
	for _, s := range steps {
		clk.Set(s.at)
		if err := v.PublishPhase(ctx, s.asset, s.phase, s.until); err != nil {
			t.Fatal(err)
		}
	}
	got := v.Publications()
	if len(got) != len(steps) {
		t.Fatalf("%d publications recorded, want %d", len(got), len(steps))
	}
	for i, s := range steps {
		g := got[i]
		if g.Asset != s.asset || g.Phase != s.phase || !g.ValidUntil.Equal(s.until) || !g.At.Equal(s.at) {
			t.Fatalf("publication %d = %+v, want %+v", i, g, s)
		}
	}
	got[0].Phase = shared.MarketPhaseOpen // the caller edits its copy
	if v.Publications()[0].Phase != shared.MarketPhaseClosed {
		t.Fatal("Publications returned the venue's own slice")
	}
}

// TestFR_VEN_03_SimvenueNotificationsReturnsACopy.
func TestFR_VEN_03_SimvenueNotificationsReturnsACopy(t *testing.T) {
	defer porttest.Guard(t)
	v := simvenue.New(fakeclock.New(t0))
	err := v.Notify(ctx, vRef, ports.RequestStateChanged{
		RequestID: "r-1", PositionID: posA, Asset: asset(t, "TSLAx"), From: shared.RequestStatePending, To: shared.RequestStateQueued,
		Quantity: qty(t, "1"), Shortfall: shared.ZeroMoney(), At: t0,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := v.Notifications()
	got[0].Venue = "other"
	if v.Notifications()[0].Venue != vRef {
		t.Fatal("Notifications returned the venue's own slice")
	}
}

// TestD65_SimvenueMarkIsPerVenueAndPositionSoASiblingRefreshKeepsItAlive: the use case refreshes the mark with MarkQueued
// while a sibling request is live (D-65); each refresh extends the single mark.
func TestD65_SimvenueMarkIsPerVenueAndPositionSoASiblingRefreshKeepsItAlive(t *testing.T) {
	defer porttest.Guard(t)
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	if err := v.OpenPosition(vRef, posA, asset(t, "TSLAx"), qty(t, "10"), money(t, "100"), bp(t, 8600)); err != nil {
		t.Fatal(err)
	}
	for _, until := range []time.Duration{10 * time.Minute, 20 * time.Minute, 30 * time.Minute} {
		if err := v.MarkQueued(ctx, vRef, posA, t0.Add(until)); err != nil {
			t.Fatal(err)
		}
		clk.Set(t0.Add(until - time.Minute))
		view, err := v.Position(ctx, vRef, posA)
		if err != nil || !view.Queued {
			t.Fatalf("one minute before %v: Queued=%v err=%v", until, view.Queued, err)
		}
	}
	if err := v.ClearQueued(ctx, vRef, posA); err != nil { // one clear removes the single mark
		t.Fatal(err)
	}
	if view, _ := v.Position(ctx, vRef, posA); view.Queued {
		t.Fatal("mark survived the clear")
	}
}

// TestD25_SimvenuePhaseAndQueueMarkBothLapseAtValidUntilWithoutAnyFacilityCall: a dead facility cannot freeze liquidations
// (the oracle reads Open) nor trap borrowers (the mark lapses).
func TestD25_SimvenuePhaseAndQueueMarkBothLapseAtValidUntilWithoutAnyFacilityCall(t *testing.T) {
	defer porttest.Guard(t)
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a := asset(t, "TSLAx")
	if err := v.OpenPosition(vRef, posA, a, qty(t, "10"), money(t, "100"), bp(t, 8600)); err != nil {
		t.Fatal(err)
	}
	until := t0.Add(30 * time.Minute)
	if err := v.PublishPhase(ctx, a, shared.MarketPhaseClosed, until); err != nil {
		t.Fatal(err)
	}
	if err := v.MarkQueued(ctx, vRef, posA, until); err != nil {
		t.Fatal(err)
	}
	clk.Set(until.Add(-time.Nanosecond))
	view, _ := v.Position(ctx, vRef, posA)
	if v.OraclePhase(a) != shared.MarketPhaseClosed || !view.Queued {
		t.Fatalf("just before validUntil: phase %s, queued %v", v.OraclePhase(a), view.Queued)
	}
	clk.Set(until)
	view, _ = v.Position(ctx, vRef, posA)
	if v.OraclePhase(a) != shared.MarketPhaseOpen || view.Queued {
		t.Fatalf("at validUntil: phase %s, queued %v, want open and not queued", v.OraclePhase(a), view.Queued)
	}
}

// TestFR_VEN_05_SimvenueClearedOrLapsedMarkEnablesLiquidationAgain: after ClearQueued, or once the phase is Open, the
// position carries no block.
func TestFR_VEN_05_SimvenueClearedOrLapsedMarkEnablesLiquidationAgain(t *testing.T) {
	defer porttest.Guard(t)
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a := asset(t, "TSLAx")
	if err := v.OpenPosition(vRef, posA, a, qty(t, "10"), money(t, "100"), bp(t, 8600)); err != nil {
		t.Fatal(err)
	}
	if err := v.MarkQueued(ctx, vRef, posA, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := v.PublishPhase(ctx, a, shared.MarketPhaseOpen, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := v.ClearQueued(ctx, vRef, posA); err != nil {
		t.Fatal(err)
	}
	view, err := v.Position(ctx, vRef, posA)
	if err != nil || view.Queued || v.OraclePhase(a) != shared.MarketPhaseOpen {
		t.Fatalf("queued %v, phase %s, err %v", view.Queued, v.OraclePhase(a), err)
	}
}

// TestD62_SimvenueViewsHoldValidMoneyAndQuantityEvenWhenEmptied: PositionView and BadDebt never expose the unset Money{} or Quantity{}.
func TestD62_SimvenueViewsHoldValidMoneyAndQuantityEvenWhenEmptied(t *testing.T) {
	defer porttest.Guard(t)
	p := newPair(t)
	p.open(t, posA, "10", "500")
	p.fund(t, "10000", "5000")
	if v := p.venue.BadDebt(vRef, posA); !v.IsValid() || !v.IsZero() {
		t.Fatalf("BadDebt before any fill = %v, want a valid zero", v)
	}
	if v := p.venue.BadDebt(vRef, posB); !v.IsValid() || !v.IsZero() {
		t.Fatalf("BadDebt of an unknown position = %v, want a valid zero", v)
	}
	if _, err := p.hooked.Execute(ctx, p.instr(t, posA, "f-1", "10", "97", "970")); err != nil {
		t.Fatal(err)
	}
	v := p.view(t, posA) // 970 of proceeds exceed the 500 debt: the debt is repaid in full, the excess goes to the borrower
	if !v.Collateral.IsValid() || !v.Collateral.IsZero() || !v.Debt.IsValid() || !v.Debt.IsZero() {
		t.Fatalf("emptied position view: collateral %v, debt %v, want valid zeros", v.Collateral, v.Debt)
	}
	if !p.venue.BadDebt(vRef, posA).IsZero() {
		t.Fatal("an overpaid position has no bad debt")
	}
	p.wantConsistent(t, posA)
}
