package runner_test

import (
	"encoding/csv"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

const (
	weeknightDir = "../../../testdata/weeknights"
	coinDir      = "../../../testdata/coin_mstr"
)

// guard turns a panic (the stubs panic "unimplemented") into a test failure, so one
// unimplemented function does not abort the whole package run.
func guard(t *testing.T) {
	if r := recover(); r != nil {
		t.Fatalf("panic: %v", r)
	}
}

func qtyOf(t testing.TB, s string) shared.Quantity {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatalf("ParseQuantity(%q): %v", s, err)
	}
	return q
}

func bpOf(t testing.TB, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// ---- D-94 (1-2): one rounding rule, one trigger ----

func TestD94_CollateralQuantityRoundsUpToTheTokenUnit(t *testing.T) {
	defer guard(t)
	cases := []struct{ usd, price, want string }{
		{"1000", "100", "10"},
		{"1000", "3", "333.333333333333333334"}, // 333.333... rounded UP
		{"1", "7", "0.142857142857142858"},      // 0.142857142857142857142... rounded UP
	}
	for _, tc := range cases {
		got, err := runner.CollateralQuantity(money(t, tc.usd), price(t, tc.price))
		if err != nil {
			t.Fatalf("%+v: %v", tc, err)
		}
		if !got.Equal(qtyOf(t, tc.want)) {
			t.Errorf("CollateralQuantity(%s, %s) = %s, want %s", tc.usd, tc.price, got, tc.want)
		}
	}
	// The collateral is worth at least its USD amount at the price, and one token unit less is worth less.
	for _, tc := range []struct{ usd, price string }{{"2000000", "186.64"}, {"12000000", "334.17"}, {"4000000", "0.123457"}} {
		got, err := runner.CollateralQuantity(money(t, tc.usd), price(t, tc.price))
		if err != nil {
			t.Fatal(err)
		}
		p := price(t, tc.price)
		value := new(big.Int).Mul(got.Units(), p.Micros()) // micros * 1e18
		target := new(big.Int).Mul(money(t, tc.usd).Micros(), big.NewInt(1e18))
		if value.Cmp(target) < 0 {
			t.Errorf("%s at %s: %s tokens are worth less than the collateral", tc.usd, tc.price, got)
		}
		less := new(big.Int).Sub(got.Units(), big.NewInt(1))
		if new(big.Int).Mul(less, p.Micros()).Cmp(target) >= 0 {
			t.Errorf("%s at %s: %s is not the smallest quantity worth the collateral", tc.usd, tc.price, got)
		}
	}
}

func TestD94_CollateralQuantityRejectsInvalidInput(t *testing.T) {
	defer guard(t)
	if _, err := runner.CollateralQuantity(shared.Money{}, price(t, "100")); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("invalid amount: %v", err)
	}
	if _, err := runner.CollateralQuantity(money(t, "100"), shared.Price{}); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("invalid price: %v", err)
	}
	if _, err := runner.CollateralQuantity(money(t, "-1"), price(t, "100")); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("negative amount: %v", err)
	}
}

func TestD94_LiquidatableIsStrictlyAboveTheLLTV(t *testing.T) {
	defer guard(t)
	// 80 tokens at 100 are worth 8000; 75% of that is exactly 6000.
	cases := []struct {
		debt string
		want bool
	}{
		{"5999.999999", false},
		{"6000", false}, // exactly at the LLTV: healthy (Morpho)
		{"6000.000001", true},
		{"9000", true},
		{"0", false},
	}
	for _, tc := range cases {
		got, err := runner.Liquidatable(qtyOf(t, "80"), money(t, tc.debt), bpOf(t, 7500), price(t, "100"))
		if err != nil || got != tc.want {
			t.Errorf("debt %s: liquidatable = %v (err %v), want %v", tc.debt, got, err, tc.want)
		}
	}
}

func TestD94_LiquidatableUsesExactArithmeticAndPriceMatters(t *testing.T) {
	defer guard(t)
	// 1.5 tokens at 1.000001 are worth 1.5000015: debt 1.500001 is below it at an LLTV of 100%, 1.500002 above it.
	for _, tc := range []struct {
		debt string
		want bool
	}{{"1.500001", false}, {"1.500002", true}} {
		got, err := runner.Liquidatable(qtyOf(t, "1.5"), money(t, tc.debt), bpOf(t, 10000), price(t, "1.000001"))
		if err != nil || got != tc.want {
			t.Errorf("debt %s: %v (err %v), want %v", tc.debt, got, err, tc.want)
		}
	}
	// A lower price makes the same position liquidatable.
	for _, tc := range []struct {
		px   string
		want bool
	}{{"100", false}, {"99.999999", true}} {
		got, err := runner.Liquidatable(qtyOf(t, "80"), money(t, "6000"), bpOf(t, 7500), price(t, tc.px))
		if err != nil || got != tc.want {
			t.Errorf("price %s: %v (err %v), want %v", tc.px, got, err, tc.want)
		}
	}
}

func TestD94_LiquidatableEdgeCases(t *testing.T) {
	defer guard(t)
	// No collateral with a debt is liquidatable (no division by zero); no debt never is.
	if got, err := runner.Liquidatable(shared.ZeroQuantity(), money(t, "1"), bpOf(t, 7500), price(t, "100")); err != nil || !got {
		t.Errorf("zero collateral: %v %v", got, err)
	}
	if got, err := runner.Liquidatable(shared.ZeroQuantity(), shared.ZeroMoney(), bpOf(t, 7500), price(t, "100")); err != nil || got {
		t.Errorf("zero collateral and debt: %v %v", got, err)
	}
	bad := []func() (bool, error){
		func() (bool, error) {
			return runner.Liquidatable(shared.Quantity{}, money(t, "1"), bpOf(t, 7500), price(t, "100"))
		},
		func() (bool, error) {
			return runner.Liquidatable(qtyOf(t, "1"), shared.Money{}, bpOf(t, 7500), price(t, "100"))
		},
		func() (bool, error) {
			return runner.Liquidatable(qtyOf(t, "1"), money(t, "1"), bpOf(t, 7500), shared.Price{})
		},
	}
	for i, f := range bad {
		if _, err := f(); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("invalid input %d: err = %v, want ErrInvalidValue", i, err)
		}
	}
}

// strictFixture builds one NVDA weekend with a Friday close of 100 so that the collateral quantity is exact:
// one 1,000,000 USD collateral bucket at LTV 60% is 10,000 tokens and a debt of 600,000.
func strictFixture(t *testing.T, closes ...string) (runner.Weekend, runner.PerpPath, runner.PositionsFile, runner.BuildOptions) {
	t.Helper()
	ws := utc("2026-02-06T21:00:00Z")
	w := runner.Weekend{
		Symbol: "NVDA", FriDate: utc("2026-02-06"), MonDate: utc("2026-02-09"), WindowStart: ws, WindowEnd: utc("2026-02-09T14:30:00Z"),
		FriClose: price(t, "100"), MonOpen: price(t, "100"), HasPerp: true, PerpInterval: runner.Interval15m, PerpCandles: len(closes),
	}
	var p runner.PerpPath
	p.Interval = runner.Interval15m
	for i, c := range closes {
		start := ws.Add(time.Duration(i) * 15 * time.Minute)
		cp := price(t, c)
		p.Candles = append(p.Candles, runner.PerpCandle{Start: start, Open: price(t, "100"), High: price(t, "100"), Low: minPrice(price(t, "100"), cp), Close: cp, Volume: qtyOf(t, "1"), Trades: 1})
	}
	pf, err := runner.ParsePositions(strings.NewReader(`version: 1
as_of: "2026-11-26"
markets:
  - id: m1
    protocol: test
    chain: base
    max_ltv_bp: 6000
    max_ltv_source: "test"
    assets:
      - symbol: NVDA
        collateral_usd: "1000000"
        source: "test"
`))
	if err != nil {
		t.Fatal(err)
	}
	opts := runner.DefaultBuildOptions()
	opts.LTV = config.LTVDistribution{StartBP: 6000, Buckets: 1}
	return w, p, pf, opts
}

func minPrice(a, b shared.Price) shared.Price {
	if b.Cmp(a) < 0 {
		return b
	}
	return a
}

func TestD94_BuildScenarioSubmitsOnlyStrictlyAboveTheLLTV(t *testing.T) {
	defer guard(t)
	// Candle 1 closes at exactly 100: LTV is exactly 60% = LLTV, healthy. Candle 2 closes at 99.999999: above it.
	w, p, pf, opts := strictFixture(t, "100", "99.999999")
	sc, err := runner.BuildScenario(w, p, pf, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(sc.Positions) != 1 || sc.Positions[0].Collateral != qtyOf(t, "10000").String() || sc.Positions[0].Debt != money(t, "600000").String() {
		t.Fatalf("positions %+v, want 10000 tokens against 600000", sc.Positions)
	}
	var submits []scenario.Action
	for _, a := range sc.Actions {
		if a.Kind == scenario.ActionSubmitLiquidation {
			submits = append(submits, a)
		}
	}
	if len(submits) != 1 {
		t.Fatalf("%d submissions, want 1", len(submits))
	}
	if want := w.WindowStart.Add(30 * time.Minute); !submits[0].At.Equal(want) {
		t.Errorf("submitted at %s, want %s (the second candle's close, not the first: LTV == LLTV is healthy)", submits[0].At, want)
	}
}

func TestD94_BuildScenarioDoesNotSubmitAPositionSittingExactlyAtTheLLTV(t *testing.T) {
	defer guard(t)
	w, p, pf, opts := strictFixture(t, "100", "100")
	sc, err := runner.BuildScenario(w, p, pf, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range sc.Actions {
		if a.Kind == scenario.ActionSubmitLiquidation {
			t.Errorf("unexpected liquidation %+v for a position exactly at its LLTV", a)
		}
	}
}

func TestD94_BuildScenarioUsesTheSharedCollateralRounding(t *testing.T) {
	defer guard(t)
	w, p, pf, opts := strictFixture(t, "100")
	w.FriClose = price(t, "3") // 1,000,000 / 3 does not divide: the shared rule rounds the quantity UP
	w.MonOpen = price(t, "3")
	sc, err := runner.BuildScenario(w, p, pf, opts)
	if err != nil {
		t.Fatal(err)
	}
	want, err := runner.CollateralQuantity(money(t, "1000000"), price(t, "3"))
	if err != nil {
		t.Fatal(err)
	}
	if sc.Positions[0].Collateral != want.String() || !want.Equal(qtyOf(t, "333333.333333333333333334")) {
		t.Errorf("collateral %s, want %s from runner.CollateralQuantity", sc.Positions[0].Collateral, want)
	}
}

func TestD94_RealWeekendPositionsUseTheSharedCollateralRounding(t *testing.T) {
	defer guard(t)
	sc := btBuild(t, "NVDA", "2026-11-06")
	w := btWeekend(t, "NVDA", "2026-11-06")
	pf, err := runner.LoadPositionsFile(realDir + "/positions.yaml")
	if err != nil {
		t.Fatal(err)
	}
	derived, err := runner.DerivePositions(pf, runner.DefaultBuildOptions().LTV)
	if err != nil {
		t.Fatal(err)
	}
	i := 0
	for _, d := range derived {
		if d.Asset != "NVDA" {
			continue
		}
		want, err := runner.CollateralQuantity(d.Collateral, w.FriClose)
		if err != nil {
			t.Fatal(err)
		}
		if sc.Positions[i].Collateral != want.String() {
			t.Errorf("position %d collateral %s, want %s", i, sc.Positions[i].Collateral, want)
		}
		i++
	}
	if i == 0 || i != len(sc.Positions) {
		t.Errorf("compared %d of %d positions", i, len(sc.Positions))
	}
}

// ---- D-95, FR-LIQ-16: the facility restores health ----

func TestFR_LIQ_16_FacilityFillSellsOnlyWhatRestoresTheTarget(t *testing.T) {
	defer guard(t)
	res := btRun(t, btScenarioPath("l16/restore_sizing"))
	m := res.Metrics
	// 26 of 80 tokens at 76 (80 less the 5% commitment discount): 1976 USD, LTV 70% afterwards.
	if m.FillCount != 1 || !m.FillVolume.Equal(qtyOf(t, "26")) || !m.FillNotional.Equal(money(t, "1976")) {
		t.Fatalf("fills %d volume %s notional %s, want 1, 26 and 1976", m.FillCount, m.FillVolume, m.FillNotional)
	}
	if !m.BadDebt.IsZero() {
		t.Errorf("bad debt %s", m.BadDebt)
	}
	if got := btEventCount(res, "LiquidationFilled"); got != 1 {
		t.Errorf("LiquidationFilled = %d", got)
	}
	if got := btEventCount(res, "ReservationReleased"); got < 1 {
		t.Errorf("the unused 54 tokens of the reservation must be released, got %d ReservationReleased events", got)
	}
}

func TestD97_FillVolumeUSDIsTheLegNotional(t *testing.T) {
	defer guard(t)
	for _, name := range btSynthetic {
		res := btRun(t, btScenarioPath(name))
		if !res.Metrics.FillVolumeUSD.Equal(res.Metrics.FillNotional) {
			t.Errorf("%s: FillVolumeUSD = %s, want FillNotional %s", name, res.Metrics.FillVolumeUSD, res.Metrics.FillNotional)
		}
	}
	res := btRun(t, btScenarioPath("l16/restore_sizing"))
	if !res.Metrics.FillVolumeUSD.Equal(money(t, "1976")) {
		t.Errorf("FillVolumeUSD = %s, want 1976 (26 x 76)", res.Metrics.FillVolumeUSD)
	}
}

func TestD97_JSONAndMarkdownReportFillVolumeInUSD(t *testing.T) {
	defer guard(t)
	res := btRun(t, btScenarioPath("l16/restore_sizing"))
	doc, err := res.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(doc), `"fill_volume_usd": "1976.000000"`) {
		t.Errorf("JSON lacks \"fill_volume_usd\": \"1976.000000\":\n%s", doc)
	}
	md, err := res.Markdown()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), "| Fill volume (USD) | 1976.000000 |") {
		t.Errorf("Markdown lacks the row \"| Fill volume (USD) | 1976.000000 |\":\n%s", md)
	}
}

func TestD97_PositionReportOfARestoredFill(t *testing.T) {
	defer guard(t)
	res := btRun(t, btScenarioPath("l16/restore_sizing"))
	ps := res.Metrics.Positions
	if len(ps) != 1 {
		t.Fatalf("%d position reports, want 1", len(ps))
	}
	p := ps[0]
	if p.ID != "pos-1" || p.Market != "venue-1" || p.LTVBeforeBP != 6250 {
		t.Errorf("identity/LTV before: %+v (LTV at the window-start price 100 is 6250)", p)
	}
	if want := utc("2026-02-07T12:05:00Z"); !p.TriggerAt.Equal(want) {
		t.Errorf("TriggerAt = %s, want %s (the submission instant)", p.TriggerAt, want)
	}
	if !p.Quantity.Equal(qtyOf(t, "26")) || !p.Price.Equal(price(t, "80")) {
		t.Errorf("quantity %s price %s, want 26 at the reference price 80", p.Quantity, p.Price)
	}
	// Penalty = the discount cost 26 * (80 - 76) = 104; no impact model for the facility.
	if !p.Penalty.Equal(money(t, "104")) || !p.Slippage.IsZero() || !p.BadDebt.IsZero() {
		t.Errorf("penalty %s slippage %s bad debt %s, want 104, 0, 0", p.Penalty, p.Slippage, p.BadDebt)
	}
	if p.Status != runner.PositionLiquidated {
		t.Errorf("status %q, want liquidated", p.Status)
	}
	// What is left: 54 tokens against a debt of 3024 at the open price 80: exactly 70%.
	if p.LTVAtOpenBP != 7000 || !p.DebtAtOpen.Equal(money(t, "3024")) || !p.Exposure.IsZero() {
		t.Errorf("LTV at open %d debt at open %s exposure %s, want 7000, 3024, 0", p.LTVAtOpenBP, p.DebtAtOpen, p.Exposure)
	}
}

func TestD94_RequestReturnedToTheVenueIsUnresolvedWithExposure(t *testing.T) {
	defer guard(t)
	res := btRun(t, btScenarioPath("l16/returned_to_venue"))
	if got := btEventCount(res, "LiquidationReturnedToVenue"); got != 1 {
		t.Fatalf("LiquidationReturnedToVenue = %d, want 1", got)
	}
	ps := res.Metrics.Positions
	if len(ps) != 1 {
		t.Fatalf("%d position reports", len(ps))
	}
	p := ps[0]
	if p.Status != runner.PositionUnresolved {
		t.Fatalf("status %q, want unresolved (LTV 7812 > LLTV 7500 at the open)", p.Status)
	}
	if p.LTVAtOpenBP != 7812 || !p.DebtAtOpen.Equal(money(t, "5000")) || !p.Quantity.IsZero() {
		t.Errorf("LTV at open %d debt %s quantity %s, want 7812, 5000, 0", p.LTVAtOpenBP, p.DebtAtOpen, p.Quantity)
	}
	// Exposure: 5000 USD from the submission (Sat 12:05Z) to the open (Mon 14:30Z) = 50h25m = 181500 s.
	if !p.Exposure.Equal(money(t, "252083.333333")) {
		t.Errorf("exposure %s, want 252083.333333 USD-hours", p.Exposure)
	}
}

func TestD94_UnresolvedPositionsOfAThinAuctionAreAboveTheLLTVAtTheOpen(t *testing.T) {
	defer guard(t)
	res := btRun(t, btScenarioPath("04_thin_auction"))
	sc := btLoad(t, btScenarioPath("04_thin_auction"))
	if len(res.Metrics.Positions) != len(sc.Positions) {
		t.Fatalf("%d reports for %d positions", len(res.Metrics.Positions), len(sc.Positions))
	}
	open := utc("2026-02-09T14:30:00Z")
	for i, p := range res.Metrics.Positions {
		if p.ID != sc.Positions[i].ID {
			t.Errorf("report %d is %s, want scenario order (%s)", i, p.ID, sc.Positions[i].ID)
		}
		switch p.Status {
		case runner.PositionUnresolved:
			if p.LTVAtOpenBP <= 7500 {
				t.Errorf("%s: unresolved with LTV %d at the open, not above the LLTV 7500", p.ID, p.LTVAtOpenBP)
			}
			want := new(big.Int).Mul(p.DebtAtOpen.Micros(), big.NewInt(int64(open.Sub(p.TriggerAt)/time.Second)))
			want.Quo(want, big.NewInt(3600))
			if p.Exposure.Micros().Cmp(want) != 0 {
				t.Errorf("%s: exposure %s, want debt x hours = %s micros", p.ID, p.Exposure, want)
			}
		case runner.PositionLiquidated, runner.PositionHealthy:
			if p.LTVAtOpenBP > 7500 {
				t.Errorf("%s: status %s but LTV %d at the open is above the LLTV", p.ID, p.Status, p.LTVAtOpenBP)
			}
			if !p.Exposure.IsZero() {
				t.Errorf("%s: exposure %s on a resolved position", p.ID, p.Exposure)
			}
		default:
			t.Errorf("%s: status %q", p.ID, p.Status)
		}
	}
}

func TestD97_QuietWeekendPositionsAreHealthy(t *testing.T) {
	defer guard(t)
	res := btRun(t, btScenarioPath("01_quiet_weekend"))
	if len(res.Metrics.Positions) == 0 {
		t.Fatal("no position reports")
	}
	for _, p := range res.Metrics.Positions {
		if p.Status != runner.PositionHealthy || !p.TriggerAt.IsZero() || !p.Quantity.IsZero() || !p.Exposure.IsZero() {
			t.Errorf("%+v: a quiet weekend leaves every position healthy and untouched", p)
		}
	}
}

func TestD97_PositionStatusIsValidated(t *testing.T) {
	defer guard(t)
	for _, s := range []runner.PositionStatus{runner.PositionHealthy, runner.PositionLiquidated, runner.PositionUnresolved} {
		if !s.IsValid() {
			t.Errorf("%q invalid", s)
		}
	}
	if runner.PositionStatus("").IsValid() || runner.PositionStatus("Healthy").IsValid() {
		t.Error("unknown statuses must be invalid")
	}
}

// ---- D-99: downside-only stress, weeknights, COIN and MSTR ----

func TestD99_UpsideMovesNeverStress(t *testing.T) {
	th := thresholds(t, 500, 300)
	for _, tc := range []struct {
		name    string
		gap, dd int64
		tier    runner.StressTier
	}{
		{"gap +33%", 330638, 0, runner.TierNone},
		{"gap +5% exactly", 50000, 0, runner.TierNone},
		{"gap -5% exactly", -50000, 0, runner.TierPrimary},
		{"gap -3% exactly", -30000, 0, runner.TierTopUp},
		{"gap -2.9999%", -29999, 0, runner.TierNone},
		{"upside gap with a -4% drawdown is top-up by drawdown only", 90000, -40000, runner.TierTopUp},
	} {
		got := runner.Classify(wk("TSLA", "2026-11-20", tc.gap, tc.dd, true), th)
		if got.Tier != tc.tier {
			t.Errorf("%s: tier %s, want %s", tc.name, got.Tier, tc.tier)
		}
	}
	if got := runner.Classify(wk("TSLA", "2026-11-20", 90000, -40000, true), th); got.Criterion != runner.CriterionPerpDrawdown {
		t.Errorf("criterion %s, want perp_drawdown (the upside gap does not count)", got.Criterion)
	}
	if got := runner.Classify(wk("TSLA", "2026-11-20", 330638, 0, true), th).Severity(); got != 0 {
		t.Errorf("severity of an upside gap = %d, want 0", got)
	}
}

// csvTags reads the (symbol, close date) -> tag column of a collector CSV.
func csvTags(t *testing.T, path, dateCol string) map[string]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Errorf("close %s: %v", path, err)
		}
	})
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[h] = i
	}
	out := map[string]string{}
	for _, r := range rows[1:] {
		out[r[col["symbol"]]+" "+r[col[dateCol]]] = r[col["tag"]]
	}
	return out
}

func TestD99_CollectorStressTagMatchesTheDownsideOnlyClassifier(t *testing.T) {
	defer guard(t)
	th := thresholds(t, 500, 300)
	type src struct {
		name, csv, dateCol string
		load               func() ([]runner.Weekend, error)
	}
	srcs := []src{
		{"weekends", realDir + "/weekends.csv", "fri_date", func() ([]runner.Weekend, error) { return runner.LoadWeekendsFile(realDir + "/weekends.csv") }},
		{"coin_mstr", coinDir + "/weekends.csv", "fri_date", func() ([]runner.Weekend, error) { return runner.LoadWeekendsFile(coinDir + "/weekends.csv") }},
		{"weeknights", weeknightDir + "/weeknights.csv", "close_date", func() ([]runner.Weekend, error) { return runner.LoadWeeknightsFile(weeknightDir + "/weeknights.csv") }},
	}
	for _, s := range srcs {
		ws, err := s.load()
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		tags := csvTags(t, s.csv, s.dateCol)
		if len(ws) != len(tags) || len(ws) == 0 {
			t.Fatalf("%s: %d rows parsed, %d tagged", s.name, len(ws), len(tags))
		}
		stressed := 0
		for _, w := range ws {
			tag, ok := tags[w.Symbol+" "+w.FriDate.Format("2006-01-02")]
			if !ok {
				t.Fatalf("%s: no tag for %s %s", s.name, w.Symbol, w.FriDate)
			}
			isStress := runner.Classify(w, th).Tier != runner.TierNone
			if isStress != (tag == "stress") {
				t.Errorf("%s %s %s: tag %q but the downside-only classifier says stressed=%v (gap %d ppm, drawdown %d ppm)",
					s.name, w.Symbol, w.FriDate.Format("2006-01-02"), tag, isStress, w.GapPPM, w.DrawdownPPM)
			}
			if isStress {
				stressed++
			}
		}
		if stressed == 0 {
			t.Errorf("%s: no stressed row", s.name)
		}
	}
}

func TestD99_ParseWeeknightsReadsTheCollectorFormat(t *testing.T) {
	defer guard(t)
	ws, err := runner.LoadWeeknightsFile(weeknightDir + "/weeknights.csv")
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 1255 {
		t.Fatalf("%d weeknights, want 1255 (251 per symbol, five symbols)", len(ws))
	}
	if !sort.SliceIsSorted(ws, func(i, j int) bool {
		if !ws[i].FriDate.Equal(ws[j].FriDate) {
			return ws[i].FriDate.Before(ws[j].FriDate)
		}
		return ws[i].Symbol < ws[j].Symbol
	}) {
		t.Error("weeknights are not sorted by (close date, symbol)")
	}
	for _, w := range ws {
		if !w.Weeknight || !map[string]bool{"Mon": true, "Tue": true, "Wed": true, "Thu": true}[w.Weekday] {
			t.Fatalf("%s %s: Weeknight %v Weekday %q", w.Symbol, w.FriDate, w.Weeknight, w.Weekday)
		}
		if !w.WindowEnd.After(w.WindowStart) || !w.MonDate.After(w.FriDate) {
			t.Fatalf("%s %s: window %s..%s dates %s..%s", w.Symbol, w.FriDate, w.WindowStart, w.WindowEnd, w.FriDate, w.MonDate)
		}
	}
	var tsla runner.Weekend
	for _, w := range ws {
		if w.Symbol == "TSLA" && w.FriDate.Format("2006-01-02") == "2025-08-25" {
			tsla = w
		}
	}
	if tsla.Symbol == "" {
		t.Fatal("TSLA 2025-08-25 missing")
	}
	if tsla.Weekday != "Mon" || tsla.MonDate.Format("2006-01-02") != "2025-08-26" || !tsla.FriClose.Equal(price(t, "346.6")) || !tsla.MonOpen.Equal(price(t, "344.93")) ||
		tsla.GapPPM != -4818 || tsla.HasPerp || !tsla.WindowStart.Equal(utc("2025-08-25T20:00:00Z")) || !tsla.WindowEnd.Equal(utc("2025-08-26T13:30:00Z")) {
		t.Errorf("TSLA 2025-08-25 parsed as %+v", tsla)
	}
}

func TestD99_ParseWeeknightsIsStrict(t *testing.T) {
	defer guard(t)
	header := "symbol,weekday,close_date,open_date,window_start_utc,window_end_utc,close_price,open_price,gap_pct,perp_interval,perp_candles,perp_expected,perp_low,max_drawdown_pct,basis_close_perp_vs_close,basis_open_perp_vs_open,tag,flags"
	row := "TSLA,Mon,2025-08-25,2025-08-26,2025-08-25T20:00:00+00:00,2025-08-26T13:30:00+00:00,346.600000,344.930000,-0.004818,,0,0,,,,,,no_perp_data"
	good, err := runner.ParseWeeknights(strings.NewReader(header + "\n" + row + "\n"))
	if err != nil || len(good) != 1 || !good[0].Weeknight || good[0].Weekday != "Mon" {
		t.Fatalf("good file: %+v %v", good, err)
	}
	for name, doc := range map[string]string{
		"wrong header":     "symbol,weekday\n" + row + "\n",
		"short row":        header + "\nTSLA,Mon\n",
		"bad price":        header + "\n" + strings.Replace(row, "346.600000", "abc", 1) + "\n",
		"window reversed":  header + "\n" + strings.Replace(row, "2025-08-26T13:30:00+00:00", "2025-08-25T19:00:00+00:00", 1) + "\n",
		"gap inconsistent": header + "\n" + strings.Replace(row, "-0.004818", "-0.5", 1) + "\n",
		"perp without low": header + "\n" + strings.Replace(row, ",,0,0,,,,,,", ",15m,0,0,,,,,,", 1) + "\n",
		"empty":            "",
	} {
		if _, err := runner.ParseWeeknights(strings.NewReader(doc)); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
	if _, err := runner.ParseWeeknights(strings.NewReader(header + "\n" + row + "\n" + row + "\n")); !errors.Is(err, shared.ErrConflict) {
		t.Errorf("duplicate row: err = %v, want ErrConflict", err)
	}
	if _, err := runner.LoadWeeknightsFile(filepath.Join(weeknightDir, "missing.csv")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing file: err = %v, want fs.ErrNotExist", err)
	}
}

func TestD99_EveryWeeknightWithPerpHasAMatchingPathFile(t *testing.T) {
	defer guard(t)
	ws, err := runner.LoadWeeknightsFile(weeknightDir + "/weeknights.csv")
	if err != nil {
		t.Fatal(err)
	}
	withPerp := 0
	for _, w := range ws {
		if !w.HasPerp {
			continue
		}
		withPerp++
		p, err := runner.LoadPerpPathFile(filepath.Join(weeknightDir, "paths", w.Symbol+"_"+w.FriDate.Format("2006-01-02")+".csv"))
		if err != nil {
			t.Fatalf("%s %s: %v", w.Symbol, w.FriDate, err)
		}
		if err := w.CheckPath(p); err != nil {
			t.Fatalf("%s %s: %v", w.Symbol, w.FriDate, err)
		}
	}
	if withPerp < 100 {
		t.Errorf("only %d weeknights have perp data", withPerp)
	}
}

func TestD99_BuildScenarioRunsAWeeknightThroughTheFacility(t *testing.T) {
	defer guard(t)
	// D-08: the overnight phase is Closed, so the facility can act on a weeknight like on a weekend.
	ws, err := runner.LoadWeeknightsFile(weeknightDir + "/weeknights.csv")
	if err != nil {
		t.Fatal(err)
	}
	var w runner.Weekend
	for _, x := range ws {
		if x.Symbol == "TSLA" && x.FriDate.Format("2006-01-02") == "2025-11-13" {
			w = x
		}
	}
	if w.Symbol == "" || !w.HasPerp {
		t.Fatalf("TSLA 2025-11-13 weeknight with perp data missing: %+v", w)
	}
	path, err := runner.LoadPerpPathFile(filepath.Join(weeknightDir, "paths", "TSLA_2025-11-13.csv"))
	if err != nil {
		t.Fatal(err)
	}
	pf, err := runner.LoadPositionsFile(realDir + "/positions.yaml")
	if err != nil {
		t.Fatal(err)
	}
	sc, err := runner.BuildScenario(w, path, pf, runner.DefaultBuildOptions())
	if err != nil {
		t.Fatal(err)
	}
	if sc.Name != "weeknight_TSLA_2025-11-13" || sc.Description == "" {
		t.Errorf("name %q description %q, want weeknight_TSLA_2025-11-13", sc.Name, sc.Description)
	}
	if !sc.Start.Equal(w.WindowStart.Add(-6*time.Hour)) || !sc.End.Equal(w.WindowEnd.Add(time.Hour)) {
		t.Errorf("window %s..%s", sc.Start, sc.End)
	}
	if _, err := runner.Run(t.Context(), sc, runner.Options{Root: btRoot}); err != nil {
		t.Fatalf("running the weeknight scenario: %v", err)
	}
}

func coinWeekend(t *testing.T, symbol string) (runner.Weekend, runner.PerpPath) {
	t.Helper()
	ws, err := runner.LoadWeekendsFile(coinDir + "/weekends.csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range ws {
		if w.Symbol == symbol && w.HasPerp {
			p, err := runner.LoadPerpPathFile(filepath.Join(coinDir, "paths", symbol+"_"+w.FriDate.Format("2006-01-02")+".csv"))
			if err != nil {
				t.Fatal(err)
			}
			return w, p
		}
	}
	t.Fatalf("no %s weekend with perp data in %s", symbol, coinDir)
	return runner.Weekend{}, runner.PerpPath{}
}

func TestD99_BuildScenarioKnowsCOINAndMSTR(t *testing.T) {
	defer guard(t)
	pf, err := runner.LoadPositionsFile(realDir + "/positions.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ sym, addr string }{
		{"COIN", "0x00000000000000000000000000000000000000a4"},
		{"MSTR", "0x00000000000000000000000000000000000000a5"},
	} {
		w, p := coinWeekend(t, tc.sym)
		sc, err := runner.BuildScenario(w, p, pf, runner.DefaultBuildOptions())
		if err != nil {
			t.Fatalf("%s: %v", tc.sym, err)
		}
		if len(sc.Assets) != 1 || sc.Assets[0] != (scenario.Asset{Symbol: tc.sym + "x", Chain: "base", Address: tc.addr}) {
			t.Errorf("%s assets %+v", tc.sym, sc.Assets)
		}
		if len(sc.Positions) == 0 {
			t.Errorf("%s: no positions, positions.yaml has no %s entry", tc.sym, tc.sym)
		}
	}
}

func TestD99_PositionsAreStylizedAndCoverCOINAndMSTR(t *testing.T) {
	defer guard(t)
	pf, err := runner.LoadPositionsFile(realDir + "/positions.yaml")
	if err != nil {
		t.Fatal(err)
	}
	total := map[string]*big.Int{}
	for _, m := range pf.Markets {
		for _, a := range m.Assets {
			if total[a.Symbol] == nil {
				total[a.Symbol] = new(big.Int)
			}
			total[a.Symbol].Add(total[a.Symbol], a.CollateralUSD.Micros())
			if (a.Symbol == "COIN" || a.Symbol == "MSTR") && !strings.Contains(a.Source, "stylized (not measured)") {
				t.Errorf("%s in %s: source %q must say \"stylized (not measured)\"", a.Symbol, m.ID, a.Source)
			}
		}
	}
	lo, hi := big.NewInt(1_000_000*1_000_000), big.NewInt(50_000_000*1_000_000)
	for _, sym := range []string{"COIN", "MSTR"} {
		v := total[sym]
		if v == nil {
			t.Errorf("positions.yaml has no %s entry", sym)
			continue
		}
		if v.Cmp(lo) < 0 || v.Cmp(hi) > 0 {
			t.Errorf("%s total %s micros is outside the order of magnitude of the existing entries (1M..50M USD)", sym, v)
		}
	}
}

// ---- D-98, FR-BL-12: the LLTV sweep book ----

func TestFR_BL_12_LLTVSweepSpreadsTheBookBelowEachLLTV(t *testing.T) {
	defer guard(t)
	pf, err := runner.LoadPositionsFile(realDir + "/positions.yaml")
	if err != nil {
		t.Fatal(err)
	}
	d := config.Default().Backtest.LTV
	runs, err := runner.LLTVSweepRuns(pf, d, []int{6000, 7000, 7500, 8000, 8500}, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 5 {
		t.Fatalf("%d runs, want 5", len(runs))
	}
	for i, lltv := range []int{6000, 7000, 7500, 8000, 8500} {
		r := runs[i]
		if r.LLTVBP != lltv || r.LTV.StartBP != lltv-1000 || r.LTV.EndBP != lltv || r.LTV.Buckets != d.Buckets {
			t.Fatalf("run %d: %+v", i, r)
		}
		for _, m := range r.File.Markets {
			if m.MaxLTV.Value() != int64(lltv) {
				t.Errorf("run %d market %s: max LTV %d, want %d", i, m.ID, m.MaxLTV.Value(), lltv)
			}
		}
		want, err := runner.DerivePositions(r.File, r.LTV)
		if err != nil || len(want) != len(r.Positions) || len(want) == 0 {
			t.Fatalf("run %d: positions %d vs DerivePositions %d (%v)", i, len(r.Positions), len(want), err)
		}
		// Per market-asset, the buckets run evenly from LLTV-1000 to LLTV; the top bucket sits exactly at the LLTV.
		wantLTV := []int64{int64(lltv) - 1000, int64(lltv) - 750, int64(lltv) - 500, int64(lltv) - 250, int64(lltv)}
		for j, p := range r.Positions {
			if p.LTV.Value() != wantLTV[p.Bucket] || p.Bucket != j%5 {
				t.Errorf("run %d position %d: bucket %d LTV %d, want %d", i, j, p.Bucket, p.LTV.Value(), wantLTV[p.Bucket%5])
			}
			if p.Market != want[j].Market || !p.Debt.Equal(want[j].Debt) || !p.Collateral.Equal(want[j].Collateral) {
				t.Errorf("run %d position %d differs from DerivePositions", i, j)
			}
		}
	}
	// The input file is not modified.
	for _, m := range pf.Markets {
		if m.MaxLTV.Value() != 6000 {
			t.Errorf("LLTVSweepRuns modified the input: market %s max LTV %d", m.ID, m.MaxLTV.Value())
		}
	}
}

func TestFR_BL_12_LLTVSweepRunsFeedTheScenarioBuilder(t *testing.T) {
	defer guard(t)
	// At LLTV 85% the top bucket sits at 85%: a 15%+ fall makes it underwater, so bad debt is reachable.
	pf, err := runner.LoadPositionsFile(realDir + "/positions.yaml")
	if err != nil {
		t.Fatal(err)
	}
	runs, err := runner.LLTVSweepRuns(pf, config.Default().Backtest.LTV, []int{8500}, 1000)
	if err != nil {
		t.Fatal(err)
	}
	w := btWeekend(t, "NVDA", "2026-11-06")
	path, err := runner.LoadPerpPathFile(filepath.Join(realDir, "paths", "NVDA_2026-11-06.csv"))
	if err != nil {
		t.Fatal(err)
	}
	opts := runner.DefaultBuildOptions()
	opts.LTV = runs[0].LTV
	sc, err := runner.BuildScenario(w, path, runs[0].File, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(sc.Positions) == 0 {
		t.Fatal("no positions")
	}
	for _, p := range sc.Positions {
		if p.LLTVBP != 8500 {
			t.Errorf("position %s LLTV %d, want 8500", p.ID, p.LLTVBP)
		}
	}
}

func TestFR_BL_12_LLTVSweepRunsRejectsBadInput(t *testing.T) {
	defer guard(t)
	pf, err := runner.LoadPositionsFile(realDir + "/positions.yaml")
	if err != nil {
		t.Fatal(err)
	}
	d := config.Default().Backtest.LTV
	cases := map[string]func() error{
		"empty list":          func() error { _, err := runner.LLTVSweepRuns(pf, d, nil, 1000); return err },
		"zero spread":         func() error { _, err := runner.LLTVSweepRuns(pf, d, []int{7000}, 0); return err },
		"spread reaches LLTV": func() error { _, err := runner.LLTVSweepRuns(pf, d, []int{7000}, 7000); return err },
		"LLTV above 100%":     func() error { _, err := runner.LLTVSweepRuns(pf, d, []int{10001}, 1000); return err },
		"zero LLTV":           func() error { _, err := runner.LLTVSweepRuns(pf, d, []int{0}, 1000); return err },
		"no buckets": func() error {
			_, err := runner.LLTVSweepRuns(pf, config.LTVDistribution{StartBP: 5000}, []int{7000}, 1000)
			return err
		},
	}
	for name, f := range cases {
		if err := f(); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
}
