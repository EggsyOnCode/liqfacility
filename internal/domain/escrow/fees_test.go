package escrow

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func feeSpec(t testing.TB, id, q string, fee int64, ref string) FeeSpec {
	t.Helper()
	return FeeSpec{CommitmentID: cid(id), Quantity: qty(t, q), FeeBP: bp(t, fee), ReferencePrice: price(t, ref)}
}

func TestFR_COM_10_FeeIsBpTimesQuantityTimesReferencePrice(t *testing.T) {
	a := newAccount(t)
	e := one[events.FeeAccrued](t, mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "1000", 50, "200"), t1)))
	checkMeta(t, e, "prov-1", t1)
	eqMoney(t, "event Fee", e.Fee, "1000")
	if e.ProviderID != pid("prov-1") || e.CommitmentID != cid("c-1") || e.Name() != events.NameFeeAccrued {
		t.Fatalf("event = %+v", e)
	}
	got, ok := a.Fee(cid("c-1"))
	if !ok || got.State != FeeStateAccrued || got.CommitmentID != cid("c-1") {
		t.Fatalf("entry = %+v ok=%v", got, ok)
	}
	eqMoney(t, "entry Fee", got.Fee, "1000")
	eqMoney(t, "AccruedFees", a.AccruedFees(), "1000")
}

func TestFR_COM_10_FeeRoundsUpAsOwedToProvider(t *testing.T) {
	// 1.5 x 100.123457 = 150.1851855; x 25 bp = 0.37546296375 -> 0.375463 (up), not 0.375462.
	a := newAccount(t)
	e := one[events.FeeAccrued](t, mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "1.5", 25, "100.123457"), t1)))
	eqMoney(t, "Fee", e.Fee, "0.375463")
}

func TestFR_COM_10_TinyFeeStillRoundsUpToOneRawUnit(t *testing.T) {
	a := newAccount(t)
	e := one[events.FeeAccrued](t, mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "0.000000000000000001", 1, "1"), t1)))
	eqMoney(t, "Fee", e.Fee, "0.000001")
}

func TestFR_COM_10_ZeroFeeRateRecordsZeroFee(t *testing.T) {
	a := newAccount(t)
	e := one[events.FeeAccrued](t, mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "10", 0, "100"), t1)))
	eqMoney(t, "Fee", e.Fee, "0")
	if _, ok := a.Fee(cid("c-1")); !ok {
		t.Fatal("zero fee must still have an entry")
	}
}

func TestD17_FeeDoesNotTouchEscrowBalances(t *testing.T) {
	a := funded(t, "500")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "200"), "r", t0))
	mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "1000", 50, "200"), t1))
	eqMoney(t, "Total", a.Total(), "500")
	eqMoney(t, "Locked", a.Locked(), "200")
	eqMoney(t, "Free", a.Free(), "300")
}

func TestFR_COM_10_FeesAccumulateAcrossCommitments(t *testing.T) {
	a := newAccount(t)
	mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "1000", 50, "200"), t1))
	mustEvs(t)(a.AccrueFee(feeSpec(t, "c-2", "10", 100, "100"), t1))
	eqMoney(t, "AccruedFees", a.AccruedFees(), "1010")
}

func TestD17_SecondAccrualForSameCommitmentIsConflict(t *testing.T) {
	a := newAccount(t)
	mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "1000", 50, "200"), t1))
	evs, err := a.AccrueFee(feeSpec(t, "c-1", "1000", 50, "300"), t1)
	wantErr(t, err, shared.ErrConflict)
	if len(evs) != 0 {
		t.Fatal("events on failure")
	}
	eqMoney(t, "AccruedFees", a.AccruedFees(), "1000")
}

func TestFR_COM_10_AccrueRejectsInvalidInput(t *testing.T) {
	a := newAccount(t)
	cases := map[string]FeeSpec{
		"empty commitment id": {CommitmentID: "", Quantity: qty(t, "1"), FeeBP: bp(t, 10), ReferencePrice: price(t, "1")},
		"zero quantity":       {CommitmentID: cid("c"), Quantity: qty(t, "0"), FeeBP: bp(t, 10), ReferencePrice: price(t, "1")},
		"unset quantity":      {CommitmentID: cid("c"), FeeBP: bp(t, 10), ReferencePrice: price(t, "1")},
		"unset price":         {CommitmentID: cid("c"), Quantity: qty(t, "1"), FeeBP: bp(t, 10)},
	}
	for name, s := range cases {
		t.Run(name, func(t *testing.T) {
			evs, err := a.AccrueFee(s, t1)
			wantErr(t, err, shared.ErrInvalidValue)
			if len(evs) != 0 {
				t.Fatal("events on failure")
			}
		})
	}
	_, err := a.AccrueFee(feeSpec(t, "c", "1", 10, "1"), zeroTime())
	wantErr(t, err, shared.ErrInvalidValue)
	eqMoney(t, "AccruedFees", a.AccruedFees(), "0")
}

func TestD54_FinalizeFeeRaisesEventAndKeepsFeeOwed(t *testing.T) {
	a := newAccount(t)
	mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "1000", 50, "200"), t0))
	e := one[events.FeeFinalized](t, mustEvs(t)(a.FinalizeFee(cid("c-1"), t1)))
	checkMeta(t, e, "prov-1", t1)
	eqMoney(t, "event Fee", e.Fee, "1000")
	if e.ProviderID != pid("prov-1") || e.CommitmentID != cid("c-1") || e.Name() != events.NameFeeFinalized {
		t.Fatalf("event = %+v", e)
	}
	got, _ := a.Fee(cid("c-1"))
	if got.State != FeeStateFinalized {
		t.Fatalf("state = %s", got.State)
	}
	// FR-COM-10: owed whether or not the commitment is used; finalising keeps it owed.
	eqMoney(t, "AccruedFees", a.AccruedFees(), "1000")
}

func TestD60_FinalizeFeeIsIdempotent(t *testing.T) {
	a := newAccount(t)
	mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "1000", 50, "200"), t0))
	mustEvs(t)(a.FinalizeFee(cid("c-1"), t1))
	evs, err := a.FinalizeFee(cid("c-1"), t1)
	if err != nil || len(evs) != 0 {
		t.Fatalf("events=%v err=%v", evs, err)
	}
	eqMoney(t, "AccruedFees", a.AccruedFees(), "1000")
}

func TestD60_FinalizeFeeOfNeverActivatedCommitmentIsNoOp(t *testing.T) {
	// PROVISIONAL D-L4-03 / D-L2-06: an expired Posted commitment recorded no fee, so there is nothing to finalise.
	a := newAccount(t)
	evs, err := a.FinalizeFee(cid("never-active"), t1)
	if err != nil || len(evs) != 0 {
		t.Fatalf("events=%v err=%v", evs, err)
	}
	if _, ok := a.Fee(cid("never-active")); ok {
		t.Fatal("finalise must not create an entry")
	}
}

func TestD17_AccrueAfterFinalizeStillConflicts(t *testing.T) {
	a := newAccount(t)
	mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "1", 50, "200"), t0))
	mustEvs(t)(a.FinalizeFee(cid("c-1"), t1))
	_, err := a.AccrueFee(feeSpec(t, "c-1", "1", 50, "200"), t1)
	wantErr(t, err, shared.ErrConflict)
}

func TestFR_COM_10_FeeEntryIsClonedWithAccount(t *testing.T) {
	a := newAccount(t)
	mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "1000", 50, "200"), t0))
	c := a.Clone()
	mustEvs(t)(c.FinalizeFee(cid("c-1"), t1))
	mustEvs(t)(c.AccrueFee(feeSpec(t, "c-2", "1", 100, "100"), t1))
	got, _ := a.Fee(cid("c-1"))
	if got.State != FeeStateAccrued {
		t.Fatal("clone finalisation leaked")
	}
	if _, ok := a.Fee(cid("c-2")); ok {
		t.Fatal("clone accrual leaked")
	}
}

// ---- I3 requirement ----

func TestI3_RequiredEscrowIsQuantityTimesDiscountedStressPrice(t *testing.T) {
	// 100 x (120 discounted by 500 bp = 114) = 11400.
	got, err := RequiredEscrow(qty(t, "100"), bp(t, 500), price(t, "120"))
	if err != nil {
		t.Fatal(err)
	}
	eqMoney(t, "required", got, "11400")
}

func TestI3_RequiredEscrowRoundsDiscountedPriceDownThenProductUp(t *testing.T) {
	// discounted: 10.000001 x 0.9999 = 9.9990009999 -> 9.999000 (6 dp, down, D-13); x 1 = 9.999 exactly.
	got, err := RequiredEscrow(qty(t, "1"), bp(t, 1), price(t, "10.000001"))
	if err != nil {
		t.Fatal(err)
	}
	eqMoney(t, "required (discounted price rounds down)", got, "9.999")
	// product: 0.333333333333333333 x 10 = 3.33333333333333333 -> 3.333334 (up).
	got, err = RequiredEscrow(qty(t, "0.333333333333333333"), bp(t, 0), price(t, "10"))
	if err != nil {
		t.Fatal(err)
	}
	eqMoney(t, "required (product rounds up)", got, "3.333334")
}

func TestI3_RequiredEscrowRejectsInvalidInput(t *testing.T) {
	_, err := RequiredEscrow(qty(t, "0"), bp(t, 100), price(t, "10"))
	wantErr(t, err, shared.ErrInvalidValue)
	_, err = RequiredEscrow(shared.Quantity{}, bp(t, 100), price(t, "10"))
	wantErr(t, err, shared.ErrInvalidValue)
	_, err = RequiredEscrow(qty(t, "1"), bp(t, 100), shared.Price{})
	wantErr(t, err, shared.ErrInvalidValue)
}

func TestI3_RequiredEscrowGrowsWithStressPrice(t *testing.T) {
	// D-16: the caller passes latest x (1 + margin); a higher stress price needs more escrow.
	lo, _ := RequiredEscrow(qty(t, "100"), bp(t, 500), price(t, "100"))
	hi, _ := RequiredEscrow(qty(t, "100"), bp(t, 500), price(t, "120"))
	if hi.Cmp(lo) <= 0 {
		t.Fatalf("required at stress 120 (%s) must exceed required at 100 (%s)", hi, lo)
	}
}

func TestI3_CheckFundedAcceptsExactlyFreeEscrow(t *testing.T) {
	a := funded(t, "11400")
	got, err := a.CheckFunded(qty(t, "100"), bp(t, 500), price(t, "120"))
	if err != nil {
		t.Fatalf("free == required must pass: %v", err)
	}
	eqMoney(t, "required", got, "11400")
}

func TestI3_CheckFundedRejectsOneRawUnitShort(t *testing.T) {
	a := funded(t, "11399.999999")
	got, err := a.CheckFunded(qty(t, "100"), bp(t, 500), price(t, "120"))
	wantErr(t, err, shared.ErrInsufficientEscrow)
	eqMoney(t, "required reported even on failure", got, "11400")
}

func TestI3_CheckFundedCountsOnlyFreeNotLockedEscrow(t *testing.T) {
	a := funded(t, "20000")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "10000"), "r", t0))
	_, err := a.CheckFunded(qty(t, "100"), bp(t, 500), price(t, "120"))
	wantErr(t, err, shared.ErrInsufficientEscrow)
}

func TestI3_CheckFundedNeverChangesTheAccount(t *testing.T) {
	a := funded(t, "20000")
	before := snapshot(a)
	_, _ = a.CheckFunded(qty(t, "100"), bp(t, 500), price(t, "120"))
	_, _ = a.CheckFunded(qty(t, "100000"), bp(t, 500), price(t, "120"))
	if snapshot(a) != before {
		t.Fatal("CheckFunded mutated the account")
	}
}
