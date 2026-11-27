package staticfeed_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/pricefeed/staticfeed"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
	"github.com/EggsyOnCode/liqfacility/internal/ports/porttest"
)

var (
	ctx = context.Background()
	t0  = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
)

func asset(t testing.TB) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc")
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func price(t testing.TB, s string) shared.Price {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestD32_Contract_StaticFeedPassesTheSharedPriceFeedSuite(t *testing.T) {
	porttest.RunPriceFeedSuite(t, func(t *testing.T) porttest.PriceFeedHarness {
		f := staticfeed.New()
		return porttest.PriceFeedHarness{
			Feed: f,
			Seed: func(t *testing.T, a shared.AssetID, o ports.PriceObservation) {
				t.Helper()
				if err := f.Set(a, o); err != nil {
					t.Fatal(err)
				}
			},
		}
	})
}

func TestD32_StaticFeedSetReplacesTheObservation(t *testing.T) {
	defer porttest.Guard(t)
	f := staticfeed.New()
	for _, p := range []string{"400", "399.5"} {
		if err := f.Set(asset(t), ports.PriceObservation{Price: price(t, p), ObservedAt: t0, Source: "test"}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := f.Latest(ctx, asset(t))
	if err != nil || !got.Price.Equal(price(t, "399.5")) {
		t.Fatalf("Latest = %+v, %v, want 399.5", got, err)
	}
}

func TestD32_StaticFeedSetRejectsInvalidObservationsAndKeepsTheOldOne(t *testing.T) {
	defer porttest.Guard(t)
	f := staticfeed.New()
	good := ports.PriceObservation{Price: price(t, "400"), ObservedAt: t0, Source: "test"}
	if err := f.Set(asset(t), good); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]ports.PriceObservation{
		"unset price":      {ObservedAt: t0, Source: "test"},
		"zero observed-at": {Price: price(t, "1"), Source: "test"},
		"empty source":     {Price: price(t, "1"), ObservedAt: t0},
	} {
		if err := f.Set(asset(t), bad); err == nil || !isInvalid(err) {
			t.Errorf("%s: Set = %v, want ErrInvalidValue", name, err)
		}
	}
	if err := f.Set(shared.AssetID{}, good); err == nil || !isInvalid(err) {
		t.Errorf("invalid asset: Set = %v, want ErrInvalidValue", err)
	}
	got, err := f.Latest(ctx, asset(t))
	if err != nil || !got.Price.Equal(good.Price) {
		t.Fatalf("Latest = %+v, %v, want the original observation", got, err)
	}
}

func TestD32_StaticFeedNormalisesObservedAtToUTC(t *testing.T) {
	defer porttest.Guard(t)
	f := staticfeed.New()
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Set(asset(t), ports.PriceObservation{Price: price(t, "400"), ObservedAt: t0.In(ny), Source: "test"}); err != nil {
		t.Fatal(err)
	}
	got, err := f.Latest(ctx, asset(t))
	if err != nil || got.ObservedAt.Location() != time.UTC || !got.ObservedAt.Equal(t0) {
		t.Fatalf("Latest = %+v, %v, want the same instant in UTC", got, err)
	}
}

func isInvalid(err error) bool { return err != nil && errors.Is(err, shared.ErrInvalidValue) }
