package main

import (
	"context"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	httpadapter "github.com/EggsyOnCode/liqfacility/internal/adapters/http"
	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func scrape(t *testing.T, m *httpadapter.Metrics) string {
	t.Helper()
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest(nethttp.MethodGet, "/metrics", nil))
	b, _ := io.ReadAll(rec.Body)
	return string(b)
}

// seriesValue returns the value text of the first sample line with the prefix.
func seriesValue(body, prefix string) (string, bool) {
	for _, l := range strings.Split(body, "\n") {
		if strings.HasPrefix(l, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(l, prefix)), true
		}
	}
	return "", false
}

func TestNFR_10_BusinessSeriesAreFedFromTheCompositionRoot(t *testing.T) {
	clock := fakeclock.New(time.Date(2026, 2, 6, 15, 0, 0, 0, time.UTC))
	cfg := testConfig(t)
	s, err := compose(cfg, clock)
	if err != nil {
		t.Fatal(err)
	}
	m := httpadapter.NewMetrics()
	feedMetrics(s, m, configAssets(cfg))
	ctx := context.Background()
	tsla, _ := shared.NewAssetID("TSLAx", "base", "0xtsla")
	tslaLabel := `{asset="` + tsla.String() + `"} `

	body := scrape(t, m)
	if v, ok := seriesValue(body, "liq_available_capacity"+tslaLabel); !ok || v != "0" {
		t.Fatalf("available capacity before any commitment = %q, %v", v, ok)
	}

	price, _ := shared.ParsePrice("100")
	setPrice := func() {
		if err := s.Prices.Set(tsla, ports.PriceObservation{Price: price, ObservedAt: clock.Now(), Source: "test"}); err != nil {
			t.Fatal(err)
		}
	}
	setPrice()
	p, err := s.Facility.Capacity.RegisterProvider(ctx, app.RegisterProvider{IdempotencyKey: "r", DisplayName: "Alpha", SettlementAddress: "0xA"})
	if err != nil {
		t.Fatal(err)
	}
	amount, _ := shared.ParseMoney("100000")
	if err := s.Facility.Escrow.Deposit(ctx, app.Deposit{IdempotencyKey: "d", ProviderID: p, Amount: amount}); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 2, 6, 21, 0, 0, 0, time.UTC)
	end := time.Date(2026, 2, 9, 14, 30, 0, 0, time.UTC)
	w, _ := shared.NewCapacityWindow(start, end, 72*time.Hour)
	qty, _ := shared.ParseQuantity("10")
	disc, _ := shared.NewBasisPoints(300)
	fee, _ := shared.NewBasisPoints(10)
	if _, err := s.Facility.Capacity.PostCommitment(ctx, app.PostCommitment{IdempotencyKey: "c", ProviderID: p, Asset: tsla, Window: w, Quantity: qty, Discount: disc, Fee: fee}); err != nil {
		t.Fatal(err)
	}
	clock.Set(start)
	setPrice()
	if err := s.Facility.Scheduler.Tick(ctx, clock.Now()); err != nil {
		t.Fatal(err)
	}
	body = scrape(t, m)
	if v, _ := seriesValue(body, "liq_available_capacity"+tslaLabel); v != "10" {
		t.Fatalf("available capacity after activation = %q, want 10", v)
	}

	venue := shared.VenueID("venue-1")
	pos := shared.PositionID("0x" + strings.Repeat("ab", 20))
	coll, _ := shared.ParseQuantity("10")
	debt, _ := shared.ParseMoney("900")
	lltv, _ := shared.NewBasisPoints(8000)
	if err := s.Venue.OpenPosition(venue, pos, tsla, coll, debt, lltv); err != nil {
		t.Fatal(err)
	}
	if err := s.Ledger.OpenPosition(venue, pos, tsla, coll, debt); err != nil {
		t.Fatal(err)
	}
	s.Ledger.SetOraclePrice(tsla, price)
	sell, _ := shared.ParseQuantity("4")
	maxDisc, _ := shared.NewBasisPoints(500)
	hf, _ := shared.NewBasisPoints(8888)
	if _, err := s.Facility.Liquidation.Submit(ctx, app.SubmitLiquidation{
		IdempotencyKey: "s", VenueID: venue, PositionID: pos, Asset: tsla, Quantity: sell,
		MaxDiscount: maxDisc, EligibleAt: clock.Now(), HealthFactor: hf, EstimatedShortfall: shared.ZeroMoney(),
	}); err != nil {
		t.Fatalf("submit: %v", err)
	}
	for i := 0; i < 3; i++ { // settlement runs on the ticks that follow the decision
		clock.Set(clock.Now().Add(time.Minute))
		setPrice()
		if err := s.Facility.Scheduler.Tick(ctx, clock.Now()); err != nil {
			t.Fatal(err)
		}
	}
	body = scrape(t, m)
	if v, ok := seriesValue(body, "liq_fills_total"+tslaLabel); !ok || v == "0" {
		t.Fatalf("liq_fills_total = %q, %v after a fill\n%s", v, ok, body)
	}
	if v, _ := seriesValue(body, "liq_available_capacity"+tslaLabel); v != "6" {
		t.Fatalf("available capacity after the fill = %q, want 6", v)
	}
	if _, ok := seriesValue(body, "liq_queue_depth"+tslaLabel); !ok {
		t.Fatalf("liq_queue_depth is not exported\n%s", body)
	}
}
