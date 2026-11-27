package escrow

import (
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

var (
	t0 = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
	t1 = t0.Add(time.Hour)
)

func money(t testing.TB, s string) shared.Money {
	t.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func price(t testing.TB, s string) shared.Price {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func qty(t testing.TB, s string) shared.Quantity {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func bp(t testing.TB, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func asset(t testing.TB) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc")
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func pid(s string) shared.ProviderID   { return shared.ProviderID(s) }
func cid(s string) shared.CommitmentID { return shared.CommitmentID(s) }

func cref(id string) LockRef { return LockRef{Purpose: events.LockPurposeCommitment, ID: id} }
func bref(id string) LockRef { return LockRef{Purpose: events.LockPurposeBid, ID: id} }

// newAccount registers provider "prov-1" at t0.
func newAccount(t testing.TB) *ProviderAccount {
	t.Helper()
	a, evs, err := NewProviderAccount(pid("prov-1"), "Alpha Capital", "0xA1", t0)
	if err != nil {
		t.Fatalf("NewProviderAccount: %v", err)
	}
	if len(evs) != 1 {
		t.Fatalf("registration raised %d events, want 1", len(evs))
	}
	return a
}

// funded returns an account with `amount` deposited.
func funded(t testing.TB, amount string) *ProviderAccount {
	t.Helper()
	a := newAccount(t)
	mustEvs(t)(a.RecordDeposit(money(t, amount), "rcpt-dep", t0))
	return a
}

func mustEvs(t testing.TB) func([]events.Event, error) []events.Event {
	return func(evs []events.Event, err error) []events.Event {
		t.Helper()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return evs
	}
}

func wantErr(t testing.TB, err error, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want errors.Is %v", err, target)
	}
}

// one asserts exactly one event of type T and returns it.
func one[T events.Event](t testing.TB, evs []events.Event) T {
	t.Helper()
	if len(evs) != 1 {
		t.Fatalf("got %d events %v, want 1", len(evs), evNames(evs))
	}
	e, ok := evs[0].(T)
	if !ok {
		t.Fatalf("event is %T (%s)", evs[0], evs[0].Name())
	}
	return e
}

func evNames(evs []events.Event) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = e.Name()
	}
	return out
}

func checkMeta(t testing.TB, e events.Event, agg string, at time.Time) {
	t.Helper()
	if e.EventID() == "" {
		t.Fatalf("%s has an empty event ID", e.Name())
	}
	if e.AggregateID() != agg {
		t.Fatalf("%s AggregateID = %q, want %q", e.Name(), e.AggregateID(), agg)
	}
	if !e.OccurredAt().Equal(at) || e.OccurredAt().Location() != time.UTC {
		t.Fatalf("%s OccurredAt = %v, want %v UTC", e.Name(), e.OccurredAt(), at)
	}
}

func eqMoney(t testing.TB, what string, got shared.Money, want string) {
	t.Helper()
	if !got.IsValid() {
		t.Fatalf("%s is not a valid Money", what)
	}
	if !got.Equal(money(t, want)) {
		t.Fatalf("%s = %s, want %s", what, got, want)
	}
}

// snapshot is the observable state of an account, for "failed call changes nothing" checks.
func snapshot(a *ProviderAccount) string {
	s := a.Total().String() + "|" + a.Locked().String() + "|" + a.Free().String() + "|" + a.AccruedFees().String()
	for _, l := range a.Locks() {
		s += "|" + l.Ref.ID + ":" + l.Amount.String() + ":" + l.Remaining.String()
		if l.Released {
			s += ":R"
		}
	}
	return s
}

func zeroTime() time.Time { return time.Time{} }

func errorsIs(err, target error) bool { return errors.Is(err, target) }
