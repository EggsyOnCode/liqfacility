package replayopens_test

import (
	"context"
	"encoding/csv"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/pricefeed/replayopens"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports/porttest"
)

var (
	ctx       = context.Background()
	officials = filepath.Join("..", "..", "..", "..", "testdata", "weekends", "official_prices.csv")
)

func asset(t testing.TB, symbol string) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID(symbol, "base", "0x"+symbol)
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

func symbols(t testing.TB) map[string]shared.AssetID {
	return map[string]shared.AssetID{"TSLA": asset(t, "TSLAx"), "NVDA": asset(t, "NVDAx"), "META": asset(t, "METAx")}
}

func ny(t testing.TB) *time.Location {
	t.Helper()
	l, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// open0930 is the 09:30 New York instant of a calendar date, in UTC.
func open0930(t testing.TB, y int, m time.Month, d int) time.Time {
	t.Helper()
	return time.Date(y, m, d, 9, 30, 0, 0, ny(t)).UTC()
}

func isInvalid(err error) bool  { return errors.Is(err, shared.ErrInvalidValue) }
func isNotFound(err error) bool { return errors.Is(err, shared.ErrNotFound) }

func loaded(t *testing.T) *replayopens.Opens {
	t.Helper()
	o := replayopens.New()
	if err := o.LoadCSV(officials, symbols(t)); err != nil {
		t.Fatal(err)
	}
	return o
}

func TestD20_Contract_ReplayOpensPassesTheSharedOpeningPrintsSuite(t *testing.T) {
	porttest.RunOpeningPrintsSuite(t, func(t *testing.T) porttest.OpensHarness {
		o := replayopens.New()
		return porttest.OpensHarness{
			Opens: o,
			Seed: func(t *testing.T, a shared.AssetID, session time.Time, p shared.Price) {
				t.Helper()
				if err := o.Add(a, session, p); err != nil {
					t.Fatal(err)
				}
			},
		}
	})
}

// TestD20_ReplayOpensLoadCSVServesTheCommittedOfficialOpens pins literals of testdata/weekends/official_prices.csv:
// a summer (EDT) and a winter (EST) session, with a three-decimal print.
func TestD20_ReplayOpensLoadCSVServesTheCommittedOfficialOpens(t *testing.T) {
	defer porttest.Guard(t)
	o := loaded(t)
	for _, c := range []struct {
		sym     string
		session time.Time
		want    string
	}{
		{"META", time.Date(2025, 8, 19, 13, 30, 0, 0, time.UTC), "767.12"}, // 2025-08-19 09:30 EDT
		{"TSLA", time.Date(2025, 8, 19, 13, 30, 0, 0, time.UTC), "335.79"},
		{"NVDA", time.Date(2025, 8, 19, 13, 30, 0, 0, time.UTC), "182.43"},
		{"TSLA", time.Date(2026, 1, 12, 14, 30, 0, 0, time.UTC), "441.225"}, // 2026-01-12 09:30 EST
		{"META", time.Date(2026, 1, 12, 14, 30, 0, 0, time.UTC), "652.525"},
	} {
		got, err := o.OpeningPrice(ctx, symbols(t)[c.sym], c.session)
		if err != nil || !got.IsValid() || !got.Equal(price(t, c.want)) {
			t.Fatalf("%s %v: OpeningPrice = %s, %v, want %s", c.sym, c.session, got, err, c.want)
		}
	}
}

// TestD20_ReplayOpensEveryRowOfTheCommittedFileIsServedAtItsNewYorkOpen reads the CSV independently and checks all rows.
func TestD20_ReplayOpensEveryRowOfTheCommittedFileIsServedAtItsNewYorkOpen(t *testing.T) {
	defer porttest.Guard(t)
	o := loaded(t)
	fh, err := os.Open(officials)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fh.Close() }()
	recs, err := csv.NewReader(fh).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) < 900 {
		t.Fatalf("only %d rows", len(recs))
	}
	for _, r := range recs[1:] {
		day, err := time.Parse("2006-01-02", r[0])
		if err != nil {
			t.Fatal(err)
		}
		session := open0930(t, day.Year(), day.Month(), day.Day())
		got, err := o.OpeningPrice(ctx, symbols(t)[r[1]], session)
		if err != nil || !got.Equal(price(t, r[2])) {
			t.Fatalf("%s %s: OpeningPrice = %s, %v, want open %s", r[0], r[1], got, err, r[2])
		}
	}
}

func TestD20_ReplayOpensDaysWithoutARowAreNotFound(t *testing.T) {
	defer porttest.Guard(t)
	o := loaded(t)
	a := asset(t, "TSLAx")
	for name, session := range map[string]time.Time{
		"Thanksgiving 2025":       open0930(t, 2025, time.November, 27),
		"a Saturday":              open0930(t, 2026, time.January, 17),
		"before the data":         open0930(t, 2025, time.August, 1),
		"after the data":          open0930(t, 2030, time.January, 2),
		"not the 09:30 open":      time.Date(2026, 1, 12, 15, 0, 0, 0, time.UTC),
		"09:30 UTC, not New York": time.Date(2026, 1, 12, 9, 30, 0, 0, time.UTC),
	} {
		if _, err := o.OpeningPrice(ctx, a, session); !isNotFound(err) {
			t.Errorf("%s: OpeningPrice = %v, want ErrNotFound", name, err)
		}
	}
	if _, err := o.OpeningPrice(ctx, asset(t, "AAPLx"), open0930(t, 2026, time.January, 12)); !isNotFound(err) {
		t.Errorf("unmapped asset: %v, want ErrNotFound", err)
	}
}

// TestD20_ReplayOpensUsesTheWallTimeOfTheOpenAcrossTheDSTChange: 2026-03-09 is the first Monday after the US clocks moved,
// so the open is 13:30Z, while Friday 2026-03-06 was still 14:30Z.
func TestD20_ReplayOpensUsesTheWallTimeOfTheOpenAcrossTheDSTChange(t *testing.T) {
	defer porttest.Guard(t)
	o := loaded(t)
	a := asset(t, "TSLAx")
	for _, c := range []time.Time{
		time.Date(2026, 3, 6, 14, 30, 0, 0, time.UTC),
		time.Date(2026, 3, 9, 13, 30, 0, 0, time.UTC),
	} {
		if _, err := o.OpeningPrice(ctx, a, c); err != nil {
			t.Errorf("session %v: %v", c, err)
		}
	}
	for _, c := range []time.Time{
		time.Date(2026, 3, 6, 13, 30, 0, 0, time.UTC),
		time.Date(2026, 3, 9, 14, 30, 0, 0, time.UTC),
	} {
		if _, err := o.OpeningPrice(ctx, a, c); !isNotFound(err) {
			t.Errorf("wrong-offset instant %v: %v, want ErrNotFound", c, err)
		}
	}
}

func TestD20_ReplayOpensLoadCSVRecordsOnlyTheMappedSymbols(t *testing.T) {
	defer porttest.Guard(t)
	o := replayopens.New()
	if err := o.LoadCSV(officials, map[string]shared.AssetID{"TSLA": asset(t, "TSLAx")}); err != nil {
		t.Fatal(err)
	}
	session := time.Date(2026, 1, 12, 14, 30, 0, 0, time.UTC)
	if _, err := o.OpeningPrice(ctx, asset(t, "TSLAx"), session); err != nil {
		t.Fatalf("mapped symbol: %v", err)
	}
	if _, err := o.OpeningPrice(ctx, asset(t, "NVDAx"), session); !isNotFound(err) {
		t.Fatalf("unmapped symbol: %v, want ErrNotFound", err)
	}
}

func TestD20_ReplayOpensLoadCSVTwiceIsHarmless(t *testing.T) {
	defer porttest.Guard(t)
	o := loaded(t)
	if err := o.LoadCSV(officials, symbols(t)); err != nil {
		t.Fatalf("second load: %v", err)
	}
}

func writeCSV(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "official_prices.csv")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestD20_ReplayOpensLoadCSVRejectsMalformedFilesAndRecordsNothing(t *testing.T) {
	defer porttest.Guard(t)
	const hdr = "date,symbol,open,close\n"
	good := "2026-01-12,TSLA,441.225,448.96\n"
	for name, body := range map[string]string{
		"wrong header": "day,sym,o,c\n" + good,
		"bad date":     hdr + good + "12/01/2026,TSLA,1,1\n",
		"bad open":     hdr + good + "2026-01-13,TSLA,abc,1\n",
		"zero open":    hdr + good + "2026-01-13,TSLA,0,1\n",
		"short row":    hdr + good + "2026-01-13,TSLA\n",
		"conflict":     hdr + good + "2026-01-12,TSLA,441.226,448.96\n",
		"no data":      hdr,
	} {
		o := replayopens.New()
		err := o.LoadCSV(writeCSV(t, body), symbols(t))
		if name == "conflict" {
			if !errors.Is(err, shared.ErrConflict) {
				t.Errorf("%s: LoadCSV = %v, want ErrConflict", name, err)
			}
		} else if !isInvalid(err) {
			t.Errorf("%s: LoadCSV = %v, want ErrInvalidValue", name, err)
		}
		if _, err := o.OpeningPrice(ctx, asset(t, "TSLAx"), time.Date(2026, 1, 12, 14, 30, 0, 0, time.UTC)); !isNotFound(err) {
			t.Errorf("%s: the good row of a rejected file was recorded (%v)", name, err)
		}
	}
}

func TestD20_ReplayOpensLoadCSVOfMissingFileReturnsTheOSError(t *testing.T) {
	defer porttest.Guard(t)
	err := replayopens.New().LoadCSV(filepath.Join(t.TempDir(), "nope.csv"), symbols(t))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("LoadCSV = %v, want fs.ErrNotExist", err)
	}
}

func TestD20_ReplayOpensAddValidatesSessionAssetAndPrice(t *testing.T) {
	defer porttest.Guard(t)
	o := replayopens.New()
	a := asset(t, "TSLAx")
	session := time.Date(2026, 1, 12, 14, 30, 0, 0, time.UTC)
	if err := o.Add(a, session.Add(30*time.Minute), price(t, "1")); !isInvalid(err) {
		t.Errorf("session not at 09:30 New York: %v, want ErrInvalidValue", err)
	}
	if err := o.Add(shared.AssetID{}, session, price(t, "1")); !isInvalid(err) {
		t.Errorf("invalid asset: %v, want ErrInvalidValue", err)
	}
	if err := o.Add(a, session, shared.Price{}); !isInvalid(err) {
		t.Errorf("unset price: %v, want ErrInvalidValue", err)
	}
	if err := o.Add(a, session, price(t, "441.225")); err != nil {
		t.Fatal(err)
	}
	if err := o.Add(a, session, price(t, "441.225")); err != nil {
		t.Errorf("the same print again: %v, want a no-op", err)
	}
	if err := o.Add(a, session, price(t, "441.226")); !errors.Is(err, shared.ErrConflict) {
		t.Errorf("another price for the same session: %v, want ErrConflict", err)
	}
	got, err := o.OpeningPrice(ctx, a, session)
	if err != nil || !got.Equal(price(t, "441.225")) {
		t.Fatalf("OpeningPrice = %s, %v, want the first print", got, err)
	}
}
