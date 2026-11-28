package runner_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

var lb1Start = time.Date(2026, 2, 6, 15, 0, 0, 0, time.UTC)

// lb1Scenario is a one-asset book: p1 (collateral 10, debt 750, LLTV 75%) and p2 (collateral 10, debt 500, LLTV 75%)
// at a Friday close of 100 and a path point at start+1h with the given price. A window that starts 6h after Start
// holds one commitment of 5 tokens at 500 bp discount and 10 bp fee, funded with a deposit of 1000.
func lb1Scenario(pathPrice string, tick time.Duration, pathAt time.Duration) *scenario.Scenario {
	return &scenario.Scenario{
		Name: "lb1", Start: lb1Start, End: lb1Start.Add(12 * time.Hour), Tick: tick,
		Assets:    []scenario.Asset{{Symbol: "TSLAx", Chain: "base", Address: "0x00000000000000000000000000000000000000a1"}},
		Providers: []scenario.Provider{{ID: "prov-1", Deposit: "1000.000000"}},
		Prices:    map[string][]scenario.PricePoint{"TSLAx": {{At: lb1Start, Price: "100.000000"}, {At: lb1Start.Add(pathAt), Price: pathPrice}}},
		Positions: []scenario.Position{
			{Venue: "v1", ID: "p1", Asset: "TSLAx", Collateral: "10.000000000000000000", Debt: "750.000000", LLTVBP: 7500},
			{Venue: "v1", ID: "p2", Asset: "TSLAx", Collateral: "10.000000000000000000", Debt: "500.000000", LLTVBP: 7500},
		},
		Actions: []scenario.Action{
			{At: lb1Start, Kind: scenario.ActionPostCommitment, Ref: "c1", Provider: "prov-1", Asset: "TSLAx", Quantity: "5.000000000000000000",
				DiscountBP: 500, FeeBP: 10, WindowStart: lb1Start.Add(6 * time.Hour), WindowEnd: lb1Start.Add(10 * time.Hour)},
			{At: lb1Start.Add(pathAt), Kind: scenario.ActionSubmitLiquidation, Ref: "s-p1", Venue: "v1", Position: "p1", Asset: "TSLAx",
				Quantity: "10.000000000000000000", MaxDiscountBP: 1200},
		},
	}
}

func submits(sc *scenario.Scenario) []scenario.Action {
	var out []scenario.Action
	for _, a := range sc.Actions {
		if a.Kind == scenario.ActionSubmitLiquidation {
			out = append(out, a)
		}
	}
	return out
}

// FR-BL-13: debts above lltvBase x collateral value at the window start are cut to it, debts below stay, and a
// position that the cut makes safe at the path price gets no liquidation action any more. The input is not modified.
func TestFR_BL_13_CapDebtsCutsDebtsAboveTheBaseCap(t *testing.T) {
	sc := lb1Scenario("90.000000", time.Minute, time.Hour)
	got, err := runner.CapDebts(sc, 6000)
	if err != nil {
		t.Fatal(err)
	}
	// Value at the Friday close is 10 x 100 = 1000: p1 is cut from 750 to 600, p2 (500) is below the cap.
	if got.Positions[0].Debt != "600.000000" || got.Positions[1].Debt != "500.000000" {
		t.Errorf("debts = %s, %s, want 600.000000, 500.000000", got.Positions[0].Debt, got.Positions[1].Debt)
	}
	// At 90 p1 sits at 600/900 = 66.7% < 75%: it is no longer liquidatable (before the cut it was at 83.3%).
	if n := len(submits(got)); n != 0 {
		t.Errorf("%d liquidation actions after the cut, want 0", n)
	}
	if got.Actions[0].Kind != scenario.ActionPostCommitment || got.Actions[0].Ref != "c1" {
		t.Errorf("the commitment action must be kept first: %+v", got.Actions)
	}
	if sc.Positions[0].Debt != "750.000000" || len(submits(sc)) != 1 {
		t.Error("CapDebts modified its input")
	}
}

func TestFR_BL_13_CapDebtsRebuildsTheLiquidationActionsAtTheCutDebt(t *testing.T) {
	sc := lb1Scenario("70.000000", time.Minute, time.Hour)
	got, err := runner.CapDebts(sc, 6000)
	if err != nil {
		t.Fatal(err)
	}
	// At 70 p1 (600 over 700 = 85.7%) is above 75%, p2 (500 over 700 = 71.4%) is not.
	s := submits(got)
	if len(s) != 1 {
		t.Fatalf("%d liquidation actions, want 1: %+v", len(s), s)
	}
	a := s[0]
	if a.Ref != "s-p1" || a.Position != "p1" || a.Venue != "v1" || a.Asset != "TSLAx" || !a.At.Equal(lb1Start.Add(time.Hour)) ||
		a.Quantity != "10.000000000000000000" || a.MaxDiscountBP != 1200 {
		t.Errorf("action = %+v", a)
	}
}

func TestFR_BL_13_CapDebtsSnapsActionsUpToTheTick(t *testing.T) {
	sc := lb1Scenario("70.000000", 5*time.Minute, 7*time.Minute)
	got, err := runner.CapDebts(sc, 6000)
	if err != nil {
		t.Fatal(err)
	}
	s := submits(got)
	if len(s) != 1 || !s[0].At.Equal(lb1Start.Add(10*time.Minute)) {
		t.Fatalf("actions %+v, want one at start+10m (the first tick at or after the path point at +7m)", s)
	}
}

func TestFR_BL_13_CapDebtsAboveEveryDebtChangesNothing(t *testing.T) {
	sc := lb1Scenario("70.000000", time.Minute, time.Hour)
	got, err := runner.CapDebts(sc, 9000)
	if err != nil {
		t.Fatal(err)
	}
	if got.Positions[0].Debt != "750.000000" || got.Positions[1].Debt != "500.000000" {
		t.Errorf("debts changed: %s, %s", got.Positions[0].Debt, got.Positions[1].Debt)
	}
	// p1 at 750/700 is above 75%: still submitted.
	if len(submits(got)) != 1 {
		t.Errorf("want the p1 liquidation kept, got %+v", submits(got))
	}
}

func TestFR_BL_13_CapDebtsRejectsABadCap(t *testing.T) {
	for _, base := range []int64{0, -1, 10001} {
		if _, err := runner.CapDebts(lb1Scenario("90.000000", time.Minute, time.Hour), base); err == nil {
			t.Errorf("cap %d accepted", base)
		}
	}
	if _, err := runner.CapDebts(nil, 6000); err == nil {
		t.Error("nil scenario accepted")
	}
}

// FR-BL-14: committed capacity is a share of the asset's total collateral; the quantity, the discount and the
// provider's deposit (twice the commitment at the Friday close, so invariant I3 holds) are replaced.
func TestFR_BL_14_WithCommitmentSetsQuantityDiscountAndDeposit(t *testing.T) {
	sc := lb1Scenario("90.000000", time.Minute, time.Hour)
	got, err := runner.WithCommitment(sc, 2500, 300)
	if err != nil {
		t.Fatal(err)
	}
	// Total collateral 20 tokens: 25% is 5 tokens; deposit ceil(2 x 5 x 100) = 1000.
	c := got.Actions[0]
	if c.Kind != scenario.ActionPostCommitment || c.Quantity != "5.000000000000000000" || c.DiscountBP != 300 || c.FeeBP != 10 {
		t.Errorf("commitment = %+v", c)
	}
	if got.Providers[0].Deposit != "1000.000000" {
		t.Errorf("deposit = %s, want 1000.000000", got.Providers[0].Deposit)
	}
	got, err = runner.WithCommitment(sc, 3333, 200)
	if err != nil {
		t.Fatal(err)
	}
	// floor(20 x 3333 / 10000) = 6.666 tokens, deposit ceil(2 x 6.666 x 100) = 1333.2.
	if got.Actions[0].Quantity != "6.666000000000000000" || got.Providers[0].Deposit != "1333.200000" {
		t.Errorf("quantity %s deposit %s", got.Actions[0].Quantity, got.Providers[0].Deposit)
	}
	if sc.Actions[0].Quantity != "5.000000000000000000" || sc.Actions[0].DiscountBP != 500 || sc.Providers[0].Deposit != "1000.000000" {
		t.Error("WithCommitment modified its input")
	}
}

func TestFR_BL_14_WithCommitmentRejectsBadInputs(t *testing.T) {
	sc := lb1Scenario("90.000000", time.Minute, time.Hour)
	for _, c := range []struct{ share, disc int64 }{{0, 300}, {50001, 300}, {2500, 0}, {2500, 5001}} {
		if _, err := runner.WithCommitment(sc, c.share, c.disc); err == nil {
			t.Errorf("share %d discount %d accepted", c.share, c.disc)
		}
	}
	if _, err := runner.WithCommitment(nil, 2500, 300); err == nil {
		t.Error("nil scenario accepted")
	}
	noCommit := lb1Scenario("90.000000", time.Minute, time.Hour)
	noCommit.Actions = noCommit.Actions[1:]
	if _, err := runner.WithCommitment(noCommit, 2500, 300); err == nil {
		t.Error("a scenario without a commitment accepted")
	}
}

// FR-BL-13: the market's discount cap (D-106, D-118): the configured default, lowered to just below
// 10000 - (LLTV - buffer) where the restore target leaves no room.
func TestFR_BL_13_MarketDiscountCapLeavesRoomForTheRestoreTarget(t *testing.T) {
	cases := []struct{ lltv, want int64 }{
		{8500, 1999}, // 10000 - (8500 - 500) - 1
		{8000, 2499},
		{7500, 2999},
		{7000, 3499},
		{6000, 4499},
		{5000, 5000}, // the default fits: 10000 - 4500 - 1 = 5499 > 5000
	}
	for _, c := range cases {
		if got := runner.MarketDiscountCapBP(5000, 500, c.lltv); got != c.want {
			t.Errorf("MarketDiscountCapBP(5000, 500, %d) = %d, want %d", c.lltv, got, c.want)
		}
	}
}

// D-135: with the benchmark cap of 1000 bp the D-106 clipping is 10000 - (lltv - 500) - 1: lltv 8500 -> 1999, no clip;
// 9000 -> 1499, no clip; 9400 -> 1099, no clip; 9500 -> 999, clipped; 9900 -> 599, clipped.
func TestD135_BenchmarkCapIsClippedByD106(t *testing.T) {
	for lltv, want := range map[int64]int64{6000: 1000, 8500: 1000, 9000: 1000, 9400: 1000, 9500: 999, 9900: 599} {
		if got := runner.MarketDiscountCapBP(1000, 500, lltv); got != want {
			t.Errorf("MarketDiscountCapBP(1000, 500, %d) = %d, want %d", lltv, got, want)
		}
	}
	// The worst case (cap at its D-106 maximum) is the same function at the largest cap: 10000 - (lltv - 500) - 1.
	for lltv, want := range map[int64]int64{6000: 4499, 8000: 2499, 8500: 1999} {
		if got := runner.MarketDiscountCapBP(10000, 500, lltv); got != want {
			t.Errorf("worst case cap at lltv %d = %d, want %d", lltv, got, want)
		}
	}
}
