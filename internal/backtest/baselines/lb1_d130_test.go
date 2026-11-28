package baselines_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func stressParams(lltv, buffer, drop, disc int64) baselines.StressSaleParams {
	return baselines.StressSaleParams{LLTVBP: lltv, BufferBP: buffer, DropBP: drop, DiscountBP: disc}
}

// D-130 (3), hand computed. L = LLTV = 80%, T = 75%, x = 15%, d = 5%:
// proceeds share = (0.80 - 0.75 x 0.85) / (1 - 0.75 / 0.95) = 0.1625 / 0.2105263... = 0.771875 exactly
// ((10^4 L - T(10^4 - x)) (10^4 - d) / (100 (10^4 - d - T)) = 16,250,000 x 9500 / 200,000 = 771,875 ppm);
// quantity share = proceeds / ((1 - d)(1 - x)) = 0.771875 / 0.8075 = 0.955882352... -> 955,883 ppm rounded up.
func TestD130_StressSaleFormulaHandComputed(t *testing.T) {
	got, err := baselines.StressSaleOf(8000, stressParams(8000, 500, 1500, 500))
	if err != nil {
		t.Fatal(err)
	}
	if got.ProceedsPPM != 771875 || got.QuantityPPM != 955883 || !got.Breached || got.Full {
		t.Errorf("stress sale = %+v, want proceeds 771875 ppm, quantity 955883 ppm, breached, not full", got)
	}
}

// With the venue discount cap of the benchmark at 80% (10000 - (8000 - 500) - 1 = 2499 bp) the target 75% sits 1 bp below
// 1 - d: the quantity (0.1625 / (0.85 x 0.0001) = 1911) exceeds the whole collateral, so the sale is the full collateral
// and its proceeds are (1 - x)(1 - d) = 0.85 x 0.7501 = 63.7585% of the pre-drop value, below the debt of 80%.
func TestD130_StressSaleIsFullCollateralWhenTheCapLeavesNoRoom(t *testing.T) {
	got, err := baselines.StressSaleOf(8000, stressParams(8000, 500, 1500, 2499))
	if err != nil {
		t.Fatal(err)
	}
	if got.QuantityPPM != 1_000_000 || got.ProceedsPPM != 637585 || !got.Full || !got.Breached {
		t.Errorf("stress sale = %+v, want full collateral with proceeds 637585 ppm", got)
	}
}

// L / (1 - x) >= 1: the position is underwater after the drop and sells everything: 8600 / 8500. Proceeds (1 - x)(1 - d) =
// 0.85 x 0.90 = 76.5%.
func TestD130_StressSaleOfAnUnderwaterPositionIsFullCollateral(t *testing.T) {
	got, err := baselines.StressSaleOf(8600, stressParams(8500, 500, 1500, 1000))
	if err != nil {
		t.Fatal(err)
	}
	if got.QuantityPPM != 1_000_000 || got.ProceedsPPM != 765000 || !got.Full || !got.Breached {
		t.Errorf("stress sale = %+v, want full collateral, proceeds 765000 ppm", got)
	}
}

// 6500 / 0.85 = 76.5% is not above the 80% LLTV, and 6800 / 0.85 = 80% is not above it either (equality is not a breach):
// both sell nothing.
func TestD130_StressSaleOfAPositionThatDoesNotBreachIsZero(t *testing.T) {
	for _, ltv := range []int64{6500, 6800} {
		got, err := baselines.StressSaleOf(ltv, stressParams(8000, 500, 1500, 500))
		if err != nil {
			t.Fatal(err)
		}
		if got.QuantityPPM != 0 || got.ProceedsPPM != 0 || got.Breached || got.Full {
			t.Errorf("LTV %d: stress sale = %+v, want none", ltv, got)
		}
	}
	// 6801 / 0.85 is just above 80%.
	if got, err := baselines.StressSaleOf(6801, stressParams(8000, 500, 1500, 500)); err != nil || !got.Breached || got.QuantityPPM == 0 {
		t.Errorf("LTV 6801: %+v, %v, want a small sale", got, err)
	}
}

func TestD130_StressSaleRejectsInvalidParameters(t *testing.T) {
	for _, c := range []struct {
		ltv int64
		p   baselines.StressSaleParams
	}{
		{0, stressParams(8000, 500, 1500, 500)},
		{8000, stressParams(0, 500, 1500, 500)},
		{8000, stressParams(10000, 500, 1500, 500)},
		{8000, stressParams(8000, 500, 0, 500)},
		{8000, stressParams(8000, 500, 10000, 500)},
		{8000, stressParams(8000, 8000, 1500, 500)}, // target 0
		{8000, stressParams(8000, 500, 1500, 2500)}, // target 7500 not below 10000 - 2500
		{8000, stressParams(8000, 500, 1500, -1)},   // negative discount
		{10001, stressParams(8000, 500, 1500, 500)}, // LTV above 100%
	} {
		if _, err := baselines.StressSaleOf(c.ltv, c.p); err == nil {
			t.Errorf("accepted ltv %d params %+v", c.ltv, c.p)
		}
	}
}

// The analytic quantity agrees with coverage.Compute on the same position (TestFR_BL_13_CoverageOfAHandComputedBook):
// 100 tokens, debt 7500 at price 100 (LTV 7500), LLTV 7000, buffer 500, cap 1000, drop 1500 sells 92.941176470588235295
// tokens of 100: 929,412 ppm.
func TestD130_StressSaleAgreesWithCoverageCompute(t *testing.T) {
	got, err := baselines.StressSaleOf(7500, stressParams(7000, 500, 1500, 1000))
	if err != nil {
		t.Fatal(err)
	}
	if got.QuantityPPM != 929412 {
		t.Errorf("quantity = %d ppm, want 929412", got.QuantityPPM)
	}
}

func bucket(t *testing.T, collateral string, ltv int64) baselines.BookBucket {
	t.Helper()
	return baselines.BookBucket{Collateral: money(t, collateral), LTVBP: ltv}
}

// D-130 (c), hand computed. Two buckets at LTV 70% and 80% of LLTV 80% (T 75%, x 15%, d 5%):
// 70%: (7000 x 10^4 - 7500 x 8500) / (8500 x 2000) = 6,250,000 / 17,000,000 = 0.36764705.. -> 367,648 ppm;
// 80%: 955,883 ppm. Equal weights: (367,648 + 955,883) / 2 = 661,765.5 ppm = 6617.655 bp -> 6618 bp (rounded up).
// Weights 1 and 3: (367,648 + 3 x 955,883) / 4 = 808,824.25 ppm = 8088.2425 bp -> 8089 bp.
func TestD130_AnalyticRequiredCapacityIsTheWeightedStressSale(t *testing.T) {
	p := stressParams(8000, 500, 1500, 500)
	got, err := baselines.AnalyticRequiredCapacityBP([]baselines.BookBucket{bucket(t, "100", 7000), bucket(t, "100", 8000)}, p)
	if err != nil || got != 6618 {
		t.Errorf("equal weights: %d, %v, want 6618", got, err)
	}
	got, err = baselines.AnalyticRequiredCapacityBP([]baselines.BookBucket{bucket(t, "100", 7000), bucket(t, "300", 8000)}, p)
	if err != nil || got != 8089 {
		t.Errorf("weights 1:3: %d, %v, want 8089", got, err)
	}
	// A book that does not breach needs no capacity.
	if got, err = baselines.AnalyticRequiredCapacityBP([]baselines.BookBucket{bucket(t, "100", 5000)}, p); err != nil || got != 0 {
		t.Errorf("healthy book: %d, %v, want 0", got, err)
	}
	if _, err = baselines.AnalyticRequiredCapacityBP(nil, p); err == nil {
		t.Error("an empty book was accepted")
	}
	if _, err = baselines.AnalyticRequiredCapacityBP([]baselines.BookBucket{bucket(t, "0", 8000)}, p); err == nil {
		t.Error("a book without collateral was accepted")
	}
}

// RequiredCapacityBP is the simulated side: the stress sale of coverage.Compute over the total collateral, rounded up to a
// bp. The book of TestFR_BL_13_CoverageOfAHandComputedBook sells 92.941176470588235295 of its 200 tokens: 46.4705882 % -> 4648 bp
// (the analytic series of the same book, buckets of equal weight at LTV 75% and 50%, gives 4648 as well).
func TestD130_RequiredCapacityBPHandComputed(t *testing.T) {
	in := covInput(t, pos(t, "p1", "100", "7500", 7000), pos(t, "p2", "100", "5000", 7000))
	got, err := baselines.RequiredCapacityBP(in, covParams(t, 0))
	if err != nil || got != 4648 {
		t.Errorf("RequiredCapacityBP = %d, %v, want 4648", got, err)
	}
	analytic, err := baselines.AnalyticRequiredCapacityBP([]baselines.BookBucket{bucket(t, "100", 7500), bucket(t, "100", 5000)}, stressParams(7000, 500, 1500, 1000))
	if err != nil || analytic != 4648 {
		t.Errorf("analytic = %d, %v, want 4648", analytic, err)
	}
}

// D-130 (7): a fill at discount d improves health only while LTV < 1 - d (selling c of collateral value V repays c(1-d) of
// the debt D: LTV falls iff D / V < 1 - d). The line is 9800, 9700, 9500 bp for 200, 300, 500 bp. A position at lltvBoost
// 8500 reaches it after an instant drop x = 1 - L / (1 - d): ceil(10^4 x 1300 / 9800) = 1327, 1238 and 1053 bp.
func TestD130_HealthLineIsOneMinusTheDiscount(t *testing.T) {
	for d, want := range map[int64]int64{200: 9800, 300: 9700, 500: 9500} {
		if got := baselines.HealthLineBP(d); got != want {
			t.Errorf("HealthLineBP(%d) = %d, want %d", d, got, want)
		}
	}
	for d, want := range map[int64]int64{200: 1327, 300: 1238, 500: 1053} {
		if got := baselines.CriticalDropBP(8500, d); got != want {
			t.Errorf("CriticalDropBP(8500, %d) = %d, want %d", d, got, want)
		}
	}
	if got := baselines.CriticalDropBP(9800, 200); got != 0 {
		t.Errorf("a position already on the line: critical drop %d, want 0", got)
	}
	if got := baselines.CriticalDropBP(9900, 200); got != 0 {
		t.Errorf("a position above the line: critical drop %d, want 0", got)
	}
}

// D-130 (1): a candidate whose gate never opened never qualifies, however good its cells.
func TestFR_BL_15_AGateThatDidNotOpenNeverQualifies(t *testing.T) {
	good := cell(t, "S1", "1000", "20", "1000", "1", "2000", "0")
	open := hl(t, 7500, 200, good)
	closed := hl(t, 7500, 200, good)
	closed.GateClosed = true
	if got := headline(t, []baselines.Candidate{open}); !got.Achievable {
		t.Fatalf("open gate: %+v", got)
	}
	if got := headline(t, []baselines.Candidate{closed}); got.Achievable {
		t.Errorf("closed gate qualified: %+v", got)
	}
	// A closed gate at the higher lltvBoost does not hide a qualifying open one below it.
	higher := hl(t, 8000, 200, cell(t, "S1", "1000", "20", "1000", "1", "2000", "0"))
	higher.GateClosed = true
	if got := headline(t, []baselines.Candidate{higher, open}); !got.Achievable || got.LLTVBoostBP != 7500 {
		t.Errorf("headline %+v, want 7500", got)
	}
	q, err := baselines.Evaluate(closed, bp(t, 50))
	if err != nil || !q.GateClosed || q.Qualifies() {
		t.Errorf("Evaluate = %+v, %v, want GateClosed and not qualifying", q, err)
	}
}

func level(capacity int64, opened, scenarios int, cands ...baselines.Candidate) baselines.CapacityLevel {
	return baselines.CapacityLevel{CapacityBP: capacity, Opened: opened, Scenarios: scenarios, Cands: cands}
}

// D-130 (5): the lowest capacity level at which the gate opened in EVERY scenario AND the three conditions hold.
// 1000 qualifies on its cells but the gate opened in 2 of 3 scenarios; 2500 has bad debt; 5000 qualifies at 200 and 300 bp
// (the lowest discount is chosen), 10000 qualifies too. The input order does not matter.
func TestD130_RequiredCapacityIsTheLowestLevelWithAnOpenGateAndAQualifyingCell(t *testing.T) {
	good := func() baselines.ScenarioCell { return cell(t, "S1", "1000", "20", "1000", "1", "2000", "0") }
	bad := cell(t, "S1", "1000", "20", "1000", "1", "2000", "5")
	levels := []baselines.CapacityLevel{
		level(10000, 3, 3, hl(t, 8000, 200, good())),
		level(5000, 3, 3, hl(t, 8000, 300, good()), hl(t, 8000, 200, good())),
		level(1000, 2, 3, hl(t, 8000, 200, good())),
		level(2500, 3, 3, hl(t, 8000, 200, bad)),
	}
	hedges := []shared.BasisPoints{bp(t, 0), bp(t, 50), bp(t, 150)}
	for i := 0; i < 3; i++ {
		got, err := baselines.SelectRequiredCapacity(levels, hedges, bp(t, 50))
		if err != nil {
			t.Fatal(err)
		}
		if !got.Achievable || got.CapacityBP != 5000 || got.Headline.DiscountBP != 200 || got.Opened != 3 || got.Scenarios != 3 {
			t.Fatalf("required capacity %+v, want 5000 bp at discount 200 with the gate open in 3 of 3 scenarios", got)
		}
		if len(got.Headline.PnLByHedge) != 3 {
			t.Errorf("PnLByHedge = %+v", got.Headline.PnLByHedge)
		}
		levels[0], levels[3] = levels[3], levels[0]
		levels[1], levels[2] = levels[2], levels[1]
	}
}

func TestD130_RequiredCapacityIsNotAchievableWithoutAnOpenQualifyingLevel(t *testing.T) {
	good := cell(t, "S1", "1000", "20", "1000", "1", "2000", "0")
	bad := cell(t, "S1", "1000", "20", "1000", "1", "2000", "5")
	hedges := []shared.BasisPoints{bp(t, 50)}
	for name, levels := range map[string][]baselines.CapacityLevel{
		"gate closed everywhere":     {level(1000, 0, 3, hl(t, 8000, 200, good)), level(5000, 2, 3, hl(t, 8000, 200, good))},
		"open but bad debt":          {level(5000, 3, 3, hl(t, 8000, 200, bad))},
		"a gate over no scenarios":   {level(5000, 0, 0, hl(t, 8000, 200, good))},
		"no levels":                  nil,
		"open level without cells":   {level(5000, 3, 3, hl(t, 8000, 200))},
		"open level without a cand.": {level(5000, 3, 3)},
	} {
		got, err := baselines.SelectRequiredCapacity(levels, hedges, bp(t, 50))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got.Achievable {
			t.Errorf("%s: achievable %+v", name, got)
		}
	}
	if _, err := baselines.SelectRequiredCapacity(nil, nil, bp(t, 50)); err == nil {
		t.Error("an empty hedge list was accepted")
	}
}

// The marks of the chosen cell follow D-109 as in the headline: P&L excluding fees 0 -> fee-dependent.
func TestD130_RequiredCapacityKeepsTheFeeDependentAndFragileMarks(t *testing.T) {
	feeDep := cell(t, "S1", "1000", "5", "1000", "3", "2000", "0")
	got, err := baselines.SelectRequiredCapacity([]baselines.CapacityLevel{level(5000, 3, 3, hl(t, 8000, 200, feeDep))}, []shared.BasisPoints{bp(t, 50)}, bp(t, 50))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Achievable || !got.Headline.FeeDependent || got.Headline.Fragile {
		t.Errorf("required capacity %+v, want achievable, fee-dependent, not fragile", got)
	}
}

// D-135: the analytic required capacity at d = 1000 bp (LLTV 80%, buffer 500, stress 15%). T = 75%.
// LTV 70%: quantity = (0.70 - 0.75 x 0.85) / (0.85 x (0.90 - 0.75)) = 0.0625 / 0.1275 = 0.4901960784 -> 490,197 ppm (up).
// LTV 80%: L/(1-x) = 94.12% is above the 1 - d line of 90%, the position sells everything: 1,000,000 ppm.
// One bucket at 70%: 4901.97 bp -> 4902. Equal weights 70% and 80%: (490,197 + 1,000,000) / 2 = 745,098.5 ppm -> 7451 bp.
func TestD135_AnalyticRequiredCapacityAtDiscount1000(t *testing.T) {
	p := stressParams(8000, 500, 1500, 1000)
	got, err := baselines.AnalyticRequiredCapacityBP([]baselines.BookBucket{bucket(t, "100", 7000)}, p)
	if err != nil || got != 4902 {
		t.Errorf("one bucket at 70%%: %d, %v, want 4902", got, err)
	}
	got, err = baselines.AnalyticRequiredCapacityBP([]baselines.BookBucket{bucket(t, "100", 7000), bucket(t, "100", 8000)}, p)
	if err != nil || got != 7451 {
		t.Errorf("buckets 70%% and 80%%: %d, %v, want 7451", got, err)
	}
	got, err = baselines.AnalyticRequiredCapacityBP([]baselines.BookBucket{bucket(t, "100", 8000)}, p)
	if err != nil || got != 10000 {
		t.Errorf("bucket on the 1 - d line side: %d, %v, want 10000", got, err)
	}
}
