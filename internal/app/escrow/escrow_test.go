package escrow_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func TestFR_ESC_01_DepositCreditsEscrowAndRaisesEvent(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "")
	err := r.F.Escrow.Deposit(r.Ctx, app.Deposit{IdempotencyKey: "d1", ProviderID: p, Amount: apptest.M(t, "2500.5")})
	apptest.NoErr(t, err)
	b := r.Balance(p)
	apptest.WantMoney(t, "total", b.Total, "2500.5")
	apptest.WantMoney(t, "free", b.Free, "2500.5")
	apptest.WantMoney(t, "locked", b.Locked, "0")
	deps := r.Settle.Of(apptest.KindDeposit)
	if len(deps) != 1 || deps[0].Provider != p || deps[0].InsideTx {
		t.Fatalf("Settlement.Deposit calls = %+v (D-50: outside any Tx)", deps)
	}
	evs := apptest.Of[events.EscrowDeposited](r)
	if len(evs) != 1 || evs[0].ProviderID != p || evs[0].Receipt == "" {
		t.Fatalf("EscrowDeposited = %+v", evs)
	}
	apptest.WantMoney(t, "event amount", evs[0].Amount, "2500.5")
	bal, err := r.Settle.Balances(r.Ctx, p)
	apptest.NoErr(t, err)
	apptest.WantMoney(t, "settlement total", bal.Total, "2500.5")
}

func TestFR_ESC_01_DepositRejectsNonPositiveBlankKeyAndUnknownProvider(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "")
	cases := []struct {
		name string
		cmd  app.Deposit
		want error
	}{
		{"zero", app.Deposit{IdempotencyKey: "d", ProviderID: p, Amount: shared.ZeroMoney()}, shared.ErrInvalidValue},
		{"negative", app.Deposit{IdempotencyKey: "d", ProviderID: p, Amount: apptest.M(t, "-1")}, shared.ErrInvalidValue},
		{"blank key", app.Deposit{IdempotencyKey: "", ProviderID: p, Amount: apptest.M(t, "1")}, shared.ErrInvalidValue},
		{"unknown provider", app.Deposit{IdempotencyKey: "d", ProviderID: "ghost", Amount: apptest.M(t, "1")}, shared.ErrNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := r.F.Escrow.Deposit(r.Ctx, tc.cmd)
			apptest.WantErr(t, err, tc.want)
		})
	}
	if n := len(r.Settle.Of(apptest.KindDeposit)); n != 0 {
		t.Fatalf("Settlement.Deposit calls = %d, want 0 for rejected commands", n)
	}
	apptest.WantMoney(t, "total", r.Balance(p).Total, "0")
}

func TestFR_ESC_01_WithdrawOnlyFreeEscrow(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "2000")
	r.Commit(p, "10", 300) // locks 1164; free 836
	err := r.F.Escrow.Withdraw(r.Ctx, app.Withdraw{IdempotencyKey: "w1", ProviderID: p, Amount: apptest.M(t, "836.000001")})
	apptest.WantErr(t, err, shared.ErrInsufficientEscrow)
	if n := len(r.Settle.Of(apptest.KindWithdraw)); n != 0 {
		t.Fatalf("Settlement.Withdraw calls = %d, want 0 when the amount exceeds free escrow", n)
	}
	apptest.WantMoney(t, "total unchanged", r.Balance(p).Total, "2000")

	mark := r.Mark()
	err = r.F.Escrow.Withdraw(r.Ctx, app.Withdraw{IdempotencyKey: "w2", ProviderID: p, Amount: apptest.M(t, "836")})
	apptest.NoErr(t, err)
	b := r.Balance(p)
	apptest.WantMoney(t, "total", b.Total, "1164")
	apptest.WantMoney(t, "locked", b.Locked, "1164")
	apptest.WantMoney(t, "free", b.Free, "0")
	evs := apptest.Of[events.EscrowWithdrawn](r)
	if len(evs) != 1 || evs[0].ProviderID != p || evs[0].Receipt == "" {
		t.Fatalf("EscrowWithdrawn = %+v", evs)
	}
	r.WantSubsequence(mark, events.NameEscrowWithdrawn)
	if w := r.Settle.Of(apptest.KindWithdraw); len(w) != 1 || w[0].InsideTx {
		t.Fatalf("Settlement.Withdraw calls = %+v", w)
	}
}

func TestFR_ESC_01_WithdrawRejectsNonPositiveAndUnknownProvider(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100")
	apptest.WantErr(t, r.F.Escrow.Withdraw(r.Ctx, app.Withdraw{IdempotencyKey: "w1", ProviderID: p, Amount: shared.ZeroMoney()}), shared.ErrInvalidValue)
	apptest.WantErr(t, r.F.Escrow.Withdraw(r.Ctx, app.Withdraw{IdempotencyKey: "w2", ProviderID: p, Amount: apptest.M(t, "-5")}), shared.ErrInvalidValue)
	apptest.WantErr(t, r.F.Escrow.Withdraw(r.Ctx, app.Withdraw{IdempotencyKey: "", ProviderID: p, Amount: apptest.M(t, "5")}), shared.ErrInvalidValue)
	apptest.WantErr(t, r.F.Escrow.Withdraw(r.Ctx, app.Withdraw{IdempotencyKey: "w3", ProviderID: "ghost", Amount: apptest.M(t, "5")}), shared.ErrNotFound)
	apptest.WantMoney(t, "total", r.Balance(p).Total, "100")
}

func TestFR_ESC_01_BalanceOfUnknownProviderIsNotFound(t *testing.T) {
	r := apptest.NewRig(t)
	_, err := r.F.Escrow.Balance(r.Ctx, "ghost")
	apptest.WantErr(t, err, shared.ErrNotFound)
}

func TestFR_ESC_04_ReconcileReportsNoBreakWhenLayersAgree(t *testing.T) {
	r := apptest.NewRig(t)
	p1 := r.Provider(apptest.Prov1, "1000")
	r.Provider(apptest.Prov2, "500")
	r.Commit(p1, "1", 300)
	rep, err := r.F.Escrow.Reconcile(r.Ctx)
	apptest.NoErr(t, err)
	if rep.ProvidersChecked != 2 || len(rep.Breaks) != 0 {
		t.Fatalf("report = %+v, want 2 providers and no break", rep)
	}
	if !rep.RanAt.Equal(r.Now()) || rep.RanAt.Location().String() != "UTC" {
		t.Fatalf("RanAt = %v, want the clock instant in UTC", rep.RanAt)
	}
}

func TestFR_ESC_04_ReconcileReportsTotalBreakAndNeverFixesIt(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "1000")
	// the provider signs a deposit on-chain by itself (D-50): the settlement layer is ahead
	_, err := r.Ledger.Deposit(r.Ctx, p, apptest.M(t, "50"))
	apptest.NoErr(t, err)
	rep, err := r.F.Escrow.Reconcile(r.Ctx)
	apptest.NoErr(t, err)
	if len(rep.Breaks) != 1 {
		t.Fatalf("breaks = %+v, want 1", rep.Breaks)
	}
	b := rep.Breaks[0]
	if b.ProviderID != p || b.Field != app.BreakFieldTotal {
		t.Fatalf("break = %+v", b)
	}
	apptest.WantMoney(t, "ledger", b.Ledger, "1000")
	apptest.WantMoney(t, "settlement", b.Settlement, "1050")
	apptest.WantMoney(t, "difference (ledger minus settlement)", b.Difference, "-50")
	apptest.WantMoney(t, "ledger balance never auto-fixed", r.Balance(p).Total, "1000")
	bal, err := r.Settle.Balances(r.Ctx, p)
	apptest.NoErr(t, err)
	apptest.WantMoney(t, "settlement balance never auto-fixed", bal.Total, "1050")
	// idempotent report: the same break again
	rep2, err := r.F.Escrow.Reconcile(r.Ctx)
	apptest.NoErr(t, err)
	if len(rep2.Breaks) != 1 {
		t.Fatalf("second report = %+v", rep2)
	}
}

func TestFR_ESC_04_ReconcileReportsLockedBreakAndOrdersBreaks(t *testing.T) {
	r := apptest.NewRig(t)
	p1 := r.Provider(apptest.Prov1, "1000")
	p2 := r.Provider(apptest.Prov2, "1000")
	_, err := r.Ledger.Lock(r.Ctx, ports.LockRef{Purpose: events.LockPurposeCommitment, ID: "ghost"}, p1, apptest.M(t, "100"))
	apptest.NoErr(t, err)
	_, err = r.Ledger.Deposit(r.Ctx, p1, apptest.M(t, "1"))
	apptest.NoErr(t, err)
	_, err = r.Ledger.Withdraw(r.Ctx, p2, apptest.M(t, "10"))
	apptest.NoErr(t, err)
	rep, err := r.F.Escrow.Reconcile(r.Ctx)
	apptest.NoErr(t, err)
	if len(rep.Breaks) != 3 {
		t.Fatalf("breaks = %+v, want 3", rep.Breaks)
	}
	want := []struct {
		p     shared.ProviderID
		f     app.BreakField
		diff  string
		ledg  string
		settl string
	}{
		{p1, app.BreakFieldLocked, "-100", "0", "100"},
		{p1, app.BreakFieldTotal, "-1", "1000", "1001"},
		{p2, app.BreakFieldTotal, "10", "1000", "990"},
	}
	for i, w := range want {
		b := rep.Breaks[i]
		if b.ProviderID != w.p || b.Field != w.f {
			t.Fatalf("break %d = %+v, want %s/%s (ascending by provider, then field)", i, b, w.p, w.f)
		}
		apptest.WantMoney(t, "difference", b.Difference, w.diff)
		apptest.WantMoney(t, "ledger", b.Ledger, w.ledg)
		apptest.WantMoney(t, "settlement", b.Settlement, w.settl)
	}
}

func TestFR_ESC_04_ReconcileWithNoProvidersIsEmpty(t *testing.T) {
	r := apptest.NewRig(t)
	rep, err := r.F.Escrow.Reconcile(r.Ctx)
	apptest.NoErr(t, err)
	if rep.ProvidersChecked != 0 || len(rep.Breaks) != 0 {
		t.Fatalf("report = %+v", rep)
	}
}

func TestFR_ESC_04_ReconcileReadsBalancesFromSettlementForEveryProvider(t *testing.T) {
	r := apptest.NewRig(t)
	r.Provider(apptest.Prov1, "1")
	r.Provider(apptest.Prov2, "1")
	before := len(r.Settle.Of(apptest.KindBalances))
	_, err := r.F.Escrow.Reconcile(r.Ctx)
	apptest.NoErr(t, err)
	if got := len(r.Settle.Of(apptest.KindBalances)) - before; got != 2 {
		t.Fatalf("Settlement.Balances calls = %d, want one per provider", got)
	}
}

func TestFR_COM_08_ExpiryUnlocksTheLockAndFinalizesTheFee(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	id := r.Commit(p, "10", 300)
	r.GoClosed()
	apptest.WantMoney(t, "fee owed after activation", r.Balance(p).AccruedFees, "1") // 10 bp x 10 x 100
	apptest.WantMoney(t, "locked while active", r.Balance(p).Locked, "1164")
	mark := r.Mark()
	r.TickAt(apptest.WindowEnd)
	r.WantSubsequence(mark, events.NameCommitmentExpired, events.NameEscrowUnlocked, events.NameFeeFinalized)
	apptest.WantMoney(t, "locked after expiry", r.Balance(p).Locked, "0")
	apptest.WantMoney(t, "free after expiry", r.Balance(p).Free, "100000")
	apptest.WantMoney(t, "fee still owed", r.Balance(p).AccruedFees, "1")
	un := r.Settle.Of(apptest.KindUnlock)
	if len(un) != 1 || un[0].Ref.ID != id.String() {
		t.Fatalf("unlocks = %+v", un)
	}
	fin := apptest.Of[events.FeeFinalized](r)
	if len(fin) != 1 || fin[0].CommitmentID != id || fin[0].ProviderID != p {
		t.Fatalf("FeeFinalized = %+v", fin)
	}
	apptest.WantMoney(t, "finalized fee", fin[0].Fee, "1")
}

func TestD54_ExhaustedCommitmentReleasesLockRemainderAndFinalizesFee(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	id := r.Commit(p, "10", 300)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	req := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.Tick() // first attempt of the settlement leg decided at Submit
	r.WantState(req, shared.RequestStateFilled)
	r.WantSubsequence(0, events.NameCommitmentExhausted, events.NameEscrowUnlocked, events.NameFeeFinalized)
	// 10 x 97 = 970 left escrow; the remainder 1164 - 970 = 194 of the lock was released
	b := r.Balance(p)
	apptest.WantMoney(t, "total", b.Total, "99030")
	apptest.WantMoney(t, "locked", b.Locked, "0")
	apptest.WantMoney(t, "free", b.Free, "99030")
	un := r.Settle.Of(apptest.KindUnlock)
	if len(un) != 1 || un[0].Ref.ID != id.String() || un[0].Ref.Purpose != events.LockPurposeCommitment {
		t.Fatalf("unlocks = %+v", un)
	}
	rep, err := r.F.Escrow.Reconcile(r.Ctx)
	apptest.NoErr(t, err)
	if len(rep.Breaks) != 0 {
		t.Fatalf("ledger and settlement disagree after a fill: %+v", rep.Breaks)
	}
}

func TestFR_ESC_02_LockLedgerFollowsCommitmentPosted(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	r.WantSubsequence(0, events.NameCommitmentPosted, events.NameEscrowLocked)
	ev := apptest.Of[events.EscrowLocked](r)
	if len(ev) != 1 || ev[0].Purpose != events.LockPurposeCommitment || ev[0].ProviderID != p {
		t.Fatalf("EscrowLocked = %+v (D-24: Escrow records the lock-ledger entry)", ev)
	}
	apptest.WantMoney(t, "locked amount", ev[0].Amount, "1164")
}
