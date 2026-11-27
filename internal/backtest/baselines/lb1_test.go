package baselines_test

import (
	"math/rand"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// ---- FR-BL-13: strategy D+coverage and the coverage of a book ----

func TestFR_BL_13_DCoverageIsASeventhStrategy(t *testing.T) {
	s := baselines.StrategyDCoverage
	if !s.IsValid() || s.Label() != "D+coverage gated facility" || string(s) != "D+coverage" {
		t.Fatalf("strategy %q label %q valid %v", s, s.Label(), s.IsValid())
	}
	grid := baselines.AllGrid()
	want := []baselines.Strategy{baselines.StrategyA, baselines.StrategyAPartial, baselines.StrategyB, baselines.StrategyC, baselines.StrategyE, baselines.StrategyD, s}
	if len(grid) != len(want) {
		t.Fatalf("AllGrid = %v, want %v", grid, want)
	}
	for i := range want {
		if grid[i] != want[i] {
			t.Errorf("AllGrid[%d] = %s, want %s", i, grid[i], want[i])
		}
	}
	// D+coverage is a facility strategy: Run (the baselines' engine) refuses it like D, and the six-strategy list is unchanged.
	if _, err := baselines.Run(s, s1(t, flatCurve(t)), baselines.DefaultConfig()); err == nil {
		t.Error("Run accepted D+coverage")
	}
	if len(baselines.All()) != 6 {
		t.Errorf("All() = %v, want the six scenario strategies", baselines.All())
	}
}

func covInput(t testing.TB, positions ...baselines.Position) baselines.Input {
	t.Helper()
	return baselines.Input{
		Name: "cov", Symbol: "TSLAx", WindowStart: ws, WindowEnd: we, FriClose: price(t, "100"), MonOpen: price(t, "100"),
		Positions: positions,
	}
}

func covParams(t testing.TB, capacityBP int64) baselines.CoverageParams {
	t.Helper()
	return baselines.CoverageParams{
		CapacityBP: bp(t, capacityBP), StressDropBP: bp(t, 1500), TargetBufferBP: bp(t, 500), DiscountCapBP: bp(t, 1000),
	}
}

// Hand computed (FR-COV-02): reference 100, stress drop 1500 bp -> stress price 85. P1 (100 tokens, debt 7500, LLTV 70%)
// is at 88.2% at 85, above 70%, below 100%: it restores to T = 7000 - 500 = 6500 at the 1000 bp cap,
// q = (10000 x 7500 - 6500 x 8500) / ((10000 - 1000 - 6500) x 85) = 19,750,000 / 212,500 = 92.941176470588235295 (rounded up).
// P2 (100 tokens, debt 5000) is at 58.8% at 85 and contributes 0. Committed capacity 25% of the 200 collateral tokens
// is 50 tokens: coverage = floor(50 x 10000 / 92.941176470588235295) = 5379.
func TestFR_BL_13_CoverageOfAHandComputedBook(t *testing.T) {
	in := covInput(t, pos(t, "p1", "100", "7500", 7000), pos(t, "p2", "100", "5000", 7000))
	res, err := baselines.CoverageOf(in, covParams(t, 2500))
	if err != nil {
		t.Fatal(err)
	}
	if res.CoverageBP != 5379 {
		t.Errorf("CoverageBP = %d, want 5379", res.CoverageBP)
	}
	wantQty(t, "Available", res.Available, "50")
	wantQty(t, "StressSale", res.StressSale, "92.941176470588235295")
	if res.StressPrice.String() != price(t, "85").String() {
		t.Errorf("StressPrice = %s, want 85", res.StressPrice)
	}
	// 10% capacity is 20 tokens: floor(20 x 10000 / 92.941176470588235295) = 2151.
	res, err = baselines.CoverageOf(in, covParams(t, 1000))
	if err != nil {
		t.Fatal(err)
	}
	if res.CoverageBP != 2151 {
		t.Errorf("CoverageBP at 10%% capacity = %d, want 2151", res.CoverageBP)
	}
}

func TestFR_BL_13_CoverageOfABookNothingStressesIsTheCeiling(t *testing.T) {
	in := covInput(t, pos(t, "p1", "100", "3000", 7000))
	res, err := baselines.CoverageOf(in, covParams(t, 500))
	if err != nil {
		t.Fatal(err)
	}
	if res.CoverageBP != coverage.MaxBP || !res.StressSale.IsZero() {
		t.Errorf("coverage %d stress sale %s, want %d and 0", res.CoverageBP, res.StressSale, coverage.MaxBP)
	}
}

// An underwater position at the stress price (9000 debt on 8500 of collateral) counts its full collateral:
// 25 tokens of capacity cover 25 of 100.
func TestFR_BL_13_CoverageOfAnUnderwaterPositionCountsItsFullCollateral(t *testing.T) {
	in := covInput(t, pos(t, "p1", "100", "9000", 7000))
	res, err := baselines.CoverageOf(in, covParams(t, 2500))
	if err != nil {
		t.Fatal(err)
	}
	if res.CoverageBP != 2500 {
		t.Errorf("CoverageBP = %d, want 2500", res.CoverageBP)
	}
	wantQty(t, "StressSale", res.StressSale, "100")
}

// The evaluation price is the reference in force at the window start, not the Friday close.
func TestFR_BL_13_CoverageOfUsesThePriceAtTheWindowStart(t *testing.T) {
	in := covInput(t, pos(t, "p1", "100", "7500", 7000))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "80")}}
	res, err := baselines.CoverageOf(in, covParams(t, 2500))
	if err != nil {
		t.Fatal(err)
	}
	if res.StressPrice.String() != price(t, "68").String() { // 80 x 8500 / 10000
		t.Errorf("StressPrice = %s, want 68", res.StressPrice)
	}
}

func TestFR_BL_13_CoverageOfRejectsInvalidParameters(t *testing.T) {
	in := covInput(t, pos(t, "p1", "100", "7500", 7000))
	bad := covParams(t, 2500)
	bad.DiscountCapBP = bp(t, 9000) // target 6500 is not below 10000 - 9000
	if _, err := baselines.CoverageOf(in, bad); err == nil {
		t.Error("a discount cap that leaves no room for the target was accepted")
	}
	bad = covParams(t, 2500)
	bad.StressDropBP = bp(t, 0)
	if _, err := baselines.CoverageOf(in, bad); err == nil {
		t.Error("a zero stress drop was accepted")
	}
	if _, err := baselines.CoverageOf(baselines.Input{}, covParams(t, 2500)); err == nil {
		t.Error("an input without prices was accepted")
	}
}

// ---- FR-BL-14: fees and the book of a scenario ----

func lb1Scenario(t testing.TB) *scenario.Scenario {
	t.Helper()
	start := ws
	return &scenario.Scenario{
		Name: "fees", Start: start, End: start.Add(12 * time.Hour), Tick: time.Minute,
		Prices: map[string][]scenario.PricePoint{"TSLAx": {
			{At: start, Price: "100.000000"}, {At: start.Add(3 * time.Hour), Price: "90.000000"}, {At: start.Add(7 * time.Hour), Price: "50.000000"},
		}},
		Positions: []scenario.Position{
			{Venue: "v1", ID: "p1", Asset: "TSLAx", Collateral: "10", Debt: "600.000000", LLTVBP: 7500},
			{Venue: "v1", ID: "p2", Asset: "TSLAx", Collateral: "10", Debt: "500.250000", LLTVBP: 7500},
			{Venue: "v1", ID: "other", Asset: "NVDAx", Collateral: "10", Debt: "99.000000", LLTVBP: 7500},
		},
		Actions: []scenario.Action{{
			At: start, Kind: scenario.ActionPostCommitment, Ref: "c1", Provider: "prov-1", Asset: "TSLAx", Quantity: "5",
			DiscountBP: 300, FeeBP: 10, WindowStart: start.Add(6 * time.Hour), WindowEnd: start.Add(10 * time.Hour),
		}},
	}
}

// The commitment fee is fee bp x quantity x reference at the window start, rounded up to a micro-dollar (D-17):
// 10 bp x 5 tokens x 90 (the price in force at start+6h) = 0.45.
func TestFR_BL_14_CommitmentFeeIsFeeBPTimesQuantityTimesTheWindowStartReference(t *testing.T) {
	fee, err := baselines.CommitmentFees(lb1Scenario(t))
	if err != nil {
		t.Fatal(err)
	}
	wantMoney(t, "fee", fee, "0.45")
}

func TestFR_BL_14_CommitmentFeeRoundsUpToAMicroDollar(t *testing.T) {
	sc := lb1Scenario(t)
	sc.Actions[0].Quantity = "0.333333333333333333"
	fee, err := baselines.CommitmentFees(sc)
	if err != nil {
		t.Fatal(err)
	}
	// 0.333333333333333333 x 90 x 10 / 10000 = 0.02999999999999999997 -> 0.03
	wantMoney(t, "fee", fee, "0.03")
}

func TestFR_BL_14_CommitmentFeesSumOverCommitmentsAndAreZeroWithoutAny(t *testing.T) {
	sc := lb1Scenario(t)
	second := sc.Actions[0]
	second.Ref, second.Quantity, second.FeeBP = "c2", "1", 50
	sc.Actions = append(sc.Actions, second)
	fee, err := baselines.CommitmentFees(sc)
	if err != nil {
		t.Fatal(err)
	}
	wantMoney(t, "fee", fee, "0.9") // 0.45 + 50 bp x 1 x 90 = 0.45
	sc.Actions = nil
	if fee, err = baselines.CommitmentFees(sc); err != nil || !fee.IsZero() {
		t.Errorf("fee without commitments = %s, %v", fee, err)
	}
	if _, err = baselines.CommitmentFees(nil); err == nil {
		t.Error("nil scenario accepted")
	}
}

func TestFR_BL_14_BookDebtSumsTheDebtOfTheCommittedAssetOnly(t *testing.T) {
	d, err := baselines.BookDebt(lb1Scenario(t))
	if err != nil {
		t.Fatal(err)
	}
	wantMoney(t, "book debt", d, "1100.25")
}

// ---- FR-BL-14: aggregation over scenarios ----

func cell(t testing.TB, name, repaid, loss, notional, fees, book, bad string) baselines.ScenarioCell {
	t.Helper()
	return baselines.ScenarioCell{
		Scenario: name, DebtRepaid: money(t, repaid), DiscountCost: money(t, loss), FillNotional: money(t, notional),
		Fees: money(t, fees), BookDebt: money(t, book), BadDebt: money(t, bad), Exposure: money(t, "0"),
	}
}

// Two scenarios: S1 repays 1000 at a 50 cost, S2 repays 3000 at a 90 cost; fees 5 and 15 over books of 2000 and 6000.
// Costs aggregate as sums over sums (D-109): 140 / 4000 = 350 bp, fees 20 / 8000 = 25 bp, 375 bp together.
// At 50 bp hedging S1 pays 5 and S2 pays 15: P&L excluding fees (50-5)+(90-15) = 120, with fees 140, worst scenario S1 at 45+5 = 50.
func TestFR_BL_14_AggregateIsSumOverSumWithHedgingOnTheFillNotional(t *testing.T) {
	cells := []baselines.ScenarioCell{
		cell(t, "S1", "1000", "50", "1000", "5", "2000", "0"),
		cell(t, "S2", "3000", "90", "3000", "15", "6000", "0"),
	}
	got, err := baselines.Aggregate(cells, bp(t, 50))
	if err != nil {
		t.Fatal(err)
	}
	if got.Scenarios != 2 || got.CostPerRepaidBP != 350 || got.FeesPerDebtBP != 25 || got.CostInclFeesBP != 375 {
		t.Errorf("scenarios %d cost %d fees %d incl %d, want 2, 350, 25, 375", got.Scenarios, got.CostPerRepaidBP, got.FeesPerDebtBP, got.CostInclFeesBP)
	}
	wantMoney(t, "PnLExFees", got.PnLExFees, "120")
	wantMoney(t, "PnL", got.PnL, "140")
	wantMoney(t, "WorstScenarioPnL", got.WorstScenarioPnL, "50")
	if got.WorstScenario != "S1" {
		t.Errorf("WorstScenario = %q, want S1", got.WorstScenario)
	}
	wantMoney(t, "BadDebt", got.BadDebt, "0")
	// 0 bp: no hedging; 150 bp: S1 pays 15, S2 pays 45.
	z, err := baselines.Aggregate(cells, bp(t, 0))
	if err != nil {
		t.Fatal(err)
	}
	wantMoney(t, "PnLExFees at 0", z.PnLExFees, "140")
	wantMoney(t, "PnL at 0", z.PnL, "160")
	h, err := baselines.Aggregate(cells, bp(t, 150))
	if err != nil {
		t.Fatal(err)
	}
	wantMoney(t, "PnLExFees at 150", h.PnLExFees, "80")
	wantMoney(t, "PnL at 150", h.PnL, "100")
	wantMoney(t, "WorstScenarioPnL at 150", h.WorstScenarioPnL, "40")
}

func TestFR_BL_14_AggregateSumsBadDebtAndTracksTheWorstOpen(t *testing.T) {
	a := cell(t, "S1", "1000", "50", "1000", "5", "2000", "12.5")
	a.Unresolved, a.Exposure, a.WorstLTVOpenBP = 2, money(t, "300.5"), 9100
	b := cell(t, "S2", "0", "0", "0", "5", "2000", "0.25")
	b.Unresolved, b.Exposure, b.WorstLTVOpenBP = 1, money(t, "100"), 9800
	got, err := baselines.Aggregate([]baselines.ScenarioCell{a, b}, bp(t, 0))
	if err != nil {
		t.Fatal(err)
	}
	wantMoney(t, "BadDebt", got.BadDebt, "12.75")
	wantMoney(t, "Exposure", got.Exposure, "400.5")
	if got.Unresolved != 3 || got.WorstLTVOpenBP != 9800 {
		t.Errorf("unresolved %d worst %d, want 3 and 9800", got.Unresolved, got.WorstLTVOpenBP)
	}
}

// Nothing repaid anywhere, nothing in the book: the per-dollar figures are 0, not a division by zero.
func TestFR_BL_14_AggregateOfNoFillsHasZeroRatios(t *testing.T) {
	got, err := baselines.Aggregate([]baselines.ScenarioCell{cell(t, "S1", "0", "0", "0", "2", "0", "0")}, bp(t, 50))
	if err != nil {
		t.Fatal(err)
	}
	if got.CostPerRepaidBP != 0 || got.FeesPerDebtBP != 0 || got.CostInclFeesBP != 0 {
		t.Errorf("ratios %d %d %d, want zeros", got.CostPerRepaidBP, got.FeesPerDebtBP, got.CostInclFeesBP)
	}
	wantMoney(t, "PnL", got.PnL, "2")
	if empty, err := baselines.Aggregate(nil, bp(t, 50)); err != nil || empty.Scenarios != 0 || !empty.PnL.IsZero() {
		t.Errorf("empty aggregate %+v, %v", empty, err)
	}
}

func TestFR_BL_14_CellOfTakesTheWorstOpenFromUnresolvedPositionsOnly(t *testing.T) {
	o := baselines.Outcome{
		Strategy: baselines.StrategyD, BadDebt: money(t, "3"), DebtRepaid: money(t, "400"), BorrowerLoss: money(t, "20"), FillNotional: money(t, "400"),
		Unresolved: 1, UnresolvedExposure: money(t, "55"),
		Positions: []runner.PositionReport{
			{ID: "a", Status: runner.PositionUnresolved, LTVAtOpenBP: 8800},
			{ID: "b", Status: runner.PositionLiquidated, LTVAtOpenBP: 9900},
			{ID: "c", Status: runner.PositionHealthy, LTVAtOpenBP: 4000},
		},
	}
	got, err := baselines.CellOf("S1", o, money(t, "1.5"), money(t, "2000"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Scenario != "S1" || got.WorstLTVOpenBP != 8800 || got.Unresolved != 1 {
		t.Errorf("cell %+v", got)
	}
	wantMoney(t, "BadDebt", got.BadDebt, "3")
	wantMoney(t, "DebtRepaid", got.DebtRepaid, "400")
	wantMoney(t, "DiscountCost", got.DiscountCost, "20")
	wantMoney(t, "FillNotional", got.FillNotional, "400")
	wantMoney(t, "Exposure", got.Exposure, "55")
	wantMoney(t, "Fees", got.Fees, "1.5")
	wantMoney(t, "BookDebt", got.BookDebt, "2000")
}

// ---- FR-BL-15: highest LLTV with zero bad debt ----

func TestFR_BL_15_HighestZeroBadDebtStopsAtTheFirstLLTVWithBadDebt(t *testing.T) {
	rows := []baselines.LLTVBadDebt{
		{LLTVBP: 8000, BadDebt: money(t, "0")}, {LLTVBP: 6000, BadDebt: money(t, "0")}, {LLTVBP: 7500, BadDebt: money(t, "0.000001")},
		{LLTVBP: 7000, BadDebt: money(t, "0")}, {LLTVBP: 8500, BadDebt: money(t, "5")},
	}
	got, ok := baselines.HighestZeroBadDebt(rows)
	if !ok || got != 7000 {
		t.Errorf("HighestZeroBadDebt = %d, %v, want 7000 (8000 is above the first LLTV with bad debt, 7500)", got, ok)
	}
	zero := []baselines.LLTVBadDebt{{LLTVBP: 6000, BadDebt: money(t, "0")}, {LLTVBP: 8500, BadDebt: money(t, "0")}}
	if got, ok = baselines.HighestZeroBadDebt(zero); !ok || got != 8500 {
		t.Errorf("all zero: %d, %v, want 8500", got, ok)
	}
	first := []baselines.LLTVBadDebt{{LLTVBP: 6000, BadDebt: money(t, "1")}, {LLTVBP: 7000, BadDebt: money(t, "0")}}
	if got, ok = baselines.HighestZeroBadDebt(first); ok || got != 0 {
		t.Errorf("bad debt at the lowest LLTV: %d, %v, want 0, false", got, ok)
	}
	if got, ok = baselines.HighestZeroBadDebt(nil); ok || got != 0 {
		t.Errorf("no rows: %d, %v", got, ok)
	}
}

// ---- FR-BL-15: the headline ----

func hl(t testing.TB, boost, disc int64, cells ...baselines.ScenarioCell) baselines.Candidate {
	t.Helper()
	return baselines.Candidate{LLTVBoostBP: boost, DiscountBP: disc, Cells: cells}
}

func headline(t *testing.T, cands []baselines.Candidate) baselines.Headline {
	t.Helper()
	got, err := baselines.SelectHeadline(2500, cands, []shared.BasisPoints{bp(t, 0), bp(t, 50), bp(t, 150)}, bp(t, 50))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// A's bonus is LIF - 1 at the LLTV in bp: 810 at 7500, 638 at 8000, 471 at 8500 (LIFBP 10810, 10638, 10471).
// 8500 has bad debt; 8000 d200 is unprofitable at 50 bp (loss 2 - hedge 5 + fees 1 < 0); 8000 d300 costs 700 bp + fees,
// above A's 638 bp bonus; 7500 qualifies at both discounts and the lower one (the cheaper for borrowers) is chosen.
func TestFR_BL_15_HeadlineIsTheHighestBoostMeetingEveryCondition(t *testing.T) {
	good := func() baselines.ScenarioCell { return cell(t, "S1", "1000", "20", "1000", "1", "2000", "0") }
	cands := []baselines.Candidate{
		hl(t, 7500, 300, cell(t, "S1", "1000", "30", "1000", "1", "2000", "0")),
		hl(t, 8500, 200, cell(t, "S1", "1000", "20", "1000", "1", "2000", "0.000001")),
		hl(t, 8000, 300, cell(t, "S1", "1000", "70", "1000", "1", "2000", "0")),
		hl(t, 7500, 200, good()),
		hl(t, 8500, 300, cell(t, "S1", "1000", "30", "1000", "1", "2000", "4")),
		hl(t, 8000, 200, cell(t, "S1", "1000", "2", "1000", "1", "2000", "0")),
	}
	got := headline(t, cands)
	if !got.Achievable || got.CapacityBP != 2500 || got.LLTVBoostBP != 7500 || got.DiscountBP != 200 {
		t.Fatalf("headline %+v, want achievable at 7500 with discount 200", got)
	}
	if got.ABonusBP != 810 || got.CostInclFeesBP != 205 {
		t.Errorf("A's bonus %d cost %d, want 810 and 205 (200 discount + 5 fees)", got.ABonusBP, got.CostInclFeesBP)
	}
	if len(got.PnLByHedge) != 3 {
		t.Fatalf("PnLByHedge = %+v", got.PnLByHedge)
	}
	wantMoney(t, "PnL at 0", got.PnLByHedge[0].PnL, "21")
	wantMoney(t, "PnL at 50", got.PnLByHedge[1].PnL, "16")
	wantMoney(t, "PnL at 150", got.PnLByHedge[2].PnL, "6")
	wantMoney(t, "PnLExFees", got.PnLExFees, "15")
	wantMoney(t, "WorstScenarioPnL", got.WorstScenarioPnL, "16")
	if got.FeeDependent || got.Fragile {
		t.Errorf("marks %v %v, want none", got.FeeDependent, got.Fragile)
	}
	// The order of the candidates does not matter.
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 5; i++ {
		rng.Shuffle(len(cands), func(a, b int) { cands[a], cands[b] = cands[b], cands[a] })
		if again := headline(t, cands); again.LLTVBoostBP != 7500 || again.DiscountBP != 200 {
			t.Fatalf("shuffled headline %+v", again)
		}
	}
}

// P&L excluding fees is 5 - 5 = 0 <= 0 with fees 3 keeping the total positive: the cell is kept and marked fee-dependent.
func TestFR_BL_15_FeeDependentCellKeepsItsValueAndIsMarked(t *testing.T) {
	got := headline(t, []baselines.Candidate{hl(t, 7500, 200, cell(t, "S1", "1000", "5", "1000", "3", "2000", "0"))})
	if !got.Achievable || got.LLTVBoostBP != 7500 {
		t.Fatalf("headline %+v", got)
	}
	if !got.FeeDependent || got.Fragile {
		t.Errorf("fee-dependent %v fragile %v, want true and false", got.FeeDependent, got.Fragile)
	}
	wantMoney(t, "PnLExFees", got.PnLExFees, "0")
	wantMoney(t, "PnL at 50", got.PnLByHedge[1].PnL, "3")
}

// S1 earns 100 + 5 fees - 5 hedging = 100, S2 earns 2 - 5 = -3: the aggregate is positive, the worst single scenario
// is negative: fragile, not fee-dependent (92 excluding fees), and the cell is not empty.
func TestFR_BL_15_FragileCellKeepsItsValueAndIsMarked(t *testing.T) {
	got := headline(t, []baselines.Candidate{hl(t, 7500, 200,
		cell(t, "S1", "1000", "100", "1000", "5", "2000", "0"),
		cell(t, "S2", "1000", "2", "1000", "0", "2000", "0"),
	)})
	if !got.Achievable || got.LLTVBoostBP != 7500 {
		t.Fatalf("headline %+v", got)
	}
	if got.FeeDependent || !got.Fragile {
		t.Errorf("fee-dependent %v fragile %v, want false and true", got.FeeDependent, got.Fragile)
	}
	wantMoney(t, "WorstScenarioPnL", got.WorstScenarioPnL, "-3")
	if got.WorstScenario != "S2" {
		t.Errorf("WorstScenario = %q, want S2", got.WorstScenario)
	}
	wantMoney(t, "PnL at 50", got.PnLByHedge[1].PnL, "97")
	wantMoney(t, "PnLExFees", got.PnLExFees, "92")
	if got.CostInclFeesBP != 522 { // 102 / 2000 = 510 bp discount cost, 5 / 4000 = 12 bp fees
		t.Errorf("cost incl fees = %d, want 522", got.CostInclFeesBP)
	}
}

// 150 bp is a robustness result, not a gate (D-109): negative there, the cell still qualifies.
func TestFR_BL_15_The150bpResultIsShownButNotAGate(t *testing.T) {
	got := headline(t, []baselines.Candidate{hl(t, 7500, 200, cell(t, "S1", "1000", "10", "1000", "1", "2000", "0"))})
	if !got.Achievable {
		t.Fatalf("headline %+v", got)
	}
	wantMoney(t, "PnL at 50", got.PnLByHedge[1].PnL, "6")
	wantMoney(t, "PnL at 150", got.PnLByHedge[2].PnL, "-4")
}

// Borrower cost including fees must be strictly below A's bonus (D-109 (1)): 7500 has a bonus of 810 bp.
func TestFR_BL_15_BorrowerCostIncludingFeesMustBeBelowABonus(t *testing.T) {
	over := cell(t, "S1", "1000", "80", "1000", "2.2", "2000", "0") // 800 bp + 11 bp = 811
	if got := headline(t, []baselines.Candidate{hl(t, 7500, 200, over)}); got.Achievable {
		t.Errorf("cost 811 bp > bonus 810 bp qualified: %+v", got)
	}
	equal := cell(t, "S1", "1000", "80", "1000", "2", "2000", "0") // 800 bp + 10 bp = 810
	if got := headline(t, []baselines.Candidate{hl(t, 7500, 200, equal)}); got.Achievable {
		t.Errorf("cost 810 bp = bonus 810 bp qualified: %+v", got)
	}
	under := cell(t, "S1", "1000", "79", "1000", "2", "2000", "0") // 790 bp + 10 bp = 800
	if got := headline(t, []baselines.Candidate{hl(t, 7500, 200, under)}); !got.Achievable || got.CostInclFeesBP != 800 || got.ABonusBP != 810 {
		t.Errorf("cost 800 bp < bonus 810 bp did not qualify: %+v", got)
	}
}

func TestFR_BL_15_NoQualifyingLLTVIsNotAchievable(t *testing.T) {
	got := headline(t, []baselines.Candidate{
		hl(t, 7500, 200, cell(t, "S1", "1000", "20", "1000", "1", "2000", "9")),
		hl(t, 8000, 200, cell(t, "S1", "1000", "1", "1000", "0", "2000", "0")),
	})
	if got.Achievable || got.CapacityBP != 2500 {
		t.Errorf("headline %+v, want not achievable for capacity 2500", got)
	}
	if empty := headline(t, nil); empty.Achievable {
		t.Errorf("no candidates: %+v", empty)
	}
	// A candidate without scenarios proves nothing and never qualifies.
	if none := headline(t, []baselines.Candidate{hl(t, 7500, 200)}); none.Achievable {
		t.Errorf("a candidate without scenarios qualified: %+v", none)
	}
}

func TestFR_BL_15_SelectHeadlineRejectsABadGateOrEmptyHedgeList(t *testing.T) {
	if _, err := baselines.SelectHeadline(2500, nil, nil, bp(t, 50)); err == nil {
		t.Error("empty hedge list accepted")
	}
}
