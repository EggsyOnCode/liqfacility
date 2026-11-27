package replayfeed_test

import (
	"context"
	"encoding/csv"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/pricefeed/replayfeed"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
	"github.com/EggsyOnCode/liqfacility/internal/ports/porttest"
)

var (
	ctx      = context.Background()
	t0       = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
	pathsDir = filepath.Join("..", "..", "..", "..", "testdata", "weekends", "paths")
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

func ob(t testing.TB, p string, at time.Time, source string) ports.PriceObservation {
	t.Helper()
	return ports.PriceObservation{Price: price(t, p), ObservedAt: at, Source: source}
}

func at(m int) time.Time { return t0.Add(time.Duration(m) * time.Minute) }

func isInvalid(err error) bool  { return errors.Is(err, shared.ErrInvalidValue) }
func isConflict(err error) bool { return errors.Is(err, shared.ErrConflict) }

func latest(t *testing.T, f *replayfeed.Feed, a shared.AssetID) ports.PriceObservation {
	t.Helper()
	o, err := f.Latest(ctx, a)
	if err != nil {
		t.Fatalf("Latest: %v", err)
	}
	return o
}

func TestD32_Contract_ReplayFeedPassesTheSharedPriceFeedSuite(t *testing.T) {
	porttest.RunPriceFeedSuite(t, func(t *testing.T) porttest.PriceFeedHarness {
		clk := fakeclock.New(t0)
		f := replayfeed.New(clk)
		return porttest.PriceFeedHarness{
			Feed: f,
			Seed: func(t *testing.T, a shared.AssetID, o ports.PriceObservation) {
				t.Helper()
				if err := f.AddSeries(a, []ports.PriceObservation{o}); err != nil {
					t.Fatal(err)
				}
				clk.Set(o.ObservedAt) // the replay cursor is the clock
			},
		}
	})
}

// TestD20_ReplayFeedLatestFollowsTheClockCursor: nothing before the first point, the point at or before Now after it,
// the last point after the series, and moving the clock back moves the feed back.
func TestD20_ReplayFeedLatestFollowsTheClockCursor(t *testing.T) {
	defer porttest.Guard(t)
	clk := fakeclock.New(t0)
	f := replayfeed.New(clk)
	a := asset(t, "TSLAx")
	if err := f.AddSeries(a, []ports.PriceObservation{ob(t, "100", at(10), "s"), ob(t, "101", at(20), "s"), ob(t, "102", at(30), "s")}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		now  time.Time
		want string // "" = ErrNotFound
	}{
		{at(0), ""}, {at(10).Add(-time.Nanosecond), ""}, {at(10), "100"}, {at(19), "100"}, {at(20), "101"},
		{at(29).Add(59 * time.Second), "101"}, {at(30), "102"}, {at(500), "102"}, {at(15), "100"}, {at(0), ""},
	} {
		clk.Set(c.now)
		o, err := f.Latest(ctx, a)
		if c.want == "" {
			if !errors.Is(err, shared.ErrNotFound) {
				t.Fatalf("at %v: Latest = %+v, %v, want ErrNotFound", c.now, o, err)
			}
			continue
		}
		if err != nil || !o.Price.Equal(price(t, c.want)) {
			t.Fatalf("at %v: Latest = %+v, %v, want %s", c.now, o, err, c.want)
		}
	}
}

func TestD20_ReplayFeedObservationCarriesObservedAtAndSourceOfTheSeries(t *testing.T) {
	defer porttest.Guard(t)
	clk := fakeclock.New(at(5))
	f := replayfeed.New(clk)
	a := asset(t, "TSLAx")
	if err := f.AddSeries(a, []ports.PriceObservation{ob(t, "100", at(1), "scenario path")}); err != nil {
		t.Fatal(err)
	}
	o := latest(t, f, a)
	if !o.ObservedAt.Equal(at(1)) || o.Source != "scenario path" || !o.Price.Equal(price(t, "100")) {
		t.Fatalf("Latest = %+v", o)
	}
}

func TestD20_ReplayFeedAddSeriesRejectsInvalidSeriesAndAddsNothing(t *testing.T) {
	defer porttest.Guard(t)
	a := asset(t, "TSLAx")
	good := ob(t, "100", at(1), "s")
	for name, c := range map[string]struct {
		asset shared.AssetID
		obs   []ports.PriceObservation
	}{
		"empty series":      {a, nil},
		"invalid asset":     {shared.AssetID{}, []ports.PriceObservation{good}},
		"unset price":       {a, []ports.PriceObservation{good, {ObservedAt: at(2), Source: "s"}}},
		"zero observed-at":  {a, []ports.PriceObservation{good, {Price: price(t, "1"), Source: "s"}}},
		"empty source":      {a, []ports.PriceObservation{good, {Price: price(t, "1"), ObservedAt: at(2)}}},
		"descending":        {a, []ports.PriceObservation{ob(t, "1", at(2), "s"), ob(t, "1", at(1), "s")}},
		"repeated instant":  {a, []ports.PriceObservation{ob(t, "1", at(2), "s"), ob(t, "2", at(2), "s")}},
		"bad point at tail": {a, []ports.PriceObservation{good, ob(t, "5", at(3), "s"), {ObservedAt: at(4), Source: "s"}}},
	} {
		clk := fakeclock.New(at(100))
		f := replayfeed.New(clk)
		if err := f.AddSeries(c.asset, c.obs); !isInvalid(err) {
			t.Errorf("%s: AddSeries = %v, want ErrInvalidValue", name, err)
		}
		if _, err := f.Latest(ctx, a); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("%s: a rejected series left observations behind (%v)", name, err)
		}
	}
}

func TestD20_ReplayFeedSeriesOfOneAssetMergeByObservedAt(t *testing.T) {
	defer porttest.Guard(t)
	clk := fakeclock.New(at(0))
	f := replayfeed.New(clk)
	a := asset(t, "TSLAx")
	if err := f.AddSeries(a, []ports.PriceObservation{ob(t, "100", at(10), "s"), ob(t, "102", at(30), "s")}); err != nil {
		t.Fatal(err)
	}
	if err := f.AddSeries(a, []ports.PriceObservation{ob(t, "101", at(20), "s"), ob(t, "103", at(40), "s")}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		m    int
		want string
	}{{10, "100"}, {25, "101"}, {30, "102"}, {45, "103"}} {
		clk.Set(at(c.m))
		if o := latest(t, f, a); !o.Price.Equal(price(t, c.want)) {
			t.Fatalf("at +%dm: Latest = %s, want %s", c.m, o.Price, c.want)
		}
	}
	// The same point again is a no-op; the same instant with another price is a conflict that adds nothing.
	if err := f.AddSeries(a, []ports.PriceObservation{ob(t, "100", at(10), "s")}); err != nil {
		t.Fatalf("repeating a point: %v", err)
	}
	err := f.AddSeries(a, []ports.PriceObservation{ob(t, "50", at(5), "s"), ob(t, "999", at(10), "s")})
	if !isConflict(err) {
		t.Fatalf("conflicting point: AddSeries = %v, want ErrConflict", err)
	}
	clk.Set(at(7))
	if _, err := f.Latest(ctx, a); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("the earlier point of a conflicting series was added (%v)", err)
	}
}

func TestD20_ReplayFeedAssetsAreIndependent(t *testing.T) {
	defer porttest.Guard(t)
	clk := fakeclock.New(at(60))
	f := replayfeed.New(clk)
	if err := f.AddSeries(asset(t, "TSLAx"), []ports.PriceObservation{ob(t, "400", at(1), "s")}); err != nil {
		t.Fatal(err)
	}
	if err := f.AddSeries(asset(t, "NVDAx"), []ports.PriceObservation{ob(t, "180", at(2), "s")}); err != nil {
		t.Fatal(err)
	}
	if latest(t, f, asset(t, "TSLAx")).Price.Cmp(price(t, "400")) != 0 || latest(t, f, asset(t, "NVDAx")).Price.Cmp(price(t, "180")) != 0 {
		t.Fatal("assets mixed up")
	}
	if _, err := f.Latest(ctx, asset(t, "METAx")); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("Latest of an unloaded asset = %v", err)
	}
}

// TestNFR_02_ReplayFeedTwoFeedsWithTheSameDataAndClockAnswerIdentically.
func TestNFR_02_ReplayFeedTwoFeedsWithTheSameDataAndClockAnswerIdentically(t *testing.T) {
	defer porttest.Guard(t)
	a := asset(t, "TSLAx")
	build := func() (*replayfeed.Feed, *fakeclock.Clock) {
		clk := fakeclock.New(at(0))
		f := replayfeed.New(clk)
		if err := f.LoadPathCSV(a, filepath.Join(pathsDir, "TSLA_2025-11-28.csv")); err != nil {
			t.Fatal(err)
		}
		return f, clk
	}
	f1, c1 := build()
	f2, c2 := build()
	start := time.Date(2025, 11, 29, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 80; i++ {
		now := start.Add(time.Duration(i) * 53 * time.Minute)
		c1.Set(now)
		c2.Set(now)
		o1, e1 := f1.Latest(ctx, a)
		o2, e2 := f2.Latest(ctx, a)
		if (e1 == nil) != (e2 == nil) || !o1.Price.Equal(o2.Price) && e1 == nil || !o1.ObservedAt.Equal(o2.ObservedAt) {
			t.Fatalf("at %v: %+v/%v vs %+v/%v", now, o1, e1, o2, e2)
		}
	}
}

// csvRow is one candle read independently of the adapter.
type csvRow struct {
	closeAt time.Time
	close   string
}

func readPath(t *testing.T, path string) []csvRow {
	t.Helper()
	fh, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fh.Close() }()
	recs, err := csv.NewReader(fh).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var rows []csvRow
	for _, r := range recs[1:] {
		open, err := time.Parse(time.RFC3339, r[0])
		if err != nil {
			t.Fatal(err)
		}
		iv, err := time.ParseDuration(r[8])
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, csvRow{closeAt: open.Add(iv), close: r[5]})
	}
	return rows
}

// TestD32_ReplayFeedLoadPathCSVServesThePerpReferenceCandleCloses pins one literal from the committed data: the first
// 4h candle of META 2025-11-21 opens 2025-11-22T00:00Z and closes at 598.14, visible from 04:00Z.
func TestD32_ReplayFeedLoadPathCSVServesThePerpReferenceCandleCloses(t *testing.T) {
	defer porttest.Guard(t)
	clk := fakeclock.New(time.Date(2025, 11, 22, 3, 59, 59, 0, time.UTC))
	f := replayfeed.New(clk)
	a := asset(t, "METAx")
	if err := f.LoadPathCSV(a, filepath.Join(pathsDir, "META_2025-11-21.csv")); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Latest(ctx, a); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("before the first candle closed: Latest = %v, want ErrNotFound (an open candle is not observed yet)", err)
	}
	clk.Set(time.Date(2025, 11, 22, 4, 0, 0, 0, time.UTC))
	o := latest(t, f, a)
	if !o.Price.Equal(price(t, "598.14")) || !o.ObservedAt.Equal(time.Date(2025, 11, 22, 4, 0, 0, 0, time.UTC)) {
		t.Fatalf("Latest = %+v", o)
	}
	if replayfeed.SourcePerpReference != "perp-reconstructed reference" || o.Source != replayfeed.SourcePerpReference {
		t.Fatalf("Source = %q, want the perp-reconstructed reference (D-32)", o.Source)
	}
	clk.Set(time.Date(2025, 11, 22, 8, 0, 0, 0, time.UTC))
	if o := latest(t, f, a); !o.Price.Equal(price(t, "597.62")) {
		t.Fatalf("second candle: Latest = %s, want 597.62", o.Price)
	}
}

// TestD32_ReplayFeedEveryCommittedPathFileLoadsAndReplaysItsCloses checks all weekends of testdata/weekends/paths
// against an independent CSV read, at and just before every candle close, for the 4h, 1h and 15m files alike.
func TestD32_ReplayFeedEveryCommittedPathFileLoadsAndReplaysItsCloses(t *testing.T) {
	defer porttest.Guard(t)
	files, err := filepath.Glob(filepath.Join(pathsDir, "*.csv"))
	if err != nil || len(files) < 100 {
		t.Fatalf("found %d path files (%v), expected the committed weekends", len(files), err)
	}
	for _, path := range files {
		base := strings.TrimSuffix(filepath.Base(path), ".csv")
		symbol, _, _ := strings.Cut(base, "_")
		a := asset(t, symbol+"x")
		rows := readPath(t, path)
		clk := fakeclock.New(rows[0].closeAt.Add(-time.Hour))
		f := replayfeed.New(clk)
		if err := f.LoadPathCSV(a, path); err != nil {
			t.Fatalf("%s: %v", base, err)
		}
		for i, r := range rows {
			clk.Set(r.closeAt.Add(-time.Nanosecond))
			o, err := f.Latest(ctx, a)
			if i == 0 {
				if !errors.Is(err, shared.ErrNotFound) {
					t.Fatalf("%s: before the first close: %+v, %v", base, o, err)
				}
			} else if err != nil || !o.Price.Equal(price(t, rows[i-1].close)) {
				t.Fatalf("%s row %d: just before the close: %+v, %v, want the previous close %s", base, i, o, err, rows[i-1].close)
			}
			clk.Set(r.closeAt)
			o, err = f.Latest(ctx, a)
			if err != nil || !o.Price.Equal(price(t, r.close)) || !o.ObservedAt.Equal(r.closeAt) || o.Source != replayfeed.SourcePerpReference {
				t.Fatalf("%s row %d: at the close: %+v, %v, want %s observed at %v", base, i, o, err, r.close, r.closeAt)
			}
		}
	}
}

func TestD32_ReplayFeedLoadPathCSVTwiceAndAcrossWeekendsMerges(t *testing.T) {
	defer porttest.Guard(t)
	clk := fakeclock.New(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	f := replayfeed.New(clk)
	a := asset(t, "TSLAx")
	for _, name := range []string{"TSLA_2025-11-28.csv", "TSLA_2025-12-05.csv", "TSLA_2025-11-28.csv"} {
		if err := f.LoadPathCSV(a, filepath.Join(pathsDir, name)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	want := readPath(t, filepath.Join(pathsDir, "TSLA_2025-12-05.csv"))
	if o := latest(t, f, a); !o.ObservedAt.Equal(want[len(want)-1].closeAt) || !o.Price.Equal(price(t, want[len(want)-1].close)) {
		t.Fatalf("Latest = %+v, want the last candle of the later weekend", o)
	}
}

func writeCSV(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "TSLA_2026-01-01.csv")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

const hdr = "t_utc,t_et,open,high,low,close,volume,trades,interval\n"

func TestD20_ReplayFeedLoadPathCSVRejectsMalformedFilesAndAddsNothing(t *testing.T) {
	defer porttest.Guard(t)
	good := "2026-01-02T00:00:00+00:00,x,1,1,1,400.5,1,1,4h\n"
	for name, body := range map[string]string{
		"wrong header":         "time,price\n2026-01-02T00:00:00+00:00,1\n",
		"bad timestamp":        hdr + good + "yesterday,x,1,1,1,400.5,1,1,4h\n",
		"bad close":            hdr + good + "2026-01-02T04:00:00+00:00,x,1,1,1,abc,1,1,4h\n",
		"zero close":           hdr + good + "2026-01-02T04:00:00+00:00,x,1,1,1,0,1,1,4h\n",
		"unknown interval":     hdr + good + "2026-01-02T04:00:00+00:00,x,1,1,1,400.5,1,1,soon\n",
		"non-positive":         hdr + good + "2026-01-02T04:00:00+00:00,x,1,1,1,400.5,1,1,0s\n",
		"short row":            hdr + good + "2026-01-02T04:00:00+00:00,x,1\n",
		"no candles":           hdr,
		"candles out of order": hdr + good + "2026-01-01T00:00:00+00:00,x,1,1,1,400.5,1,1,4h\n",
	} {
		clk := fakeclock.New(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC))
		f := replayfeed.New(clk)
		a := asset(t, "TSLAx")
		if err := f.LoadPathCSV(a, writeCSV(t, body)); !isInvalid(err) {
			t.Errorf("%s: LoadPathCSV = %v, want ErrInvalidValue", name, err)
		}
		if _, err := f.Latest(ctx, a); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("%s: a rejected file left observations behind (%v)", name, err)
		}
	}
}

func TestD20_ReplayFeedLoadPathCSVOfMissingFileReturnsTheOSError(t *testing.T) {
	defer porttest.Guard(t)
	f := replayfeed.New(fakeclock.New(t0))
	err := f.LoadPathCSV(asset(t, "TSLAx"), filepath.Join(t.TempDir(), "nope.csv"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("LoadPathCSV = %v, want fs.ErrNotExist", err)
	}
}

func TestD20_ReplayFeedLoadPathCSVParsesTheIntervalColumn(t *testing.T) {
	defer porttest.Guard(t)
	body := hdr +
		"2026-01-02T00:00:00+00:00,x,1,1,1,100,1,1,15m\n" +
		"2026-01-02T00:15:00+00:00,x,1,1,1,101,1,1,15m\n" +
		"2026-01-02T01:00:00+00:00,x,1,1,1,102,1,1,1h\n"
	clk := fakeclock.New(time.Date(2026, 1, 2, 0, 14, 59, 0, time.UTC))
	f := replayfeed.New(clk)
	a := asset(t, "TSLAx")
	if err := f.LoadPathCSV(a, writeCSV(t, body)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Latest(ctx, a); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("Latest = %v, want ErrNotFound before 00:15", err)
	}
	for _, c := range []struct {
		now  time.Time
		want string
	}{
		{time.Date(2026, 1, 2, 0, 15, 0, 0, time.UTC), "100"},
		{time.Date(2026, 1, 2, 0, 30, 0, 0, time.UTC), "101"},
		{time.Date(2026, 1, 2, 1, 59, 0, 0, time.UTC), "101"},
		{time.Date(2026, 1, 2, 2, 0, 0, 0, time.UTC), "102"},
	} {
		clk.Set(c.now)
		if o := latest(t, f, a); !o.Price.Equal(price(t, c.want)) {
			t.Fatalf("at %v: Latest = %s, want %s", c.now, o.Price, c.want)
		}
	}
}
