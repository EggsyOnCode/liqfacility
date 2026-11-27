package impact_test

import (
	"errors"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func lvl(t tb, p, v string) impact.Level { return impact.Level{Price: price(t, p), Volume: qty(t, v)} }

// book: bids 100x1, 99x2, 98x10; asks 101x5. Mid is 100.5.
func book(t tb) impact.Book {
	b, err := impact.NewBook(capturedAt,
		[]impact.Level{lvl(t, "100", "1"), lvl(t, "99", "2"), lvl(t, "98", "10")},
		[]impact.Level{lvl(t, "101", "5")})
	if err != nil {
		t.Fatalf("NewBook: %v", err)
	}
	return b
}

func TestFR_BL_05_BookAccessorsAndMid(t *testing.T) {
	b := book(t)
	if !b.CapturedAt().Equal(capturedAt) {
		t.Errorf("capturedAt = %v", b.CapturedAt())
	}
	if len(b.Bids()) != 3 || len(b.Asks()) != 1 || !b.Bids()[0].Price.Equal(price(t, "100")) {
		t.Errorf("levels = %v / %v", b.Bids(), b.Asks())
	}
	mid, err := b.Mid()
	if err != nil || !mid.Equal(price(t, "100.5")) {
		t.Errorf("mid = %v, %v; want 100.5", mid, err)
	}
}

func TestFR_BL_05_MidRoundsDown(t *testing.T) {
	b, err := impact.NewBook(capturedAt, []impact.Level{lvl(t, "100.000001", "1")}, []impact.Level{lvl(t, "100.000004", "1")})
	if err != nil {
		t.Fatal(err)
	}
	mid, err := b.Mid()
	if err != nil || !mid.Equal(price(t, "100.000002")) { // (100.000001+100.000004)/2 = 100.0000025
		t.Fatalf("mid = %v, %v; want 100.000002", mid, err)
	}
}

func TestFR_BL_05_MidNeedsAsks(t *testing.T) {
	b, err := impact.NewBook(capturedAt, []impact.Level{lvl(t, "100", "1")}, nil)
	if err != nil {
		t.Fatalf("a book without asks is valid: %v", err)
	}
	if _, err := b.Mid(); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("Mid err = %v, want ErrInvalidValue", err)
	}
}

func TestFR_BL_05_NewBookRejects(t *testing.T) {
	good := func() ([]impact.Level, []impact.Level) {
		return []impact.Level{lvl(t, "100", "1"), lvl(t, "99", "2")}, []impact.Level{lvl(t, "101", "5"), lvl(t, "102", "1")}
	}
	cases := map[string]func(b, a []impact.Level) ([]impact.Level, []impact.Level){
		"no bids":         func(b, a []impact.Level) ([]impact.Level, []impact.Level) { return nil, a },
		"bids ascending":  func(b, a []impact.Level) ([]impact.Level, []impact.Level) { b[0], b[1] = b[1], b[0]; return b, a },
		"bids duplicate":  func(b, a []impact.Level) ([]impact.Level, []impact.Level) { b[1].Price = b[0].Price; return b, a },
		"asks descending": func(b, a []impact.Level) ([]impact.Level, []impact.Level) { a[0], a[1] = a[1], a[0]; return b, a },
		"crossed":         func(b, a []impact.Level) ([]impact.Level, []impact.Level) { a[0].Price = price(t, "100"); return b, a },
		"zero bid volume": func(b, a []impact.Level) ([]impact.Level, []impact.Level) { b[0].Volume = qty(t, "0"); return b, a },
		"zero ask volume": func(b, a []impact.Level) ([]impact.Level, []impact.Level) { a[1].Volume = qty(t, "0"); return b, a },
		"unset bid price": func(b, a []impact.Level) ([]impact.Level, []impact.Level) { b[1].Price = shared.Price{}; return b, a },
		"unset bid volume": func(b, a []impact.Level) ([]impact.Level, []impact.Level) {
			b[1].Volume = shared.Quantity{}
			return b, a
		},
	}
	for name, mutate := range cases {
		b, a := good()
		b, a = mutate(b, a)
		if _, err := impact.NewBook(capturedAt, b, a); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
}

func TestFR_BL_05_BookCopiesLevels(t *testing.T) {
	bids := []impact.Level{lvl(t, "100", "1"), lvl(t, "99", "2")}
	b, err := impact.NewBook(capturedAt, bids, nil)
	if err != nil {
		t.Fatal(err)
	}
	bids[0].Volume = qty(t, "999")
	got := b.Bids()
	got[1].Volume = qty(t, "888")
	if !b.Bids()[0].Volume.Equal(qty(t, "1")) || !b.Bids()[1].Volume.Equal(qty(t, "2")) {
		t.Fatal("book levels must be copied in and out")
	}
}

func TestFR_BL_05_WalkSellSmallSaleStaysInTopLevels(t *testing.T) {
	// $150 at reference 100: 1.5 tokens = 1@100 + 0.5@99 = 149.5; avg 99.666666; impact 33.33bp.
	p, err := book(t).WalkSell(price(t, "100"), money(t, "150"))
	if err != nil {
		t.Fatal(err)
	}
	if !p.SaleSize.Equal(money(t, "150")) || !p.TokensSold.Equal(qty(t, "1.5")) || !p.Proceeds.Equal(money(t, "149.5")) {
		t.Errorf("sale %v tokens %v proceeds %v", p.SaleSize, p.TokensSold, p.Proceeds)
	}
	if !p.AveragePrice.Equal(price(t, "99.666666")) {
		t.Errorf("avg = %v, want 99.666666", p.AveragePrice)
	}
	if p.Impact.Value() != 33 || p.FilledFraction.Value() != 10000 {
		t.Errorf("impact %d filled %d, want 33 / 10000", p.Impact.Value(), p.FilledFraction.Value())
	}
}

func TestFR_BL_05_WalkSellDeepSale(t *testing.T) {
	// $1000 at 100: 10 tokens = 1@100 + 2@99 + 7@98 = 984; avg 98.4; 160bp.
	p, err := book(t).WalkSell(price(t, "100"), money(t, "1000"))
	if err != nil {
		t.Fatal(err)
	}
	if !p.Proceeds.Equal(money(t, "984")) || !p.AveragePrice.Equal(price(t, "98.4")) || p.Impact.Value() != 160 || p.FilledFraction.Value() != 10000 {
		t.Errorf("%+v", p)
	}
}

func TestFR_BL_05_WalkSellExhaustsBook(t *testing.T) {
	// $10000 at 100: 100 tokens intended, 13 available: 100+198+980 = 1278.
	p, err := book(t).WalkSell(price(t, "100"), money(t, "10000"))
	if err != nil {
		t.Fatal(err)
	}
	if !p.TokensSold.Equal(qty(t, "13")) || !p.Proceeds.Equal(money(t, "1278")) {
		t.Errorf("tokens %v proceeds %v, want 13 / 1278", p.TokensSold, p.Proceeds)
	}
	if !p.AveragePrice.Equal(price(t, "98.307692")) { // 1278/13 = 98.30769230..
		t.Errorf("avg = %v, want 98.307692", p.AveragePrice)
	}
	// impact is over the filled part: (1300-1278)/1300 = 169.23bp
	if p.Impact.Value() != 169 || p.FilledFraction.Value() != 1300 {
		t.Errorf("impact %d filled %d, want 169 / 1300", p.Impact.Value(), p.FilledFraction.Value())
	}
}

func TestFR_BL_05_WalkSellAboveReferenceClampsImpactToZero(t *testing.T) {
	// Reference far below the best bid: every token sells above reference.
	p, err := book(t).WalkSell(price(t, "50"), money(t, "50"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Impact.Value() != 0 || p.FilledFraction.Value() != 10000 {
		t.Errorf("impact %d filled %d, want 0 / 10000", p.Impact.Value(), p.FilledFraction.Value())
	}
}

func TestFR_BL_05_WalkSellRejectsBadInputs(t *testing.T) {
	b := book(t)
	for name, tc := range map[string]struct {
		ref  shared.Price
		sale shared.Money
	}{
		"unset reference": {shared.Price{}, money(t, "100")},
		"zero sale":       {price(t, "100"), money(t, "0")},
		"negative sale":   {price(t, "100"), money(t, "-5")},
		"unset sale":      {price(t, "100"), shared.Money{}},
		"below one unit":  {price(t, "10000000000000"), money(t, "0.000001")},
	} {
		if _, err := b.WalkSell(tc.ref, tc.sale); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
}

func TestFR_BL_05_BookSnapshotBuildsKrakenCurve(t *testing.T) {
	sizes := []shared.Money{money(t, "150"), money(t, "1000"), money(t, "10000")}
	s, err := book(t).Snapshot(asset(t), "book levels=3", sizes)
	if err != nil {
		t.Fatal(err)
	}
	if s.Source != ports.ImpactSourceKrakenBook || s.Route != "book levels=3" || !s.CapturedAt.Equal(capturedAt) {
		t.Errorf("snapshot header = %+v", s)
	}
	if !s.ReferencePrice.Equal(price(t, "100.5")) {
		t.Errorf("reference = %v, want the mid 100.5", s.ReferencePrice)
	}
	if len(s.Points) != 3 || !s.Points[0].SaleSize.Equal(sizes[0]) || !s.Points[2].SaleSize.Equal(sizes[2]) {
		t.Fatalf("points = %+v", s.Points)
	}
	if _, err := impact.NewCurve(s); err != nil {
		t.Errorf("a Kraken-book snapshot must satisfy NewCurve: %v", err)
	}
}

func TestFR_BL_05_BookSnapshotRejectsBadSizes(t *testing.T) {
	for name, sizes := range map[string][]shared.Money{
		"empty":      nil,
		"descending": {money(t, "1000"), money(t, "150")},
		"duplicate":  {money(t, "150"), money(t, "150")},
		"zero":       {money(t, "0"), money(t, "150")},
	} {
		if _, err := book(t).Snapshot(asset(t), "r", sizes); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
	noAsks, _ := impact.NewBook(capturedAt, []impact.Level{lvl(t, "100", "1")}, nil)
	if _, err := noAsks.Snapshot(asset(t), "r", []shared.Money{money(t, "10")}); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("no asks (no mid) err = %v, want ErrInvalidValue", err)
	}
}
