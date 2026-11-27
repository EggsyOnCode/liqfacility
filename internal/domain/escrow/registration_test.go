package escrow

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_COM_01_RegistrationRecordsIDNameAndSettlementAddress(t *testing.T) {
	a, evs, err := NewProviderAccount(pid("prov-1"), "Alpha Capital", "0xA1", t0)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID() != pid("prov-1") || a.DisplayName() != "Alpha Capital" || a.SettlementAddress() != "0xA1" {
		t.Fatalf("account = %v %q %q", a.ID(), a.DisplayName(), a.SettlementAddress())
	}
	e := one[events.ProviderRegistered](t, evs)
	checkMeta(t, e, "prov-1", t0)
	if e.ProviderID != pid("prov-1") || e.DisplayName != "Alpha Capital" || e.SettlementAddress != "0xA1" {
		t.Fatalf("event = %+v", e)
	}
	if e.Name() != events.NameProviderRegistered {
		t.Fatalf("name = %s", e.Name())
	}
}

func TestFR_COM_01_RegisteredAccountStartsWithValidZeroBalances(t *testing.T) {
	a := newAccount(t)
	eqMoney(t, "Total", a.Total(), "0")
	eqMoney(t, "Locked", a.Locked(), "0")
	eqMoney(t, "Free", a.Free(), "0")
	eqMoney(t, "AccruedFees", a.AccruedFees(), "0")
	if len(a.Locks()) != 0 {
		t.Fatal("new account has locks")
	}
	l := a.Ledger()
	eqMoney(t, "Ledger.Total", l.Total, "0")
	eqMoney(t, "Ledger.Locked", l.Locked, "0")
}

func TestFR_COM_01_RegistrationRejectsMissingFields(t *testing.T) {
	cases := []struct {
		name string
		id   shared.ProviderID
		disp string
		addr string
	}{
		{"empty id", "", "Alpha", "0xA1"},
		{"empty display name", pid("p"), "", "0xA1"},
		{"empty settlement address", pid("p"), "Alpha", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, evs, err := NewProviderAccount(c.id, c.disp, c.addr, t0)
			wantErr(t, err, shared.ErrInvalidValue)
			if a != nil || len(evs) != 0 {
				t.Fatal("a failed registration must return no account and no events")
			}
		})
	}
	_, _, err := NewProviderAccount(pid("p"), "Alpha", "0xA1", zeroTime())
	wantErr(t, err, shared.ErrInvalidValue)
}

func TestFR_COM_01_LiquidatorRegistersTheSameWay(t *testing.T) {
	// D-19: a liquidator is a ProviderAccount that never posts a commitment; nothing distinguishes it.
	a, evs, err := NewProviderAccount(pid("liq-9"), "Liquidator Nine", "0xB9", t0)
	if err != nil || a == nil || len(evs) != 1 {
		t.Fatalf("liquidator registration failed: %v", err)
	}
	if _, err := a.RecordDeposit(money(t, "10"), "r", t0); err != nil {
		t.Fatal(err)
	}
	if _, err := a.RecordLock(bref("bid-1"), money(t, "10"), "r", t0); err != nil {
		t.Fatalf("a liquidator must be able to lock for a bid: %v", err)
	}
}

func TestNFR_02_EventIDsAreDeterministicAndUnique(t *testing.T) {
	run := func() []string {
		a, e0, _ := NewProviderAccount(pid("prov-1"), "Alpha", "0xA1", t0)
		all := append([]events.Event{}, e0...)
		all = append(all, mustEvs(t)(a.RecordDeposit(money(t, "100"), "r1", t0))...)
		all = append(all, mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "40"), "r2", t0))...)
		all = append(all, mustEvs(t)(a.RecordUnlock(cref("c-1"), "r3", t0))...)
		ids := make([]string, len(all))
		for i, e := range all {
			ids[i] = e.EventID()
		}
		return ids
	}
	a, b := run(), run()
	seen := map[string]bool{}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("event IDs differ between identical runs: %v vs %v", a, b)
		}
		if a[i] == "" || seen[a[i]] {
			t.Fatalf("event ID %q empty or repeated in %v", a[i], a)
		}
		seen[a[i]] = true
	}
}

func TestFR_COM_01_CloneIsIndependent(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "30"), "r", t0))
	c := a.Clone()
	if snapshot(c) != snapshot(a) {
		t.Fatal("clone differs from original")
	}
	mustEvs(t)(c.RecordLock(cref("c-2"), money(t, "20"), "r", t0))
	mustEvs(t)(c.RecordWithdrawal(money(t, "10"), "r", t0))
	eqMoney(t, "original Locked", a.Locked(), "30")
	eqMoney(t, "original Total", a.Total(), "100")
	if _, ok := a.Lock(cref("c-2")); ok {
		t.Fatal("clone mutation leaked into the original")
	}
}
