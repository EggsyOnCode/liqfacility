package report_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/report"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const (
	h1 = "## 1. Borrower cost per dollar repaid"
	h2 = "## 2. Unresolved exposure and worst LTV at the open"
	h3 = "## 3. Bad debt"
	h4 = "## 4. Provider P&L after hedging"
	h5 = "## 5. Coverage and residual risk"
	h6 = "## 6. Summary: headline result"
)

var sevenLabels = append(append([]string{}, allLabels...), "D+coverage gated facility")

// table returns the rows of every Markdown table of sec as trimmed cells, header and separator rows included.
func table(sec string) [][]string {
	var rows [][]string
	for _, line := range strings.Split(sec, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		rows = append(rows, cells)
	}
	return rows
}

func atoi(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("%q is not an integer: %v", s, err)
	}
	return n
}

func isNegative(cell string) bool {
	return regexp.MustCompile(`(^|[^0-9a-zA-Z])-[0-9]`).MatchString(cell)
}

func assertOrdered(t *testing.T, doc string, headings ...string) {
	t.Helper()
	last := -1
	for _, h := range headings {
		i := strings.Index(doc, "\n"+h)
		if i < 0 && strings.HasPrefix(doc, h) {
			i = 0
		}
		if i < 0 {
			t.Errorf("report has no %q section", h)
			continue
		}
		if i <= last {
			t.Errorf("%q is out of order", h)
		}
		last = i
	}
}

// FR-BL-15: the six sections come first, in the order of the SRS, ahead of the kept sections.
func TestFR_BL_15_SixSectionsInTheSRSOrderBeforeTheKeptSections(t *testing.T) {
	doc := md(t)
	assertOrdered(t, doc, h1, h2, h3, h4, h5, h6, "## Comparison", "## Impact sweep", "## Liquidity cliff", "## LLTV sweep", "## Weekends", "## Per-position breakdown", "## Caveats")
}

// FR-BL-15 (1) and D-109 (a): borrower cost per dollar repaid per strategy, with the commitment fees per dollar of debt
// beside the per-fill discount cost; for D and D+coverage the cost including fees is the sum of the two.
func TestFR_BL_15_Section1ShowsFeesBesideTheDiscountCostAndTheirSum(t *testing.T) {
	sec := section(t, md(t), h1)
	mustContain(t, sec, "Commitment fees per $ of debt (bp)", "Borrower cost including fees (bp)", "Discount cost per $ repaid (bp)", "A's bonus (bp)")
	for _, label := range sevenLabels {
		if !strings.Contains(sec, label) {
			t.Errorf("section 1 lacks the strategy %q", label)
		}
	}
	checked := 0
	for _, row := range table(sec) {
		if len(row) != 6 || (row[0] != "D facility" && !strings.HasPrefix(row[0], "D+coverage gated facility")) {
			continue
		}
		disc, err := strconv.Atoi(row[2])
		if err != nil {
			continue // n/a
		}
		fees, incl := atoi(t, row[3]), atoi(t, row[4])
		if disc+fees != incl {
			t.Errorf("row %v: discount cost %d + fees %d != cost including fees %d", row, disc, fees, incl)
		}
		checked++
	}
	if checked == 0 {
		t.Error("no D or D+coverage row with numbers in section 1")
	}
}

// FR-BL-15 (2).
func TestFR_BL_15_Section2ShowsUnresolvedExposureAndTheWorstLTVAtTheOpen(t *testing.T) {
	sec := section(t, md(t), h2)
	mustContain(t, sec, "Unresolved exposure (USD-h)", "Worst LTV at the open (bp)")
	for _, label := range sevenLabels {
		if !strings.Contains(sec, label) {
			t.Errorf("section 2 lacks the strategy %q", label)
		}
	}
}

// FR-BL-15 (3), D-140: the "highest LLTV with zero bad debt" table was removed because it saturates; section 3 shows the bad
// debt itself, one column per swept lltvBoost, one row per strategy, for the real closures and the synthetic shocks.
func TestFR_BL_15_Section3ShowsBadDebtPerLLTVAndStrategy(t *testing.T) {
	sec := section(t, md(t), h3)
	mustContain(t, sec, "removed per D-140", "Real closures (weekends and weeknights):", "Synthetic shocks:")
	for _, row := range table(sec) {
		for _, cell := range row {
			if strings.HasPrefix(cell, "Capacity ") {
				t.Errorf("section 3 still has a per-capacity column %q (the highest-LLTV table was removed)", cell)
			}
		}
	}
	rows := table(sec)
	if len(rows) == 0 {
		t.Fatal("no table in section 3")
	}
	for _, b := range report.ReducedBacktest().LLTVBoostSweepBP {
		want := fmt.Sprintf("lltvBoost %d%%", b/100)
		found := false
		for _, cell := range rows[0] {
			if cell == want {
				found = true
			}
		}
		if !found {
			t.Errorf("header %v has no column %q", rows[0], want)
		}
	}
	for _, label := range sevenLabels {
		if !strings.Contains(sec, "| "+label) {
			t.Errorf("section 3 lacks a row for %q", label)
		}
	}
}

// FR-BL-15 (4): provider P&L per discount and hedging cost; every negative cell is flagged and nothing else is.
func TestFR_BL_15_Section4FlagsEveryNegativeCell(t *testing.T) {
	sec := section(t, md(t), h4)
	mustContain(t, sec, "per discount", "[NEG]")
	for _, d := range report.ReducedBacktest().DiscountSweepBP {
		mustContain(t, sec, fmt.Sprintf("%d bp", d))
	}
	flagged := 0
	for _, row := range table(sec) {
		for _, cell := range row {
			if isNegative(cell) != strings.Contains(cell, "[NEG]") {
				t.Errorf("cell %q: negative %v but flagged %v", cell, isNegative(cell), strings.Contains(cell, "[NEG]"))
			}
			if strings.Contains(cell, "[NEG]") {
				flagged++
			}
		}
	}
	_ = flagged
}

// FR-BL-15 (4): the cell formatter flags exactly the negative amounts, including a negative amount that truncates to 0.00.
func TestFR_BL_15_PnLCellFlagsOnlyNegativeAmounts(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"1234.567", "1234.56"},
		{"0", "0.00"},
		{"-0.004", "-0.00 [NEG]"},
		{"-12.5", "-12.50 [NEG]"},
		{"0.01", "0.01"},
	}
	for _, c := range cases {
		m, err := shared.ParseMoney(c.in)
		if err != nil {
			t.Fatal(err)
		}
		if got := report.PnLCell(m); got != c.want {
			t.Errorf("PnLCell(%s) = %q, want %q", c.in, got, c.want)
		}
	}
}

// FR-BL-15 (5): coverage per weekend and asset, and the residual risk of the uncapped boost book.
func TestFR_BL_15_Section5HasCoveragePerWeekendAndTheResidualRiskOfTheBoostBook(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, h5)
	mustContain(t, sec, "Coverage per weekend and asset", "Residual risk", "Bad debt", "Unresolved exposure (USD-h)", "Worst LTV at the open (bp)",
		"liquidation threshold lltvBoost")
	heads := regexp.MustCompile(`(?m)^### Real weekend ([A-Z]+ \d{4}-\d{2}-\d{2})$`).FindAllStringSubmatch(doc, -1)
	if len(heads) == 0 {
		t.Fatal("no real weekends")
	}
	for _, h := range heads {
		if !strings.Contains(sec, "| "+h[1]+" |") {
			t.Errorf("section 5 has no coverage row for %q", h[1])
		}
	}
	for _, b := range report.ReducedBacktest().LLTVBoostSweepBP {
		mustContain(t, sec, fmt.Sprintf("%d%%", b/100))
	}
}

// FR-BL-15 (6) and D-109: one row per capacity level; each is a headline cell or "not achievable"; the marks follow the figures.
func TestFR_BL_15_Section6HeadlineRowsAreConsistentWithTheirMarks(t *testing.T) {
	sec := section(t, md(t), h6)
	rows := tableWithHeader(sec, "Headline lltvBoost")
	if len(rows) < 3 {
		t.Fatalf("section 6 per-capacity table has %d rows", len(rows))
	}
	header := rows[0]
	col := map[string]int{}
	for i, c := range header {
		col[c] = i
	}
	for _, name := range []string{"Capacity", "Headline lltvBoost", "Discount (bp)", "A's bonus (bp)", "Borrower cost incl. fees (bp)",
		"Stress", "Provider P&L 0 bp", "Provider P&L 50 bp", "Provider P&L 150 bp", "P&L excl. fees (50 bp)", "Worst scenario P&L (50 bp)", "Marks"} {
		if _, ok := col[name]; !ok {
			t.Fatalf("section 6 header %v lacks %q", header, name)
		}
	}
	levels := report.ReducedBacktest().CapacitySweepBP
	data := rows[2:]
	// D-130: one row per capacity level and stress level (calibrated, then 15%).
	if len(data) != 2*len(levels) {
		t.Fatalf("%d capacity rows, want %d (a row per capacity and stress level)", len(data), 2*len(levels))
	}
	for i, row := range data {
		if want := capacityCell(levels[i/2]); row[col["Capacity"]] != want {
			t.Errorf("row %d capacity %q, want %q", i, row[col["Capacity"]], want)
		}
		if want := []string{"calibrated", "15%"}[i%2]; !strings.Contains(row[col["Stress"]], want) {
			t.Errorf("row %d stress %q, want %q", i, row[col["Stress"]], want)
		}
		if strings.Contains(row[col["Headline lltvBoost"]], "not achievable") {
			continue
		}
		cost, bonus := atoi(t, row[col["Borrower cost incl. fees (bp)"]]), atoi(t, row[col["A's bonus (bp)"]])
		if cost >= bonus || bonus == 0 {
			t.Errorf("row %v: cost including fees %d is not below A's bonus %d", row, cost, bonus)
		}
		if isNegative(row[col["Provider P&L 50 bp"]]) {
			t.Errorf("row %v: headline with negative provider P&L at 50 bp", row)
		}
		marks := row[col["Marks"]]
		if got, want := strings.Contains(marks, "fee-dependent"), !isPositive(row[col["P&L excl. fees (50 bp)"]]); got != want {
			t.Errorf("row %v: fee-dependent mark %v, want %v (P&L excluding fees <= 0)", row, got, want)
		}
		if got, want := strings.Contains(marks, "fragile"), isNegative(row[col["Worst scenario P&L (50 bp)"]]); got != want {
			t.Errorf("row %v: fragile mark %v, want %v (worst scenario negative)", row, got, want)
		}
	}
}

// capacityCell is how a capacity level is printed: "75% (capital-heavy)" from 75% (D-130 (2)), "25%" below.
func capacityCell(bp int) string {
	if bp >= 7500 {
		return fmt.Sprintf("%d%% (capital-heavy)", bp/100)
	}
	return fmt.Sprintf("%d%%", bp/100)
}

// tableWithHeader returns the rows of the first table of sec whose header row has a cell equal to head.
func tableWithHeader(sec, head string) [][]string {
	var cur [][]string
	flush := func() [][]string {
		if len(cur) > 0 {
			for _, c := range cur[0] {
				if c == head {
					return cur
				}
			}
		}
		return nil
	}
	for _, line := range strings.Split(sec, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "|") {
			if r := flush(); r != nil {
				return r
			}
			cur = nil
			continue
		}
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		cur = append(cur, cells)
	}
	return flush()
}

func isPositive(cell string) bool {
	m := regexp.MustCompile(`^[0-9]+(\.[0-9]+)?`).FindString(cell)
	return m != "" && strings.Trim(m, "0.") != ""
}

// FR-BL-15: kept sections and data caveats.
func TestFR_BL_15_KeepsThePositionBreakdownLiquidityCliffAndTheDataCaveats(t *testing.T) {
	doc := md(t)
	mustContain(t, doc, "## Per-position breakdown", "## Liquidity cliff", "stylized (not measured)")
	cav := section(t, doc, "## Caveats")
	for _, want := range []string{"thin", "COIN", "MSTR", "2026-11-27", "4h"} {
		if !strings.Contains(cav, want) {
			t.Errorf("caveats do not mention %q", want)
		}
	}
	if !regexp.MustCompile(`(?i)weeknight[^\n]*4h|4h[^\n]*weeknight`).MatchString(cav) {
		t.Error("caveats do not say that weeknight paths use 4h candles")
	}
}

// FR-BL-14: the whole grid is rendered: every boost level appears in section 1, every capacity level in section 6.
func TestFR_BL_14_ReducedReportCoversEveryReducedGridValue(t *testing.T) {
	doc := md(t)
	b := report.ReducedBacktest()
	for _, v := range b.LLTVBoostSweepBP {
		mustContain(t, section(t, doc, h1), fmt.Sprintf("%d%%", v/100))
	}
	for _, v := range b.CapacitySweepBP {
		mustContain(t, section(t, doc, h6), fmt.Sprintf("%d%%", v/100))
	}
	mustContain(t, section(t, doc, h1), "0.5x", "1x", "2x")
	mustContain(t, section(t, doc, h4), "0 bp", "50 bp", "150 bp")
}

func countingRun(t *testing.T, bt config.Backtest) int64 {
	t.Helper()
	var n atomic.Int64
	out, err := report.GenerateWith(context.Background(), root, report.Options{
		Grid: report.GridReduced, Backtest: &bt, GridOnly: true, OnFacilityRun: func() { n.Add(1) },
	})
	if err != nil {
		t.Fatalf("GenerateWith: %v", err)
	}
	doc := string(out.Markdown)
	mustContain(t, doc, h1, h6)
	if strings.Contains(doc, "## Comparison") {
		t.Error("GridOnly rendered the kept sections")
	}
	return n.Load()
}

// FR-BL-14: a parameter that does not change a strategy's mechanics is applied without re-running it: impact never re-runs
// D, hedging only changes P&L, while a different provider discount is a different facility run.
func TestFR_BL_14_ImpactAndHedgingDoNotRerunTheFacilityButTheDiscountDoes(t *testing.T) {
	small := report.ReducedBacktest()
	small.LLTVBoostSweepBP, small.CapacitySweepBP, small.DiscountSweepBP = []int{8500}, []int{1000}, []int{300}
	small.ImpactSweepPermille, small.HedgeCostSweepBP = []int{1000}, []int{50}
	base := countingRun(t, small)
	if base == 0 {
		t.Fatal("the facility never ran")
	}
	wide := small
	wide.ImpactSweepPermille, wide.HedgeCostSweepBP = []int{500, 1000, 2000}, []int{0, 50, 150}
	if n := countingRun(t, wide); n != base {
		t.Errorf("3 impacts x 3 hedging costs ran the facility %d times, 1 x 1 ran it %d times", n, base)
	}
	two := small
	two.DiscountSweepBP = []int{200, 300}
	if n := countingRun(t, two); n <= base {
		t.Errorf("two discounts ran the facility %d times, one discount %d times", n, base)
	}
}

// FR-BL-14: the committed docs/benchmark/report.md is the full-grid report (make bench).
func TestFR_BL_15_CommittedFullReportHasTheSixSectionsInOrder(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(root, "docs", "benchmark", "report.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(raw)
	assertOrdered(t, doc, h1, h2, h3, h4, h5, h6, "## Comparison", "## Caveats")
	full := config.Default().Backtest
	for _, v := range full.LLTVBoostSweepBP {
		mustContain(t, section(t, doc, h1), fmt.Sprintf("%d%%", v/100))
	}
	sec6 := section(t, doc, h6)
	for _, v := range full.CapacitySweepBP {
		mustContain(t, sec6, "| "+capacityCell(v)+" |")
	}
	for _, v := range full.DiscountSweepBP {
		mustContain(t, section(t, doc, h4), fmt.Sprintf("%d bp", v))
	}
	for _, label := range sevenLabels {
		mustContain(t, section(t, doc, h1), label)
	}
	mustContain(t, doc, "stylized (not measured)")
}
