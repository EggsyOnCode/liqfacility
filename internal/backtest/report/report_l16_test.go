package report_test

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
)

// guard turns a panic (the stubs panic "unimplemented") into a test failure.
func guard(t *testing.T) {
	if r := recover(); r != nil {
		t.Fatalf("panic: %v", r)
	}
}

var allLabels = []string{"A frozen feed", "A-partial restore-to-target", "B blocked until open", "C static LTV cap", "D facility", "E 24/7 continuous"}

func TestD97_ComparisonReportsFillVolumeInUSDNeverSummedTokens(t *testing.T) {
	doc := md(t)
	if regexp.MustCompile(`\| Fill volume \|`).MatchString(doc) {
		t.Error("a column named just \"Fill volume\" sums tokens across assets; D-97 requires \"Fill volume (USD)\"")
	}
	mustContain(t, doc, "Fill volume (USD)")
}

func TestD96_PartialRowAppearsInEveryComparisonTable(t *testing.T) {
	doc := md(t)
	parts := regexp.MustCompile(`(?m)^### (Real weekend|Synthetic shock|Weeknight) `).Split(doc, -1)[1:]
	if len(parts) < 5 {
		t.Fatalf("only %d scenario sections", len(parts))
	}
	for _, p := range parts {
		body := p
		if i := strings.Index(body, "\n## "); i >= 0 {
			body = body[:i]
		}
		if !strings.Contains(body, "| A-partial restore-to-target |") {
			t.Errorf("section %q has no A-partial row", firstLine(p))
		}
	}
}

func TestD94_HedgingCostIsASweepOf0_50_150(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, "## Hedging cost sweep")
	last := -1
	for _, row := range []string{"| 0 bp |", "| 50 bp |", "| 150 bp |"} {
		i := strings.Index(sec, row)
		if i < 0 {
			t.Errorf("hedging sweep lacks a row starting %q", row)
		}
		if i < last {
			t.Errorf("hedging sweep rows must be in the order 0, 50, 150 bp")
		}
		last = i
	}
	mustContain(t, sec, "Provider P&L")
}

func TestD98_LLTVSweepIsItsOwnSectionWithBadDebtPerStrategy(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, "## LLTV sweep")
	for _, lltv := range []string{"| 60% |", "| 70% |", "| 75% |", "| 80% |", "| 85% |"} {
		if !strings.Contains(sec, lltv) {
			t.Errorf("LLTV sweep lacks a row starting %q", lltv)
		}
	}
	for _, label := range allLabels {
		if !strings.Contains(sec, label) {
			t.Errorf("LLTV sweep lacks the strategy %q", label)
		}
	}
	mustContain(t, sec, "Bad debt", "position book spread evenly from (LLTV - 1000 bp) to LLTV")
	// Every report weekend and both shocks are swept.
	for _, sub := range []string{"moderate_shock", "severe_shock", "Real weekend "} {
		if !strings.Contains(sec, sub) {
			t.Errorf("LLTV sweep does not cover %q", sub)
		}
	}
	if n := strings.Count(sec, "| 60% |"); n < 5 {
		t.Errorf("only %d swept scenarios (rows for 60%%), want one per report weekend and shock", n)
	}
}

func TestD97_PerPositionBreakdownIsAStandardSection(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, "## Per-position breakdown")
	for _, col := range []string{"LTV before (bp)", "Trigger time", "Quantity", "Price", "Penalty", "Slippage", "Outcome", "LTV at Monday open (bp)"} {
		if !strings.Contains(sec, col) {
			t.Errorf("per-position breakdown lacks the column %q", col)
		}
	}
	for _, label := range allLabels {
		if !strings.Contains(sec, label) {
			t.Errorf("per-position breakdown lacks the strategy %q", label)
		}
	}
	// One block per real weekend of the report.
	for _, m := range regexp.MustCompile(`(?m)^### Real weekend (\S+ \d{4}-\d{2}-\d{2})$`).FindAllStringSubmatch(doc, -1) {
		if !strings.Contains(sec, m[1]) {
			t.Errorf("per-position breakdown has no block for the real weekend %s", m[1])
		}
	}
	for _, o := range []string{"liquidated", "healthy"} {
		if !strings.Contains(sec, o) {
			t.Errorf("per-position breakdown never shows the outcome %q", o)
		}
	}
}

func TestD97_UnresolvedExposureShowsEachPositionsLTVAtTheMondayOpen(t *testing.T) {
	// Where a strategy leaves positions unresolved, the breakdown names each of them with its LTV at the Monday open.
	doc := md(t)
	sec := section(t, doc, "## Per-position breakdown")
	if !regexp.MustCompile(`(?m)^\|.*\| unresolved \|.*\| \d+ \|$`).MatchString(sec) {
		t.Error("no row with the outcome unresolved and its LTV at the Monday open (the liquidity cliff makes A's liquidator walk away from the large positions)")
	}
}

func TestD99_PositionsAreLabelledStylizedNotMeasured(t *testing.T) {
	doc := md(t)
	mustContain(t, doc, "stylized (not measured)")
	if !strings.Contains(section(t, doc, "## Caveats"), "stylized (not measured)") {
		t.Error("the caveats must label the position totals \"stylized (not measured)\"")
	}
	if i := strings.Index(doc, "## Comparison"); i < 0 || !strings.Contains(doc[i:i+2000], "stylized (not measured)") {
		t.Error("the label must appear next to the comparison, not only in the caveats")
	}
}

func TestD94_ReportExplainsTheLiquidityCliffAsWhyAWalksAway(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, "## Liquidity cliff")
	mustContain(t, sec, "Kraken", "700k", "walks away")
	if !strings.Contains(strings.ToLower(sec), "real data") {
		t.Error("the cliff is real data, not a bug; the section must say so")
	}
}

func TestD94_ReportExplainsTheNonMonotonicImpactSweep(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, "## Impact sweep")
	mustContain(t, sec, "non-monotonic", "liquidity cliff")
}

func TestD99_EveryStressSectionIsADownsideMove(t *testing.T) {
	defer guard(t)
	doc := md(t)
	mustContain(t, doc, "downside-only")
	type key struct{ sym, date string }
	stressed := map[key]bool{}
	load := func(dir, file string, weeknights bool) {
		var ws []runner.Weekend
		var err error
		if weeknights {
			ws, err = runner.LoadWeeknightsFile(filepath.Join(root, "testdata", dir, file))
		} else {
			ws, err = runner.LoadWeekendsFile(filepath.Join(root, "testdata", dir, file))
		}
		if err != nil {
			t.Fatal(err)
		}
		th, err := runner.NewStressThresholds(500, 300)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range ws {
			if runner.Classify(w, th).Tier != runner.TierNone {
				stressed[key{w.Symbol, w.FriDate.Format("2006-01-02")}] = true
			}
		}
	}
	load("weekends", "weekends.csv", false)
	load("coin_mstr", "weekends.csv", false)
	load("weeknights", "weeknights.csv", true)
	headings := regexp.MustCompile(`(?m)^### (?:Real weekend|Weeknight) (\S+) (\d{4}-\d{2}-\d{2})$`).FindAllStringSubmatch(doc, -1)
	if len(headings) < 3 {
		t.Fatalf("only %d stressed sections", len(headings))
	}
	for _, h := range headings {
		if !stressed[key{h[1], h[2]}] {
			t.Errorf("%s %s has a section but is not a downside stress closure (gap <= -3%% or perp drawdown <= -3%%)", h[1], h[2])
		}
	}
}

func TestD99_WeeknightClosuresAreReportedLikeWeekends(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, "## Weeknight closures")
	heads := regexp.MustCompile(`(?m)^### Weeknight (\S+) (\d{4}-\d{2}-\d{2})$`).FindAllStringSubmatch(doc, -1)
	if len(heads) < 3 {
		t.Fatalf("%d weeknight sections, want at least 3", len(heads))
	}
	// The facility can act overnight (D-08: the overnight phase is Closed), so D is a row of the weeknight tables.
	mustContain(t, sec, "D facility", "Stress criterion: ", "A-partial restore-to-target")
	if strings.Contains(sec, "D unavailable") {
		t.Error("D must run on weeknights: the overnight phase is Closed (D-08)")
	}
}

func TestD99_DataCoverageListsCOINAndMSTR(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, "## Data coverage")
	for _, sym := range []string{"TSLA", "NVDA", "META", "COIN", "MSTR"} {
		if !regexp.MustCompile(`(?m)^- ` + sym + `: `).MatchString(sec) {
			t.Errorf("data coverage has no line \"- %s: ...\"", sym)
		}
	}
	// Assets without an exit-depth curve are reported without the impact-dependent baselines, with the reason.
	for _, line := range strings.Split(sec, "\n") {
		if strings.Contains(line, "no impact curve") && !strings.Contains(line, "n/a") {
			t.Errorf("a missing curve must read \"n/a (no impact curve: <reason>)\": %q", line)
		}
	}
}
