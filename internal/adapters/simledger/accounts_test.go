package simledger

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_COM_01_RegisterProviderRecordsAddressAndOpensZeroAccount(t *testing.T) {
	l := New(fakeclock.New(t0))
	if err := l.RegisterProvider(ctx, prov1, "0xA1"); err != nil {
		t.Fatal(err)
	}
	addr, ok := l.ProviderAddress(prov1)
	if !ok || addr != "0xA1" {
		t.Fatalf("address = %q ok=%v", addr, ok)
	}
	b, err := l.Balances(ctx, prov1)
	if err != nil {
		t.Fatal(err)
	}
	wantMoney(t, "Total", b.Total, "0")
	wantMoney(t, "Locked", b.Locked, "0")
	wantMoney(t, "Free", b.Free, "0")
}

func TestD64_RegisterProviderIsIdempotentForSameAddress(t *testing.T) {
	r := fundedRig(t, "50")
	if err := r.l.RegisterProvider(ctx, prov1, "0xA1"); err != nil {
		t.Fatalf("repeat registration: %v", err)
	}
	r.wantBal(prov1, "50", "0", "50") // the repeat must not reset the account
}

func TestD64_RegisterProviderWithDifferentAddressIsConflict(t *testing.T) {
	r := newRig(t)
	wantErr(t, r.l.RegisterProvider(ctx, prov1, "0xB2"), shared.ErrConflict)
	addr, _ := r.l.ProviderAddress(prov1)
	if addr != "0xA1" {
		t.Fatalf("address changed to %q", addr)
	}
}

func TestD64_RegisterProviderRejectsEmptyInput(t *testing.T) {
	l := New(fakeclock.New(t0))
	wantErr(t, l.RegisterProvider(ctx, "", "0xA1"), shared.ErrInvalidValue)
	wantErr(t, l.RegisterProvider(ctx, prov1, ""), shared.ErrInvalidValue)
	if _, ok := l.ProviderAddress(prov1); ok {
		t.Fatal("a failed registration opened an account")
	}
}

func TestFR_ESC_01_OperationsOnUnregisteredProviderAreNotFound(t *testing.T) {
	l := New(fakeclock.New(t0))
	_, err := l.Balances(ctx, prov1)
	wantErr(t, err, shared.ErrNotFound)
	_, err = l.Deposit(ctx, prov1, money(t, "1"))
	wantErr(t, err, shared.ErrNotFound)
	_, err = l.Withdraw(ctx, prov1, money(t, "1"))
	wantErr(t, err, shared.ErrNotFound)
	_, err = l.Lock(ctx, cref("c-1"), prov1, money(t, "1"))
	wantErr(t, err, shared.ErrNotFound)
}

func TestFR_ESC_01_DepositCreditsTotalAndFreeAndReturnsReceipt(t *testing.T) {
	r := newRig(t)
	r.clk.Set(t0.Add(time.Minute))
	rc := r.deposit(prov1, "250.5")
	wantReceipt(t, rc, "250.5", false, t0.Add(time.Minute))
	r.wantBal(prov1, "250.5", "0", "250.5")
	rc2 := r.deposit(prov1, "0.000001")
	r.wantBal(prov1, "250.500001", "0", "250.500001")
	if rc.Reference == rc2.Reference {
		t.Fatal("distinct operations share a receipt reference")
	}
}

func TestD50_DepositIsNotIdempotentOnTheSettlementLayer(t *testing.T) {
	r := newRig(t)
	r.deposit(prov1, "10")
	rc := r.deposit(prov1, "10")
	if rc.AlreadySettled {
		t.Fatal("deposit must never report AlreadySettled")
	}
	r.wantBal(prov1, "20", "0", "20")
}

func TestFR_ESC_01_DepositRejectsNonPositive(t *testing.T) {
	r := newRig(t)
	for _, s := range []string{"0", "-1"} {
		_, err := r.l.Deposit(ctx, prov1, money(t, s))
		wantErr(t, err, shared.ErrInvalidValue)
	}
	_, err := r.l.Deposit(ctx, prov1, shared.Money{})
	wantErr(t, err, shared.ErrInvalidValue)
	r.wantBal(prov1, "0", "0", "0")
}

func TestFR_ESC_01_WithdrawDebitsFreeFundsOnly(t *testing.T) {
	r := fundedRig(t, "100")
	r.lock(cref("c-1"), prov1, "70")
	rc, err := r.l.Withdraw(ctx, prov1, money(t, "30"))
	if err != nil {
		t.Fatal(err)
	}
	wantReceipt(t, rc, "30", false, t0)
	r.wantBal(prov1, "70", "70", "0")
}

func TestFR_ESC_01_WithdrawBeyondFreeIsInsufficientEscrowAndChangesNothing(t *testing.T) {
	r := fundedRig(t, "100")
	r.lock(cref("c-1"), prov1, "70")
	_, err := r.l.Withdraw(ctx, prov1, money(t, "30.000001"))
	wantErr(t, err, shared.ErrInsufficientEscrow)
	r.wantBal(prov1, "100", "70", "30")
}

func TestFR_ESC_01_WithdrawRejectsNonPositive(t *testing.T) {
	r := fundedRig(t, "100")
	for _, s := range []string{"0", "-1"} {
		_, err := r.l.Withdraw(ctx, prov1, money(t, s))
		wantErr(t, err, shared.ErrInvalidValue)
	}
	r.wantBal(prov1, "100", "0", "100")
}

func TestFR_ESC_01_AccountsAreIsolated(t *testing.T) {
	r := fundedRig(t, "100")
	if err := r.l.RegisterProvider(ctx, prov2, "0xA2"); err != nil {
		t.Fatal(err)
	}
	r.deposit(prov2, "5")
	r.lock(cref("c-1"), prov1, "60")
	r.wantBal(prov1, "100", "60", "40")
	r.wantBal(prov2, "5", "0", "5")
	_, err := r.l.Withdraw(ctx, prov2, money(t, "6"))
	wantErr(t, err, shared.ErrInsufficientEscrow)
}

func TestFR_ESC_01_ReceiptsAreDeterministicAcrossIdenticalRuns(t *testing.T) {
	run := func() []string {
		r := newRig(t)
		var refs []string
		refs = append(refs, r.deposit(prov1, "100").Reference)
		refs = append(refs, r.lock(cref("c-1"), prov1, "40").Reference)
		rc, _ := r.l.Unlock(ctx, cref("c-1"))
		refs = append(refs, rc.Reference)
		rc, _ = r.l.Withdraw(ctx, prov1, money(t, "10"))
		refs = append(refs, rc.Reference)
		return refs
	}
	a, b := run(), run()
	seen := map[string]bool{}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("references differ between identical runs: %v vs %v", a, b)
		}
		if seen[a[i]] {
			t.Fatalf("reference %q repeated: %v", a[i], a)
		}
		seen[a[i]] = true
	}
}
