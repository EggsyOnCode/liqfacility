package simledger

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// settledRig has prov-1 funded with 2000, a 1000 commitment lock c-1, and a registered position.
func settledRig(t testing.TB, collateral, debt string) *rig {
	t.Helper()
	r := fundedRig(t, "2000")
	r.lock(cref("c-1"), prov1, "1000")
	if err := r.l.OpenPosition(venue, posA, asset(t), qty(t, collateral), money(t, debt)); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestFR_ESC_03_ExecuteMovesStablecoinsToVenueAndCollateralToProvider(t *testing.T) {
	r := settledRig(t, "100", "5000")
	r.clk.Set(t0.Add(time.Minute))
	rc, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, rc, "950", false, t0.Add(time.Minute))
	if rc.FillID != "fill-1" {
		t.Fatalf("receipt FillID = %q", rc.FillID)
	}
	if !rc.BadDebt.IsZero() {
		t.Fatalf("BadDebt = %s, want zero", rc.BadDebt)
	}
	r.wantBal(prov1, "1050", "50", "1000")
	wantMoney(t, "VenueReceived", r.l.VenueReceived(venue), "950")
	wantQty(t, "provider collateral", r.l.CollateralOf(prov1, asset(t)), "10")
	ps, ok := r.l.Position(venue, posA)
	if !ok {
		t.Fatal("position missing")
	}
	wantQty(t, "position collateral", ps.Collateral, "90")
	wantMoney(t, "position debt", ps.Debt, "4050")
	wantMoney(t, "excess", ps.ExcessToBorrower, "0")
	wantMoney(t, "bad debt", ps.BadDebt, "0")
}

func TestI7_ExecuteConservesTokensAndStablecoins(t *testing.T) {
	r := settledRig(t, "100", "5000")
	beforeTotal := r.bal(prov1).Total
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950")); err != nil {
		t.Fatal(err)
	}
	// Stablecoins debited from escrow == credited to venue.
	debited, _ := beforeTotal.Sub(r.bal(prov1).Total)
	if !debited.Equal(r.l.VenueReceived(venue)) {
		t.Fatalf("escrow debited %s but venue credited %s", debited, r.l.VenueReceived(venue))
	}
	// Tokens leaving the position == tokens credited to the provider.
	ps, _ := r.l.Position(venue, posA)
	left, _ := qty(t, "100").Sub(ps.Collateral)
	if !left.Equal(r.l.CollateralOf(prov1, asset(t))) {
		t.Fatalf("position lost %s tokens but provider gained %s", left, r.l.CollateralOf(prov1, asset(t)))
	}
}

func TestI7_ConservationHoldsOverManyFills(t *testing.T) {
	r := settledRig(t, "100", "50000")
	for i, q := range []string{"1", "2.5", "0.000000000000000001", "7"} {
		fill := string(rune('a' + i))
		// price 95, proceeds = floor(q x 95) at 6dp
		pr, _ := shared.Notional(qty(t, q), price(t, "95"), shared.RoundDown)
		if pr.IsZero() {
			continue
		}
		if _, err := r.l.Execute(ctx, ins(t, "fill-"+fill, q, "95", pr.String())); err != nil {
			t.Fatalf("fill %s: %v", fill, err)
		}
	}
	start := money(t, "2000")
	debited, _ := start.Sub(r.bal(prov1).Total)
	if !debited.Equal(r.l.VenueReceived(venue)) {
		t.Fatalf("escrow debited %s, venue credited %s", debited, r.l.VenueReceived(venue))
	}
	ps, _ := r.l.Position(venue, posA)
	left, _ := qty(t, "100").Sub(ps.Collateral)
	if !left.Equal(r.l.CollateralOf(prov1, asset(t))) {
		t.Fatalf("tokens: position lost %s, provider gained %s", left, r.l.CollateralOf(prov1, asset(t)))
	}
}

func TestFR_ESC_05_ExecuteIsIdempotentPerFillID(t *testing.T) {
	r := settledRig(t, "100", "5000")
	first, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950"))
	if err != nil {
		t.Fatal(err)
	}
	settled, err := r.l.FillSettled(ctx, "fill-1")
	if err != nil || !settled {
		t.Fatalf("FillSettled = %v, %v", settled, err)
	}
	r.clk.Advance(time.Hour)
	again, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950"))
	if err != nil {
		t.Fatal(err)
	}
	if !again.AlreadySettled || again.Reference != first.Reference || again.FillID != "fill-1" || !again.SettledAt.Equal(first.SettledAt) {
		t.Fatalf("repeat receipt = %+v, original = %+v", again, first)
	}
	if !again.Amount.Equal(first.Amount) || !again.BadDebt.Equal(first.BadDebt) {
		t.Fatal("repeat receipt must carry the original amounts")
	}
	r.wantBal(prov1, "1050", "50", "1000")
	wantMoney(t, "VenueReceived", r.l.VenueReceived(venue), "950")
	wantQty(t, "provider collateral", r.l.CollateralOf(prov1, asset(t)), "10")
}

func TestD23_RepeatedFillIDMovesNothingEvenIfInstructionDiffers(t *testing.T) {
	r := settledRig(t, "100", "5000")
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950")); err != nil {
		t.Fatal(err)
	}
	// Dedupe is checked first: a retried fill ID is answered from the ledger, whatever the new payload says.
	rc, err := r.l.Execute(ctx, ins(t, "fill-1", "1", "95", "95"))
	if err != nil || !rc.AlreadySettled {
		t.Fatalf("receipt=%+v err=%v", rc, err)
	}
	wantMoney(t, "receipt Amount is the original", rc.Amount, "950")
	r.wantBal(prov1, "1050", "50", "1000")
}

func TestD23_FillSettledIsFalseForUnknownAndFailedFills(t *testing.T) {
	r := settledRig(t, "100", "5000")
	ok, err := r.l.FillSettled(ctx, "never")
	if err != nil || ok {
		t.Fatalf("FillSettled(never) = %v, %v", ok, err)
	}
	// A failed Execute (proceeds above the lock) leaves the fill unsettled so the use case can retry.
	if _, err := r.l.Execute(ctx, ins(t, "fill-big", "20", "95", "1900")); err == nil {
		t.Fatal("expected failure")
	}
	ok, _ = r.l.FillSettled(ctx, "fill-big")
	if ok {
		t.Fatal("a failed Execute must not mark the fill settled")
	}
}

func TestD23_ConcurrentExecuteOfOneFillSettlesOnce(t *testing.T) {
	r := settledRig(t, "100", "5000")
	var wg sync.WaitGroup
	var mu sync.Mutex
	fresh, already := 0, 0
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rc, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950"))
			if err != nil {
				t.Errorf("Execute: %v", err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if rc.AlreadySettled {
				already++
			} else {
				fresh++
			}
		}()
	}
	wg.Wait()
	if fresh != 1 || already != 39 {
		t.Fatalf("fresh=%d already=%d", fresh, already)
	}
	r.wantBal(prov1, "1050", "50", "1000")
}

func TestFR_ESC_03_ExecuteDrawsOnlyTheNamedLock(t *testing.T) {
	r := settledRig(t, "100", "5000")
	r.lock(bref("bid-1"), prov1, "500")
	in := ins(t, "fill-1", "5", "95", "475")
	in.Lock = bref("bid-1")
	if _, err := r.l.Execute(ctx, in); err != nil {
		t.Fatal(err)
	}
	r.wantBal(prov1, "1525", "1025", "500")
	// Unlock of the bid releases only its remainder (500 - 475 = 25); the commitment lock is untouched.
	rc, err := r.l.Unlock(ctx, bref("bid-1"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, rc, "25", false, t0)
	r.wantBal(prov1, "1525", "1000", "525")
}

func TestD55_UnlockAfterFillsReleasesRemainderOnly(t *testing.T) {
	r := settledRig(t, "100", "5000")
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950")); err != nil {
		t.Fatal(err)
	}
	rc, err := r.l.Unlock(ctx, cref("c-1"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, rc, "50", false, t0)
	r.wantBal(prov1, "1050", "0", "1050")
}

func TestFR_ESC_03_ExecuteBeyondLockIsInsufficientEscrowAndChangesNothing(t *testing.T) {
	r := settledRig(t, "100", "5000")
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950")); err != nil { // lock 1000 -> remainder 50
		t.Fatal(err)
	}
	_, err := r.l.Execute(ctx, ins(t, "fill-2", "1", "95", "95")) // 95 > 50
	wantErr(t, err, shared.ErrInsufficientEscrow)
	r.wantBal(prov1, "1050", "50", "1000")
	wantMoney(t, "VenueReceived", r.l.VenueReceived(venue), "950")
	ps, _ := r.l.Position(venue, posA)
	wantQty(t, "position collateral untouched by the failed fill", ps.Collateral, "90")
	if ok, _ := r.l.FillSettled(ctx, "fill-2"); ok {
		t.Fatal("failed fill marked settled")
	}
}

func TestFR_ESC_03_ExecuteAfterUnlockIsInsufficientEscrow(t *testing.T) {
	r := settledRig(t, "100", "5000")
	if _, err := r.l.Unlock(ctx, cref("c-1")); err != nil {
		t.Fatal(err)
	}
	_, err := r.l.Execute(ctx, ins(t, "fill-1", "1", "95", "95"))
	wantErr(t, err, shared.ErrInsufficientEscrow)
	r.wantBal(prov1, "2000", "0", "2000")
}

func TestFR_ESC_03_ExecuteWithUnknownLockOrWrongOwnerFailsWithoutEffect(t *testing.T) {
	r := settledRig(t, "100", "5000")
	if err := r.l.RegisterProvider(ctx, prov2, "0xA2"); err != nil {
		t.Fatal(err)
	}
	r.deposit(prov2, "1000")
	unknown := ins(t, "fill-1", "1", "95", "95")
	unknown.Lock = cref("ghost")
	_, err := r.l.Execute(ctx, unknown)
	if !errors.Is(err, shared.ErrNotFound) && !errors.Is(err, shared.ErrInsufficientEscrow) {
		t.Fatalf("unknown lock: err = %v, want ErrNotFound or ErrInsufficientEscrow", err)
	}
	wrongOwner := ins(t, "fill-2", "1", "95", "95")
	wrongOwner.ProviderID = prov2 // c-1 belongs to prov-1
	if _, err := r.l.Execute(ctx, wrongOwner); err == nil {
		t.Fatal("a fill must not draw on another provider's lock")
	}
	r.wantBal(prov1, "2000", "1000", "1000")
	r.wantBal(prov2, "1000", "0", "1000")
	wantMoney(t, "VenueReceived", r.l.VenueReceived(venue), "0")
	for _, f := range []shared.FillID{"fill-1", "fill-2"} {
		if ok, _ := r.l.FillSettled(ctx, f); ok {
			t.Fatalf("failed fill %s marked settled", f)
		}
	}
}

func TestFR_ESC_03_ExecuteRejectsInvalidInstruction(t *testing.T) {
	r := settledRig(t, "100", "5000")
	mut := map[string]func(*ports.SettlementInstruction){
		"empty fill id":    func(i *ports.SettlementInstruction) { i.FillID = "" },
		"empty venue":      func(i *ports.SettlementInstruction) { i.VenueID = "" },
		"empty position":   func(i *ports.SettlementInstruction) { i.PositionID = "" },
		"empty provider":   func(i *ports.SettlementInstruction) { i.ProviderID = "" },
		"invalid asset":    func(i *ports.SettlementInstruction) { i.Asset = shared.AssetID{} },
		"unset quantity":   func(i *ports.SettlementInstruction) { i.Quantity = shared.Quantity{} },
		"zero quantity":    func(i *ports.SettlementInstruction) { i.Quantity = qty(t, "0") },
		"unset price":      func(i *ports.SettlementInstruction) { i.Price = shared.Price{} },
		"unset proceeds":   func(i *ports.SettlementInstruction) { i.Proceeds = shared.Money{} },
		"zero proceeds":    func(i *ports.SettlementInstruction) { i.Proceeds = money(t, "0") },
		"negative proceed": func(i *ports.SettlementInstruction) { i.Proceeds = money(t, "-1") },
		"bad lock purpose": func(i *ports.SettlementInstruction) { i.Lock.Purpose = "other" },
		"empty lock id":    func(i *ports.SettlementInstruction) { i.Lock.ID = "" },
	}
	for name, f := range mut {
		t.Run(name, func(t *testing.T) {
			in := ins(t, "fill-x", "1", "95", "95")
			f(&in)
			_, err := r.l.Execute(ctx, in)
			wantErr(t, err, shared.ErrInvalidValue)
		})
	}
	r.wantBal(prov1, "2000", "1000", "1000")
}

func TestFR_ESC_03_ExecuteBeyondPositionCollateralOrWrongAssetFails(t *testing.T) {
	r := settledRig(t, "5", "5000")
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "6", "95", "570")); err == nil {
		t.Fatal("cannot take more collateral than the position holds (I7)")
	}
	wrong := ins(t, "fill-2", "1", "95", "95")
	wrong.Asset = otherAsset(t)
	r.l.SetOraclePrice(otherAsset(t), price(t, "100"))
	if _, err := r.l.Execute(ctx, wrong); err == nil {
		t.Fatal("asset differing from the position's must fail")
	}
	r.wantBal(prov1, "2000", "1000", "1000")
	ps, _ := r.l.Position(venue, posA)
	wantQty(t, "position collateral", ps.Collateral, "5")
}

func TestFR_ESC_03_ExecuteOnUnregisteredPositionStillSettles(t *testing.T) {
	r := fundedRig(t, "2000")
	r.lock(cref("c-1"), prov1, "1000")
	rc, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, rc, "950", false, t0)
	if !rc.BadDebt.IsZero() {
		t.Fatalf("BadDebt = %s", rc.BadDebt)
	}
	if _, ok := r.l.Position(venue, posA); ok {
		t.Fatal("Execute must not invent a position")
	}
}

// ---- floor check: I9, D-28, D-57 ----

func TestI9_ExecuteAcceptsAFillExactlyAtTheFloor(t *testing.T) {
	r := settledRig(t, "100", "5000")
	// oracle 100, max discount 500 bp: floor price 95.
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950")); err != nil {
		t.Fatalf("a fill exactly at the floor must pass: %v", err)
	}
}

func TestI9_ExecuteRejectsAFillBelowTheFloor(t *testing.T) {
	r := settledRig(t, "100", "5000")
	_, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "94.999999", "949.99999"))
	if err == nil {
		t.Fatal("a fill 10 raw units below the floor must be rejected")
	}
	if errors.Is(err, shared.ErrInsufficientEscrow) {
		t.Fatalf("a floor rejection is not an escrow shortfall: %v", err)
	}
	r.wantBal(prov1, "2000", "1000", "1000")
	if ok, _ := r.l.FillSettled(ctx, "fill-1"); ok {
		t.Fatal("a rejected fill must not be marked settled")
	}
}

func TestD57_FloorToleratesOneRawUsdcUnit(t *testing.T) {
	r := settledRig(t, "100", "5000")
	// Floor 95; one unit below: price 94.999999, qty 1 -> proceeds 94.999999. (usdc + 1) >= 95.000000 passes.
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "1", "94.999999", "94.999999")); err != nil {
		t.Fatalf("one raw unit below the floor is tolerated: %v", err)
	}
}

func TestD57_FloorRejectsTwoRawUsdcUnitsBelow(t *testing.T) {
	r := settledRig(t, "100", "5000")
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "1", "94.999998", "94.999998")); err == nil {
		t.Fatal("two raw units below the floor must be rejected")
	}
}

func TestD57_FillAtRoundedUpFloorPriceIsAcceptedEvenThoughProceedsFallBelowExactFloor(t *testing.T) {
	// Oracle 100.000001, 500 bp: exact floor price 95.00000095, facility rounds it UP to 95.000001 (D-13).
	// 1.5 x 95.000001 = 142.5000015 -> proceeds 142.500001 (down), below the exact floor product 142.500001425
	// by less than one raw unit. A strict check would reject it; D-57 accepts it.
	r := settledRig(t, "100", "5000")
	r.l.SetOraclePrice(asset(t), price(t, "100.000001"))
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "1.5", "95.000001", "142.500001")); err != nil {
		t.Fatalf("D-57 tolerance must accept this fill: %v", err)
	}
}

func TestD69_FloorIgnoresTheInstructionReferencePrice(t *testing.T) {
	// SettlementInstruction.ReferencePrice is informational; the ledger reads its own oracle (100 here).
	r := settledRig(t, "100", "5000")
	cheat := ins(t, "fill-1", "10", "50", "500")
	cheat.ReferencePrice = price(t, "52.631579") // would make 50 look like a 500 bp discount
	if _, err := r.l.Execute(ctx, cheat); err == nil {
		t.Fatal("a fill far below the oracle floor must be rejected whatever ReferencePrice says")
	}
	// And a high ReferencePrice does not reject a fill that clears the oracle floor.
	high := ins(t, "fill-2", "10", "95", "950")
	high.ReferencePrice = price(t, "1000")
	if _, err := r.l.Execute(ctx, high); err != nil {
		t.Fatalf("ReferencePrice must not be enforced: %v", err)
	}
}

func TestI9_ExecuteWithoutOraclePriceIsNotFound(t *testing.T) {
	l := New(fakeclock.New(t0)) // no SetOraclePrice
	if err := l.RegisterProvider(ctx, prov1, "0xA1"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Deposit(ctx, prov1, money(t, "100")); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Lock(ctx, cref("c-1"), prov1, money(t, "100")); err != nil {
		t.Fatal(err)
	}
	_, err := l.Execute(ctx, ins(t, "fill-1", "1", "95", "95"))
	wantErr(t, err, shared.ErrNotFound)
	b, _ := l.Balances(ctx, prov1)
	wantMoney(t, "Total", b.Total, "100")
}

func TestI9_OracleUpdateMovesTheFloor(t *testing.T) {
	r := settledRig(t, "100", "5000")
	r.l.SetOraclePrice(asset(t), price(t, "80")) // floor now 76
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "77", "770")); err != nil {
		t.Fatalf("fill above the new floor: %v", err)
	}
	r.l.SetOraclePrice(asset(t), price(t, "100")) // floor back to 95
	if _, err := r.l.Execute(ctx, ins(t, "fill-2", "10", "77", "770")); err == nil {
		t.Fatal("the same fill is now below the floor")
	}
}

// ---- debt cap and bad debt: D-28, D-53 ----

func TestD28_ProceedsAboveRemainingDebtGoBackToTheBorrower(t *testing.T) {
	r := settledRig(t, "100", "500")
	rc, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, rc, "950", false, t0) // the venue is paid the full proceeds
	if !rc.BadDebt.IsZero() {
		t.Fatalf("BadDebt = %s", rc.BadDebt)
	}
	ps, _ := r.l.Position(venue, posA)
	wantMoney(t, "debt", ps.Debt, "0")
	wantMoney(t, "excess to borrower", ps.ExcessToBorrower, "450")
	wantMoney(t, "bad debt", ps.BadDebt, "0")
	wantQty(t, "collateral", ps.Collateral, "90")
}

func TestD53_BadDebtIsWrittenOffWhenCollateralIsExhausted(t *testing.T) {
	// Underwater: 10 tokens worth ~1000, debt 1200. Seizing all 10 at 95 repays 950; 250 is written off.
	r := settledRig(t, "10", "1200")
	rc, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, rc, "950", false, t0)
	wantMoney(t, "receipt BadDebt", rc.BadDebt, "250")
	ps, _ := r.l.Position(venue, posA)
	wantMoney(t, "debt after write-off", ps.Debt, "0")
	wantMoney(t, "position BadDebt", ps.BadDebt, "250")
	wantQty(t, "collateral", ps.Collateral, "0")
}

func TestD53_RepeatedExecuteReturnsTheOriginalBadDebt(t *testing.T) {
	r := settledRig(t, "10", "1200")
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950")); err != nil {
		t.Fatal(err)
	}
	again, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950"))
	if err != nil {
		t.Fatal(err)
	}
	if !again.AlreadySettled {
		t.Fatal("expected AlreadySettled")
	}
	wantMoney(t, "repeat BadDebt", again.BadDebt, "250")
	ps, _ := r.l.Position(venue, posA)
	wantMoney(t, "cumulative bad debt not doubled", ps.BadDebt, "250")
}

func TestD53_NoBadDebtWhileCollateralRemains(t *testing.T) {
	// Debt far above collateral value, but the position still holds tokens: nothing is written off yet.
	r := settledRig(t, "100", "20000")
	rc, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950"))
	if err != nil {
		t.Fatal(err)
	}
	if !rc.BadDebt.IsValid() || !rc.BadDebt.IsZero() {
		t.Fatalf("BadDebt = %s, want valid zero", rc.BadDebt)
	}
	ps, _ := r.l.Position(venue, posA)
	wantMoney(t, "debt", ps.Debt, "19050")
	wantMoney(t, "bad debt", ps.BadDebt, "0")
}

func TestD53_BadDebtAccumulatesAcrossLegsOfOnePosition(t *testing.T) {
	r := settledRig(t, "10", "1200")
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "4", "95", "380")); err != nil {
		t.Fatal(err)
	}
	rc, err := r.l.Execute(ctx, ins(t, "fill-2", "6", "95", "570"))
	if err != nil {
		t.Fatal(err)
	}
	wantMoney(t, "last leg BadDebt (1200 - 380 - 570)", rc.BadDebt, "250")
	ps, _ := r.l.Position(venue, posA)
	wantMoney(t, "position BadDebt", ps.BadDebt, "250")
}

func TestD28_OpenPositionValidation(t *testing.T) {
	r := newRig(t)
	if err := r.l.OpenPosition(venue, posA, asset(t), qty(t, "1"), money(t, "10")); err != nil {
		t.Fatal(err)
	}
	wantErr(t, r.l.OpenPosition(venue, posA, asset(t), qty(t, "1"), money(t, "10")), shared.ErrConflict)
	// The same position ID on another venue is a different position.
	if err := r.l.OpenPosition("venue-2", posA, asset(t), qty(t, "1"), money(t, "10")); err != nil {
		t.Fatal(err)
	}
	wantErr(t, r.l.OpenPosition(venue, "", asset(t), qty(t, "1"), money(t, "10")), shared.ErrInvalidValue)
	wantErr(t, r.l.OpenPosition("", "p", asset(t), qty(t, "1"), money(t, "10")), shared.ErrInvalidValue)
	wantErr(t, r.l.OpenPosition(venue, "p", shared.AssetID{}, qty(t, "1"), money(t, "10")), shared.ErrInvalidValue)
	wantErr(t, r.l.OpenPosition(venue, "p", asset(t), shared.Quantity{}, money(t, "10")), shared.ErrInvalidValue)
	wantErr(t, r.l.OpenPosition(venue, "p", asset(t), qty(t, "1"), money(t, "-1")), shared.ErrInvalidValue)
	wantErr(t, r.l.OpenPosition(venue, "p", asset(t), qty(t, "1"), shared.Money{}), shared.ErrInvalidValue)
}

func TestD22_PositionIDsAreScopedPerVenue(t *testing.T) {
	r := settledRig(t, "100", "5000")
	if err := r.l.OpenPosition("venue-2", posA, asset(t), qty(t, "100"), money(t, "5000")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "10", "95", "950")); err != nil {
		t.Fatal(err)
	}
	p2, _ := r.l.Position("venue-2", posA)
	wantQty(t, "venue-2 position untouched", p2.Collateral, "100")
	wantMoney(t, "venue-2 received", r.l.VenueReceived("venue-2"), "0")
}

func TestFR_ESC_03_ReceiptsOfExecuteAreDeterministic(t *testing.T) {
	run := func() []string {
		r := settledRig(t, "100", "5000")
		var refs []string
		for _, f := range []string{"f1", "f2", "f3"} {
			rc, err := r.l.Execute(ctx, ins(t, f, "1", "95", "95"))
			if err != nil {
				t.Fatal(err)
			}
			refs = append(refs, rc.Reference)
		}
		return refs
	}
	a, b := run(), run()
	for i := range a {
		if a[i] != b[i] || a[i] == "" {
			t.Fatalf("references differ: %v vs %v", a, b)
		}
		for j := 0; j < i; j++ {
			if a[j] == a[i] {
				t.Fatalf("references repeat: %v", a)
			}
		}
	}
}
