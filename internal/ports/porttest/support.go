package porttest

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

var ctx = context.Background()

// t0 is the fixed instant every fixture is built around.
var t0 = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)

// sub runs fn as a subtest and turns a panic (an unimplemented adapter) into a
// failure of that subtest, so one missing method does not hide the others.
func sub(t *testing.T, name string, fn func(t *testing.T)) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("panic: %v", r)
			}
		}()
		fn(t)
	})
}

// goAll runs fn(i) for i in [0,n) concurrently and fails the test with the
// first error or panic.
func goAll(t *testing.T, n int, fn func(i int) error) {
	t.Helper()
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					errs[i] = fmt.Errorf("panic: %v", r)
				}
			}()
			errs[i] = fn(i)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("goroutine %d: %v", i, err)
		}
	}
}

func wantErr(t testing.TB, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want errors.Is %v", err, target)
	}
}

func noErr(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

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

func bps(t testing.TB, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func asset(t testing.TB, symbol string) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID(symbol, "base", "0x"+symbol)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func wantMoney(t testing.TB, what string, got shared.Money, want string) {
	t.Helper()
	if !got.IsValid() || !got.Equal(money(t, want)) {
		t.Fatalf("%s = %s, want %s", what, got, want)
	}
}

func wantQty(t testing.TB, what string, got shared.Quantity, want string) {
	t.Helper()
	if !got.IsValid() || !got.Equal(qty(t, want)) {
		t.Fatalf("%s = %s, want %s", what, got, want)
	}
}

// ev builds a real domain event (MarketPhaseChanged) with the given IDs; the
// asset is the aggregate ID.
func ev(t testing.TB, id string, a shared.AssetID, at time.Time) events.DomainEvent {
	t.Helper()
	m, err := events.NewMeta(id, a.String(), at)
	if err != nil {
		t.Fatal(err)
	}
	return events.MarketPhaseChanged{
		Meta: m, Asset: a, From: shared.MarketPhaseOpen, To: shared.MarketPhaseClosed, ValidUntil: at.Add(time.Hour),
	}
}

func eventIDs(evs []events.DomainEvent) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = e.EventID()
	}
	return out
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func wantIDs(t testing.TB, what string, got []string, want ...string) {
	t.Helper()
	if !sameStrings(got, want) {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func isConflict(err error) bool { return errors.Is(err, shared.ErrConflict) }

// Guard turns a panic of the test that defers it (an unimplemented adapter) into a failure of that test, so the
// other tests of the package still run. Use as `defer porttest.Guard(t)` first in a test.
func Guard(t testing.TB) {
	if r := recover(); r != nil {
		t.Fatalf("panic: %v", r)
	}
}
