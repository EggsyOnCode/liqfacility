package report_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/report"
)

const root = "../../.."

var (
	genOnce sync.Once
	genOut  *report.Output
	genErr  error
)

// generated runs the whole benchmark once per test binary on the reduced fixture grid (FR-BL-14: make bench runs the
// full grid; the tests keep make ci fast with report.GridReduced, which differs only in the swept values and scenarios of the grid).
func generated(t *testing.T) *report.Output {
	t.Helper()
	genOnce.Do(func() {
		genOut, genErr = report.GenerateWith(context.Background(), root, report.Options{Grid: report.GridReduced})
	})
	if genErr != nil {
		t.Fatalf("Generate: %v", genErr)
	}
	return genOut
}

func md(t *testing.T) string { return string(generated(t).Markdown) }

func mustContain(t *testing.T, doc string, subs ...string) {
	t.Helper()
	for _, s := range subs {
		if !strings.Contains(doc, s) {
			t.Errorf("report does not contain %q", s)
		}
	}
}

func TestFR_BL_06_SparklineRamp(t *testing.T) {
	cases := []struct {
		in   []int64
		want string
	}{
		{nil, ""},
		{[]int64{}, ""},
		{[]int64{5}, "."},
		{[]int64{3, 3, 3}, "..."},
		{[]int64{0, 7}, ".#"},
		{[]int64{0, 1, 2, 3, 4, 5, 6, 7}, "._-~=+*#"},
		{[]int64{-7, 0, 7}, ".~#"}, // floor((v-min)*7/(max-min)): levels 0, 3, 7
		{[]int64{10, 5, 0}, "#~."}, // floor(5*7/10) = 3 for the middle value
	}
	for _, tc := range cases {
		if got := report.Sparkline(tc.in); got != tc.want {
			t.Errorf("Sparkline(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFR_BL_06_SparklineIsASCIIAndOneCharPerValue(t *testing.T) {
	vals := []int64{9, -4, 100, 100, 0, 33, 1 << 40, -(1 << 40)}
	got := report.Sparkline(vals)
	if len(got) != len(vals) {
		t.Fatalf("len = %d, want %d", len(got), len(vals))
	}
	for _, r := range got {
		if !strings.ContainsRune("._-~=+*#", r) {
			t.Errorf("character %q outside the ramp", r)
		}
	}
}

func TestFR_BL_06_ReportHasTheComparisonTableWithEveryMetric(t *testing.T) {
	doc := md(t)
	mustContain(t, doc, "# Benchmark report", "## Comparison")
	for _, label := range []string{"A frozen feed", "A-partial restore-to-target", "B blocked until open", "C static LTV cap", "D facility", "E 24/7 continuous"} {
		mustContain(t, doc, label)
	}
	if strings.Contains(section(t, doc, "## Comparison"), "Highest LTV with zero bad debt") {
		t.Error("D-140: the comparison table must not have the highest-LTV-with-zero-bad-debt column")
	}
	for _, col := range []string{
		"Bad debt", "Fill count", "Fill volume (USD)", "Average discount (bp)", "Peak queue",
		"Borrower loss", "Provider P&L", "Time to resolution",
		// D-94, D-97
		"Unresolved", "Borrower loss per $ repaid (bp)", "Unresolved exposure (USD-h)",
	} {
		mustContain(t, doc, col)
	}
}

func TestFR_BL_06_ReportCoversAtLeastThreeRealWeekendsAndBothSyntheticShocks(t *testing.T) {
	doc := md(t)
	re := regexp.MustCompile(`(?m)^### Real weekend ([A-Z]+) (\d{4}-\d{2}-\d{2})$`)
	dates := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(doc, -1) {
		dates[m[2]] = true
	}
	if len(dates) < 3 {
		t.Errorf("report covers %d distinct real weekend dates, want >= 3 (headings `### Real weekend SYMBOL YYYY-MM-DD`): %v", len(dates), dates)
	}
	mustContain(t, doc, "### Synthetic shock moderate_shock", "### Synthetic shock severe_shock")
}

func TestFR_BL_06_ImpactSweepAtHalfOneAndTwo(t *testing.T) {
	doc := md(t)
	mustContain(t, doc, "## Impact sweep")
	sec := section(t, doc, "## Impact sweep")
	for _, row := range []string{"| 0.5x |", "| 1x |", "| 2x |"} {
		if !strings.Contains(sec, row) {
			t.Errorf("impact sweep lacks a row starting %q", row)
		}
	}
	if strings.Index(sec, "| 0.5x |") > strings.Index(sec, "| 1x |") || strings.Index(sec, "| 1x |") > strings.Index(sec, "| 2x |") {
		t.Error("sweep rows must be in the order 0.5x, 1x, 2x")
	}
}

func TestD36_LTVSensitivityRunUsesTheConfiguredStartLTVs(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, "## LTV sensitivity")
	for _, start := range []string{"| 3000 |", "| 5000 |", "| 7000 |"} {
		if !strings.Contains(sec, start) {
			t.Errorf("LTV sensitivity lacks a row starting %q", start)
		}
	}
}

func TestD35_EveryRealWeekendCarriesItsStressCriterionLabel(t *testing.T) {
	doc := md(t)
	parts := strings.Split(doc, "### Real weekend ")[1:]
	if len(parts) < 3 {
		t.Fatalf("only %d real weekend sections", len(parts))
	}
	re := regexp.MustCompile(`(?m)^Stress criterion: (monday_gap_and_perp_drawdown|monday_gap|perp_drawdown) \((primary|top_up)\)$`)
	for _, p := range parts {
		body := p
		if i := strings.Index(body, "\n## "); i >= 0 {
			body = body[:i]
		}
		if i := strings.Index(body, "\n### "); i >= 0 {
			body = body[:i]
		}
		if !re.MatchString(body) {
			t.Errorf("section %q has no `Stress criterion: <criterion> (<tier>)` line", firstLine(p))
		}
	}
}

func TestFR_BL_09_NamesTheFeedPerpReconstructedReferenceEverywhere(t *testing.T) {
	doc := md(t)
	mustContain(t, doc, "perp-reconstructed reference")
	lower := strings.ToLower(doc)
	for _, bad := range []string{"perp reference", "perp feed", "hyperliquid reference", "perp-reconstructed feed", "perp-based reference", "reconstructed perp"} {
		if strings.Contains(lower, bad) {
			t.Errorf("report uses %q; the 24/7 series is always called \"perp-reconstructed reference\"", bad)
		}
	}
}

func TestFR_BL_09_ChainlinkSectionStatesNoData(t *testing.T) {
	doc := md(t)
	mustContain(t, doc, "## Chainlink comparison", "no Chainlink 24/7 data was collected")
}

func TestFR_BL_09_HonestFramingCaveats(t *testing.T) {
	doc := md(t)
	sec := section(t, doc, "## Caveats")
	for _, s := range []string{
		"today's position book is replayed on historical weekends",
		"predate the markets",
		"UNVERIFIED",
		"positions.yaml",
		"NVDA 2026-11-20",
		"verified (CEO reinstatement", // D-140
		"stylized (not measured)",     // D-99
		"downside-only",               // D-99
	} {
		if !strings.Contains(sec, s) {
			t.Errorf("caveats do not contain %q", s)
		}
	}
	// D-99: the +33% NVDA 2026-11-20 gap is an upside move, so it is no longer a stress weekend; the caveat still flags it.
	if strings.Contains(doc, "### Real weekend NVDA 2026-11-20") {
		t.Error("NVDA 2026-11-20 (+33% gap) is an upside move and must not be a stress weekend section")
	}
}

func TestFR_BL_09_PlaceholderCountMatchesPositionsFile(t *testing.T) {
	// The caveat names how many positions.yaml entries are UNVERIFIED placeholders ("N of M").
	doc := md(t)
	re := regexp.MustCompile(`(\d+) of (\d+) positions\.yaml entries are UNVERIFIED placeholders`)
	m := re.FindStringSubmatch(doc)
	if m == nil {
		t.Fatal(`caveat must read "<N> of <M> positions.yaml entries are UNVERIFIED placeholders"`)
	}
	if m[1] == "0" {
		t.Error("the committed positions.yaml has placeholders; N must be > 0")
	}
}

func TestFR_BL_07_AllStrategiesAppearInEveryWeekendSection(t *testing.T) {
	doc := md(t)
	parts := regexp.MustCompile(`(?m)^### (Real weekend|Synthetic shock) `).Split(doc, -1)[1:]
	if len(parts) < 5 {
		t.Fatalf("only %d weekend sections", len(parts))
	}
	for _, p := range parts {
		body := p
		if i := strings.Index(body, "\n## "); i >= 0 {
			body = body[:i]
		}
		for _, label := range []string{"A frozen feed", "A-partial restore-to-target", "B blocked until open", "C static LTV cap", "D facility"} {
			if !strings.Contains(body, label) {
				t.Errorf("section %q lacks %q", firstLine(p), label)
			}
		}
	}
}

func TestFR_BL_08_WeekendsWithoutPerpDataShowENotAvailable(t *testing.T) {
	// Every weekend section carries an E row: either figures or `n/a (no perp-reconstructed reference)`.
	doc := md(t)
	if !strings.Contains(doc, "E 24/7 continuous") {
		t.Fatal("no E rows")
	}
	if regexp.MustCompile(`(?m)^\| E 24/7 continuous \|.*n/a`).MatchString(doc) &&
		!strings.Contains(doc, "n/a (no perp-reconstructed reference)") {
		t.Error("an unavailable E must say `n/a (no perp-reconstructed reference)`")
	}
}

func TestFR_BL_06_ReportHasASparklinePerRealWeekend(t *testing.T) {
	doc := md(t)
	n := len(regexp.MustCompile(`(?m)^Perp-reconstructed reference path: `+"`"+`[._\-~=+*#]+`+"`").FindAllString(doc, -1))
	m := len(regexp.MustCompile(`(?m)^### Real weekend `).FindAllString(doc, -1))
	if m < 3 || n < 1 {
		t.Errorf("%d sparklines for %d real weekends; weekends with perp data print `Perp-reconstructed reference path: `+\"`...`\"", n, m)
	}
	if strings.Contains(doc, "<svg") {
		t.Error("PROVISIONAL choice: charts are Markdown tables and ASCII sparklines, no SVG")
	}
	// The only extra file is the chart-ready series of D-130 (3).
	files := generated(t).Files
	if _, ok := files["required_capacity.csv"]; !ok || len(files) != 1 {
		t.Errorf("want exactly required_capacity.csv as an extra file, got %d files", len(files))
	}
}

func TestFR_BT_04_GenerateIsByteIdentical(t *testing.T) {
	a := generated(t)
	b, err := report.GenerateWith(context.Background(), root, report.Options{Grid: report.GridReduced})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Markdown, b.Markdown) {
		t.Fatal("two Generate calls differ")
	}
	if len(a.Files) != len(b.Files) {
		t.Fatal("file sets differ")
	}
	for k, v := range a.Files {
		if !bytes.Equal(v, b.Files[k]) {
			t.Errorf("file %s differs", k)
		}
	}
}

func TestFR_BT_04_ReportHasNoWallClockOrAbsolutePaths(t *testing.T) {
	doc := md(t)
	if strings.Contains(doc, "/home/") || strings.Contains(doc, "/tmp/") {
		t.Error("report contains an absolute path")
	}
	if regexp.MustCompile(`generated (at|on) `).MatchString(doc) {
		t.Error("report must not carry a generation timestamp")
	}
}

// FR-BL-14: the reduced fixture grid is committed as testdata/benchmark/report_reduced.md and compared byte for byte
// (LIQ_UPDATE_GOLDEN=1 regenerates it); docs/benchmark/report.md is the full-grid report, checked by
// TestFR_BL_15_CommittedFullReportHasTheSixSectionsInOrder.
func TestFR_BL_06_CommittedReducedReportEqualsGeneratedReport(t *testing.T) {
	want := generated(t).Markdown
	path := filepath.Join(root, "testdata", "benchmark", "report_reduced.md")
	if os.Getenv("LIQ_UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("testdata/benchmark/report_reduced.md is not committed: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Error("testdata/benchmark/report_reduced.md differs from the freshly generated reduced report; run with LIQ_UPDATE_GOLDEN=1")
	}
}

func TestFR_BL_06_WriteDirWritesReportAndFiles(t *testing.T) {
	out := &report.Output{Markdown: []byte("# x\n"), Files: map[string][]byte{"charts/a.svg": []byte("<svg/>")}}
	dir := filepath.Join(t.TempDir(), "nested", "bench")
	if err := out.WriteDir(dir); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "report.md")); err != nil || string(b) != "# x\n" {
		t.Errorf("report.md: %q %v", b, err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "charts", "a.svg")); err != nil || string(b) != "<svg/>" {
		t.Errorf("chart: %q %v", b, err)
	}
}

func TestFR_BL_06_GenerateFailsOnMissingRoot(t *testing.T) {
	if _, err := report.Generate(context.Background(), filepath.Join(t.TempDir(), "nowhere")); err == nil {
		t.Fatal("Generate on a root without testdata must fail")
	}
}

func TestFR_BL_06_GenerateHonoursCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := report.Generate(ctx, root); err == nil {
		t.Fatal("cancelled context must fail")
	}
}

// section returns the text from heading up to the next heading of the same or higher level.
func section(t *testing.T, doc, heading string) string {
	t.Helper()
	i := strings.Index(doc, heading)
	if i < 0 {
		t.Fatalf("report has no %q section", heading)
	}
	rest := doc[i+len(heading):]
	level := len(heading) - len(strings.TrimLeft(heading, "#"))
	re := regexp.MustCompile(`(?m)^#{1,` + string(rune('0'+level)) + `} `)
	if loc := re.FindStringIndex(rest); loc != nil {
		return rest[:loc[0]]
	}
	return rest
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
