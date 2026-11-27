package escrow

import (
	"reflect"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func bal(t testing.TB, total, locked string) Balances {
	t.Helper()
	return Balances{Total: money(t, total), Locked: money(t, locked)}
}

func TestFR_ESC_04_AgreeingBalancesProduceNoBreaks(t *testing.T) {
	l := map[shared.ProviderID]Balances{"a": bal(t, "100", "40"), "b": bal(t, "0", "0")}
	s := map[shared.ProviderID]Balances{"a": bal(t, "100", "40"), "b": bal(t, "0", "0")}
	br, err := Reconcile(l, s)
	if err != nil {
		t.Fatal(err)
	}
	if len(br) != 0 {
		t.Fatalf("breaks = %+v", br)
	}
}

func TestFR_ESC_04_TotalDisagreementIsReportedWithDifference(t *testing.T) {
	l := map[shared.ProviderID]Balances{"a": bal(t, "100", "40")}
	s := map[shared.ProviderID]Balances{"a": bal(t, "90.5", "40")}
	br, err := Reconcile(l, s)
	if err != nil {
		t.Fatal(err)
	}
	if len(br) != 1 {
		t.Fatalf("breaks = %+v", br)
	}
	b := br[0]
	if b.ProviderID != "a" || b.Field != BreakFieldTotal {
		t.Fatalf("break = %+v", b)
	}
	eqMoney(t, "Ledger", b.Ledger, "100")
	eqMoney(t, "Settlement", b.Settlement, "90.5")
	eqMoney(t, "Difference (ledger - settlement)", b.Difference, "9.5")
}

func TestFR_ESC_04_NegativeDifferenceWhenSettlementHoldsMore(t *testing.T) {
	l := map[shared.ProviderID]Balances{"a": bal(t, "100", "40")}
	s := map[shared.ProviderID]Balances{"a": bal(t, "100", "50")}
	br, _ := Reconcile(l, s)
	if len(br) != 1 || br[0].Field != BreakFieldLocked {
		t.Fatalf("breaks = %+v", br)
	}
	eqMoney(t, "Difference", br[0].Difference, "-10")
}

func TestFR_ESC_04_BothFieldsBreakOrderedLockedBeforeTotal(t *testing.T) {
	// PROVISIONAL D-L4-04: "ascending by provider ID then field" is read bytewise, so "locked" precedes "total".
	l := map[shared.ProviderID]Balances{"a": bal(t, "100", "40")}
	s := map[shared.ProviderID]Balances{"a": bal(t, "99", "39")}
	br, _ := Reconcile(l, s)
	if len(br) != 2 || br[0].Field != BreakFieldLocked || br[1].Field != BreakFieldTotal {
		t.Fatalf("breaks = %+v", br)
	}
}

func TestFR_ESC_04_BreaksAreOrderedByProviderIDBytewise(t *testing.T) {
	l := map[shared.ProviderID]Balances{
		"p-10": bal(t, "1", "0"), "p-2": bal(t, "1", "0"), "P-1": bal(t, "1", "0"), "p-1": bal(t, "1", "0"),
	}
	s := map[shared.ProviderID]Balances{}
	br, _ := Reconcile(l, s)
	var got []shared.ProviderID
	for _, b := range br {
		got = append(got, b.ProviderID)
	}
	want := []shared.ProviderID{"P-1", "p-1", "p-10", "p-2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestFR_ESC_04_ProviderMissingFromSettlementCountsAsZero(t *testing.T) {
	l := map[shared.ProviderID]Balances{"a": bal(t, "5", "0"), "z": bal(t, "0", "0")}
	br, err := Reconcile(l, map[shared.ProviderID]Balances{})
	if err != nil {
		t.Fatal(err)
	}
	if len(br) != 1 || br[0].ProviderID != "a" || br[0].Field != BreakFieldTotal {
		t.Fatalf("breaks = %+v", br)
	}
	eqMoney(t, "Settlement", br[0].Settlement, "0")
	eqMoney(t, "Difference", br[0].Difference, "5")
}

func TestFR_ESC_04_OnlyLedgerProvidersAreCompared(t *testing.T) {
	l := map[shared.ProviderID]Balances{"a": bal(t, "5", "0")}
	s := map[shared.ProviderID]Balances{"a": bal(t, "5", "0"), "stranger": bal(t, "999", "999")}
	br, _ := Reconcile(l, s)
	if len(br) != 0 {
		t.Fatalf("breaks = %+v", br)
	}
}

func TestFR_ESC_04_ReconcileNeverChangesEitherSide(t *testing.T) {
	l := map[shared.ProviderID]Balances{"a": bal(t, "100", "40")}
	s := map[shared.ProviderID]Balances{"a": bal(t, "1", "1")}
	_, _ = Reconcile(l, s)
	eqMoney(t, "ledger total", l["a"].Total, "100")
	eqMoney(t, "settlement total", s["a"].Total, "1")
	eqMoney(t, "settlement locked", s["a"].Locked, "1")
}

func TestFR_ESC_04_ReconcileIsDeterministic(t *testing.T) {
	l := map[shared.ProviderID]Balances{}
	s := map[shared.ProviderID]Balances{}
	for _, id := range []string{"e", "b", "d", "a", "c"} {
		l[shared.ProviderID(id)] = bal(t, "10", "5")
		s[shared.ProviderID(id)] = bal(t, "9", "4")
	}
	first, _ := Reconcile(l, s)
	for i := 0; i < 20; i++ {
		again, _ := Reconcile(l, s)
		if !reflect.DeepEqual(brSig(first), brSig(again)) {
			t.Fatal("reconcile output order varies between runs")
		}
	}
}

func brSig(br []Break) []string {
	out := make([]string, len(br))
	for i, b := range br {
		out[i] = string(b.ProviderID) + "/" + string(b.Field) + "/" + b.Difference.String()
	}
	return out
}

func TestFR_ESC_04_InvalidBalanceIsInvalidValue(t *testing.T) {
	l := map[shared.ProviderID]Balances{"a": {Total: shared.Money{}, Locked: money(t, "0")}}
	_, err := Reconcile(l, map[shared.ProviderID]Balances{"a": bal(t, "0", "0")})
	wantErr(t, err, shared.ErrInvalidValue)
	l = map[shared.ProviderID]Balances{"a": bal(t, "0", "0")}
	_, err = Reconcile(l, map[shared.ProviderID]Balances{"a": {Total: money(t, "0"), Locked: shared.Money{}}})
	wantErr(t, err, shared.ErrInvalidValue)
}

func TestFR_ESC_04_LedgerOfAccountFeedsReconcile(t *testing.T) {
	a := funded(t, "100")
	mustEvs(t)(a.RecordLock(cref("c-1"), money(t, "40"), "r", t0))
	l := map[shared.ProviderID]Balances{a.ID(): a.Ledger()}
	br, err := Reconcile(l, map[shared.ProviderID]Balances{a.ID(): bal(t, "100", "40")})
	if err != nil || len(br) != 0 {
		t.Fatalf("breaks=%+v err=%v", br, err)
	}
	// An unlock the settlement layer never executed shows up as a locked break; the ledger is not fixed.
	mustEvs(t)(a.RecordUnlock(cref("c-1"), "r", t0))
	l[a.ID()] = a.Ledger()
	br, _ = Reconcile(l, map[shared.ProviderID]Balances{a.ID(): bal(t, "100", "40")})
	if len(br) != 1 || br[0].Field != BreakFieldLocked {
		t.Fatalf("breaks = %+v", br)
	}
	eqMoney(t, "Difference", br[0].Difference, "-40")
}
