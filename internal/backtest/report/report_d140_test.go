package report_test

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/report"
)

const hExec = "## Executive summary"

// D-140 (5): a short executive summary at the very top.
func TestD140_ExecutiveSummaryIsAtTheTopAndShort(t *testing.T) {
	doc := md(t)
	if !strings.HasPrefix(doc, "# Benchmark report\n\n"+hExec+"\n") {
		t.Fatalf("the report must open with the title and the executive summary, got %q", firstLine(doc[len("# Benchmark report\n\n"):]))
	}
	sec := section(t, doc, hExec)
	if n := len(strings.Split(strings.TrimRight(hExec+sec, "\n"), "\n")); n > 25 {
		t.Errorf("executive summary has %d lines, want at most 25", n)
	}
	mustContain(t, sec,
		"Borrower cost per $ repaid (bp)", "Unresolved exposure, weekends (USD-h)", "Unresolved exposure, weeknights (USD-h)",
		"Required capacity", "Calibrated stress", "15% stress", "(L - T(1-x)) / (1 - T/(1-d))", "stress result")
	for _, label := range []string{"A frozen feed", "A-partial restore-to-target", "B blocked until open", "C static LTV cap", "E 24/7 continuous", "D facility"} {
		if !strings.Contains(sec, "| "+label+" |") {
			t.Errorf("executive summary lacks the strategy row %q", label)
		}
	}
	rows := tableWithHeader(sec, "Calibrated stress")
	if len(rows) < 3 {
		t.Fatalf("no required-capacity table in the executive summary: %v", rows)
	}
}

// D-140 (3c): the top states, computed from the run, what the real closures produced; section 3 agrees.
func TestD140_RealClosureBadDebtStatementIsComputedAndConsistent(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, hExec)
	zero := strings.Contains(sec, "produced zero bad debt for all strategies at all swept LLTVs")
	not := strings.Contains(sec, "did NOT produce zero bad debt")
	if zero == not {
		t.Fatalf("the summary must state exactly one outcome for the real closures, got zero=%v not=%v", zero, not)
	}
	_, real, ok := strings.Cut(section(t, doc, h3), "Real closures (weekends and weeknights):")
	if !ok {
		t.Fatal("section 3 has no real-closure table")
	}
	real, _, _ = strings.Cut(real, "Synthetic shocks:")
	allZero := true
	for _, row := range table(real)[2:] {
		for _, cell := range row[2:] {
			if cell != "0.00" && cell != "n/a" {
				allZero = false
			}
		}
	}
	if zero && !allZero {
		t.Error("the summary says zero bad debt but section 3 shows bad debt on the real closures")
	}
}

// D-140 (3): the stress-result qualifier and the required-capacity table are above the first numbered section.
func TestD140_RequiredCapacityIsLabelledAStressResult(t *testing.T) {
	doc := md(t)
	if i, j := strings.Index(doc, "stress result"), strings.Index(doc, h1); i < 0 || j < 0 || i > j {
		t.Errorf("the 'stress result' statement must come before section 1 (at %d, section 1 at %d)", i, j)
	}
}

// D-140 (4): the discount sweep ran every swept discount; its table has D's fills, cost per $ repaid and provider P&L per hedging cost.
func TestD140_DiscountSweepTable(t *testing.T) {
	bt := report.ReducedBacktest()
	bt.DiscountSweepBP = []int{200, 300, 500}
	out, err := report.GenerateWith(context.Background(), root, report.Options{Grid: report.GridReduced, Backtest: &bt, GridOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	doc := string(out.Markdown)
	sec := section(t, doc, "### Discount sweep")
	re := regexp.MustCompile(`ran the facility at all 3 swept discounts \(200, 300, 500 bp\): (\d+) facility runs in total over (\d+) scenarios, (\d+) lltvBoost levels and (\d+) capacity levels \(200 bp: (\d+) runs, 300 bp: (\d+) runs, 500 bp: (\d+) runs\)`)
	m := re.FindStringSubmatch(sec)
	if m == nil {
		t.Fatalf("no run-count confirmation in the discount sweep: %q", sec)
	}
	n := func(i int) int { v, _ := strconv.Atoi(m[i]); return v }
	if n(5) == 0 || n(5) != n(6) || n(6) != n(7) || n(5)+n(6)+n(7) != n(1) {
		t.Errorf("per-discount run counts %d/%d/%d do not add to %d", n(5), n(6), n(7), n(1))
	}
	if n(1) > n(2)*n(3)*n(4)*3 {
		t.Errorf("%d runs exceeds the grid %d x %d x %d x 3", n(1), n(2), n(3), n(4))
	}
	rows := tableWithHeader(sec, "Discount (bp)")
	if len(rows) != 5 { // header, separator, three discounts
		t.Fatalf("discount table has %d rows: %v", len(rows), rows)
	}
	head := strings.Join(rows[0], "|")
	for _, want := range []string{"D fills", "Borrower cost per $ repaid (bp)", "Provider P&L 0 bp hedging", "Provider P&L 50 bp hedging", "Provider P&L 150 bp hedging"} {
		if !strings.Contains(head, want) {
			t.Errorf("discount table header %q lacks %q", head, want)
		}
	}
	for i, d := range []string{"200", "300", "500"} {
		if rows[i+2][0] != d {
			t.Errorf("row %d starts with %q, want %s", i, rows[i+2][0], d)
		}
	}
}

// D-140 (2a, 2b, 2f): the removed column and caveat, and the corrected method sentence.
func TestD140_RemovedColumnCaveatAndMethodSentence(t *testing.T) {
	doc := md(t)
	for _, gone := range []string{"Highest LTV with zero bad debt", "can only come from rounding", "is unverified", "flagged unverified", "PROVISIONAL D-L7-04a)."} {
		if strings.Contains(doc, gone) {
			t.Errorf("the report still contains %q", gone)
		}
	}
	caveats := section(t, doc, "## Caveats")
	mustContain(t, caveats, "removed from the report per D-140", "FR-BT-03", "saturate", "verified (CEO reinstatement", "excluded from the downside stress")
	mustContain(t, doc, "Quantity rounding (always up)", "per-position LTVs against the evenly spread book")
}
