package liquidation_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

var (
	// t0 is a Saturday 12:00 UTC, so the market is Closed.
	t0 = time.Date(2025, 6, 7, 12, 0, 0, 0, time.UTC)

	closed    = shared.MarketPhaseClosed
	reopening = shared.MarketPhaseReopening
	open      = shared.MarketPhaseOpen
)

// guard turns a panic (the stubs panic "unimplemented") into a test failure, so one
// unimplemented method does not abort the whole package run.
func guard(t *testing.T) {
	if r := recover(); r != nil {
		t.Fatalf("panic: %v", r)
	}
}

// idGen is a deterministic IDSource.
type idGen struct{ n int }

func (g *idGen) New() string { g.n++; return fmt.Sprintf("gen-%03d", g.n) }

func mustAsset(t testing.TB) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc0000000000000000000000000000000000001")
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func qty(t testing.TB, s string) shared.Quantity {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatalf("quantity %q: %v", s, err)
	}
	return q
}

func px(t testing.TB, s string) shared.Price {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatalf("price %q: %v", s, err)
	}
	return p
}

func usd(t testing.TB, s string) shared.Money {
	t.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		t.Fatalf("money %q: %v", s, err)
	}
	return m
}

func bp(t testing.TB, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func seq(t testing.TB, v uint64) shared.Sequence {
	t.Helper()
	s, err := shared.NewSequence(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func params(t testing.TB, id string, sq uint64, q string) liquidation.NewRequestParams {
	t.Helper()
	return liquidation.NewRequestParams{
		ID:                 shared.RequestID(id),
		Venue:              "venue-1",
		Position:           "0xb0b0000000000000000000000000000000000001",
		Asset:              mustAsset(t),
		Quantity:           qty(t, q),
		MaxDiscount:        bp(t, 1500),
		EligibleAt:         t0,
		Sequence:           seq(t, sq),
		HealthFactor:       bp(t, 9500),
		EstimatedShortfall: usd(t, "100"),
		Phase:              closed,
	}
}

func newReq(t testing.TB, id string, sq uint64, q string) (*liquidation.Request, *idGen) {
	t.Helper()
	ids := &idGen{}
	r, _, err := liquidation.NewRequest(params(t, id, sq, q), ids, t0)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	return r, ids
}

func slice(t testing.TB, id, commitment string, q string, disc int64) events.ReservationSlice {
	t.Helper()
	return events.ReservationSlice{
		ReservationID: shared.ReservationID(id),
		CommitmentID:  shared.CommitmentID(commitment),
		ProviderID:    "prov-" + shared.ProviderID(commitment),
		Quantity:      qty(t, q),
		Discount:      bp(t, disc),
	}
}

// reservedReq returns a Reserved request of quantity q (fully reserved by one slice).
func reservedReq(t testing.TB, id string, sq uint64, q string) (*liquidation.Request, *idGen) {
	t.Helper()
	r, ids := newReq(t, id, sq, q)
	child, _, err := r.Reserve([]events.ReservationSlice{slice(t, "res-"+id, "c1", q, 500)}, closed, t0)
	if err != nil || child != nil {
		t.Fatalf("Reserve: child=%v err=%v", child, err)
	}
	return r, ids
}

// queuedReq returns a Queued request.
func queuedReq(t testing.TB, id string, sq uint64, q string) (*liquidation.Request, *idGen) {
	t.Helper()
	r, ids := newReq(t, id, sq, q)
	if _, err := r.Queue(events.QueueReasonNoCapacity, closed, t0); err != nil {
		t.Fatalf("Queue: %v", err)
	}
	return r, ids
}

// inAuctionReq returns an InAuction request.
func inAuctionReq(t testing.TB, id string, sq uint64, q string) (*liquidation.Request, *idGen) {
	t.Helper()
	r, ids := queuedReq(t, id, sq, q)
	if _, err := r.EnterAuction("auc-1", t0); err != nil {
		t.Fatalf("EnterAuction: %v", err)
	}
	return r, ids
}

func commitLeg(t testing.TB, req, fill, q, price string) events.FillLeg {
	t.Helper()
	return events.FillLeg{
		FillID:        shared.FillID(fill),
		RequestID:     shared.RequestID(req),
		ProviderID:    "prov-1",
		CommitmentID:  "c1",
		ReservationID: shared.ReservationID("res-" + fill),
		Quantity:      qty(t, q),
		Price:         px(t, price),
	}
}

func auctionLeg(t testing.TB, req, fill, q, price string) events.FillLeg {
	t.Helper()
	return events.FillLeg{
		FillID:     shared.FillID(fill),
		RequestID:  shared.RequestID(req),
		ProviderID: "prov-2",
		BidID:      shared.BidID("bid-" + fill),
		Quantity:   qty(t, q),
		Price:      px(t, price),
	}
}

// decision builds a FillDecision at reference price 100, fresh, LTV 80%, large debt.
func decision(t testing.TB, auction shared.AuctionID, legs ...events.FillLeg) liquidation.FillDecision {
	t.Helper()
	return liquidation.FillDecision{
		Phase:          closed,
		Observation:    liquidation.PriceObservation{Price: px(t, "100"), ObservedAt: t0.Add(-10 * time.Second)},
		StalenessLimit: 60 * time.Second,
		Health:         liquidation.PositionHealth{LTVBasisPoints: 8000, Debt: usd(t, "100000")},
		AuctionID:      auction,
		Legs:           legs,
	}
}

// settlingReq returns a Settling request from a commitment fill: 6 @ 95 (fill-a) and 4 @ 90 (fill-b).
func settlingReq(t testing.TB, id string) (*liquidation.Request, *idGen) {
	t.Helper()
	r, ids := reservedReq(t, id, 1, "10")
	d := decision(t, "", commitLeg(t, id, "fill-a", "6", "95"), commitLeg(t, id, "fill-b", "4", "90"))
	if _, _, err := r.DecideFill(d, t0); err != nil || r.State() != shared.RequestStateSettling {
		t.Fatalf("DecideFill: state=%s err=%v", r.State(), err)
	}
	return r, ids
}

// settlingAuctionReq returns a Settling request from an auction fill of two legs, 6 and 4 @ 95.
func settlingAuctionReq(t testing.TB, id string) (*liquidation.Request, *idGen) {
	t.Helper()
	r, ids := inAuctionReq(t, id, 1, "10")
	d := decision(t, "auc-1", auctionLeg(t, id, "fill-a", "6", "95"), auctionLeg(t, id, "fill-b", "4", "95"))
	if _, _, err := r.DecideFill(d, t0); err != nil || r.State() != shared.RequestStateSettling {
		t.Fatalf("DecideFill: state=%s err=%v", r.State(), err)
	}
	return r, ids
}

func receipt(t testing.TB, fill, paid, bad string, at time.Time) liquidation.LegReceipt {
	t.Helper()
	return liquidation.LegReceipt{FillID: shared.FillID(fill), Amount: usd(t, paid), BadDebt: usd(t, bad), SettledAt: at}
}

func names(evs []events.Event) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = e.Name()
	}
	return out
}

// one returns the single event of type T in evs, failing when there are none or several.
func one[T events.Event](t testing.TB, evs []events.Event) T {
	t.Helper()
	var found []T
	for _, e := range evs {
		if v, ok := e.(T); ok {
			found = append(found, v)
		}
	}
	if len(found) != 1 {
		var zero T
		t.Fatalf("want exactly one %T, got %d in %v", zero, len(found), names(evs))
	}
	return found[0]
}

func has[T events.Event](evs []events.Event) bool {
	for _, e := range evs {
		if _, ok := e.(T); ok {
			return true
		}
	}
	return false
}

func wantNames(t testing.TB, evs []events.Event, want ...string) {
	t.Helper()
	got := names(evs)
	if len(got) != len(want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("events = %v, want %v", got, want)
		}
	}
}

func wantIs(t testing.TB, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("err = %v, want errors.Is %v", err, target)
	}
}

func wantState(t testing.TB, r *liquidation.Request, s shared.RequestState) {
	t.Helper()
	if r.State() != s {
		t.Fatalf("state = %s, want %s", r.State(), s)
	}
}

func wantQty(t testing.TB, got shared.Quantity, want string) {
	t.Helper()
	if !got.Equal(qty(t, want)) {
		t.Fatalf("quantity = %s, want %s", got, want)
	}
}

// checkMeta asserts every event carries the aggregate ID, the instant and a unique non-empty event ID.
func checkMeta(t testing.TB, evs []events.Event, aggregate string, at time.Time) {
	t.Helper()
	seen := map[string]bool{}
	for _, e := range evs {
		if e.AggregateID() != aggregate {
			t.Fatalf("%s aggregate id = %q, want %q", e.Name(), e.AggregateID(), aggregate)
		}
		if !e.OccurredAt().Equal(at) || e.OccurredAt().Location() != time.UTC {
			t.Fatalf("%s occurred at %v, want %v UTC", e.Name(), e.OccurredAt(), at)
		}
		if e.EventID() == "" || seen[e.EventID()] {
			t.Fatalf("%s event id %q empty or duplicate", e.Name(), e.EventID())
		}
		seen[e.EventID()] = true
	}
}

// mustEntry builds a queue entry.
func mustEntry(t testing.TB, id string, sq uint64, at time.Time, shortfall string) liquidation.QueueEntry {
	t.Helper()
	e, err := liquidation.NewQueueEntry(shared.RequestID(id), mustAsset(t), at, seq(t, sq), usd(t, shortfall), qty(t, "1"))
	if err != nil {
		t.Fatalf("NewQueueEntry: %v", err)
	}
	return e
}

func entryIDs(es []liquidation.QueueEntry) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.ID().String()
	}
	return out
}
