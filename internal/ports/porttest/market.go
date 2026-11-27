package porttest

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// PriceFeedHarness is a PriceFeed together with the adapter-specific way to give it data.
type PriceFeedHarness struct {
	Feed ports.PriceFeed
	// Seed makes obs the feed's latest observation of the asset as of the instant obs.ObservedAt: a static feed
	// stores it, a replay feed loads it and moves its clock there. Successive Seeds of one asset have ascending
	// ObservedAt.
	Seed func(t *testing.T, asset shared.AssetID, obs ports.PriceObservation)
}

// PriceFeedFactory builds a fresh, empty feed.
type PriceFeedFactory func(t *testing.T) PriceFeedHarness

func obs(t testing.TB, p string, at time.Time, source string) ports.PriceObservation {
	t.Helper()
	return ports.PriceObservation{Price: price(t, p), ObservedAt: at, Source: source}
}

func sameObs(a, b ports.PriceObservation) bool {
	return a.Price.IsValid() && a.Price.Equal(b.Price) && a.ObservedAt.Equal(b.ObservedAt) && a.Source == b.Source
}

// RunPriceFeedSuite runs the ports.PriceFeed contract (D-32, NFR-02): the latest observation with price, observed-at
// instant and source, ErrNotFound for an asset without a price, no dependence on the wall clock.
func RunPriceFeedSuite(t *testing.T, f PriceFeedFactory) {
	t.Helper()
	a, b := asset(t, "TSLAx"), asset(t, "NVDAx")
	const src = "perp-reconstructed reference"

	sub(t, "LatestOfUnknownAssetIsNotFound", func(t *testing.T) {
		h := f(t)
		_, err := h.Feed.Latest(ctx, a)
		wantErr(t, err, shared.ErrNotFound)
	})
	sub(t, "LatestReturnsPriceObservedAtAndSource", func(t *testing.T) {
		h := f(t)
		want := obs(t, "401.25", t0, src)
		h.Seed(t, a, want)
		got, err := h.Feed.Latest(ctx, a)
		noErr(t, err)
		if !sameObs(got, want) {
			t.Fatalf("Latest = %+v, want %+v", got, want)
		}
		if got.ObservedAt.Location() != time.UTC {
			t.Fatalf("ObservedAt is not UTC: %v", got.ObservedAt.Location())
		}
	})
	sub(t, "LatestFollowsTheFeedNotTheWallClock", func(t *testing.T) {
		h := f(t)
		old := obs(t, "400", t0, src)
		newer := obs(t, "395.5", t0.Add(15*time.Minute), src)
		h.Seed(t, a, old)
		h.Seed(t, a, newer)
		got, err := h.Feed.Latest(ctx, a)
		noErr(t, err)
		if !sameObs(got, newer) {
			t.Fatalf("Latest = %+v, want the newer %+v", got, newer)
		}
	})
	sub(t, "AssetsAreIndependent", func(t *testing.T) {
		h := f(t)
		pa, pb := obs(t, "400", t0, src), obs(t, "180.5", t0.Add(time.Minute), "other source")
		h.Seed(t, a, pa)
		h.Seed(t, b, pb)
		gotA, err := h.Feed.Latest(ctx, a)
		noErr(t, err)
		gotB, err := h.Feed.Latest(ctx, b)
		noErr(t, err)
		if !sameObs(gotA, pa) || !sameObs(gotB, pb) {
			t.Fatalf("Latest = %+v and %+v, want %+v and %+v", gotA, gotB, pa, pb)
		}
		_, err = h.Feed.Latest(ctx, asset(t, "METAx"))
		wantErr(t, err, shared.ErrNotFound)
	})
	sub(t, "RepeatedReadsAreIdentical", func(t *testing.T) {
		h := f(t)
		h.Seed(t, a, obs(t, "400.123456", t0, src))
		first, err := h.Feed.Latest(ctx, a)
		noErr(t, err)
		for i := 0; i < 3; i++ {
			again, err := h.Feed.Latest(ctx, a)
			noErr(t, err)
			if !sameObs(again, first) {
				t.Fatalf("read %d differs: %+v vs %+v", i, again, first)
			}
		}
	})
}

// OpensHarness is an OpeningPrints adapter together with the adapter-specific way to give it data.
type OpensHarness struct {
	Opens ports.OpeningPrints
	// Seed records the official opening price of the asset for the session starting at session (09:30 New York).
	Seed func(t *testing.T, asset shared.AssetID, session time.Time, p shared.Price)
}

// OpensFactory builds a fresh, empty adapter.
type OpensFactory func(t *testing.T) OpensHarness

// RunOpeningPrintsSuite runs the ports.OpeningPrints contract (D-20): the print of the session, ErrNotFound otherwise,
// across the winter and summer UTC offsets of the 09:30 New York open.
func RunOpeningPrintsSuite(t *testing.T, f OpensFactory) {
	t.Helper()
	a, b := asset(t, "TSLAx"), asset(t, "NVDAx")
	winter := time.Date(2026, 1, 12, 14, 30, 0, 0, time.UTC) // 09:30 EST
	summer := time.Date(2025, 8, 19, 13, 30, 0, 0, time.UTC) // 09:30 EDT

	sub(t, "OpeningPriceOfUnknownAssetOrSessionIsNotFound", func(t *testing.T) {
		h := f(t)
		_, err := h.Opens.OpeningPrice(ctx, a, winter)
		wantErr(t, err, shared.ErrNotFound)
		h.Seed(t, a, winter, price(t, "441.225"))
		_, err = h.Opens.OpeningPrice(ctx, a, winter.AddDate(0, 0, 1))
		wantErr(t, err, shared.ErrNotFound)
		_, err = h.Opens.OpeningPrice(ctx, b, winter)
		wantErr(t, err, shared.ErrNotFound)
	})
	sub(t, "OpeningPriceReturnsTheSeededPrintInWinterAndSummerTime", func(t *testing.T) {
		h := f(t)
		h.Seed(t, a, winter, price(t, "441.225"))
		h.Seed(t, a, summer, price(t, "335.79"))
		for _, c := range []struct {
			at   time.Time
			want string
		}{{winter, "441.225"}, {summer, "335.79"}} {
			got, err := h.Opens.OpeningPrice(ctx, a, c.at)
			noErr(t, err)
			if !got.IsValid() || !got.Equal(price(t, c.want)) {
				t.Fatalf("OpeningPrice(%v) = %s, want %s", c.at, got, c.want)
			}
		}
	})
	sub(t, "AssetsAndSessionsAreIndependent", func(t *testing.T) {
		h := f(t)
		h.Seed(t, a, winter, price(t, "441.225"))
		h.Seed(t, b, winter, price(t, "183.22"))
		gotA, err := h.Opens.OpeningPrice(ctx, a, winter)
		noErr(t, err)
		gotB, err := h.Opens.OpeningPrice(ctx, b, winter)
		noErr(t, err)
		if !gotA.Equal(price(t, "441.225")) || !gotB.Equal(price(t, "183.22")) {
			t.Fatalf("prints %s and %s", gotA, gotB)
		}
	})
	sub(t, "SessionIsIdentifiedByTheInstantNotTheLocation", func(t *testing.T) {
		h := f(t)
		h.Seed(t, a, winter, price(t, "441.225"))
		ny, err := time.LoadLocation("America/New_York")
		noErr(t, err)
		got, err := h.Opens.OpeningPrice(ctx, a, winter.In(ny))
		noErr(t, err)
		if !got.Equal(price(t, "441.225")) {
			t.Fatalf("print %s", got)
		}
	})
}
