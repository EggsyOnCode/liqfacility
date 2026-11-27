package porttest

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// SettlementHarness is a Settlement together with the adapter-specific hooks the suite needs. The settlement
// layer's own oracle is what Execute's floor check reads (I9, D-28, D-57, D-69b).
type SettlementHarness struct {
	Settlement ports.Settlement
	// SetOracle sets the oracle price Execute's floor check reads.
	SetOracle func(a shared.AssetID, p shared.Price)
	// OpenPosition registers the venue position the fills draw collateral from.
	OpenPosition func(t *testing.T, venue shared.VenueID, pos shared.PositionID, a shared.AssetID, collateral shared.Quantity, debt shared.Money)
	// Now is the clock the receipts' SettledAt come from.
	Now func() time.Time
	// CollateralOf is the collateral of the asset credited to the provider by settled fills.
	CollateralOf func(p shared.ProviderID, a shared.AssetID) shared.Quantity
	// VenueReceived is the stablecoin total credited to the venue by settled fills.
	VenueReceived func(venue shared.VenueID) shared.Money
	// PositionOf reads the venue position after fills: remaining collateral and debt.
	PositionOf func(venue shared.VenueID, pos shared.PositionID) (collateral shared.Quantity, debt shared.Money, ok bool)
}

// SettlementFactory builds a fresh settlement layer: no provider registered, no oracle price, no position.
type SettlementFactory func(t *testing.T) SettlementHarness

const provS = shared.ProviderID("prov-1")

func commitRef(id string) ports.LockRef {
	return ports.LockRef{Purpose: events.LockPurposeCommitment, ID: id}
}

func bidRef(id string) ports.LockRef { return ports.LockRef{Purpose: events.LockPurposeBid, ID: id} }

// RunSettlementSuite runs the ports.Settlement contract (D-22, D-23, D-28, D-50, D-53, D-55, D-57, D-62, D-64, I7, I9,
// FR-ESC-01, FR-ESC-03, FR-ESC-05): provider registration, deposit, withdraw, idempotent lock and unlock, and Execute with
// conservation, fill-ID idempotency, the oracle floor and bad debt.
func RunSettlementSuite(t *testing.T, f SettlementFactory) {
	t.Helper()
	a := asset(t, "TSLAx")

	rig := func(t *testing.T) SettlementHarness {
		t.Helper()
		h := f(t)
		noErr(t, h.Settlement.RegisterProvider(ctx, provS, "0xA1"))
		h.SetOracle(a, price(t, "100"))
		return h
	}
	funded := func(t *testing.T, amount string) SettlementHarness {
		t.Helper()
		h := rig(t)
		_, err := h.Settlement.Deposit(ctx, provS, money(t, amount))
		noErr(t, err)
		return h
	}
	wantBal := func(t *testing.T, h SettlementHarness, total, locked, free string) {
		t.Helper()
		b, err := h.Settlement.Balances(ctx, provS)
		noErr(t, err)
		wantMoney(t, "Total", b.Total, total)
		wantMoney(t, "Locked", b.Locked, locked)
		wantMoney(t, "Free", b.Free, free)
	}
	instr := func(fill, q, p, proceeds string) ports.SettlementInstruction {
		return ports.SettlementInstruction{
			FillID: shared.FillID(fill), VenueID: vRef, PositionID: posA, Asset: a, ProviderID: provS,
			Lock: commitRef("c-1"), Quantity: qty(t, q), Price: price(t, p), Proceeds: money(t, proceeds),
			ReferencePrice: price(t, "100"), MaxDiscount: bps(t, 500),
		}
	}
	// ready: 10000 deposited, 5000 locked under c-1, a position of 200 tokens with 20000 debt.
	ready := func(t *testing.T) SettlementHarness {
		t.Helper()
		h := funded(t, "10000")
		_, err := h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "5000"))
		noErr(t, err)
		h.OpenPosition(t, vRef, posA, a, qty(t, "200"), money(t, "20000"))
		return h
	}
	wantReceipt := func(t *testing.T, h SettlementHarness, rc ports.SettlementReceipt, amount string, already bool) {
		t.Helper()
		if rc.Reference == "" {
			t.Fatal("receipt has no reference")
		}
		wantMoney(t, "receipt Amount", rc.Amount, amount)
		if !rc.BadDebt.IsValid() {
			t.Fatal("receipt BadDebt must be a valid Money (D-62)")
		}
		if rc.AlreadySettled != already {
			t.Fatalf("AlreadySettled = %v, want %v", rc.AlreadySettled, already)
		}
		if !already && !rc.SettledAt.Equal(h.Now()) {
			t.Fatalf("SettledAt = %v, want the clock's %v", rc.SettledAt, h.Now())
		}
	}

	sub(t, "RegisterProviderIsIdempotentAndRejectsAnotherAddress", func(t *testing.T) {
		h := f(t)
		noErr(t, h.Settlement.RegisterProvider(ctx, provS, "0xA1"))
		noErr(t, h.Settlement.RegisterProvider(ctx, provS, "0xA1"))
		wantErr(t, h.Settlement.RegisterProvider(ctx, provS, "0xB2"), shared.ErrConflict)
		wantBal(t, h, "0", "0", "0")
	})
	sub(t, "BalancesAndDepositOfUnregisteredProviderAreNotFound", func(t *testing.T) {
		h := f(t)
		_, err := h.Settlement.Balances(ctx, "nobody")
		wantErr(t, err, shared.ErrNotFound)
		_, err = h.Settlement.Deposit(ctx, "nobody", money(t, "1"))
		wantErr(t, err, shared.ErrNotFound)
	})
	sub(t, "DepositCreditsTotalAndFreeAndReturnsAReceipt", func(t *testing.T) {
		h := rig(t)
		rc, err := h.Settlement.Deposit(ctx, provS, money(t, "1500.5"))
		noErr(t, err)
		wantReceipt(t, h, rc, "1500.5", false)
		wantBal(t, h, "1500.5", "0", "1500.5")
	})
	sub(t, "WithdrawPaysOnlyFreeFundsAndKeepsLockedOnes", func(t *testing.T) {
		h := funded(t, "1000")
		_, err := h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "600"))
		noErr(t, err)
		_, err = h.Settlement.Withdraw(ctx, provS, money(t, "401"))
		wantErr(t, err, shared.ErrInsufficientEscrow)
		wantBal(t, h, "1000", "600", "400")
		rc, err := h.Settlement.Withdraw(ctx, provS, money(t, "400"))
		noErr(t, err)
		wantReceipt(t, h, rc, "400", false)
		wantBal(t, h, "600", "600", "0")
	})
	sub(t, "LockMovesFreeFundsToLockedAndIsIdempotentPerRef", func(t *testing.T) {
		h := funded(t, "1000")
		first, err := h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "300"))
		noErr(t, err)
		wantReceipt(t, h, first, "300", false)
		wantBal(t, h, "1000", "300", "700")
		again, err := h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "300"))
		noErr(t, err)
		if !again.AlreadySettled || again.Reference != first.Reference {
			t.Fatalf("repeat = %+v, want the original receipt with AlreadySettled", again)
		}
		wantBal(t, h, "1000", "300", "700")
	})
	sub(t, "LockRefWithAnotherAmountOrProviderIsConflictAndLocksNothing", func(t *testing.T) {
		h := funded(t, "1000")
		noErr(t, h.Settlement.RegisterProvider(ctx, "prov-2", "0xB2"))
		_, err := h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "300"))
		noErr(t, err)
		_, err = h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "301"))
		wantErr(t, err, shared.ErrConflict)
		_, err = h.Settlement.Lock(ctx, commitRef("c-1"), "prov-2", money(t, "300"))
		wantErr(t, err, shared.ErrConflict)
		wantBal(t, h, "1000", "300", "700")
	})
	sub(t, "LockRefsAreScopedByPurpose", func(t *testing.T) {
		h := funded(t, "1000")
		_, err := h.Settlement.Lock(ctx, commitRef("x"), provS, money(t, "100"))
		noErr(t, err)
		_, err = h.Settlement.Lock(ctx, bidRef("x"), provS, money(t, "200"))
		noErr(t, err)
		wantBal(t, h, "1000", "300", "700")
	})
	sub(t, "LockBeyondFreeFundsIsInsufficientEscrow", func(t *testing.T) {
		h := funded(t, "1000")
		_, err := h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "1000.000001"))
		wantErr(t, err, shared.ErrInsufficientEscrow)
		wantBal(t, h, "1000", "0", "1000")
	})
	sub(t, "UnlockReleasesTheWholeRemainderAndIsIdempotent", func(t *testing.T) {
		h := funded(t, "1000")
		_, err := h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "300"))
		noErr(t, err)
		rc, err := h.Settlement.Unlock(ctx, commitRef("c-1"))
		noErr(t, err)
		wantReceipt(t, h, rc, "300", false)
		wantBal(t, h, "1000", "0", "1000")
		again, err := h.Settlement.Unlock(ctx, commitRef("c-1"))
		noErr(t, err)
		wantReceipt(t, h, again, "0", true)
		wantBal(t, h, "1000", "0", "1000")
	})
	sub(t, "UnlockOfUnknownRefIsNotFound", func(t *testing.T) {
		h := funded(t, "1000")
		_, err := h.Settlement.Unlock(ctx, commitRef("nope"))
		wantErr(t, err, shared.ErrNotFound)
	})

	sub(t, "ExecuteMovesTokensAndMoneyAndConservesBoth", func(t *testing.T) {
		h := ready(t)
		rc, err := h.Settlement.Execute(ctx, instr("f-1", "10", "97", "970"))
		noErr(t, err)
		wantReceipt(t, h, rc, "970", false)
		if rc.FillID != "f-1" || !rc.BadDebt.IsZero() {
			t.Fatalf("receipt = %+v, want FillID f-1 and zero bad debt", rc)
		}
		wantBal(t, h, "9030", "4030", "5000") // the fill draws down the lock it names (D-55)
		wantMoney(t, "venue received", h.VenueReceived(vRef), "970")
		wantQty(t, "provider collateral", h.CollateralOf(provS, a), "10")
		col, debt, ok := h.PositionOf(vRef, posA)
		if !ok {
			t.Fatal("position vanished")
		}
		wantQty(t, "position collateral", col, "190") // tokens out of the position == tokens to the provider (I7)
		wantMoney(t, "position debt", debt, "19030")  // proceeds repay debt
		if done, err := h.Settlement.FillSettled(ctx, "f-1"); err != nil || !done {
			t.Fatalf("FillSettled = %v, %v", done, err)
		}
		if done, err := h.Settlement.FillSettled(ctx, "f-2"); err != nil || done {
			t.Fatalf("FillSettled of an unknown fill = %v, %v", done, err)
		}
	})
	sub(t, "ExecuteTwiceWithOneFillIDMovesNothingTheSecondTime", func(t *testing.T) {
		h := ready(t)
		first, err := h.Settlement.Execute(ctx, instr("f-1", "10", "97", "970"))
		noErr(t, err)
		again, err := h.Settlement.Execute(ctx, instr("f-1", "10", "97", "970"))
		noErr(t, err)
		if !again.AlreadySettled || again.Reference != first.Reference || !again.Amount.Equal(first.Amount) || again.FillID != "f-1" {
			t.Fatalf("repeat = %+v, want the original receipt with AlreadySettled", again)
		}
		wantBal(t, h, "9030", "4030", "5000")
		wantMoney(t, "venue received", h.VenueReceived(vRef), "970")
		wantQty(t, "provider collateral", h.CollateralOf(provS, a), "10")
		col, debt, _ := h.PositionOf(vRef, posA)
		wantQty(t, "position collateral", col, "190")
		wantMoney(t, "position debt", debt, "19030")
	})
	sub(t, "ExecuteWithTheLockNotCoveringProceedsIsInsufficientEscrowAndMovesNothing", func(t *testing.T) {
		h := funded(t, "10000")
		_, err := h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "500"))
		noErr(t, err)
		h.OpenPosition(t, vRef, posA, a, qty(t, "200"), money(t, "20000"))
		_, err = h.Settlement.Execute(ctx, instr("f-1", "10", "97", "970"))
		wantErr(t, err, shared.ErrInsufficientEscrow)
		wantBal(t, h, "10000", "500", "9500")
		wantMoney(t, "venue received", h.VenueReceived(vRef), "0")
		wantQty(t, "provider collateral", h.CollateralOf(provS, a), "0")
		col, debt, _ := h.PositionOf(vRef, posA)
		wantQty(t, "position collateral", col, "200")
		wantMoney(t, "position debt", debt, "20000")
		if done, _ := h.Settlement.FillSettled(ctx, "f-1"); done {
			t.Fatal("a failed Execute marked the fill settled")
		}
	})
	sub(t, "ExecuteBelowTheOracleFloorFailsAndMovesNothing", func(t *testing.T) {
		h := ready(t) // oracle 100, maximum discount 5%: floor price 95
		_, err := h.Settlement.Execute(ctx, instr("f-1", "10", "94", "940"))
		if err == nil {
			t.Fatal("a fill below the floor was settled (I9)")
		}
		wantBal(t, h, "10000", "5000", "5000")
		wantMoney(t, "venue received", h.VenueReceived(vRef), "0")
		if done, _ := h.Settlement.FillSettled(ctx, "f-1"); done {
			t.Fatal("a rejected fill is marked settled")
		}
	})
	sub(t, "ExecuteExactlyAtTheOracleFloorSucceeds", func(t *testing.T) {
		h := ready(t)
		rc, err := h.Settlement.Execute(ctx, instr("f-1", "10", "95", "950"))
		noErr(t, err)
		wantReceipt(t, h, rc, "950", false)
	})
	sub(t, "ExecuteRejectsMoreCollateralThanThePositionHolds", func(t *testing.T) {
		h := ready(t)
		_, err := h.Settlement.Execute(ctx, instr("f-1", "200.000001", "97", "19400.000097"))
		if err == nil {
			t.Fatal("a fill above the position's collateral was settled")
		}
		wantBal(t, h, "10000", "5000", "5000")
	})
	sub(t, "ManyFillsConserveTokensAndMoney", func(t *testing.T) {
		h := funded(t, "100000")
		_, err := h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "40000"))
		noErr(t, err)
		_, err = h.Settlement.Lock(ctx, bidRef("b-1"), provS, money(t, "30000"))
		noErr(t, err)
		h.OpenPosition(t, vRef, posA, a, qty(t, "500"), money(t, "50000"))
		fills := []struct {
			lock       ports.LockRef
			id, q, p   string
			proceeds   string
			wantTokens string
		}{
			{commitRef("c-1"), "f-1", "100", "97", "9700", "100"},
			{bidRef("b-1"), "f-2", "50.5", "98", "4949", "150.5"},
			{commitRef("c-1"), "f-3", "0.25", "99.5", "24.875", "150.75"},
		}
		for _, fl := range fills {
			in := instr(fl.id, fl.q, fl.p, fl.proceeds)
			in.Lock = fl.lock
			_, err := h.Settlement.Execute(ctx, in)
			noErr(t, err)
			wantQty(t, "provider collateral after "+fl.id, h.CollateralOf(provS, a), fl.wantTokens)
		}
		wantMoney(t, "venue received", h.VenueReceived(vRef), "14673.875")
		wantBal(t, h, "85326.125", "55326.125", "30000") // locked 70000 - 14673.875 drawn from the two locks
		col, debt, _ := h.PositionOf(vRef, posA)
		wantQty(t, "position collateral", col, "349.25")
		wantMoney(t, "position debt", debt, "35326.125")
	})
	sub(t, "FullFillOfAnUnderwaterPositionWritesOffTheRemainingDebt", func(t *testing.T) {
		h := funded(t, "10000")
		_, err := h.Settlement.Lock(ctx, commitRef("c-1"), provS, money(t, "5000"))
		noErr(t, err)
		h.OpenPosition(t, vRef, posA, a, qty(t, "10"), money(t, "2000"))
		rc, err := h.Settlement.Execute(ctx, instr("f-1", "10", "97", "970"))
		noErr(t, err)
		wantMoney(t, "BadDebt", rc.BadDebt, "1030")
		col, debt, _ := h.PositionOf(vRef, posA)
		wantQty(t, "position collateral", col, "0")
		wantMoney(t, "position debt", debt, "0")
		again, err := h.Settlement.Execute(ctx, instr("f-1", "10", "97", "970"))
		noErr(t, err)
		if !again.AlreadySettled {
			t.Fatal("repeat is not AlreadySettled")
		}
		wantMoney(t, "BadDebt of the repeat", again.BadDebt, "1030") // the value of the original settlement
	})
	sub(t, "UnlockAfterAFillReleasesOnlyTheRemainder", func(t *testing.T) {
		h := ready(t)
		_, err := h.Settlement.Execute(ctx, instr("f-1", "10", "97", "970"))
		noErr(t, err)
		rc, err := h.Settlement.Unlock(ctx, commitRef("c-1"))
		noErr(t, err)
		wantReceipt(t, h, rc, "4030", false)
		wantBal(t, h, "9030", "0", "9030")
	})
}
