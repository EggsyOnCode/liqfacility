package pooldepth_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/pooldepth"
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

func asset(t tb, symbol, chain, addr string) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID(symbol, chain, addr)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func utc(s string) time.Time {
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return v.UTC()
}

func newDepth(t *testing.T, src ports.ImpactSource, content string) *pooldepth.FileDepth {
	t.Helper()
	d, err := pooldepth.NewFileDepth(src, strings.NewReader(content))
	if err != nil {
		t.Fatalf("NewFileDepth: %v", err)
	}
	return d
}

// render prints every field of a snapshot for equality checks.
func render(s ports.PoolSnapshot) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%v|%s|%s|%s|%s", s.Asset, s.Source, s.CapturedAt.UTC().Format(time.RFC3339Nano), s.ReferencePrice, s.Route)
	for _, p := range s.Points {
		fmt.Fprintf(&b, "|%s,%s,%d,%s,%s,%d", p.SaleSize, p.TokensSold, p.FilledFraction.Value(), p.Proceeds, p.AveragePrice, p.Impact.Value())
	}
	return b.String()
}
