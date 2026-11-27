package capacity

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Fixed instants. Windows in the tests start two hours after t0 and last 48 hours.
var (
	t0       = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
	winStart = t0.Add(2 * time.Hour)
	winEnd   = winStart.Add(48 * time.Hour)
	cfg      = Config{ReservationTTL: 15 * time.Minute, MaxWindow: 72 * time.Hour, LeadTime: time.Hour}
)

func mustAsset(t testing.TB) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc")
	if err != nil {
		t.Fatal(err)
	}
	return a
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

func window(t testing.TB, start, end time.Time) shared.CapacityWindow {
	t.Helper()
	w, err := shared.NewCapacityWindow(start, end, 1000*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func cid(s string) shared.CommitmentID    { return shared.CommitmentID(s) }
func pid(s string) shared.ProviderID      { return shared.ProviderID(s) }
func rid(s string) shared.RequestID       { return shared.RequestID(s) }
func resid(s string) shared.ReservationID { return shared.ReservationID(s) }

func newBook(t testing.TB) *Book {
	t.Helper()
	b, err := NewBook(mustAsset(t), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// spec builds a valid commitment spec over the default window.
func spec(t testing.TB, id, provider, quantity string, discount int64) CommitmentSpec {
	t.Helper()
	return specWin(t, id, provider, quantity, discount, winStart, winEnd)
}

func specWin(t testing.TB, id, provider, quantity string, discount int64, start, end time.Time) CommitmentSpec {
	t.Helper()
	return CommitmentSpec{
		ID: cid(id), Provider: pid(provider), Window: window(t, start, end),
		Quantity: qty(t, quantity), Discount: bp(t, discount), Fee: bp(t, 50),
		Locked: money(t, "1000"),
	}
}

func must(t testing.TB, evs []events.Event, err error) []events.Event {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return evs
}

func post(t testing.TB, b *Book, s CommitmentSpec, now time.Time) []events.Event {
	t.Helper()
	evs, err := b.Post(s, now)
	return must(t, evs, err)
}

func activate(t testing.TB, b *Book, now time.Time) []events.Event {
	t.Helper()
	evs, err := b.Activate(now, price(t, "10"))
	return must(t, evs, err)
}

func reserve(t testing.TB, b *Book, req, q string, now time.Time) []events.Event {
	t.Helper()
	evs, err := b.Reserve(rid(req), qty(t, q), now)
	return must(t, evs, err)
}

// activeBook posts the given (id, quantity, discount) commitments in order at
// t0 over the default window and activates them at winStart.
func activeBook(t testing.TB, rows ...[3]string) *Book {
	t.Helper()
	b := newBook(t)
	for _, r := range rows {
		var d int64
		if _, err := fmt.Sscan(r[2], &d); err != nil {
			t.Fatal(err)
		}
		post(t, b, spec(t, r[0], "prov-"+r[0], r[1], d), t0)
	}
	activate(t, b, winStart)
	return b
}

// of returns the events of type T in order.
func of[T events.Event](all []events.Event) []T {
	var out []T
	for _, e := range all {
		if v, ok := e.(T); ok {
			out = append(out, v)
		}
	}
	return out
}

func names(all []events.Event) []string {
	out := make([]string, len(all))
	for i, e := range all {
		out[i] = e.Name()
	}
	return out
}

func wantNames(t testing.TB, all []events.Event, want ...string) {
	t.Helper()
	got := strings.Join(names(all), ",")
	if got != strings.Join(want, ",") {
		t.Fatalf("events = [%s], want [%s]", got, strings.Join(want, ","))
	}
}

func wantErr(t testing.TB, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want errors.Is %v", err, target)
	}
}

func wantQty(t testing.TB, got shared.Quantity, want string) {
	t.Helper()
	if !got.Equal(qty(t, want)) {
		t.Fatalf("quantity = %s, want %s", got, want)
	}
}

func checkMeta(t testing.TB, e events.Event, at time.Time) {
	t.Helper()
	if e.AggregateID() != mustAsset(t).String() {
		t.Errorf("%s AggregateID = %q, want asset %q", e.Name(), e.AggregateID(), mustAsset(t))
	}
	if !e.OccurredAt().Equal(at.UTC()) {
		t.Errorf("%s OccurredAt = %v, want %v", e.Name(), e.OccurredAt(), at.UTC())
	}
	if e.EventID() == "" {
		t.Errorf("%s has empty EventID", e.Name())
	}
}

// sig renders the load-bearing fields of an event for determinism comparisons.
func sig(e events.Event) string {
	base := fmt.Sprintf("%s|%s|%s|%s", e.Name(), e.EventID(), e.AggregateID(), e.OccurredAt().Format(time.RFC3339Nano))
	switch v := e.(type) {
	case events.CapacityReserved:
		s := base + "|" + v.Quantity.String() + "|" + fmt.Sprint(v.AverageDiscount.Value()) + "|" + v.ExpiresAt.String()
		for _, sl := range v.Slices {
			s += "|" + sl.ReservationID.String() + "," + sl.CommitmentID.String() + "," + sl.Quantity.String()
		}
		return s
	case events.ReservationReleased:
		return base + "|" + v.ReservationID.String() + "|" + v.Quantity.String() + "|" + string(v.Reason)
	case events.ReservationConsumed:
		return base + "|" + v.ReservationID.String() + "|" + v.Quantity.String()
	case events.CommitmentExpired:
		return base + "|" + v.CommitmentID.String() + "|" + v.ConsumedQuantity.String() + "|" + v.ExpiredQuantity.String()
	case events.CapacityExhausted:
		return base + "|" + v.Requested.String() + "|" + v.Reserved.String()
	}
	return base
}

func sigs(all []events.Event) []string {
	out := make([]string, len(all))
	for i, e := range all {
		out[i] = sig(e)
	}
	return out
}

// firstSlice returns the single slice of the CapacityReserved in evs.
func firstSlice(t testing.TB, evs []events.Event) events.ReservationSlice {
	t.Helper()
	r := of[events.CapacityReserved](evs)
	if len(r) != 1 || len(r[0].Slices) < 1 {
		t.Fatalf("want one CapacityReserved with slices, got %v", names(evs))
	}
	return r[0].Slices[0]
}

func testAsset() shared.AssetID {
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc")
	if err != nil {
		panic(err)
	}
	return a
}

func mustPrice(s string) shared.Price {
	p, err := shared.ParsePrice(s)
	if err != nil {
		panic(err)
	}
	return p
}

// as returns evs[i] asserted to type T, failing the test instead of panicking.
func as[T events.Event](t testing.TB, evs []events.Event, i int) T {
	t.Helper()
	var zero T
	if i < 0 || i >= len(evs) {
		t.Fatalf("event index %d out of range (%d events)", i, len(evs))
		return zero
	}
	v, ok := evs[i].(T)
	if !ok {
		t.Fatalf("event %d is %T, want %T", i, evs[i], zero)
		return zero
	}
	return v
}
