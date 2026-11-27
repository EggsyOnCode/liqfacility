package pooldepth_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/pooldepth"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const (
	bookHeader = "snapshot_utc,side,price,volume,level_ts"
	bidRow     = "2026-11-26T23:39:12+00:00,bids,100.00,1.000000,1795736350"
	askRow     = "2026-11-26T23:39:12+00:00,asks,101.00,5.000000,1795736350"
)

func TestFR_BL_05_ParseKrakenBookSmallGolden(t *testing.T) {
	b, err := pooldepth.OpenKrakenBook("testdata/book_small.csv")
	if err != nil {
		t.Fatal(err)
	}
	if !b.CapturedAt().Equal(utc("2026-11-26T23:39:12Z")) {
		t.Errorf("capturedAt = %v", b.CapturedAt())
	}
	if len(b.Bids()) != 3 || len(b.Asks()) != 1 {
		t.Fatalf("levels = %d bids %d asks", len(b.Bids()), len(b.Asks()))
	}
	if !b.Bids()[2].Price.Equal(price(t, "98")) || !b.Bids()[2].Volume.Equal(qty(t, "10")) || !b.Asks()[0].Price.Equal(price(t, "101")) {
		t.Errorf("levels = %v / %v", b.Bids(), b.Asks())
	}
	mid, err := b.Mid()
	if err != nil || !mid.Equal(price(t, "100.5")) {
		t.Errorf("mid = %v, %v", mid, err)
	}
	p, err := b.WalkSell(price(t, "100"), money(t, "1000"))
	if err != nil || p.Impact.Value() != 160 {
		t.Errorf("walk = %+v, %v; want impact 160", p, err)
	}
}

// Walking the raw Kraken books reproduces the measured curves of impact_curves.csv.
func TestFR_BL_05_RawKrakenBooksReproduceMeasuredCurves(t *testing.T) {
	sizes := []shared.Money{money(t, "50000"), money(t, "250000"), money(t, "1000000")}
	for _, sym := range []string{"TSLA", "NVDA", "META"} {
		b, err := pooldepth.OpenKrakenBook(fmt.Sprintf("../../../testdata/pools/kraken_%sxUSD_book.csv", sym))
		if err != nil {
			t.Fatalf("%s: %v", sym, err)
		}
		g := goldenCurves[ports.ImpactSourceKrakenBook][sym]
		s, err := b.Snapshot(asset(t, sym, "kraken", sym+"xUSD"), "book", sizes)
		if err != nil {
			t.Fatalf("%s: %v", sym, err)
		}
		if !s.ReferencePrice.Equal(price(t, g.ref)) {
			t.Errorf("%s: mid = %v, want %s (the ref_price of the curves file)", sym, s.ReferencePrice, g.ref)
		}
		for i, w := range g.points {
			p := s.Points[i]
			if p.Impact.Value() != w.impact || p.FilledFraction.Value() != w.filled {
				t.Errorf("%s %d: impact %d filled %d, want %d / %d", sym, w.sale, p.Impact.Value(), p.FilledFraction.Value(), w.impact, w.filled)
			}
		}
		if _, err := impact.NewCurve(s); err != nil {
			t.Errorf("%s: %v", sym, err)
		}
	}
}

func TestFR_BL_05_RawBookTSLAProceedsGolden(t *testing.T) {
	b, err := pooldepth.OpenKrakenBook("../../../testdata/pools/kraken_TSLAxUSD_book.csv")
	if err != nil {
		t.Fatal(err)
	}
	mid, _ := b.Mid()
	p, err := b.WalkSell(mid, money(t, "50000"))
	if err != nil {
		t.Fatal(err)
	}
	// 49848.498478643094 exact, rounded down to micro-dollars.
	if !p.Proceeds.Equal(money(t, "49848.498478")) {
		t.Errorf("proceeds = %v, want 49848.498478", p.Proceeds)
	}
}

func TestFR_BL_05_ParseKrakenBookRejects(t *testing.T) {
	cases := map[string]string{
		"empty":             "",
		"wrong header":      "snapshot,side,price,volume,level_ts\n" + bidRow + "\n",
		"unknown side":      bookHeader + "\n" + strings.Replace(bidRow, "bids", "bid", 1) + "\n",
		"no bids":           bookHeader + "\n" + askRow + "\n",
		"two snapshots":     bookHeader + "\n" + bidRow + "\n" + strings.Replace(askRow, "23:39:12", "23:39:13", 1) + "\n",
		"bad timestamp":     bookHeader + "\n" + strings.Replace(bidRow, "2026-11-26T23:39:12+00:00", "now", 1) + "\n",
		"bids ascending":    bookHeader + "\n" + bidRow + "\n" + strings.Replace(bidRow, "100.00", "101.00", 1) + "\n",
		"duplicate price":   bookHeader + "\n" + bidRow + "\n" + bidRow + "\n",
		"crossed":           bookHeader + "\n" + bidRow + "\n" + strings.Replace(askRow, "101.00", "99.00", 1) + "\n",
		"zero volume":       bookHeader + "\n" + strings.Replace(bidRow, "1.000000", "0", 1) + "\n",
		"negative volume":   bookHeader + "\n" + strings.Replace(bidRow, "1.000000", "-1", 1) + "\n",
		"negative price":    bookHeader + "\n" + strings.Replace(bidRow, "100.00", "-100.00", 1) + "\n",
		"price 7 decimals":  bookHeader + "\n" + strings.Replace(bidRow, "100.00", "100.0000001", 1) + "\n",
		"volume garbage":    bookHeader + "\n" + strings.Replace(bidRow, "1.000000", "one", 1) + "\n",
		"short row":         bookHeader + "\n" + "2026-11-26T23:39:12+00:00,bids,100.00\n",
		"long row":          bookHeader + "\n" + bidRow + ",extra\n",
		"bare quote":        bookHeader + "\n" + strings.Replace(bidRow, "bids", "bi\"ds", 1) + "\n",
		"oversized price":   bookHeader + "\n" + strings.Replace(bidRow, "100.00", strings.Repeat("9", pooldepth.MaxFieldLen+1), 1) + "\n",
		"oversized volume":  bookHeader + "\n" + strings.Replace(bidRow, "1.000000", strings.Repeat("9", pooldepth.MaxFieldLen+1), 1) + "\n",
		"huge digit string": bookHeader + "\n" + strings.Replace(bidRow, "1.000000", strings.Repeat("3", 2<<20), 1) + "\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := pooldepth.ParseKrakenBook(strings.NewReader(content)); !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("err = %v, want ErrInvalidValue", err)
			}
		})
	}
}

func TestNFR_08_ParseKrakenBookTooManyRows(t *testing.T) {
	var b strings.Builder
	b.WriteString(bookHeader + "\n")
	for i := 0; i < pooldepth.MaxRows+1; i++ {
		fmt.Fprintf(&b, "2026-11-26T23:39:12+00:00,bids,%d.000000,1.000000,1\n", 1_000_000-i)
	}
	if _, err := pooldepth.ParseKrakenBook(strings.NewReader(b.String())); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v, want ErrInvalidValue", err)
	}
}

func TestFR_BL_05_ParseKrakenBookAcceptsBidsOnly(t *testing.T) {
	b, err := pooldepth.ParseKrakenBook(strings.NewReader(bookHeader + "\n" + bidRow + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Asks()) != 0 || len(b.Bids()) != 1 {
		t.Errorf("levels = %v / %v", b.Bids(), b.Asks())
	}
}

func TestFR_BL_05_BookParsingIsDeterministic(t *testing.T) {
	read := func() string {
		b, err := pooldepth.OpenKrakenBook("../../../testdata/pools/kraken_NVDAxUSD_book.csv")
		if err != nil {
			t.Fatal(err)
		}
		s, err := b.Snapshot(asset(t, "NVDA", "kraken", "NVDAxUSD"), "book", []shared.Money{money(t, "50000"), money(t, "250000")})
		if err != nil {
			t.Fatal(err)
		}
		return render(s)
	}
	if a, b := read(), read(); a != b {
		t.Fatalf("runs differ:\n%s\n%s", a, b)
	}
}

func TestFR_BL_05_OpenKrakenBookMissingFile(t *testing.T) {
	if _, err := pooldepth.OpenKrakenBook("testdata/nope.csv"); err == nil {
		t.Fatal("want an error")
	}
}
