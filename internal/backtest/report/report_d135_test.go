package report_test

import (
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/report"
)

const worstLabel = "worst case (cap at its D-106 maximum)"

// D-135: the report states the benchmark cap and its config key, and the method section's worked example is at d = 1000 bp
// with the 1 - d line at 90%.
func TestD135_MethodUsesTheBenchmarkCap(t *testing.T) {
	sec := section(t, md(t), hMethod)
	mustContain(t, sec, "d = 1000 bp", "1 - d line", "90%", "at or above 1 - d", "sell their full collateral")
	if strings.Contains(sec, "d = 1998 bp") || strings.Contains(sec, "d = 1999 bp") {
		t.Error("the method section still shows the D-106 maximum as the venue cap")
	}
	mustContain(t, section(t, md(t), hAnalytic), "backtest.stress_discount_cap_bp", "1000 bp")
}

// D-135: a different configured cap is the one the report states.
func TestD135_ConfiguredCapIsReported(t *testing.T) {
	bt := report.ReducedBacktest()
	bt.StressDiscountCapBP = 700
	out, err := report.GenerateWith(t.Context(), root, report.Options{Grid: report.GridReduced, Backtest: &bt})
	if err != nil {
		t.Fatal(err)
	}
	sec := section(t, string(out.Markdown), hMethod)
	mustContain(t, sec, "d = 700 bp", "93%")
}

// D-135: one sensitivity at the old assumption, labelled, wherever required capacity is shown (the gate table of the
// required capacity subsection and the analytic vs simulated series); the larger cap sells more per breached position, so its
// required capacity is never below the benchmark's.
func TestD135_WorstCaseSensitivityIsLabelledAndNeverBelowTheBenchmark(t *testing.T) {
	doc := md(t)
	mustContain(t, section(t, doc, hRequired), worstLabel)
	an := section(t, doc, hAnalytic)
	mustContain(t, an, worstLabel)
	main := tableWithHeader(an, "LLTV")
	worst := tableWithHeader(an, "LLTV (worst case)")
	if len(worst) != len(main) || len(main) < 3 {
		t.Fatalf("worst-case table has %d rows, main %d", len(worst), len(main))
	}
	for i := 2; i < len(main); i++ {
		if main[i][0] != worst[i][0] || main[i][1] != worst[i][1] || main[i][2] != worst[i][2] {
			t.Fatalf("row %d keys differ: %v vs %v", i, main[i][:3], worst[i][:3])
		}
		if atoi(t, worst[i][4]) < atoi(t, main[i][4]) {
			t.Errorf("row %v: worst-case analytic %s below benchmark %s", main[i][:3], worst[i][4], main[i][4])
		}
		if main[i][5] != "n/a" && atoi(t, worst[i][5]) < atoi(t, main[i][5]) {
			t.Errorf("row %v: worst-case simulated %s below benchmark %s", main[i][:3], worst[i][5], main[i][5])
		}
	}
}
