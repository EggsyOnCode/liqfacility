package impact_test

import (
	"strconv"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

type tb interface {
	Helper()
	Fatal(args ...any)
	Fatalf(format string, args ...any)
}

func money(t tb, s string) shared.Money {
	t.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		t.Fatalf("ParseMoney(%q): %v", s, err)
	}
	return m
}

func price(t tb, s string) shared.Price {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatalf("ParsePrice(%q): %v", s, err)
	}
	return p
}

func qty(t tb, s string) shared.Quantity {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatalf("ParseQuantity(%q): %v", s, err)
	}
	return q
}

func bp(t tb, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatalf("NewBasisPoints(%d): %v", v, err)
	}
	return b
}

func mult(t tb, permille int64) impact.Multiplier {
	t.Helper()
	m, err := impact.NewMultiplier(permille)
	if err != nil {
		t.Fatalf("NewMultiplier(%d): %v", permille, err)
	}
	return m
}

func asset(t tb) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID("TSLA", "base", "0xabc")
	if err != nil {
		t.Fatal(err)
	}
	return a
}

var capturedAt = time.Date(2026, 11, 26, 23, 39, 4, 0, time.UTC)

// pt builds a measured point: sale in USD, impact and filled in bp. Tokens and
// proceeds are consistent with reference 100 for a fully filled sale.
func pt(t tb, sale string, impactBP, filledBP int64) ports.ImpactPoint {
	t.Helper()
	return ports.ImpactPoint{
		SaleSize:       money(t, sale),
		TokensSold:     qty(t, "1"),
		FilledFraction: bp(t, filledBP),
		Proceeds:       money(t, "1"),
		AveragePrice:   price(t, "100"),
		Impact:         bp(t, impactBP),
	}
}

// snap builds a snapshot at reference price 100.
func snap(t tb, points ...ports.ImpactPoint) ports.PoolSnapshot {
	t.Helper()
	return ports.PoolSnapshot{
		Asset:          asset(t),
		Source:         ports.ImpactSourceKrakenBook,
		CapturedAt:     capturedAt,
		ReferencePrice: price(t, "100"),
		Route:          "test",
		Points:         points,
	}
}

// curve is the three-point curve used by most tests:
// 50k -> 30bp, 250k -> 132bp, 1M -> 3077bp (TSLA Kraken shape), fully filled.
func curve(t tb) impact.Curve {
	t.Helper()
	c, err := impact.NewCurve(snap(t,
		pt(t, "50000", 30, 10000),
		pt(t, "250000", 132, 10000),
		pt(t, "1000000", 3077, 10000)))
	if err != nil {
		t.Fatalf("NewCurve: %v", err)
	}
	return c
}

func eval(t tb, c impact.Curve, sale string, permille int64) impact.Result {
	t.Helper()
	r, err := c.Evaluate(money(t, sale), mult(t, permille))
	if err != nil {
		t.Fatalf("Evaluate(%s, %d): %v", sale, permille, err)
	}
	return r
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
