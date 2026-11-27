package simledger

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// The reconciliation job (FR-ESC-04) compares the Go lock ledger (escrow.ProviderAccount) with Settlement.Balances.
// These tests drive both side by side to show the comparison sees real breaks and agrees when they track.

func TestFR_ESC_04_LedgerAndSimledgerAgreeWhenBothFollowTheSameOperations(t *testing.T) {
	r := newRig(t)
	acct, _, err := escrow.NewProviderAccount(prov1, "Alpha", "0xA1", t0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acct.RecordDeposit(money(t, "1000"), r.deposit(prov1, "1000").Reference, t0); err != nil {
		t.Fatal(err)
	}
	lref := escrow.LockRef{Purpose: cref("c-1").Purpose, ID: "c-1"}
	rc := r.lock(cref("c-1"), prov1, "400")
	if _, err := acct.RecordLock(lref, money(t, "400"), rc.Reference, t0); err != nil {
		t.Fatal(err)
	}
	if err := r.l.OpenPosition(venue, posA, asset(t), qty(t, "100"), money(t, "5000")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.l.Execute(ctx, ins(t, "fill-1", "2", "95", "190")); err != nil {
		t.Fatal(err)
	}
	if _, err := acct.RecordFillSettled(lref, "fill-1", money(t, "190"), t0); err != nil {
		t.Fatal(err)
	}
	compare := func() []escrow.Break {
		b := r.bal(prov1)
		br, err := escrow.Reconcile(
			map[shared.ProviderID]escrow.Balances{prov1: acct.Ledger()},
			map[shared.ProviderID]escrow.Balances{prov1: {Total: b.Total, Locked: b.Locked}})
		if err != nil {
			t.Fatal(err)
		}
		return br
	}
	if br := compare(); len(br) != 0 {
		t.Fatalf("breaks = %+v", br)
	}
	// The settlement layer releases the lock but the ledger misses the receipt: a locked break, never auto-fixed.
	if _, err := r.l.Unlock(ctx, cref("c-1")); err != nil {
		t.Fatal(err)
	}
	br := compare()
	if len(br) != 1 || br[0].Field != escrow.BreakFieldLocked {
		t.Fatalf("breaks = %+v", br)
	}
	wantMoney(t, "Difference", br[0].Difference, "210")
	wantMoney(t, "ledger untouched", acct.Locked(), "210")
}
