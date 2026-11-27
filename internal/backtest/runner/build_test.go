package runner_test

import (
	"bufio"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// realScenarios are the committed real-weekend scenarios: the weekend with the
// largest |Monday gap| among those with a perp path for TSLA, NVDA and META,
// plus NVDA's stressed weekend of 2026-11-06 (a -7.27% gap with a perp drawdown
// that makes the facility fill).
var realScenarios = []struct{ symbol, fri string }{
	{"TSLA", "2026-11-20"}, {"NVDA", "2026-11-20"}, {"META", "2026-11-20"}, {"NVDA", "2026-11-06"},
}

func btBuild(t *testing.T, symbol, fri string) *scenario.Scenario {
	t.Helper()
	sc, err := runner.BuildWeekend(realDir, symbol, fri, runner.DefaultBuildOptions())
	if err != nil {
		t.Fatalf("BuildWeekend(%s, %s): %v", symbol, fri, err)
	}
	return sc
}

func TestFR_BT_02_DefaultBuildOptions(t *testing.T) {
	o := runner.DefaultBuildOptions()
	if o.Calendar != "testdata/calendars/nyse.yaml" || o.Tick != time.Minute || o.CommitmentShareBP != 2500 || o.DiscountBP != 500 || o.FeeBP != 10 || o.MaxDiscountBP != 1000 {
		t.Fatalf("%+v", o)
	}
	if o.LTV.StartBP != 5000 || o.LTV.Buckets != 5 || o.LTV.EndBP != 0 {
		t.Fatalf("LTV %+v, want the config default", o.LTV)
	}
}

// FR-BT-02: every committed real scenario is exactly what the builder produces from the weekend data.
func TestFR_BT_02_CommittedRealScenariosAreBuilderOutput(t *testing.T) {
	for _, rs := range realScenarios {
		name := fmt.Sprintf("real_%s_%s", rs.symbol, rs.fri)
		t.Run(name, func(t *testing.T) {
			built := btBuild(t, rs.symbol, rs.fri)
			loaded := btLoad(t, btRealPath(name))
			built.Path, loaded.Path = "", ""
			if built.Name != name || loaded.Description == "" {
				t.Errorf("name %q (want %q), committed description %q", built.Name, name, loaded.Description)
			}
			built.Description, loaded.Description = "", ""
			if !reflect.DeepEqual(built, loaded) {
				t.Fatalf("builder output differs from testdata/scenarios/real/%s.yaml\nbuilt:  %s\nloaded: %s", name, summary(built), summary(loaded))
			}
		})
	}
}

func summary(sc *scenario.Scenario) string {
	n := 0
	for _, p := range sc.Prices {
		n += len(p)
	}
	return fmt.Sprintf("%s %s..%s tick %s, %d price points, %d positions, %d actions, %d venues", sc.Name, sc.Start, sc.End, sc.Tick, n, len(sc.Positions), len(sc.Actions), len(sc.Venues))
}

// FR-BT-02: the three required weekends are the largest |Monday gap| ones, and the file names its source row.
func TestFR_BT_02_RealScenariosUseTheLargestGapWeekends(t *testing.T) {
	weekends := realWeekends(t)
	for _, sym := range []string{"TSLA", "NVDA", "META"} {
		var best runner.Weekend
		bestGap := int64(-1)
		for _, w := range weekends {
			g := w.GapPPM
			if g < 0 {
				g = -g
			}
			if w.Symbol == sym && w.HasPerp && g > bestGap {
				best, bestGap = w, g
			}
		}
		fri := best.FriDate.Format("2006-01-02")
		bestRow := csvLine(t, sym+","+fri+",")
		path := btRealPath(fmt.Sprintf("real_%s_%s", sym, fri))
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: the largest-gap weekend %s %s has no committed scenario: %v", sym, sym, fri, err)
			continue
		}
		var comments []string
		sc := bufio.NewScanner(strings.NewReader(string(raw)))
		for sc.Scan() && strings.HasPrefix(sc.Text(), "#") {
			comments = append(comments, sc.Text())
		}
		if want := fmt.Sprintf("weekends.csv row %d", bestRow); !strings.Contains(strings.Join(comments, "\n"), want) {
			t.Errorf("%s: header comment does not name the source row (%q) in:\n%s", path, want, strings.Join(comments, "\n"))
		}
	}
}

func TestFR_BT_02_RealScenarioDirectoryHoldsAtLeastThree(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(btRoot, "testdata", "scenarios", "real", "*.yaml"))
	if err != nil || len(files) < 3 {
		t.Fatalf("%d real scenario files (%v), want at least 3", len(files), err)
	}
	for _, f := range files {
		sc := btLoad(t, f)
		if !strings.HasPrefix(sc.Name, "real_") || filepath.Base(f) != sc.Name+".yaml" {
			t.Errorf("%s: scenario name %q", f, sc.Name)
		}
	}
}

// FR-BT-02: the builder's structure for one weekend, checked against the source files.
func TestFR_BT_02_BuildScenarioStructure(t *testing.T) {
	sc := btBuild(t, "NVDA", "2026-11-06")
	w := btWeekend(t, "NVDA", "2026-11-06")
	if sc.Name != "real_NVDA_2026-11-06" || sc.Description == "" {
		t.Errorf("name %q description %q", sc.Name, sc.Description)
	}
	if !sc.Start.Equal(w.WindowStart.Add(-6*time.Hour)) || !sc.End.Equal(w.WindowEnd.Add(time.Hour)) || sc.Tick != time.Minute || sc.Calendar != "testdata/calendars/nyse.yaml" {
		t.Errorf("window %s..%s tick %s calendar %q", sc.Start, sc.End, sc.Tick, sc.Calendar)
	}
	if len(sc.Assets) != 1 || sc.Assets[0] != (scenario.Asset{Symbol: "NVDAx", Chain: "base", Address: "0x00000000000000000000000000000000000000a2"}) {
		t.Fatalf("assets %+v", sc.Assets)
	}
	pts := sc.Prices["NVDAx"]
	if len(pts) < 2 || !pts[0].At.Equal(sc.Start) || pts[0].Price != w.FriClose.String() {
		t.Fatalf("price path starts with %+v, want {Start, Friday close %s}", pts[:min(1, len(pts))], w.FriClose)
	}
	path, err := runner.LoadPerpPathFile(filepath.Join(realDir, "paths", "NVDA_2026-11-06.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) != len(path.Candles)+1 {
		t.Errorf("%d price points, want %d (Friday close plus one per candle)", len(pts), len(path.Candles)+1)
	}
	for i, c := range path.Candles {
		if i+1 >= len(pts) {
			break
		}
		if want := c.Start.Add(path.Interval.Duration()); !pts[i+1].At.Equal(want) || pts[i+1].Price != c.Close.String() {
			t.Fatalf("point %d = %+v, want the close %s of the candle ending %s", i+1, pts[i+1], c.Close, want)
		}
	}
	if op := sc.Opens["NVDAx"]; len(op) != 1 || op[0].Session != "2026-11-09" || op[0].Price != w.MonOpen.String() {
		t.Errorf("opens %+v, want Monday 2026-11-09 at %s", op, w.MonOpen)
	}
	if len(sc.Stale) != 0 || len(sc.Halts) != 0 || len(sc.Providers) != 1 || sc.Providers[0].ID != "prov-1" {
		t.Errorf("stale %d halts %d providers %+v", len(sc.Stale), len(sc.Halts), sc.Providers)
	}
	if len(sc.Venues) != 2 || sc.Venues[0].ID != "kamino-xstocks" || sc.Venues[0].APIKey != "key-kamino-xstocks" || sc.Venues[1].ID != "aave-v4-base-equities-hub" {
		t.Errorf("venues %+v", sc.Venues)
	}
	btCheckPositions(t, sc, w)
	btCheckActions(t, sc, w, pts)
}

func btWeekend(t *testing.T, symbol, fri string) runner.Weekend {
	t.Helper()
	for _, w := range realWeekends(t) {
		if w.Symbol == symbol && w.FriDate.Format("2006-01-02") == fri {
			return w
		}
	}
	t.Fatalf("weekend %s %s not in weekends.csv", symbol, fri)
	return runner.Weekend{}
}

func btCheckPositions(t *testing.T, sc *scenario.Scenario, w runner.Weekend) {
	t.Helper()
	pf, err := runner.LoadPositionsFile(realDir + "/positions.yaml")
	if err != nil {
		t.Fatal(err)
	}
	opts := runner.DefaultBuildOptions()
	derived, err := runner.DerivePositions(pf, opts.LTV)
	if err != nil {
		t.Fatal(err)
	}
	var want []runner.BucketPosition
	for _, d := range derived {
		if d.Asset == w.Symbol {
			want = append(want, d)
		}
	}
	if len(sc.Positions) != len(want) || len(want) == 0 {
		t.Fatalf("%d positions, want %d", len(sc.Positions), len(want))
	}
	for i, d := range want {
		p := sc.Positions[i]
		// D-94: one rounding rule, the collateral quantity is rounded UP (runner.CollateralQuantity).
		coll := new(big.Int).Mul(d.Collateral.Micros(), big.NewInt(1e18))
		coll, rem := new(big.Int).QuoRem(coll, w.FriClose.Micros(), new(big.Int))
		if rem.Sign() > 0 {
			coll.Add(coll, big.NewInt(1))
		}
		wantColl := mustQuantity(t, coll)
		if p.ID != fmt.Sprintf("%s-%s-b%d", d.Market, w.Symbol, d.Bucket) || p.Venue != d.Market || p.Asset != w.Symbol+"x" ||
			p.Debt != d.Debt.String() || p.Collateral != wantColl || p.LLTVBP != 6000 {
			t.Errorf("position %d = %+v, want %s collateral %s debt %s lltv 6000", i, p, d.Market, wantColl, d.Debt)
		}
	}
}

func mustQuantity(t testing.TB, units *big.Int) string {
	t.Helper()
	q, err := shared.NewQuantity(units)
	if err != nil {
		t.Fatal(err)
	}
	return q.String()
}

func btCheckActions(t *testing.T, sc *scenario.Scenario, w runner.Weekend, pts []scenario.PricePoint) {
	t.Helper()
	if len(sc.Actions) < 2 || sc.Actions[0].Kind != scenario.ActionPostCommitment {
		t.Fatalf("actions %+v, want a commitment first", sc.Actions)
	}
	total := new(big.Int)
	for _, p := range sc.Positions {
		q, err := shared.ParseQuantity(p.Collateral)
		if err != nil {
			t.Fatal(err)
		}
		total.Add(total, q.Units())
	}
	q := new(big.Int).Mul(total, big.NewInt(2500))
	q.Quo(q, big.NewInt(10_000))
	c := sc.Actions[0]
	if c.Ref != "c1" || c.Provider != "prov-1" || c.Asset != "NVDAx" || !c.At.Equal(sc.Start) || c.Quantity != mustQuantity(t, q) ||
		c.DiscountBP != 500 || c.FeeBP != 10 || !c.WindowStart.Equal(w.WindowStart) || !c.WindowEnd.Equal(w.WindowEnd) {
		t.Errorf("commitment %+v, want quantity %s over the weekend window", c, mustQuantity(t, q))
	}
	// Deposit = ceil(2 * Q * Friday close).
	dep := new(big.Int).Mul(q, w.FriClose.Micros())
	dep.Mul(dep, big.NewInt(2))
	div, rem := new(big.Int).QuoRem(dep, big.NewInt(1e18), new(big.Int))
	if rem.Sign() > 0 {
		div.Add(div, big.NewInt(1))
	}
	if want := mustMoney(t, div); sc.Providers[0].Deposit != want {
		t.Errorf("deposit %s, want %s", sc.Providers[0].Deposit, want)
	}
	// Liquidations: the first price point (after Start) at which LTV exceeds the LLTV (D-94), ascending, ties in position order.
	byRef := map[string]scenario.Action{}
	for i, a := range sc.Actions[1:] {
		if a.Kind != scenario.ActionSubmitLiquidation || a.MaxDiscountBP != 1000 {
			t.Errorf("action %+v is not a submit_liquidation with max discount 1000", a)
		}
		if i > 0 && a.At.Before(sc.Actions[i].At) {
			t.Errorf("actions are not ascending at %s", a.At)
		}
		byRef[a.Ref] = a
	}
	submitted := 0
	for _, p := range sc.Positions {
		coll, _ := shared.ParseQuantity(p.Collateral)
		debt, _ := shared.ParseMoney(p.Debt)
		var at time.Time
		for _, pt := range pts[1:] {
			price, _ := shared.ParsePrice(pt.Price)
			lhs := new(big.Int).Mul(debt.Micros(), big.NewInt(1e18))
			lhs.Mul(lhs, big.NewInt(10_000))
			rhs := new(big.Int).Mul(coll.Units(), price.Micros())
			rhs.Mul(rhs, big.NewInt(p.LLTVBP))
			if lhs.Cmp(rhs) > 0 { // D-94: strictly above the LLTV (Morpho convention)
				at = pt.At
				break
			}
		}
		a, ok := byRef["s-"+p.ID]
		switch {
		case at.IsZero() && ok:
			t.Errorf("%s never reaches its LLTV but has a liquidation at %s", p.ID, a.At)
		case !at.IsZero() && !ok:
			t.Errorf("%s reaches its LLTV at %s but has no liquidation", p.ID, at)
		case ok:
			submitted++
			if !a.At.Equal(at) || a.Venue != p.Venue || a.Position != p.ID || a.Asset != p.Asset || a.Quantity != p.Collateral {
				t.Errorf("liquidation %+v, want %s at %s for the full collateral %s", a, p.ID, at, p.Collateral)
			}
		}
	}
	if submitted == 0 || submitted != len(sc.Actions)-1 {
		t.Errorf("%d liquidations for %d actions", submitted, len(sc.Actions)-1)
	}
	if !sort.SliceIsSorted(sc.Actions, func(i, j int) bool { return sc.Actions[i].At.Before(sc.Actions[j].At) }) {
		t.Error("actions are not sorted by instant")
	}
}

func mustMoney(t testing.TB, micros *big.Int) string {
	t.Helper()
	m, err := shared.NewMoney(micros)
	if err != nil {
		t.Fatal(err)
	}
	return m.String()
}

// The three quiet weekends rise: no position reaches its LLTV, so only the commitment is posted.
func TestFR_BT_02_QuietWeekendsHaveOnlyTheCommitment(t *testing.T) {
	for _, rs := range realScenarios[:3] {
		sc := btBuild(t, rs.symbol, rs.fri)
		if len(sc.Actions) != 1 || sc.Actions[0].Kind != scenario.ActionPostCommitment {
			t.Errorf("%s %s: actions %+v, want only the commitment", rs.symbol, rs.fri, sc.Actions)
		}
	}
}

// FR-BT-04: building is deterministic.
func TestFR_BT_04_BuildIsDeterministic(t *testing.T) {
	a, b := btBuild(t, "NVDA", "2026-11-06"), btBuild(t, "NVDA", "2026-11-06")
	if !reflect.DeepEqual(a, b) {
		t.Fatal("two builds of the same weekend differ")
	}
}

func TestFR_BT_02_BuildOptionsChangeTheScenario(t *testing.T) {
	o := runner.DefaultBuildOptions()
	o.Tick, o.CommitmentShareBP, o.DiscountBP, o.FeeBP, o.MaxDiscountBP = 30*time.Second, 5000, 700, 20, 900
	sc, err := runner.BuildWeekend(realDir, "NVDA", "2026-11-06", o)
	if err != nil {
		t.Fatal(err)
	}
	def := btBuild(t, "NVDA", "2026-11-06")
	if sc.Tick != 30*time.Second || sc.Actions[0].DiscountBP != 700 || sc.Actions[0].FeeBP != 20 || sc.Actions[1].MaxDiscountBP != 900 {
		t.Errorf("options not applied: %+v", sc.Actions[:2])
	}
	// The commitment is floor(total x share / 10000) of the summed collateral (FR-BT-02). The
	// summed total is not a multiple of 4 under the single round-up rule of D-94, so the 5000 bp
	// commitment is floor(T/2) and the 2500 bp one floor(T/4): compare each with the total
	// computed from the scenario positions rather than assuming one is exactly twice the other.
	total := new(big.Int)
	for _, p := range sc.Positions {
		q, err := shared.ParseQuantity(p.Collateral)
		if err != nil {
			t.Fatal(err)
		}
		total.Add(total, q.Units())
	}
	if total.Sign() == 0 {
		t.Fatal("scenario has no collateral")
	}
	for _, c := range []struct {
		label string
		sc    *scenario.Scenario
		share int64
	}{{"5000 bp", sc, 5000}, {"default 2500 bp", def, 2500}} {
		got, _ := shared.ParseQuantity(c.sc.Actions[0].Quantity)
		want := new(big.Int).Mul(total, big.NewInt(c.share))
		want.Quo(want, big.NewInt(10_000))
		if got.Units().Cmp(want) != 0 {
			t.Errorf("%s commitment %s, want floor(%s x %d / 10000)", c.label, got, total, c.share)
		}
	}
	got, _ := shared.ParseQuantity(sc.Actions[0].Quantity)
	was, _ := shared.ParseQuantity(def.Actions[0].Quantity)
	twice := new(big.Int).Mul(was.Units(), big.NewInt(2))
	if diff := new(big.Int).Sub(got.Units(), twice); diff.Sign() < 0 || diff.Cmp(big.NewInt(2)) > 0 {
		t.Errorf("commitment %s is not within two units above twice %s", got, was)
	}
}

func TestFR_BT_02_BuildWeekendErrors(t *testing.T) {
	o := runner.DefaultBuildOptions()
	cases := []struct {
		name            string
		symbol, fri     string
		dir             string
		wantInvalid     bool
		wantNotFound    bool
		wantAnyNonEmpty bool
	}{
		{name: "malformed date", symbol: "NVDA", fri: "06/11/2026", dir: realDir, wantInvalid: true},
		{name: "no such weekend", symbol: "NVDA", fri: "2026-11-07", dir: realDir, wantNotFound: true},
		{name: "unknown symbol", symbol: "ZZZZ", fri: "2026-11-06", dir: realDir, wantNotFound: true},
		{name: "weekend without a perp path", symbol: "TSLA", fri: "2025-08-22", dir: realDir, wantInvalid: true},
		{name: "missing data directory", symbol: "NVDA", fri: "2026-11-06", dir: filepath.Join(t.TempDir(), "nope"), wantAnyNonEmpty: true},
	}
	for _, c := range cases {
		sc, err := runner.BuildWeekend(c.dir, c.symbol, c.fri, o)
		if sc != nil || err == nil {
			t.Errorf("%s: got scenario %v, error %v", c.name, sc != nil, err)
			continue
		}
		if c.wantInvalid && !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: %v, want shared.ErrInvalidValue", c.name, err)
		}
		if c.wantNotFound && !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("%s: %v, want shared.ErrNotFound", c.name, err)
		}
	}
}

func TestFR_BT_02_BuildScenarioRejectsAMismatchedPath(t *testing.T) {
	w := btWeekend(t, "NVDA", "2026-11-06")
	other, err := runner.LoadPerpPathFile(filepath.Join(realDir, "paths", "NVDA_2026-09-11.csv")) // a 1h path against a 15m weekend
	if err != nil {
		t.Fatal(err)
	}
	pf, err := runner.LoadPositionsFile(realDir + "/positions.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runner.BuildScenario(w, other, pf, runner.DefaultBuildOptions()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("error = %v, want shared.ErrInvalidValue", err)
	}
}

func TestFR_BT_02_BuildScenarioRejectsAnInvalidDistribution(t *testing.T) {
	w := btWeekend(t, "NVDA", "2026-11-06")
	path, err := runner.LoadPerpPathFile(filepath.Join(realDir, "paths", "NVDA_2026-11-06.csv"))
	if err != nil {
		t.Fatal(err)
	}
	pf, err := runner.LoadPositionsFile(realDir + "/positions.yaml")
	if err != nil {
		t.Fatal(err)
	}
	o := runner.DefaultBuildOptions()
	o.LTV.Buckets = 0
	if _, err := runner.BuildScenario(w, path, pf, o); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("error = %v, want shared.ErrInvalidValue", err)
	}
}

// csvLine is the 1-based line number in weekends.csv (the header is line 1) of the row starting with prefix.
func csvLine(t *testing.T, prefix string) int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(realDir, "weekends.csv"))
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, prefix) {
			return i + 1
		}
	}
	t.Fatalf("no weekends.csv row starts with %q", prefix)
	return 0
}
