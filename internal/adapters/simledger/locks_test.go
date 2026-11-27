package simledger

import (
	"sync"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func TestFR_ESC_02_LockMovesFreeToLocked(t *testing.T) {
	r := fundedRig(t, "100")
	r.clk.Set(t0.Add(time.Hour))
	rc := r.lock(cref("c-1"), prov1, "40")
	wantReceipt(t, rc, "40", false, t0.Add(time.Hour))
	r.wantBal(prov1, "100", "40", "60")
}

func TestFR_ESC_02_LockBeyondFreeIsInsufficientEscrow(t *testing.T) {
	r := fundedRig(t, "100")
	r.lock(cref("c-1"), prov1, "60")
	_, err := r.l.Lock(ctx, cref("c-2"), prov1, money(t, "40.000001"))
	wantErr(t, err, shared.ErrInsufficientEscrow)
	r.wantBal(prov1, "100", "60", "40")
	r.lock(cref("c-2"), prov1, "40") // exactly the free amount passes
	r.wantBal(prov1, "100", "100", "0")
}

func TestFR_ESC_02_LockRejectsInvalidInput(t *testing.T) {
	r := fundedRig(t, "100")
	cases := map[string]struct {
		ref ports.LockRef
		amt shared.Money
	}{
		"zero":        {cref("c-1"), money(t, "0")},
		"negative":    {cref("c-1"), money(t, "-1")},
		"unset":       {cref("c-1"), shared.Money{}},
		"empty id":    {ports.LockRef{Purpose: cref("").Purpose}, money(t, "1")},
		"bad purpose": {ports.LockRef{Purpose: "other", ID: "x"}, money(t, "1")},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := r.l.Lock(ctx, c.ref, prov1, c.amt)
			wantErr(t, err, shared.ErrInvalidValue)
		})
	}
	r.wantBal(prov1, "100", "0", "100")
}

func TestD55_LockIsIdempotentPerRefAndReturnsOriginalReceipt(t *testing.T) {
	r := fundedRig(t, "100")
	first := r.lock(cref("c-1"), prov1, "40")
	r.clk.Advance(time.Hour)
	again, err := r.l.Lock(ctx, cref("c-1"), prov1, money(t, "40"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, again, "40", true, first.SettledAt)
	if again.Reference != first.Reference {
		t.Fatalf("repeat returned reference %q, want the original %q", again.Reference, first.Reference)
	}
	r.wantBal(prov1, "100", "40", "60") // nothing more locked
}

func TestD55_LockSameRefDifferentAmountOrProviderIsConflict(t *testing.T) {
	r := fundedRig(t, "100")
	if err := r.l.RegisterProvider(ctx, prov2, "0xA2"); err != nil {
		t.Fatal(err)
	}
	r.deposit(prov2, "100")
	r.lock(cref("c-1"), prov1, "40")
	_, err := r.l.Lock(ctx, cref("c-1"), prov1, money(t, "41"))
	wantErr(t, err, shared.ErrConflict)
	_, err = r.l.Lock(ctx, cref("c-1"), prov2, money(t, "40"))
	wantErr(t, err, shared.ErrConflict)
	r.wantBal(prov1, "100", "40", "60")
	r.wantBal(prov2, "100", "0", "100")
}

func TestD55_LockRefIncludesPurpose(t *testing.T) {
	r := fundedRig(t, "100")
	r.lock(cref("x"), prov1, "10")
	rc := r.lock(bref("x"), prov1, "20")
	if rc.AlreadySettled {
		t.Fatal("a bid lock must not collide with a commitment lock of the same ID text")
	}
	r.wantBal(prov1, "100", "30", "70")
}

func TestFR_ESC_02_UnlockReleasesWholeRemainder(t *testing.T) {
	r := fundedRig(t, "100")
	r.lock(cref("c-1"), prov1, "40")
	r.clk.Set(t0.Add(2 * time.Hour))
	rc, err := r.l.Unlock(ctx, cref("c-1"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, rc, "40", false, t0.Add(2*time.Hour))
	r.wantBal(prov1, "100", "0", "100")
}

func TestFR_ESC_02_UnlockOfBidLockReleasesLosingBidFunds(t *testing.T) {
	r := fundedRig(t, "100")
	r.lock(bref("bid-1"), prov1, "55")
	rc, err := r.l.Unlock(ctx, bref("bid-1"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, rc, "55", false, t0)
	r.wantBal(prov1, "100", "0", "100")
}

func TestD55_UnlockIsIdempotentWithZeroAmount(t *testing.T) {
	r := fundedRig(t, "100")
	r.lock(cref("c-1"), prov1, "40")
	if _, err := r.l.Unlock(ctx, cref("c-1")); err != nil {
		t.Fatal(err)
	}
	rc, err := r.l.Unlock(ctx, cref("c-1"))
	if err != nil {
		t.Fatal(err)
	}
	if !rc.AlreadySettled || !rc.Amount.IsValid() || !rc.Amount.IsZero() || rc.Reference == "" {
		t.Fatalf("repeat unlock receipt = %+v", rc)
	}
	r.wantBal(prov1, "100", "0", "100")
}

func TestD55_UnlockUnknownRefIsNotFound(t *testing.T) {
	r := fundedRig(t, "100")
	_, err := r.l.Unlock(ctx, cref("ghost"))
	wantErr(t, err, shared.ErrNotFound)
	r.lock(cref("x"), prov1, "1")
	_, err = r.l.Unlock(ctx, bref("x"))
	wantErr(t, err, shared.ErrNotFound)
}

func TestD55_LockOfReleasedRefIsAlreadySettledNoOp(t *testing.T) {
	// PROVISIONAL D-L4-02: the ledger remembers released refs; a stale retry of Lock never re-locks.
	r := fundedRig(t, "100")
	r.lock(cref("c-1"), prov1, "40")
	if _, err := r.l.Unlock(ctx, cref("c-1")); err != nil {
		t.Fatal(err)
	}
	rc, err := r.l.Lock(ctx, cref("c-1"), prov1, money(t, "40"))
	if err != nil {
		t.Fatal(err)
	}
	if !rc.AlreadySettled {
		t.Fatal("expected AlreadySettled")
	}
	r.wantBal(prov1, "100", "0", "100")
}

func TestD55_WithdrawCannotTouchLockedFundsEvenAfterPartialFills(t *testing.T) {
	r := fundedRig(t, "1000")
	r.lock(cref("c-1"), prov1, "600")
	if _, err := r.l.Execute(ctx, ins(t, "f-1", "10", "95", "950")); err == nil {
		t.Fatal("proceeds above the lock must fail") // 950 > 600
	}
	rc, err := r.l.Execute(ctx, ins(t, "f-2", "5", "95", "475"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, rc, "475", false, t0)
	r.wantBal(prov1, "525", "125", "400")
	_, err = r.l.Withdraw(ctx, prov1, money(t, "400.000001"))
	wantErr(t, err, shared.ErrInsufficientEscrow)
}

func TestD55_ConcurrentLocksOfOneRefLockOnce(t *testing.T) {
	r := fundedRig(t, "100")
	var wg sync.WaitGroup
	var mu sync.Mutex
	fresh, already := 0, 0
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rc, err := r.l.Lock(ctx, cref("c-1"), prov1, money(t, "40"))
			if err != nil {
				t.Errorf("Lock: %v", err)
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
		t.Fatalf("fresh=%d already=%d, want 1 and 39", fresh, already)
	}
	r.wantBal(prov1, "100", "40", "60")
}
