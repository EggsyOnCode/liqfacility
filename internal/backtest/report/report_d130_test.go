package report_test

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/report"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/config"
)

// heavyBacktest is the reduced grid with every capital-heavy level, all three discounts and two boosts: enough to see the
// capital-heavy labels, the 1 - d line of every tested discount and a gate that opens (100% and 150%).
func heavyBacktest() config.Backtest {
	b := report.ReducedBacktest()
	b.CapacitySweepBP = []int{500, 2500, 7500, 10000, 15000}
	b.DiscountSweepBP = []int{200, 300, 500}
	return b
}

// lowBacktest has only a capacity at which the coverage gate cannot open (5% of the collateral against a stress sale of
// most of it).
func lowBacktest() config.Backtest {
	b := report.ReducedBacktest()
	b.CapacitySweepBP = []int{500}
	return b
}

type custom struct {
	once sync.Once
	out  *report.Output
	err  error
}

func (c *custom) get(t *testing.T, bt config.Backtest) *report.Output {
	t.Helper()
	c.once.Do(func() {
		c.out, c.err = report.GenerateWith(context.Background(), root, report.Options{Grid: report.GridReduced, Backtest: &bt})
	})
	if c.err != nil {
		t.Fatalf("GenerateWith: %v", c.err)
	}
	return c.out
}

var heavy, low custom

func heavyMD(t *testing.T) string { return string(heavy.get(t, heavyBacktest()).Markdown) }
func lowMD(t *testing.T) string   { return string(low.get(t, lowBacktest()).Markdown) }

const (
	hRequired = "### Required capacity"
	hByLevel  = "### Headline by capacity level"
	hAnalytic = "### Analytic vs simulated required capacity"
	hOneMinus = "### The 1 - d line"
	hMethod   = "### Method: the stress sale"
	hCalib    = "### Stress calibration"
)

// D-130 (5): section 6 leads with the required capacity table, keeps the per-capacity table below it, then the analytic
// series, the 1 - d line and the method.
func TestFR_BL_15_Section6LeadsWithTheRequiredCapacityTable(t *testing.T) {
	sec := section(t, md(t), h6)
	last := -1
	for _, h := range []string{hRequired, hByLevel, hAnalytic, hOneMinus, hMethod} {
		i := strings.Index(sec, "\n"+h)
		if i < 0 && strings.HasPrefix(sec, h) {
			i = 0
		}
		if i < 0 {
			t.Errorf("section 6 has no %q", h)
			continue
		}
		if i <= last {
			t.Errorf("%q is out of order in section 6", h)
		}
		last = i
	}
	if first := strings.Index(sec, "|"); first < 0 || first > strings.Index(sec, hByLevel) {
		t.Error("the first table of section 6 is not the required capacity table")
	}
}

var requiredCell = regexp.MustCompile(`^[0-9]+%( \(capital-heavy\))?, discount [0-9]+ bp, gate open in [0-9]+% of scenarios(, fee-dependent)?(, fragile)?$`)

// D-130 (5): rows lltvBoost above lltvBase, columns calibrated stress and 15%; each cell is "not achievable" or a capacity level
// with the discount, the share of scenarios in which the gate opened and the marks.
func TestFR_BL_15_RequiredCapacityTableShape(t *testing.T) {
	for name, doc := range map[string]string{"reduced": md(t), "heavy": heavyMD(t)} {
		sec := section(t, doc, hRequired)
		rows := tableWithHeader(sec, "lltvBoost")
		if len(rows) < 3 {
			t.Fatalf("%s: required capacity table has %d rows", name, len(rows))
		}
		if len(rows[0]) != 3 || !strings.Contains(rows[0][1], "Calibrated stress") || !strings.Contains(rows[0][2], "15% stress") {
			t.Fatalf("%s: header %v, want lltvBoost | Calibrated stress | 15%% stress", name, rows[0])
		}
		want := report.ReducedBacktest().LLTVBoostSweepBP
		if len(rows[2:]) != len(want) {
			t.Fatalf("%s: %d rows, want one per swept lltvBoost above lltvBase: %v", name, len(rows[2:]), want)
		}
		for i, row := range rows[2:] {
			if row[0] != fmt.Sprintf("%d%%", want[i]/100) {
				t.Errorf("%s: row %d is %q, want %d%%", name, i, row[0], want[i]/100)
			}
			for _, c := range row[1:] {
				if c != "not achievable" && !requiredCell.MatchString(c) {
					t.Errorf("%s: cell %q is neither \"not achievable\" nor a capacity with discount, gate share and marks", name, c)
				}
			}
		}
	}
}

// D-130 (1): with only 5% capacity the gate cannot open, so every per-capacity row reads "not achievable: coverage gate
// never opened" and every required capacity cell is "not achievable".
func TestFR_BL_15_AGateThatNeverOpenedIsNotAchievable(t *testing.T) {
	doc := lowMD(t)
	sec := section(t, doc, h6)
	rows := tableWithHeader(section(t, doc, hByLevel), "Headline lltvBoost")
	if len(rows) < 4 {
		t.Fatalf("per-capacity table has %d rows", len(rows))
	}
	col := -1
	for i, c := range rows[0] {
		if c == "Headline lltvBoost" {
			col = i
		}
	}
	for _, row := range rows[2:] {
		if row[col] != "not achievable: coverage gate never opened" {
			t.Errorf("row %v: %q, want \"not achievable: coverage gate never opened\"", row, row[col])
		}
	}
	for _, row := range tableWithHeader(section(t, doc, hRequired), "lltvBoost")[2:] {
		for _, c := range row[1:] {
			if c != "not achievable" {
				t.Errorf("required capacity cell %q with a gate that never opened", c)
			}
		}
	}
	_ = sec
}

// D-130 (2): levels at or above 75% are labelled "capital-heavy" wherever they appear in the grid; lower levels are not.
func TestFR_BL_14_CapacityLevelsFrom75PercentAreLabelledCapitalHeavy(t *testing.T) {
	doc := heavyMD(t)
	sec6 := section(t, doc, h6)
	for _, want := range []string{"| 75% (capital-heavy) |", "| 100% (capital-heavy) |", "| 150% (capital-heavy) |", "| 25% |", "| 5% |"} {
		mustContain(t, sec6, want)
	}
	for _, bad := range []string{"| 25% (capital-heavy)", "| 5% (capital-heavy)"} {
		if strings.Contains(doc, bad) {
			t.Errorf("a level below 75%% is labelled capital-heavy: %q", bad)
		}
	}
	mustContain(t, section(t, doc, h3), "Capacity 75% (capital-heavy)", "Capacity 150% (capital-heavy)", "Capacity 25% ")
	mustContain(t, section(t, doc, h4), "75% (capital-heavy)")
	mustContain(t, section(t, doc, h5), "75% (capital-heavy)")
	// Coverage reaches the minimum at 100% and 150%: those rows are not "gate never opened".
	for _, row := range tableWithHeader(section(t, doc, hByLevel), "Headline lltvBoost")[2:] {
		if (strings.HasPrefix(row[0], "100%") || strings.HasPrefix(row[0], "150%")) && strings.Contains(strings.Join(row, " "), "gate never opened") {
			t.Errorf("row %v: the gate cannot stay closed at %s of the collateral", row, row[0])
		}
	}
}

// D-130 (4): the per-asset calibrated stress is reported with the closure that set it and equals runner.CalibrateStress over
// the committed weekends and weeknights; the 15% sensitivity is kept.
func TestFR_BL_14_CalibrationTableMatchesTheCommittedClosures(t *testing.T) {
	td := filepath.Join(root, "testdata")
	main, err := runner.LoadWeekendsFile(filepath.Join(td, "weekends", "weekends.csv"))
	if err != nil {
		t.Fatal(err)
	}
	coin, err := runner.LoadWeekendsFile(filepath.Join(td, "coin_mstr", "weekends.csv"))
	if err != nil {
		t.Fatal(err)
	}
	nights, err := runner.LoadWeeknightsFile(filepath.Join(td, "weeknights", "weeknights.csv"))
	if err != nil {
		t.Fatal(err)
	}
	all := append(append(append([]runner.Weekend{}, main...), coin...), nights...)
	sec := section(t, md(t), hCalib)
	rows := tableWithHeader(sec, "Asset")
	if len(rows) != 2+5 {
		t.Fatalf("calibration table has %d rows, want a header, a separator and 5 assets", len(rows))
	}
	col := map[string]int{}
	for i, c := range rows[0] {
		col[c] = i
	}
	for _, name := range []string{"Asset", "Calibrated stress drop (bp)", "Worst downside move (ppm)", "Closure", "Floored"} {
		if _, ok := col[name]; !ok {
			t.Fatalf("header %v lacks %q", rows[0], name)
		}
	}
	for i, sym := range []string{"TSLA", "NVDA", "META", "COIN", "MSTR"} {
		row := rows[2+i]
		want, err := runner.CalibrateStress(sym, all, 1500, 500)
		if err != nil {
			t.Fatal(err)
		}
		if row[col["Asset"]] != sym || row[col["Calibrated stress drop (bp)"]] != strconv.FormatInt(want.DropBP, 10) ||
			row[col["Worst downside move (ppm)"]] != strconv.FormatInt(want.WorstPPM, 10) {
			t.Errorf("row %v, want %s %d bp %d ppm", row, sym, want.DropBP, want.WorstPPM)
		}
		if want.Closure != "" && row[col["Closure"]] != want.Closure {
			t.Errorf("%s: closure %q, want %q", sym, row[col["Closure"]], want.Closure)
		}
		if got := row[col["Floored"]]; got != map[bool]string{true: "yes", false: "no"}[want.Floored] {
			t.Errorf("%s: floored %q, want %v", sym, got, want.Floored)
		}
		if want.DropBP < 500 {
			t.Errorf("%s: calibrated drop %d bp below the 500 bp floor", sym, want.DropBP)
		}
	}
	mustContain(t, sec, "15%", "1.5 x", "500 bp")
}

// D-130 (3) and (c): the analytic vs simulated series is a Markdown table and a deterministic CSV with the same rows;
// the difference is simulated minus analytic.
func TestFR_BL_15_AnalyticVersusSimulatedSeriesTableAndCSV(t *testing.T) {
	out := generated(t)
	rows := tableWithHeader(section(t, string(out.Markdown), hAnalytic), "LLTV")
	if len(rows) < 3 {
		t.Fatalf("analytic table has %d rows", len(rows))
	}
	want := []string{"LLTV", "Stress", "Asset", "Stress drop (bp)", "Analytic required capacity (bp)", "Simulated required capacity (bp)", "Difference (bp)"}
	if strings.Join(rows[0], "|") != strings.Join(want, "|") {
		t.Fatalf("header %v, want %v", rows[0], want)
	}
	csv := strings.Split(strings.TrimSpace(string(out.Files["required_capacity.csv"])), "\n")
	if csv[0] != "lltv_bp,stress,asset,stress_drop_bp,analytic_bp,simulated_bp,difference_bp" {
		t.Fatalf("csv header %q", csv[0])
	}
	data := rows[2:]
	if len(csv)-1 != len(data) {
		t.Fatalf("csv has %d rows, table %d", len(csv)-1, len(data))
	}
	// Per swept lltvBoost: 5 assets x 2 stress levels.
	if n := 5 * 2 * len(report.ReducedBacktest().LLTVBoostSweepBP); len(data) != n {
		t.Errorf("%d rows, want %d (lltvBoost x 5 assets x calibrated and 15%%)", len(data), n)
	}
	for i, row := range data {
		f := strings.Split(csv[i+1], ",")
		if len(f) != 7 {
			t.Fatalf("csv row %q", csv[i+1])
		}
		an, sim, diff := atoi(t, f[4]), atoi(t, f[5]), atoi(t, f[6])
		if diff != sim-an {
			t.Errorf("csv row %q: difference %d, want simulated - analytic = %d", csv[i+1], diff, sim-an)
		}
		if an < 0 || an > 10000 || sim < 0 || sim > 10000 {
			t.Errorf("csv row %q: capacity outside 0..10000 bp", csv[i+1])
		}
		if f[0] != strings.TrimSuffix(row[0], "%")+"00" || f[2] != row[2] || f[3] != row[3] || f[4] != row[4] || f[5] != row[5] || f[6] != row[6] {
			t.Errorf("table row %v and csv row %v disagree", row, f)
		}
		if strings.Contains(row[1], "15%") && row[3] != "1500" {
			t.Errorf("row %v: the 15%% case must use a 1500 bp drop", row)
		}
		if strings.Contains(row[1], "calibrated") && atoi(t, row[3]) < 500 {
			t.Errorf("row %v: calibrated drop below the floor", row)
		}
	}
}

// D-130 (7): the 1 - d line of every tested discount, in its own subsection, with what it means for lltvBoost 85%.
func TestFR_BL_15_OneMinusDLineForEveryTestedDiscount(t *testing.T) {
	sec := section(t, heavyMD(t), hOneMinus)
	rows := tableWithHeader(sec, "Discount (bp)")
	if len(rows) != 2+3 {
		t.Fatalf("1 - d table has %d rows, want 3 discounts", len(rows))
	}
	for i, want := range [][]string{{"200", "9800", "98%"}, {"300", "9700", "97%"}, {"500", "9500", "95%"}} {
		for j, c := range want {
			if rows[2+i][j] != c {
				t.Errorf("row %d: %v, want prefix %v", i, rows[2+i], want)
				break
			}
		}
	}
	mustContain(t, sec, "lltvBoost 85%", "cannot improve")
	// The drops that take a position at 85% to the line (1327, 1238, 1053 bp).
	mustContain(t, sec, "1327", "1238", "1053")
}

// D-130 (6): the method section states the formula and a worked example a reader can check by hand: L = 80%, T = 75%, x = 15%
// at the 500 bp discount (proceeds 77.1875%, quantity 95.5883%) and at the benchmark cap of 1000 bp (D-135: the full collateral,
// proceeds (1-x)(1-d) = 76.5000%), and explains why capacity of 50% or less stayed below 100% coverage.
func TestFR_BL_15_MethodSectionHasTheFormulaAndAWorkedExample(t *testing.T) {
	sec := section(t, md(t), hMethod)
	mustContain(t, sec,
		"(L - T(1-x)) / (1 - T/(1-d))", "proceeds / ((1-d)(1-x))", "worked example", "L = 80%", "T = 75%", "x = 15%",
		"77.1875%", "95.5883%", "1000 bp", "100%", "76.5000%", "capped at the debt", "50%")
}

// D-130: D+coverage appears once per stress level wherever the stress level matters.
func TestFR_BL_15_DCoverageIsShownAtBothStressLevels(t *testing.T) {
	doc := md(t)
	for _, h := range []string{h1, h2, h3, h4} {
		sec := section(t, doc, h)
		mustContain(t, sec, "D+coverage gated facility (calibrated stress)", "D+coverage gated facility (15% stress)")
	}
	mustContain(t, section(t, doc, h5), "calibrated stress", "15% stress")
}
