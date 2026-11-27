package escrow

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_ESC_01_DepositGrowsTotalAndRaisesEvent(t *testing.T) {
	a := newAccount(t)
	e := one[events.EscrowDeposited](t, mustEvs(t)(a.RecordDeposit(money(t, "250.5"), "rcpt-1", t1)))
	checkMeta(t, e, "prov-1", t1)
	eqMoney(t, "event Amount", e.Amount, "250.5")
	if e.ProviderID != pid("prov-1") || e.Receipt != "rcpt-1" {
		t.Fatalf("event = %+v", e)
	}
	eqMoney(t, "Total", a.Total(), "250.5")
	eqMoney(t, "Free", a.Free(), "250.5")
	eqMoney(t, "Locked", a.Locked(), "0")
}

func TestFR_ESC_01_DepositsAccumulate(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordDeposit(money(t, "0.000001"), "r", t1))
	eqMoney(t, "Total", a.Total(), "100.000001")
}

func TestFR_ESC_01_DepositRejectsNonPositiveAmount(t *testing.T) {
	a := funded(t, "100")
	before := snapshot(a)
	for _, s := range []string{"0", "-1"} {
		evs, err := a.RecordDeposit(money(t, s), "r", t1)
		wantErr(t, err, shared.ErrInvalidValue)
		if len(evs) != 0 {
			t.Fatal("failed deposit raised events")
		}
	}
	_, err := a.RecordDeposit(shared.Money{}, "r", t1)
	wantErr(t, err, shared.ErrInvalidValue)
	_, err = a.RecordDeposit(money(t, "1"), "r", zeroTime())
	wantErr(t, err, shared.ErrInvalidValue)
	if snapshot(a) != before {
		t.Fatal("failed deposit changed the account")
	}
}

func TestFR_ESC_01_WithdrawOnlyFreeEscrow(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "70"), "r", t0))
	e := one[events.EscrowWithdrawn](t, mustEvs(t)(a.RecordWithdrawal(money(t, "30"), "rcpt-w", t1)))
	checkMeta(t, e, "prov-1", t1)
	eqMoney(t, "event Amount", e.Amount, "30")
	if e.Receipt != "rcpt-w" || e.ProviderID != pid("prov-1") {
		t.Fatalf("event = %+v", e)
	}
	eqMoney(t, "Total", a.Total(), "70")
	eqMoney(t, "Locked", a.Locked(), "70")
	eqMoney(t, "Free", a.Free(), "0")
}

func TestFR_ESC_01_WithdrawBeyondFreeIsInsufficientEscrow(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "70"), "r", t0))
	before := snapshot(a)
	evs, err := a.RecordWithdrawal(money(t, "30.000001"), "r", t1)
	wantErr(t, err, shared.ErrInsufficientEscrow)
	if len(evs) != 0 || snapshot(a) != before {
		t.Fatal("rejected withdrawal must change nothing and raise nothing")
	}
}

func TestFR_ESC_01_WithdrawRejectsNonPositiveAmount(t *testing.T) {
	a := funded(t, "100")
	for _, s := range []string{"0", "-5"} {
		_, err := a.RecordWithdrawal(money(t, s), "r", t1)
		wantErr(t, err, shared.ErrInvalidValue)
	}
}

func TestFR_ESC_01_WithdrawEverythingWhenNothingLocked(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordWithdrawal(money(t, "100"), "r", t1))
	eqMoney(t, "Total", a.Total(), "0")
	eqMoney(t, "Free", a.Free(), "0")
}

func TestFR_ESC_02_LockMovesFreeToLockedAndRaisesEvent(t *testing.T) {
	a := funded(t, "100")
	e := one[events.EscrowLocked](t, mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "40"), "rcpt-l", t1)))
	checkMeta(t, e, "prov-1", t1)
	eqMoney(t, "event Amount", e.Amount, "40")
	if e.Purpose != events.LockPurposeCommitment || e.Reference != "c-1" || e.Receipt != "rcpt-l" || e.ProviderID != pid("prov-1") {
		t.Fatalf("event = %+v", e)
	}
	eqMoney(t, "Total", a.Total(), "100")
	eqMoney(t, "Locked", a.Locked(), "40")
	eqMoney(t, "Free", a.Free(), "60")
	lv, ok := a.Lock(cref("c-1"))
	if !ok || lv.Released || !lv.Amount.Equal(money(t, "40")) || !lv.Remaining.Equal(money(t, "40")) || lv.Ref != cref("c-1") {
		t.Fatalf("lock view = %+v, ok=%v", lv, ok)
	}
}

func TestFR_ESC_02_LockOnBidUsesBidPurpose(t *testing.T) {
	a := funded(t, "100")
	e := one[events.EscrowLocked](t, mustEvs(t)(a.RecordLock(bref("bid-1"), money(t, "25"), "r", t1)))
	if e.Purpose != events.LockPurposeBid || e.Reference != "bid-1" {
		t.Fatalf("event = %+v", e)
	}
	// A commitment and a bid may share an ID text without colliding: the reference is purpose plus ID (D-55).
	mustEvs(t)(a.RecordLock(cref("bid-1"), money(t, "25"), "r", t1))
	eqMoney(t, "Locked", a.Locked(), "50")
	if len(a.Locks()) != 2 {
		t.Fatalf("locks = %d, want 2", len(a.Locks()))
	}
}

func TestI3_LockBeyondFreeIsInsufficientEscrow(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "60"), "r", t0))
	before := snapshot(a)
	evs, err := a.RecordLock(cref("c-2"), money(t, "40.000001"), "r", t1)
	wantErr(t, err, shared.ErrInsufficientEscrow)
	if len(evs) != 0 || snapshot(a) != before {
		t.Fatal("rejected lock must change nothing")
	}
	// Exactly the free amount is allowed (locked <= escrowed).
	mustEvs(t)(a.RecordLock(cref("c-2"), money(t, "40"), "r", t1))
	eqMoney(t, "Free", a.Free(), "0")
}

func TestFR_ESC_02_LockRejectsInvalidInput(t *testing.T) {
	a := funded(t, "100")
	before := snapshot(a)
	cases := map[string]struct {
		ref LockRef
		amt string
	}{
		"zero amount":     {cref("c-1"), "0"},
		"negative amount": {cref("c-1"), "-1"},
		"empty ID":        {LockRef{Purpose: events.LockPurposeCommitment}, "1"},
		"bad purpose":     {LockRef{Purpose: "other", ID: "x"}, "1"},
		"empty purpose":   {LockRef{ID: "x"}, "1"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			evs, err := a.RecordLock(c.ref, money(t, c.amt), "r", t1)
			wantErr(t, err, shared.ErrInvalidValue)
			if len(evs) != 0 {
				t.Fatal("events on failure")
			}
		})
	}
	if snapshot(a) != before {
		t.Fatal("failed locks changed the account")
	}
}

func TestD55_RecordLockIsIdempotentPerReference(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "40"), "r", t0))
	before := snapshot(a)
	evs, err := a.RecordLock(cref("c-1"), money(t, "40"), "r-retry", t1)
	if err != nil || len(evs) != 0 {
		t.Fatalf("repeat lock: events=%v err=%v, want a silent no-op", evs, err)
	}
	if snapshot(a) != before {
		t.Fatal("repeat lock locked more")
	}
}

func TestD55_RecordLockSameRefDifferentAmountIsConflict(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "40"), "r", t0))
	before := snapshot(a)
	evs, err := a.RecordLock(cref("c-1"), money(t, "41"), "r", t1)
	wantErr(t, err, shared.ErrConflict)
	if len(evs) != 0 || snapshot(a) != before {
		t.Fatal("conflicting lock must change nothing")
	}
}

func TestD55_RecordLockOfReleasedRefStaysNoOp(t *testing.T) {
	// PROVISIONAL D-L4-02: a released ref is remembered; repeating the Lock with the same amount is a no-op
	// and never re-locks (so a stale retry cannot resurrect a lock the settlement layer already released).
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "40"), "r", t0))
	mustEvs(t)(a.RecordUnlock(cref("c-1"), "r", t0))
	evs, err := a.RecordLock(cref("c-1"), money(t, "40"), "r", t1)
	if err != nil || len(evs) != 0 {
		t.Fatalf("events=%v err=%v", evs, err)
	}
	eqMoney(t, "Locked", a.Locked(), "0")
	lv, _ := a.Lock(cref("c-1"))
	if !lv.Released {
		t.Fatal("entry must stay released")
	}
}

func TestFR_ESC_02_UnlockReleasesWholeRemainder(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "40"), "r", t0))
	e := one[events.EscrowUnlocked](t, mustEvs(t)(a.RecordUnlock(cref("c-1"), "rcpt-u", t1)))
	checkMeta(t, e, "prov-1", t1)
	eqMoney(t, "event Amount", e.Amount, "40")
	if e.Purpose != events.LockPurposeCommitment || e.Reference != "c-1" || e.Receipt != "rcpt-u" || e.ProviderID != pid("prov-1") {
		t.Fatalf("event = %+v", e)
	}
	eqMoney(t, "Locked", a.Locked(), "0")
	eqMoney(t, "Free", a.Free(), "100")
	eqMoney(t, "Total", a.Total(), "100")
	lv, ok := a.Lock(cref("c-1"))
	if !ok || !lv.Released || !lv.Remaining.IsZero() || !lv.Remaining.IsValid() {
		t.Fatalf("lock view = %+v", lv)
	}
}

func TestFR_ESC_02_UnlockOfLosingBidReleasesBidLock(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(bref("bid-7"), money(t, "55"), "r", t0))
	e := one[events.EscrowUnlocked](t, mustEvs(t)(a.RecordUnlock(bref("bid-7"), "r", t1)))
	if e.Purpose != events.LockPurposeBid || e.Reference != "bid-7" {
		t.Fatalf("event = %+v", e)
	}
	eqMoney(t, "Free", a.Free(), "100")
}

func TestFR_ESC_02_UnlockIsIdempotent(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "40"), "r", t0))
	mustEvs(t)(a.RecordUnlock(cref("c-1"), "r", t0))
	before := snapshot(a)
	evs, err := a.RecordUnlock(cref("c-1"), "r2", t1)
	if err != nil || len(evs) != 0 {
		t.Fatalf("second unlock: events=%v err=%v, want silent no-op", evs, err)
	}
	if snapshot(a) != before {
		t.Fatal("second unlock changed the account")
	}
}

func TestFR_ESC_02_UnlockUnknownRefIsNotFound(t *testing.T) {
	a := funded(t, "100")
	evs, err := a.RecordUnlock(cref("ghost"), "r", t1)
	wantErr(t, err, shared.ErrNotFound)
	if len(evs) != 0 {
		t.Fatal("events on failure")
	}
	// Purpose is part of the reference.
	mustEvs(t)(a.RecordLock(cref("x"), money(t, "1"), "r", t1))
	_, err = a.RecordUnlock(bref("x"), "r", t1)
	wantErr(t, err, shared.ErrNotFound)
}

func TestD55_UnlockReleasesOnlyThatLock(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "40"), "r", t0))
	mustEvs(t)(a.RecordLock(cref("c-2"), money(t, "10"), "r", t0))
	mustEvs(t)(a.RecordUnlock(cref("c-1"), "r", t1))
	eqMoney(t, "Locked", a.Locked(), "10")
	lv, _ := a.Lock(cref("c-2"))
	if lv.Released || !lv.Remaining.Equal(money(t, "10")) {
		t.Fatalf("other lock disturbed: %+v", lv)
	}
}

func TestFR_ESC_03_FillDrawsDownTheLockAndTotal(t *testing.T) {
	a := funded(t, "1000")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "600"), "r", t0))
	evs, err := a.RecordFillSettled(cref("c-1"), shared.FillID("fill-1"), money(t, "250"), t1)
	if err != nil || len(evs) != 0 {
		t.Fatalf("events=%v err=%v", evs, err)
	}
	eqMoney(t, "Total", a.Total(), "750")
	eqMoney(t, "Locked", a.Locked(), "350")
	eqMoney(t, "Free", a.Free(), "400")
	lv, _ := a.Lock(cref("c-1"))
	eqMoney(t, "lock Amount", lv.Amount, "600")
	eqMoney(t, "lock Remaining", lv.Remaining, "350")
}

func TestD55_UnlockAfterFillsReleasesOnlyTheRemainder(t *testing.T) {
	a := funded(t, "1000")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "600"), "r", t0))
	mustEvs(t)(a.RecordFillSettled(cref("c-1"), "fill-1", money(t, "250"), t1))
	mustEvs(t)(a.RecordFillSettled(cref("c-1"), "fill-2", money(t, "100"), t1))
	e := one[events.EscrowUnlocked](t, mustEvs(t)(a.RecordUnlock(cref("c-1"), "r", t1)))
	eqMoney(t, "released remainder", e.Amount, "250")
	eqMoney(t, "Total", a.Total(), "650")
	eqMoney(t, "Locked", a.Locked(), "0")
	eqMoney(t, "Free", a.Free(), "650")
}

func TestD54_UnlockOfFullyConsumedLockReleasesZero(t *testing.T) {
	a := funded(t, "1000")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "300"), "r", t0))
	mustEvs(t)(a.RecordFillSettled(cref("c-1"), "fill-1", money(t, "300"), t1))
	e := one[events.EscrowUnlocked](t, mustEvs(t)(a.RecordUnlock(cref("c-1"), "r", t1)))
	eqMoney(t, "released remainder", e.Amount, "0")
	eqMoney(t, "Total", a.Total(), "700")
}

func TestD55_FillIsIdempotentPerFillID(t *testing.T) {
	a := funded(t, "1000")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "600"), "r", t0))
	mustEvs(t)(a.RecordFillSettled(cref("c-1"), "fill-1", money(t, "250"), t1))
	before := snapshot(a)
	evs, err := a.RecordFillSettled(cref("c-1"), "fill-1", money(t, "250"), t1)
	if err != nil || len(evs) != 0 {
		t.Fatalf("events=%v err=%v", evs, err)
	}
	if snapshot(a) != before {
		t.Fatal("a repeated fill ID drew the lock twice")
	}
}

func TestFR_ESC_03_FillErrors(t *testing.T) {
	a := funded(t, "1000")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "100"), "r", t0))
	mustEvs(t)(a.RecordLock(cref("c-2"), money(t, "100"), "r", t0))
	mustEvs(t)(a.RecordUnlock(cref("c-2"), "r", t0))
	before := snapshot(a)
	cases := []struct {
		name string
		ref  LockRef
		fill shared.FillID
		amt  string
		want error
	}{
		{"unknown lock", cref("ghost"), "f", "1", shared.ErrNotFound},
		{"proceeds above remainder", cref("c-1"), "f", "100.000001", shared.ErrInsufficientEscrow},
		{"released lock", cref("c-2"), "f", "1", shared.ErrInsufficientEscrow},
		{"zero proceeds", cref("c-1"), "f", "0", shared.ErrInvalidValue},
		{"negative proceeds", cref("c-1"), "f", "-1", shared.ErrInvalidValue},
		{"empty fill id", cref("c-1"), "", "1", shared.ErrInvalidValue},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			evs, err := a.RecordFillSettled(c.ref, c.fill, money(t, c.amt), t1)
			wantErr(t, err, c.want)
			if len(evs) != 0 {
				t.Fatal("events on failure")
			}
		})
	}
	if snapshot(a) != before {
		t.Fatal("failed fills changed the account")
	}
}

func TestI3_LockedNeverExceedsTotal(t *testing.T) {
	// A walk through every mutation: after each step 0 <= locked <= total and free = total - locked.
	a := newAccount(t)
	step := func(name string) {
		t.Helper()
		tot, lk, fr := a.Total(), a.Locked(), a.Free()
		if lk.Sign() < 0 || lk.Cmp(tot) > 0 {
			t.Fatalf("%s: locked %s outside [0,%s]", name, lk, tot)
		}
		sum, _ := lk.Add(fr)
		if !sum.Equal(tot) {
			t.Fatalf("%s: locked+free %s != total %s", name, sum, tot)
		}
	}
	mustEvs(t)(a.RecordDeposit(money(t, "100"), "r", t0))
	step("deposit")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "100"), "r", t0))
	step("lock all")
	mustEvs(t)(a.RecordFillSettled(cref("c-1"), "f1", money(t, "30"), t0))
	step("fill")
	mustEvs(t)(a.RecordUnlock(cref("c-1"), "r", t0))
	step("unlock")
	mustEvs(t)(a.RecordWithdrawal(money(t, "70"), "r", t0))
	step("withdraw")
}
