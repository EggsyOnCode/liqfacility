package runner_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestD32_ReferenceSeriesName(t *testing.T) {
	if runner.ReferenceSeriesName != "perp-reconstructed reference" {
		t.Fatalf("ReferenceSeriesName = %q", runner.ReferenceSeriesName)
	}
	if low := strings.ToLower(runner.ReferenceSeriesName); strings.Contains(low, "oracle") || strings.Contains(low, "chainlink") {
		t.Fatal("the 24/7 series must never be called an oracle or Chainlink price")
	}
}

func TestD32_PerpIntervalEnum(t *testing.T) {
	for iv, d := range map[runner.PerpInterval]string{runner.Interval15m: "15m0s", runner.Interval1h: "1h0m0s", runner.Interval4h: "4h0m0s"} {
		if !iv.IsValid() || iv.Duration().String() != d {
			t.Errorf("%q valid=%v duration=%v, want %s", iv, iv.IsValid(), iv.Duration(), d)
		}
	}
	for _, bad := range []runner.PerpInterval{"", "5m", "1d", "15M"} {
		if bad.IsValid() || bad.Duration() != 0 {
			t.Errorf("%q must be invalid with zero duration", bad)
		}
	}
}

func TestFR_BT_02_ParseWeekendsGolden(t *testing.T) {
	ws, err := runner.LoadWeekendsFile("testdata/weekends_small.csv")
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 4 {
		t.Fatalf("rows = %d, want 4", len(ws))
	}
	// Sorted by (FriDate, Symbol).
	order := []string{"TSLA 2025-08-29", "TSLA 2025-09-12", "TSLA 2026-01-16", "NVDA 2026-11-06"}
	for i, w := range ws {
		if got := w.Symbol + " " + w.FriDate.Format("2006-01-02"); got != order[i] {
			t.Errorf("row %d = %s, want %s", i, got, order[i])
		}
	}

	noPerp := ws[1] // TSLA 2025-09-12: Monday gap +6.8672%, before the perp listing
	if !noPerp.MonDate.Equal(utc("2025-09-15")) || !noPerp.WindowStart.Equal(utc("2025-09-12T20:00:00Z")) || !noPerp.WindowEnd.Equal(utc("2025-09-15T13:30:00Z")) {
		t.Errorf("dates = %v %v %v", noPerp.MonDate, noPerp.WindowStart, noPerp.WindowEnd)
	}
	if !noPerp.FriClose.Equal(price(t, "395.94")) || !noPerp.MonOpen.Equal(price(t, "423.13")) || noPerp.GapPPM != 68672 {
		t.Errorf("prices/gap = %v %v %d", noPerp.FriClose, noPerp.MonOpen, noPerp.GapPPM)
	}
	if noPerp.HasPerp || noPerp.PerpInterval != "" || noPerp.PerpCandles != 0 || noPerp.PerpLow.IsValid() || noPerp.DrawdownPPM != 0 {
		t.Errorf("no-perp row = %+v", noPerp)
	}
	if noPerp.BoatsBars != 60 || !noPerp.SunBoatsVWAP.Equal(price(t, "401.1439")) || len(noPerp.Flags) != 1 || !noPerp.HasFlag("no_perp_data") || noPerp.HasFlag("no_boats_data") {
		t.Errorf("boats/flags = %d %v %v", noPerp.BoatsBars, noPerp.SunBoatsVWAP, noPerp.Flags)
	}

	nv := ws[3]
	if !nv.HasPerp || nv.PerpInterval != runner.Interval15m || nv.PerpCandles != 262 || nv.PerpExpected != 262 {
		t.Errorf("nvda perp = %+v", nv)
	}
	if nv.GapPPM != -72734 || nv.DrawdownPPM != -72546 || !nv.PerpLow.Equal(price(t, "173.1")) {
		t.Errorf("nvda gap %d dd %d low %v", nv.GapPPM, nv.DrawdownPPM, nv.PerpLow)
	}
	if len(nv.Flags) != 0 || nv.HasFlag("anything") {
		t.Errorf("empty flags column must give no flags, got %v", nv.Flags)
	}

	jan := ws[2] // 4h path, no boats data
	if jan.PerpInterval != runner.Interval4h || jan.BoatsBars != 0 || jan.SunBoatsVWAP.IsValid() {
		t.Errorf("jan = %+v", jan)
	}
	if len(jan.Flags) != 2 || jan.Flags[0] != "4h_boundary_coverage" || jan.Flags[1] != "no_boats_data" {
		t.Errorf("flags = %v, want file order", jan.Flags)
	}
}

func TestFR_BT_02_ParseWeekendsSortsAndIsStableUnderRowOrder(t *testing.T) {
	a := mustWeekends(t, weekendsCSV(nvdaRow, strings.Replace(nvdaRow, "NVDA,2026-11-06,2026-11-09", "META,2026-11-06,2026-11-09", 1)))
	b := mustWeekends(t, weekendsCSV(strings.Replace(nvdaRow, "NVDA,2026-11-06,2026-11-09", "META,2026-11-06,2026-11-09", 1), nvdaRow))
	if a[0].Symbol != "META" || b[0].Symbol != "META" || a[1].Symbol != "NVDA" {
		t.Fatalf("same Friday sorts by symbol: %s,%s / %s,%s", a[0].Symbol, a[1].Symbol, b[0].Symbol, b[1].Symbol)
	}
}

func TestFR_BT_02_ParseWeekendsRejects(t *testing.T) {
	cases := map[string]string{
		"empty":                 "",
		"wrong header":          strings.Replace(weekendsHeader, "gap_pct", "gap", 1) + "\n" + nvdaRow + "\n",
		"short header":          "symbol,fri_date\nNVDA,2026-11-06\n",
		"short row":             weekendsHeader + "\nNVDA,2026-11-06\n",
		"long row":              weekendsHeader + "\n" + nvdaRow + ",extra\n",
		"empty symbol":          weekendsCSV(setField(nvdaRow, 0, "")),
		"bad fri date":          weekendsCSV(setField(nvdaRow, 1, "2026-13-40")),
		"bad mon date":          weekendsCSV(setField(nvdaRow, 2, "monday")),
		"window end before":     weekendsCSV(setField(nvdaRow, 4, "2026-11-06T20:00:00+00:00")),
		"window start no zone":  weekendsCSV(setField(nvdaRow, 3, "2026-11-06T21:00:00")),
		"fri close zero":        weekendsCSV(setField(nvdaRow, 5, "0")),
		"fri close garbage":     weekendsCSV(setField(nvdaRow, 5, "1e2")),
		"mon open negative":     weekendsCSV(setField(nvdaRow, 6, "-173.065")),
		"gap garbage":           weekendsCSV(setField(nvdaRow, 7, "abc")),
		"gap 7 decimals":        weekendsCSV(setField(nvdaRow, 7, "-0.0727341")),
		"gap empty":             weekendsCSV(setField(nvdaRow, 7, "")),
		"unknown interval":      weekendsCSV(setField(nvdaRow, 8, "5m")),
		"interval without low":  weekendsCSV(setField(setField(nvdaRow, 11, ""), 12, "")),
		"low without interval":  weekendsCSV(setField(nvdaRow, 8, "")),
		"candles negative":      weekendsCSV(setField(nvdaRow, 9, "-1")),
		"candles garbage":       weekendsCSV(setField(nvdaRow, 9, "many")),
		"boats negative":        weekendsCSV(setField(nvdaRow, 13, "-1")),
		"boats above window":    weekendsCSV(setField(nvdaRow, 13, "61")),
		"drawdown garbage":      weekendsCSV(setField(nvdaRow, 12, "x")),
		"oversized symbol":      weekendsCSV(setField(nvdaRow, 0, strings.Repeat("A", runner.MaxFieldLen+1))),
		"oversized close":       weekendsCSV(setField(nvdaRow, 5, strings.Repeat("9", runner.MaxFieldLen+1))),
		"huge digit string":     weekendsCSV(setField(nvdaRow, 5, strings.Repeat("9", 2<<20))),
		"bare quote":            weekendsCSV(setField(nvdaRow, 0, "NV\"DA")),
		"gap inconsistent sign": weekendsCSV(setField(nvdaRow, 6, "200.000000")), // open > close but gap_pct says -7.27%
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := runner.ParseWeekends(strings.NewReader(content)); !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("err = %v, want ErrInvalidValue", err)
			}
		})
	}
}

func TestFR_BT_02_ParseWeekendsDuplicateIsConflict(t *testing.T) {
	if _, err := runner.ParseWeekends(strings.NewReader(weekendsCSV(nvdaRow, nvdaRow))); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
}

func TestNFR_08_ParseWeekendsTooManyRows(t *testing.T) {
	var b strings.Builder
	b.WriteString(weekendsHeader + "\n")
	for i := 0; i < runner.MaxRows+1; i++ {
		b.WriteString(nvdaRow + "\n")
	}
	if _, err := runner.ParseWeekends(strings.NewReader(b.String())); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v, want ErrInvalidValue", err)
	}
}

func TestFR_BT_02_LoadWeekendsFileMissing(t *testing.T) {
	if _, err := runner.LoadWeekendsFile("testdata/nope.csv"); err == nil {
		t.Fatal("want error")
	}
}

func TestFR_BT_02_RealWeekendsFile(t *testing.T) {
	ws := realWeekends(t)
	if len(ws) != 198 {
		t.Fatalf("rows = %d, want 198 (66 weekends x 3 symbols)", len(ws))
	}
	perp, syms := 0, map[string]int{}
	for i, w := range ws {
		if w.HasPerp {
			perp++
			if !w.PerpInterval.IsValid() || w.PerpCandles != w.PerpExpected || !w.PerpLow.IsValid() {
				t.Errorf("%s %s: perp fields %+v", w.Symbol, w.FriDate, w)
			}
		}
		syms[w.Symbol]++
		if i > 0 && (ws[i-1].FriDate.After(w.FriDate) || (ws[i-1].FriDate.Equal(w.FriDate) && ws[i-1].Symbol >= w.Symbol)) {
			t.Fatalf("rows %d,%d out of order", i-1, i)
		}
		if w.HasFlag("no_perp_data") == w.HasPerp {
			t.Errorf("%s %s: no_perp_data flag disagrees with the perp columns", w.Symbol, w.FriDate)
		}
	}
	if perp != 161 || syms["TSLA"] != 66 || syms["NVDA"] != 66 || syms["META"] != 66 {
		t.Fatalf("perp rows %d symbols %v, want 161 and 66 each", perp, syms)
	}
}

func TestFR_BT_02_RealWeekendsMatchOfficialPrices(t *testing.T) {
	o, err := runner.LoadOfficialPricesFile(realDir + "/official_prices.csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range realWeekends(t) {
		if err := w.CheckOfficial(o); err != nil {
			t.Errorf("%s %s: %v", w.Symbol, w.FriDate.Format("2006-01-02"), err)
		}
	}
}

// Perp paths

func TestD32_ParsePerpPathGolden(t *testing.T) {
	p, err := runner.LoadPerpPathFile("testdata/paths/TSLA_2026-01-16.csv")
	if err != nil {
		t.Fatal(err)
	}
	if p.Interval != runner.Interval4h || len(p.Candles) != 21 {
		t.Fatalf("interval %q candles %d", p.Interval, len(p.Candles))
	}
	c := p.Candles[0]
	if !c.Start.Equal(utc("2026-01-17T00:00:00Z")) || !c.Open.Equal(price(t, "437.71")) || !c.High.Equal(price(t, "437.86")) ||
		!c.Low.Equal(price(t, "437.29")) || !c.Close.Equal(price(t, "437.6")) || c.Trades != 1666 {
		t.Errorf("first candle = %+v", c)
	}
	if c.Volume.String() != "644.605000000000000000" {
		t.Errorf("volume = %v", c.Volume)
	}
	if g := p.Gaps(); len(g) != 0 {
		t.Errorf("gaps = %v, want none", g)
	}
}

func TestD32_PerpPathCoverageFlagsFourHourBoundary(t *testing.T) {
	p, err := runner.LoadPerpPathFile("testdata/paths/TSLA_2026-01-16.csv")
	if err != nil {
		t.Fatal(err)
	}
	cov := p.Coverage(utc("2026-01-16T21:00:00Z"), utc("2026-01-20T14:30:00Z"))
	// 4h candles are UTC aligned: nothing before 00:00 UTC and nothing after 12:00 UTC.
	if cov.Lead.String() != "3h0m0s" || cov.Trail.String() != "2h30m0s" || cov.Missing != 0 {
		t.Fatalf("coverage = %+v, want lead 3h trail 2h30m missing 0", cov)
	}
	q, err := runner.LoadPerpPathFile("testdata/paths/NVDA_2026-11-06.csv")
	if err != nil {
		t.Fatal(err)
	}
	full := q.Coverage(utc("2026-11-06T21:00:00Z"), utc("2026-11-09T14:30:00Z"))
	if full.Lead != 0 || full.Trail != 0 || full.Missing != 0 {
		t.Fatalf("15m path coverage = %+v, want none uncovered", full)
	}
}

func TestD32_ParsePerpPathRejects(t *testing.T) {
	row := func(start, hi, lo, op, cl, iv string) string {
		return fmt.Sprintf("%s,x,%s,%s,%s,%s,1,1,%s\n", start, op, hi, lo, cl, iv)
	}
	base := row("2026-11-06T21:00:00+00:00", "101", "99", "100", "100", "15m")
	cases := map[string]string{
		"empty":            "",
		"header only":      pathHeader + "\n",
		"wrong header":     "t,t_et,open,high,low,close,volume,trades,interval\n" + base,
		"unknown interval": pathHeader + "\n" + row("2026-11-06T21:00:00+00:00", "101", "99", "100", "100", "5m"),
		"mixed intervals":  pathHeader + "\n" + base + row("2026-11-06T21:15:00+00:00", "101", "99", "100", "100", "1h"),
		"not ascending":    pathHeader + "\n" + base + row("2026-11-06T21:00:00+00:00", "101", "99", "100", "100", "15m"),
		"descending":       pathHeader + "\n" + row("2026-11-06T21:15:00+00:00", "101", "99", "100", "100", "15m") + base,
		"misaligned":       pathHeader + "\n" + row("2026-11-06T21:07:00+00:00", "101", "99", "100", "100", "15m"),
		"high below close": pathHeader + "\n" + row("2026-11-06T21:00:00+00:00", "100", "99", "100", "100.5", "15m"),
		"high below open":  pathHeader + "\n" + row("2026-11-06T21:00:00+00:00", "100", "99", "100.5", "100", "15m"),
		"low above open":   pathHeader + "\n" + row("2026-11-06T21:00:00+00:00", "101", "100.5", "100", "100.6", "15m"),
		"low above close":  pathHeader + "\n" + row("2026-11-06T21:00:00+00:00", "101", "100.5", "100.6", "100", "15m"),
		"price garbage":    pathHeader + "\n" + row("2026-11-06T21:00:00+00:00", "101", "99", "x", "100", "15m"),
		"price zero":       pathHeader + "\n" + row("2026-11-06T21:00:00+00:00", "101", "0", "100", "100", "15m"),
		"bad time":         pathHeader + "\n" + row("later", "101", "99", "100", "100", "15m"),
		"oversized price":  pathHeader + "\n" + row("2026-11-06T21:00:00+00:00", strings.Repeat("9", runner.MaxFieldLen+1), "99", "100", "100", "15m"),
		"short row":        pathHeader + "\n2026-11-06T21:00:00+00:00,x,100\n",
		"bare quote":       pathHeader + "\n" + strings.Replace(base, "x", "x\"y", 1),
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := runner.ParsePerpPath(strings.NewReader(content)); !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("err = %v, want ErrInvalidValue", err)
			}
		})
	}
}

func TestD32_PerpPathGaps(t *testing.T) {
	p, err := runner.ParsePerpPath(strings.NewReader(pathCSV("15m",
		[2]string{"2026-11-06T21:00:00+00:00", "99"},
		[2]string{"2026-11-06T21:15:00+00:00", "99"},
		[2]string{"2026-11-06T22:00:00+00:00", "99"}))) // 21:30 and 21:45 are missing
	if err != nil {
		t.Fatal(err)
	}
	g := p.Gaps()
	if len(g) != 2 || !g[0].Equal(utc("2026-11-06T21:30:00Z")) || !g[1].Equal(utc("2026-11-06T21:45:00Z")) {
		t.Fatalf("gaps = %v", g)
	}
	if cov := p.Coverage(utc("2026-11-06T21:00:00Z"), utc("2026-11-06T22:15:00Z")); cov.Missing != 2 || cov.Lead != 0 || cov.Trail != 0 {
		t.Errorf("coverage = %+v", cov)
	}
}

func TestD32_WorstDrawdownPPM(t *testing.T) {
	p, err := runner.ParsePerpPath(strings.NewReader(pathCSV("15m",
		[2]string{"2026-11-06T21:00:00+00:00", "90"},   // ends 21:15
		[2]string{"2026-11-06T21:15:00+00:00", "98"},   // 21:15-21:30
		[2]string{"2026-11-06T21:30:00+00:00", "97.5"}, // 21:30-21:45
		[2]string{"2026-11-06T21:45:00+00:00", "80"}))) // starts at the window end below
	if err != nil {
		t.Fatal(err)
	}
	fri := price(t, "100")
	cases := []struct {
		name     string
		from, to string
		want     int64
	}{
		{"window covers candles 2 and 3", "2026-11-06T21:15:00Z", "2026-11-06T21:45:00Z", -25000},
		{"candle ending exactly at from is excluded", "2026-11-06T21:15:00Z", "2026-11-06T21:30:00Z", -20000},
		{"candle overlapping from by a second is included", "2026-11-06T21:14:59Z", "2026-11-06T21:30:00Z", -100000},
		{"candle starting exactly at to is excluded", "2026-11-06T21:15:00Z", "2026-11-06T21:45:00Z", -25000},
		{"candle starting one second before to is included", "2026-11-06T21:15:00Z", "2026-11-06T21:45:01Z", -200000},
	}
	for _, tc := range cases {
		got, err := p.WorstDrawdownPPM(fri, utc(tc.from), utc(tc.to))
		if err != nil || got != tc.want {
			t.Errorf("%s: %d, %v; want %d", tc.name, got, err, tc.want)
		}
	}
}

func TestD32_WorstDrawdownRoundsDownAndAllowsRise(t *testing.T) {
	p, err := runner.ParsePerpPath(strings.NewReader(pathCSV("15m", [2]string{"2026-11-06T21:00:00+00:00", "99.9999"})))
	if err != nil {
		t.Fatal(err)
	}
	// low 99.9999 against 3: not meaningful; use a close of 100 -> -1 ppm exactly.
	if got, _ := p.WorstDrawdownPPM(price(t, "100"), utc("2026-11-06T21:00:00Z"), utc("2026-11-06T21:15:00Z")); got != -1 {
		t.Errorf("drawdown = %d, want -1", got)
	}
	// floor, not truncation: (99.9999-100.000001)/100.000001 = -1.01e-6 -> -2 ppm.
	if got, _ := p.WorstDrawdownPPM(price(t, "100.000001"), utc("2026-11-06T21:00:00Z"), utc("2026-11-06T21:15:00Z")); got != -2 {
		t.Errorf("drawdown = %d, want -2 (floor of -1.01)", got)
	}
	// A low above the close is a positive number, never clamped.
	if got, _ := p.WorstDrawdownPPM(price(t, "99"), utc("2026-11-06T21:00:00Z"), utc("2026-11-06T21:15:00Z")); got <= 0 {
		t.Errorf("drawdown = %d, want positive for a low above the close", got)
	}
}

func TestD32_WorstDrawdownErrors(t *testing.T) {
	p, err := runner.ParsePerpPath(strings.NewReader(pathCSV("15m", [2]string{"2026-11-06T21:00:00+00:00", "99"})))
	if err != nil {
		t.Fatal(err)
	}
	from, to := utc("2026-11-06T21:00:00Z"), utc("2026-11-06T21:15:00Z")
	if _, err := p.WorstDrawdownPPM(price(t, "100"), utc("2026-11-07T00:00:00Z"), utc("2026-11-07T01:00:00Z")); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("no overlap err = %v, want ErrNotFound", err)
	}
	if _, err := p.WorstDrawdownPPM(shared.Price{}, from, to); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("unset close err = %v", err)
	}
	if _, err := p.WorstDrawdownPPM(price(t, "100"), to, from); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("reversed window err = %v", err)
	}
	if _, err := p.WorstDrawdownPPM(price(t, "100"), from, from); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("empty window err = %v", err)
	}
}

func TestD32_CheckPath(t *testing.T) {
	ws := mustWeekends(t, weekendsCSV(nvdaRow))
	p, err := runner.LoadPerpPathFile("testdata/paths/NVDA_2026-11-06.csv")
	if err != nil {
		t.Fatal(err)
	}
	if err := ws[0].CheckPath(p); err != nil {
		t.Fatalf("matching path rejected: %v", err)
	}
	short := p
	short.Candles = p.Candles[:len(p.Candles)-1]
	if err := ws[0].CheckPath(short); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("short path err = %v, want ErrInvalidValue", err)
	}
	wrong := p
	wrong.Interval = runner.Interval1h
	if err := ws[0].CheckPath(wrong); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("interval mismatch err = %v, want ErrInvalidValue", err)
	}
}

func TestD32_LoadPerpPaths(t *testing.T) {
	ws, err := runner.LoadWeekendsFile("testdata/weekends_small.csv")
	if err != nil {
		t.Fatal(err)
	}
	paths, err := runner.LoadPerpPaths("testdata/paths", ws)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("paths = %d, want 2 (only weekends with a perp)", len(paths))
	}
	if p, ok := paths[runner.PathKey{Symbol: "NVDA", FriDate: utc("2026-11-06")}]; !ok || len(p.Candles) != 262 {
		t.Errorf("NVDA path missing or wrong: %v", ok)
	}
	if _, ok := paths[runner.PathKey{Symbol: "TSLA", FriDate: utc("2026-01-16")}]; !ok {
		t.Error("TSLA path missing")
	}
}

func TestD32_LoadPerpPathsMissingFileIsNotFound(t *testing.T) {
	ws := mustWeekends(t, weekendsCSV(setField(setField(nvdaRow, 0, "META"), 1, "2026-11-06")))
	if _, err := runner.LoadPerpPaths("testdata/paths", ws); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestD32_LoadPerpPathsChecksAgainstWeekendRow(t *testing.T) {
	ws := mustWeekends(t, weekendsCSV(setField(setField(nvdaRow, 9, "100"), 10, "100")))
	if _, err := runner.LoadPerpPaths("testdata/paths", ws); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v, want ErrInvalidValue (candle count differs from the weekend row)", err)
	}
}

func TestD32_RealPathsAgreeWithWeekendsFile(t *testing.T) {
	ws := realWeekends(t)
	paths, err := runner.LoadPerpPaths(realDir+"/paths", ws)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 161 {
		t.Fatalf("paths = %d, want 161", len(paths))
	}
	for _, w := range ws {
		if !w.HasPerp {
			continue
		}
		p := paths[runner.PathKey{Symbol: w.Symbol, FriDate: w.FriDate}]
		got, err := p.WorstDrawdownPPM(w.FriClose, w.WindowStart, w.WindowEnd)
		if err != nil {
			t.Errorf("%s %s: %v", w.Symbol, w.FriDate.Format("2006-01-02"), err)
			continue
		}
		if d := got - w.DrawdownPPM; d < -1 || d > 1 {
			t.Errorf("%s %s: recomputed drawdown %d ppm vs file %d ppm", w.Symbol, w.FriDate.Format("2006-01-02"), got, w.DrawdownPPM)
		}
		cov := p.Coverage(w.WindowStart, w.WindowEnd)
		if cov.Missing != 0 {
			t.Errorf("%s %s: %d missing candles; the manifest says there are none", w.Symbol, w.FriDate.Format("2006-01-02"), cov.Missing)
		}
		if w.HasFlag("4h_boundary_coverage") != (w.PerpInterval == runner.Interval4h) {
			t.Errorf("%s %s: 4h_boundary_coverage flag disagrees with interval %s", w.Symbol, w.FriDate.Format("2006-01-02"), w.PerpInterval)
		}
		if w.PerpInterval == runner.Interval15m && (cov.Lead != 0 || cov.Trail != 0) {
			t.Errorf("%s %s: 15m path must cover the window, lead %v trail %v", w.Symbol, w.FriDate.Format("2006-01-02"), cov.Lead, cov.Trail)
		}
		if w.PerpInterval == runner.Interval4h && (cov.Lead == 0 && cov.Trail == 0) {
			t.Errorf("%s %s: 4h path must leave at least one window end uncovered (DST weekends start on a 4h UTC boundary, so lead may be 0), lead %v trail %v", w.Symbol, w.FriDate.Format("2006-01-02"), cov.Lead, cov.Trail)
		}
	}
}

// Official prices

func TestFR_BT_02_OfficialPricesGolden(t *testing.T) {
	o, err := runner.LoadOfficialPricesFile("testdata/official_small.csv")
	if err != nil {
		t.Fatal(err)
	}
	if o.Len() != 8 {
		t.Fatalf("len = %d, want 8", o.Len())
	}
	s, err := o.Session("TSLA", utc("2025-09-12"))
	if err != nil || !s.Open.Equal(price(t, "370.94")) || !s.Close.Equal(price(t, "395.94")) {
		t.Fatalf("session = %+v, %v", s, err)
	}
	// Any instant on the UTC calendar day addresses the session.
	if s2, err := o.Session("TSLA", utc("2025-09-12T17:45:00Z")); err != nil || !s2.Close.Equal(s.Close) {
		t.Errorf("midday lookup = %+v, %v", s2, err)
	}
	for name, tc := range map[string]struct {
		sym, date string
	}{"unknown symbol": {"META", "2025-09-12"}, "unknown date": {"TSLA", "2025-09-13"}, "lowercase symbol": {"tsla", "2025-09-12"}} {
		if _, err := o.Session(tc.sym, utc(tc.date)); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", name, err)
		}
	}
}

func TestFR_BT_02_OfficialPricesRejects(t *testing.T) {
	const h = "date,symbol,open,close\n"
	cases := map[string]string{
		"empty":           "",
		"wrong header":    "day,symbol,open,close\n2025-09-12,TSLA,1,2\n",
		"short row":       h + "2025-09-12,TSLA,1\n",
		"long row":        h + "2025-09-12,TSLA,1,2,3\n",
		"bad date":        h + "12/09/2025,TSLA,1,2\n",
		"empty symbol":    h + "2025-09-12,,1,2\n",
		"open zero":       h + "2025-09-12,TSLA,0,2\n",
		"close negative":  h + "2025-09-12,TSLA,1,-2\n",
		"price garbage":   h + "2025-09-12,TSLA,x,2\n",
		"price 7 decimal": h + "2025-09-12,TSLA,1.0000001,2\n",
		"oversized":       h + "2025-09-12,TSLA," + strings.Repeat("9", runner.MaxFieldLen+1) + ",2\n",
		"huge digits":     h + "2025-09-12,TSLA," + strings.Repeat("9", 2<<20) + ",2\n",
		"bare quote":      h + "2025-09-12,TS\"LA,1,2\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := runner.ParseOfficialPrices(strings.NewReader(content)); !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("err = %v, want ErrInvalidValue", err)
			}
		})
	}
	if _, err := runner.ParseOfficialPrices(strings.NewReader(h + "2025-09-12,TSLA,1,2\n2025-09-12,TSLA,3,4\n")); !errors.Is(err, shared.ErrConflict) {
		t.Errorf("duplicate err = %v, want ErrConflict", err)
	}
}

func TestFR_BT_02_RealOfficialPrices(t *testing.T) {
	o, err := runner.LoadOfficialPricesFile(realDir + "/official_prices.csv")
	if err != nil {
		t.Fatal(err)
	}
	if o.Len() != 963 {
		t.Fatalf("len = %d, want 963", o.Len())
	}
	s, err := o.Session("META", utc("2025-08-19"))
	if err != nil || !s.Open.Equal(price(t, "767.12")) || !s.Close.Equal(price(t, "751.48")) {
		t.Fatalf("session = %+v, %v", s, err)
	}
}

func TestFR_BT_02_CheckOfficial(t *testing.T) {
	o, err := runner.LoadOfficialPricesFile("testdata/official_small.csv")
	if err != nil {
		t.Fatal(err)
	}
	ws, err := runner.LoadWeekendsFile("testdata/weekends_small.csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range ws {
		if err := w.CheckOfficial(o); err != nil {
			t.Errorf("%s %v: %v", w.Symbol, w.FriDate, err)
		}
	}
	bad := ws[1]
	bad.FriClose = price(t, "395.95")
	if err := bad.CheckOfficial(o); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("close mismatch err = %v", err)
	}
	bad = ws[1]
	bad.MonOpen = price(t, "423.14")
	if err := bad.CheckOfficial(o); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("open mismatch err = %v", err)
	}
	empty, _ := runner.ParseOfficialPrices(strings.NewReader("date,symbol,open,close\n"))
	if err := ws[1].CheckOfficial(empty); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("missing session err = %v, want ErrNotFound", err)
	}
}

// Overnight boats

func TestFR_BT_02_OvernightBoatsGolden(t *testing.T) {
	b, err := runner.LoadOvernightBoatsFile("testdata/boats_small.csv")
	if err != nil {
		t.Fatal(err)
	}
	fri := utc("2025-09-12")
	bars := b.Bars("TSLA", fri)
	if len(bars) != 2 || !bars[0].Start.Equal(utc("2025-09-15T00:00:00Z")) || !bars[1].Start.Equal(utc("2025-09-15T00:02:00Z")) {
		t.Fatalf("bars = %+v", bars)
	}
	if !bars[1].Open.Equal(price(t, "20")) || !bars[1].High.Equal(price(t, "21")) || !bars[1].Low.Equal(price(t, "19")) || !bars[1].Close.Equal(price(t, "20.5")) || bars[1].Trades != 9 || !bars[1].VWAP.Equal(price(t, "20")) {
		t.Errorf("second bar = %+v", bars[1])
	}
	if got := bars[1].Volume.String(); got != "300.000000000000000000" {
		t.Errorf("volume = %s", got)
	}
	v, err := b.VWAP("TSLA", fri)
	if err != nil || !v.Equal(price(t, "17.5")) { // (100*10 + 300*20) / 400
		t.Errorf("vwap = %v, %v; want 17.5", v, err)
	}
	if m, err := b.MissingMinutes("TSLA", fri); err != nil || m != runner.BoatsWindowMinutes-2 {
		t.Errorf("missing = %d, %v; want %d", m, err, runner.BoatsWindowMinutes-2)
	}
	if got := len(b.Bars("NVDA", fri)); got != 1 {
		t.Errorf("NVDA bars = %d, want 1 (symbols are separate)", got)
	}
	if len(b.Bars("META", fri)) != 0 || len(b.Bars("TSLA", utc("2030-01-04"))) != 0 {
		t.Error("unknown symbol or weekend must give no bars")
	}
}

func TestFR_BT_02_BoatsVWAPRoundsDown(t *testing.T) {
	b, err := runner.LoadOvernightBoatsFile("testdata/boats_small.csv")
	if err != nil {
		t.Fatal(err)
	}
	// (1.000001*1 + 1.000002*2) / 3 = 1.0000016666.. -> 1.000001
	v, err := b.VWAP("TSLA", utc("2025-09-19"))
	if err != nil || !v.Equal(price(t, "1.000001")) {
		t.Fatalf("vwap = %v, %v; want 1.000001", v, err)
	}
}

func TestFR_BT_02_BoatsNoBarsIsNotFound(t *testing.T) {
	b, err := runner.LoadOvernightBoatsFile("testdata/boats_small.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.VWAP("META", utc("2025-09-12")); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("VWAP err = %v, want ErrNotFound", err)
	}
	if _, err := b.MissingMinutes("META", utc("2025-09-12")); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("MissingMinutes err = %v, want ErrNotFound", err)
	}
}

func TestFR_BT_02_BoatsZeroVolumeIsInvalid(t *testing.T) {
	content := "symbol,weekend_fri,sunday,t_utc,t_et,open,high,low,close,volume,trades,vwap\n" +
		"TSLA,2025-09-12,2025-09-14,2025-09-15T00:00:00Z,x,1,1,1,1,0,0,1.000000\n"
	b, err := runner.ParseOvernightBoats(strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.VWAP("TSLA", utc("2025-09-12")); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v, want ErrInvalidValue", err)
	}
}

func TestFR_BT_02_BoatsRejects(t *testing.T) {
	const h = "symbol,weekend_fri,sunday,t_utc,t_et,open,high,low,close,volume,trades,vwap\n"
	const ok = "TSLA,2025-09-12,2025-09-14,2025-09-15T00:00:00Z,x,1,1,1,1,5,1,1.000000"
	cases := map[string]string{
		"empty":           "",
		"wrong header":    strings.Replace(h, "vwap", "vw", 1) + ok + "\n",
		"short row":       h + "TSLA,2025-09-12\n",
		"bad fri":         h + setField(ok, 1, "friday") + "\n",
		"bad time":        h + setField(ok, 3, "midnight") + "\n",
		"empty symbol":    h + setField(ok, 0, "") + "\n",
		"price zero":      h + setField(ok, 5, "0") + "\n",
		"vwap negative":   h + setField(ok, 11, "-1") + "\n",
		"volume garbage":  h + setField(ok, 9, "lots") + "\n",
		"trades garbage":  h + setField(ok, 10, "x") + "\n",
		"trades negative": h + setField(ok, 10, "-1") + "\n",
		"oversized":       h + setField(ok, 5, strings.Repeat("9", runner.MaxFieldLen+1)) + "\n",
		"huge digits":     h + setField(ok, 9, strings.Repeat("9", 2<<20)) + "\n",
		"bare quote":      h + setField(ok, 0, "TS\"LA") + "\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := runner.ParseOvernightBoats(strings.NewReader(content)); !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("err = %v, want ErrInvalidValue", err)
			}
		})
	}
	if _, err := runner.ParseOvernightBoats(strings.NewReader(h + ok + "\n" + ok + "\n")); !errors.Is(err, shared.ErrConflict) {
		t.Errorf("duplicate bar err = %v, want ErrConflict", err)
	}
}

func TestFR_BT_02_RealBoatsAgreeWithWeekendsFile(t *testing.T) {
	b, err := runner.LoadOvernightBoatsFile(realDir + "/overnight_boats.csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range realWeekends(t) {
		id := fmt.Sprintf("%s %s", w.Symbol, w.FriDate.Format("2006-01-02"))
		bars := b.Bars(w.Symbol, w.FriDate)
		if len(bars) != w.BoatsBars {
			t.Errorf("%s: %d bars, weekends.csv says %d", id, len(bars), w.BoatsBars)
		}
		if w.BoatsBars == 0 {
			if !w.HasFlag("no_boats_data") {
				t.Errorf("%s: no bars but no no_boats_data flag", id)
			}
			if _, err := b.VWAP(w.Symbol, w.FriDate); !errors.Is(err, shared.ErrNotFound) {
				t.Errorf("%s: VWAP err = %v, want ErrNotFound", id, err)
			}
			continue
		}
		v, err := b.VWAP(w.Symbol, w.FriDate)
		if err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		// weekends.csv rounds the VWAP to 4 decimals (100 micro-dollars).
		diff := new(bigInt).Sub(v.Micros(), w.SunBoatsVWAP.Micros())
		if diff.CmpAbs(bigOf(100)) > 0 {
			t.Errorf("%s: vwap %v vs file %v", id, v, w.SunBoatsVWAP)
		}
		miss, err := b.MissingMinutes(w.Symbol, w.FriDate)
		if err != nil || miss != runner.BoatsWindowMinutes-w.BoatsBars {
			t.Errorf("%s: missing %d (%v), want %d", id, miss, err, runner.BoatsWindowMinutes-w.BoatsBars)
		}
		var flagged int
		for _, f := range w.Flags {
			if n, ok := strings.CutPrefix(f, "boats_"); ok {
				if _, err := fmt.Sscanf(n, "%d_missing_min", &flagged); err != nil {
					t.Errorf("%s: unparsable boats flag %q: %v", id, f, err)
				}
			}
		}
		if flagged != miss {
			t.Errorf("%s: missing %d but flags %v", id, miss, w.Flags)
		}
	}
}
