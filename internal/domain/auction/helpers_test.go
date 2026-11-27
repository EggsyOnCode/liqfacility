package auction

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Fixed instants and config. The auction opens at t0 and collects for 15 minutes.
var (
	t0     = time.Date(2026, 3, 8, 20, 0, 0, 0, time.UTC)
	cfg    = Config{Duration: 15 * time.Minute, IndicativeInterval: 30 * time.Second}
	cutoff = t0.Add(15 * time.Minute)
)

const aucID = "auc-1"

func testAsset() shared.AssetID {
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc")
	if err != nil {
		panic(err)
	}
	return a
}

func px(tb testing.TB, s string) shared.Price {
	tb.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		tb.Fatal(err)
	}
	return p
}

func qty(tb testing.TB, s string) shared.Quantity {
	tb.Helper()
	v, err := shared.ParseQuantity(s)
	if err != nil {
		tb.Fatal(err)
	}
	return v
}

func usd(tb testing.TB, s string) shared.Money {
	tb.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		tb.Fatal(err)
	}
	return m
}

func bps(tb testing.TB, v int64) shared.BasisPoints {
	tb.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		tb.Fatal(err)
	}
	return b
}

func rid(s string) shared.RequestID  { return shared.RequestID(s) }
func bidID(s string) shared.BidID    { return shared.BidID(s) }
func pid(s string) shared.ProviderID { return shared.ProviderID(s) }

// ord builds a queue entry: request id, quantity, maximum discount in basis points.
func ord(tb testing.TB, id, quantity string, maxDiscount int64) QueuedOrder {
	tb.Helper()
	return QueuedOrder{RequestID: rid(id), Quantity: qty(tb, quantity), MaxDiscount: bps(tb, maxDiscount)}
}

func newAuc(tb testing.TB) *Auction {
	tb.Helper()
	a, err := New(shared.AuctionID(aucID), testAsset(), cfg)
	if err != nil {
		tb.Fatalf("New: %v", err)
	}
	return a
}

// openAuc builds an auction and opens it at t0 with the given reference price and queue.
func openAuc(tb testing.TB, ref string, orders ...QueuedOrder) *Auction {
	tb.Helper()
	a := newAuc(tb)
	if _, err := a.Open(t0, px(tb, ref), orders); err != nil {
		tb.Fatalf("Open: %v", err)
	}
	return a
}

var ample = func() shared.Money { m, _ := shared.ParseMoney("1000000000"); return m }()

// bidSpecOf builds a BidSpec.
func bidSpecOf(tb testing.TB, id, provider, limit, quantity string) BidSpec {
	tb.Helper()
	return BidSpec{ID: bidID(id), Provider: pid(provider), LimitPrice: px(tb, limit), Quantity: qty(tb, quantity)}
}

// place places a bid backed by ample escrow and fails the test on error.
func place(tb testing.TB, a *Auction, id, provider, limit, quantity string, at time.Time) []events.Event {
	tb.Helper()
	evs, err := a.PlaceBid(bidSpecOf(tb, id, provider, limit, quantity), ample, at)
	if err != nil {
		tb.Fatalf("PlaceBid %s: %v", id, err)
	}
	return evs
}

// clearOnly clears at the cutoff and returns the single AuctionCleared payload.
func clearOnly(tb testing.TB, a *Auction) events.AuctionCleared {
	tb.Helper()
	evs, err := a.Clear(cutoff)
	if err != nil {
		tb.Fatalf("Clear: %v", err)
	}
	wantNames(tb, evs, events.NameAuctionCleared)
	c, ok := evs[0].(events.AuctionCleared)
	if !ok {
		tb.Fatalf("evs[0] is %T, want events.AuctionCleared", evs[0])
	}
	return c
}

func names(all []events.Event) []string {
	out := make([]string, len(all))
	for i, e := range all {
		out[i] = e.Name()
	}
	return out
}

func wantNames(tb testing.TB, all []events.Event, want ...string) {
	tb.Helper()
	got := strings.Join(names(all), ",")
	if got != strings.Join(want, ",") {
		tb.Fatalf("events = [%s], want [%s]", got, strings.Join(want, ","))
	}
}

func wantErr(tb testing.TB, err, sentinel error) {
	tb.Helper()
	if err == nil {
		tb.Fatalf("want error wrapping %v, got nil", sentinel)
	}
	if !errors.Is(err, sentinel) {
		tb.Fatalf("error %v does not wrap %v", err, sentinel)
	}
}

// trim removes the trailing zeros of a fixed-point rendering ("4.000000000000000000" -> "4").
func trim(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

// leg renders a fill leg as "request<-bid:quantity@price".
func leg(f events.FillLeg) string {
	return fmt.Sprintf("%s<-%s:%s@%s", f.RequestID, f.BidID, trim(f.Quantity.String()), trim(f.Price.String()))
}

func legs(fs []events.FillLeg) []string {
	out := make([]string, len(fs))
	for i, f := range fs {
		out[i] = leg(f)
	}
	return out
}

// sell renders a sell order as "request:quantity@floor".
func sell(o events.SellOrder) string {
	return fmt.Sprintf("%s:%s@%s", o.RequestID, trim(o.Quantity.String()), trim(o.Floor.String()))
}

func sells(os []events.SellOrder) []string {
	out := make([]string, len(os))
	for i, o := range os {
		out[i] = sell(o)
	}
	return out
}

func wantList(tb testing.TB, what string, got, want []string) {
	tb.Helper()
	if strings.Join(got, " | ") != strings.Join(want, " | ") {
		tb.Fatalf("%s = [%s], want [%s]", what, strings.Join(got, " | "), strings.Join(want, " | "))
	}
}

// bidOutcomes renders the per-bid outcomes as "bid:filled/quantity".
func bidOutcomes(bs []events.BidOutcome) []string {
	out := make([]string, len(bs))
	for i, b := range bs {
		out[i] = fmt.Sprintf("%s:%s/%s", b.BidID, trim(b.FilledQuantity.String()), trim(b.Quantity.String()))
	}
	return out
}

// describe renders everything observable about a sequence of events, for determinism checks.
func describe(evs []events.Event) string {
	var sb strings.Builder
	for _, e := range evs {
		fmt.Fprintf(&sb, "%s|%s|%s|%s;", e.Name(), e.EventID(), e.AggregateID(), e.OccurredAt().Format(time.RFC3339Nano))
		switch v := e.(type) {
		case events.AuctionOpened:
			fmt.Fprintf(&sb, "ref=%s until=%s orders=%v;", v.ReferencePrice, v.CollectUntil.Format(time.RFC3339Nano), sells(v.Orders))
		case events.BidPlaced:
			fmt.Fprintf(&sb, "bid=%s %s %s %s;", v.BidID, v.ProviderID, v.LimitPrice, v.Quantity)
		case events.AuctionCleared:
			fmt.Fprintf(&sb, "out=%s px=%s exec=%s", v.Outcome, v.ClearingPrice, v.ExecutedQuantity)
			for _, f := range v.Fills {
				fmt.Fprintf(&sb, " fill[%s %s %s]", f.FillID, f.ProviderID, leg(f))
			}
			fmt.Fprintf(&sb, " unfilled=%v bids=%v;", sells(v.Unfilled), bidOutcomes(v.Bids))
		}
	}
	return sb.String()
}
