package baselines_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const repoRoot = "../../.."

var (
	ws     = time.Date(2026, 2, 6, 21, 0, 0, 0, time.UTC)  // Friday close
	we     = time.Date(2026, 2, 9, 14, 30, 0, 0, time.UTC) // Monday open
	resume = time.Date(2026, 2, 9, 1, 0, 0, 0, time.UTC)   // Sunday 20:00 New York (EST)
	sat12  = time.Date(2026, 2, 7, 12, 0, 0, 0, time.UTC)
	sun12  = time.Date(2026, 2, 8, 12, 0, 0, 0, time.UTC)
)

func money(t testing.TB, s string) shared.Money {
	t.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		t.Fatalf("ParseMoney(%q): %v", s, err)
	}
	return m
}

func price(t testing.TB, s string) shared.Price {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatalf("ParsePrice(%q): %v", s, err)
	}
	return p
}

func qty(t testing.TB, s string) shared.Quantity {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatalf("ParseQuantity(%q): %v", s, err)
	}
	return q
}

func bp(t testing.TB, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatalf("NewBasisPoints(%d): %v", v, err)
	}
	return b
}

func mult(t testing.TB, permille int64) impact.Multiplier {
	t.Helper()
	m, err := impact.NewMultiplier(permille)
	if err != nil {
		t.Fatalf("NewMultiplier(%d): %v", permille, err)
	}
	return m
}

func pt(t testing.TB, sale string, impactBP int64) ports.ImpactPoint {
	t.Helper()
	return ports.ImpactPoint{
		SaleSize: money(t, sale), TokensSold: qty(t, "1"), FilledFraction: bp(t, 10000),
		Proceeds: money(t, "1"), AveragePrice: price(t, "100"), Impact: bp(t, impactBP),
	}
}

func mkCurve(t testing.TB, points ...ports.ImpactPoint) impact.Curve {
	t.Helper()
	a, err := shared.NewAssetID("TSLA", "base", "0xabc")
	if err != nil {
		t.Fatal(err)
	}
	c, err := impact.NewCurve(ports.PoolSnapshot{
		Asset: a, Source: ports.ImpactSourceKrakenBook, CapturedAt: ws, ReferencePrice: price(t, "100"), Route: "test", Points: points,
	})
	if err != nil {
		t.Fatalf("NewCurve: %v", err)
	}
	return c
}

// flatCurve has zero impact for every sale below one billion dollars.
func flatCurve(t testing.TB) impact.Curve { return mkCurve(t, pt(t, "1000000000", 0)) }

// stepCurve has zero impact below 2000 USD, 100bp from 2000 and 500bp from 1,000,000.
func stepCurve(t testing.TB) impact.Curve {
	return mkCurve(t, pt(t, "2000", 100), pt(t, "1000000", 500))
}

func cfgWith(t testing.TB, mut func(*baselines.Config)) baselines.Config {
	t.Helper()
	c := baselines.DefaultConfig()
	if mut != nil {
		mut(&c)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("test config invalid: %v", err)
	}
	return c
}

func pos(t testing.TB, id, q, debt string, lltv int64) baselines.Position {
	t.Helper()
	return baselines.Position{ID: id, Market: "m", Quantity: qty(t, q), Debt: money(t, debt), LLTV: bp(t, lltv)}
}

// s1 is the reference input: price 100 on Friday, 80 from Saturday 12:00Z, Monday open 80;
// one position of 80 tokens with debt 5000 and LLTV 75% (LTV 62.5% at 100, 78.1% at 80).
func s1(t testing.TB, c impact.Curve) baselines.Input {
	t.Helper()
	return baselines.Input{
		Name: "s1", Symbol: "TSLAx", WindowStart: ws, WindowEnd: we,
		FriClose: price(t, "100"), MonOpen: price(t, "80"),
		Path: []baselines.PricePoint{
			{At: ws, Price: price(t, "100")},
			{At: sat12, Price: price(t, "80")},
		},
		Positions: []baselines.Position{pos(t, "pos-1", "80", "5000", 7500)},
		Curve:     c,
	}
}

func sig(o baselines.Outcome) string {
	return fmt.Sprintf("%s|%s|%s|bad=%s|fills=%d|vol=%s|notional=%s|disc=%d|peak=%d|ltv=%d|loss=%s|pnl=%s|ttr=%s|unres=%d",
		o.Strategy, o.Multiplier, o.Unavailable, o.BadDebt, o.FillCount, o.FillVolume, o.FillNotional, o.AvgDiscountBP,
		o.PeakQueue, o.HighestLTVZeroBadDebtBP, o.BorrowerLoss, o.ProviderPnL, o.TimeToResolution, o.Unresolved)
}

func wantMoney(t *testing.T, label string, got shared.Money, want string) {
	t.Helper()
	if !got.Equal(money(t, want)) {
		t.Errorf("%s = %s, want %s", label, got, want)
	}
}

func wantQty(t *testing.T, label string, got shared.Quantity, want string) {
	t.Helper()
	if !got.Equal(qty(t, want)) {
		t.Errorf("%s = %s, want %s", label, got, want)
	}
}

type impactMultiplier = impact.Multiplier

func baselinesDefaultSweep(t testing.TB) []impact.Multiplier { return impact.DefaultSweep() }
