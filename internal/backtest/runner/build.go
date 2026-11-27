package runner

import (
	"fmt"
	"math/big"
	"path/filepath"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// BuildOptions are the fixed knobs of the real-weekend scenario builder.
type BuildOptions struct {
	// Calendar is the market calendar file, relative to the repository root.
	Calendar string
	// Tick is the scenario's tick cadence.
	Tick time.Duration
	// LTV is the LTV distribution passed to DerivePositions (D-36).
	LTV config.LTVDistribution
	// CommitmentShareBP is the share of the weekend's total collateral tokens
	// (all positions of the symbol, summed) that the single provider commits.
	CommitmentShareBP int64
	// DiscountBP and FeeBP are the commitment's terms.
	DiscountBP, FeeBP int64
	// MaxDiscountBP is the max_discount_bp of every submitted liquidation.
	MaxDiscountBP int64
}

// DefaultBuildOptions returns Calendar "testdata/calendars/nyse.yaml", Tick one
// minute, LTV config.Default().Backtest.LTV, CommitmentShareBP 2500, DiscountBP
// 500, FeeBP 10 and MaxDiscountBP 1000.
func DefaultBuildOptions() BuildOptions {
	return BuildOptions{
		Calendar: "testdata/calendars/nyse.yaml", Tick: time.Minute, LTV: config.Default().Backtest.LTV,
		CommitmentShareBP: 2500, DiscountBP: 500, FeeBP: 10, MaxDiscountBP: 1000,
	}
}

// BuildWeekend loads the weekend of symbol (for example "NVDA") whose Friday is
// friDate ("2006-01-02") from dir (the testdata/weekends layout: weekends.csv,
// paths/<SYMBOL>_<friDate>.csv, positions.yaml) and calls BuildScenario. A
// malformed friDate, or a weekend without a perp path (HasPerp false), is
// shared.ErrInvalidValue; a weekend row that does not exist is shared.ErrNotFound;
// an unreadable file is an error.
func BuildWeekend(dir, symbol, friDate string, opts BuildOptions) (*scenario.Scenario, error) {
	fri, err := time.Parse("2006-01-02", friDate)
	if err != nil {
		return nil, fmt.Errorf("%w: friday date %q", shared.ErrInvalidValue, friDate)
	}
	all, err := LoadWeekendsFile(filepath.Join(dir, "weekends.csv"))
	if err != nil {
		return nil, err
	}
	w, ok := findWeekend(all, symbol, fri)
	if !ok {
		return nil, fmt.Errorf("%w: weekend %s %s", shared.ErrNotFound, symbol, friDate)
	}
	if !w.HasPerp {
		return nil, fmt.Errorf("%w: weekend %s %s has no perp path", shared.ErrInvalidValue, symbol, friDate)
	}
	path, err := LoadPerpPathFile(filepath.Join(dir, "paths", symbol+"_"+friDate+".csv"))
	if err != nil {
		return nil, err
	}
	pf, err := LoadPositionsFile(filepath.Join(dir, "positions.yaml"))
	if err != nil {
		return nil, err
	}
	return BuildScenario(w, path, pf, opts)
}

func findWeekend(all []Weekend, symbol string, fri time.Time) (Weekend, bool) {
	for _, w := range all {
		if w.Symbol == symbol && w.FriDate.Equal(fri) {
			return w, true
		}
	}
	return Weekend{}, false
}

// assetAddresses are the addresses of the three served xStocks of the backtest.
var assetAddresses = map[string]string{
	"TSLA": "0x00000000000000000000000000000000000000a1",
	"NVDA": "0x00000000000000000000000000000000000000a2",
	"META": "0x00000000000000000000000000000000000000a3",
	"COIN": "0x00000000000000000000000000000000000000a4",
	"MSTR": "0x00000000000000000000000000000000000000a5",
}

const (
	weiPerToken   = 1_000_000_000_000_000_000
	bpDenominator = 10_000
	providerID    = "prov-1"
)

// BuildScenario turns one real weekend into a scenario (FR-BT-02, D-32, D-36).
// It is a pure function of its arguments. The path must satisfy w.CheckPath(path)
// (otherwise the error is returned). The scenario is built as follows, every
// price, quantity and money field in the canonical String() form of its type:
//
//   - Name "real_<SYMBOL>_<fri date>"; Description is one non-empty sentence;
//     Start = w.WindowStart - 6h; End = w.WindowEnd + 1h; Tick and Calendar from
//     opts.
//   - One asset {Symbol: <SYMBOL>+"x", Chain: "base", Address:
//     "0x00000000000000000000000000000000000000a1" for TSLA, "...a2" for NVDA,
//     "...a3" for META}; any other symbol is shared.ErrNotFound.
//   - Positions: DerivePositions(pf, opts.LTV) restricted to the symbol, in that
//     order. Position ID "<market>-<SYMBOL>-b<bucket>", Venue the market id,
//     LLTVBP the market's maximum LTV, Debt the bucket's debt, Collateral
//     floor(bucket collateral USD * 1e18 / w.FriClose) as a Quantity. One Venue
//     {ID: market, APIKey: "key-"+market} per market with a position, in file order.
//   - One Provider {ID "prov-1", DisplayName "Provider 1", SettlementAddress
//     "0x00000000000000000000000000000000000000b1", APIKey "key-prov-1"} whose
//     Deposit is ceil(2 * Q * w.FriClose) in Money, where Q is the commitment
//     quantity: floor(total collateral tokens * CommitmentShareBP / 10000).
//   - Prices[<SYMBOL>x]: first point {Start, w.FriClose}, then one point per
//     candle at candle.Start + path.Interval.Duration() with the candle's Close,
//     keeping only those after Start and not after End.
//   - Opens[<SYMBOL>x]: one entry {Session: w.MonDate as "2006-01-02", Price: w.MonOpen}.
//   - Actions, ascending by instant, ties in the order given here: first
//     post_commitment {At: Start, Ref "c1", Provider "prov-1", Quantity Q,
//     DiscountBP, FeeBP, WindowStart: w.WindowStart, WindowEnd: w.WindowEnd};
//     then, per position in position order, at the first price point after Start
//     whose price makes Liquidatable true (LTV strictly above the LLTV, D-94), one submit_liquidation {At: that instant, Ref
//     "s-"+position ID, Venue, Position, Asset, Quantity: the full collateral,
//     MaxDiscountBP}. A position that never satisfies it gets no action. Ties at
//     one instant keep position order.
//   - No Stale, Halts or other providers.
func BuildScenario(w Weekend, path PerpPath, pf PositionsFile, opts BuildOptions) (*scenario.Scenario, error) {
	if err := w.CheckPath(path); err != nil {
		return nil, err
	}
	addr, ok := assetAddresses[w.Symbol]
	if !ok {
		return nil, fmt.Errorf("%w: asset %s", shared.ErrNotFound, w.Symbol)
	}
	derived, err := DerivePositions(pf, opts.LTV)
	if err != nil {
		return nil, err
	}
	fri := w.FriDate.Format("2006-01-02")
	prefix := "real_"
	if w.Weeknight {
		prefix = "weeknight_"
	}
	sc := &scenario.Scenario{
		Name: prefix + w.Symbol + "_" + fri, Description: describe(w),
		Start: w.WindowStart.Add(-6 * time.Hour), End: w.WindowEnd.Add(time.Hour), Tick: opts.Tick, Calendar: opts.Calendar,
		Assets: []scenario.Asset{{Symbol: w.Symbol + "x", Chain: "base", Address: addr}},
	}
	asset := sc.Assets[0].Symbol
	total, err := addPositions(sc, w, pf, derived)
	if err != nil {
		return nil, err
	}
	qty := new(big.Int).Mul(total, big.NewInt(opts.CommitmentShareBP))
	qty.Quo(qty, big.NewInt(bpDenominator))
	sc.Providers = []scenario.Provider{{
		ID: providerID, DisplayName: "Provider 1", SettlementAddress: "0x00000000000000000000000000000000000000b1",
		Deposit: ceilDeposit(qty, w.FriClose), APIKey: "key-" + providerID,
	}}
	pts := pricePath(sc.Start, sc.End, w, path)
	sc.Prices = map[string][]scenario.PricePoint{asset: pts}
	sc.Opens = map[string][]scenario.OpenPrice{asset: {{Session: w.MonDate.Format("2006-01-02"), Price: w.MonOpen.String()}}}
	if sc.Actions, err = buildActions(sc, w, asset, qty, pts, opts); err != nil {
		return nil, err
	}
	return sc, nil
}

func describe(w Weekend) string {
	gap, sign := w.GapPPM, "+"
	if gap < 0 {
		gap, sign = -gap, "-"
	}
	kind := "weekend"
	if w.Weeknight {
		kind = "weeknight closure"
	}
	return fmt.Sprintf("Real "+kind+" %s %s to %s: perp-reconstructed reference path, official Monday open %s, Monday gap %s%d.%04d%%.",
		w.Symbol, w.FriDate.Format("2006-01-02"), w.MonDate.Format("2006-01-02"), w.MonOpen, sign, gap/10_000, gap%10_000)
}

// addPositions appends the venues and positions of the weekend's symbol and
// returns the total collateral in token units.
func addPositions(sc *scenario.Scenario, w Weekend, pf PositionsFile, derived []BucketPosition) (*big.Int, error) {
	maxLTV := map[string]int64{}
	for _, m := range pf.Markets {
		maxLTV[m.ID] = m.MaxLTV.Value()
	}
	total := new(big.Int)
	seen := map[string]bool{}
	for _, d := range derived {
		if d.Asset != w.Symbol {
			continue
		}
		coll, err := CollateralQuantity(d.Collateral, w.FriClose)
		if err != nil {
			return nil, err
		}
		total.Add(total, coll.Units())
		if !seen[d.Market] {
			seen[d.Market] = true
			sc.Venues = append(sc.Venues, scenario.Venue{ID: d.Market, APIKey: "key-" + d.Market})
		}
		sc.Positions = append(sc.Positions, scenario.Position{
			Venue: d.Market, ID: fmt.Sprintf("%s-%s-b%d", d.Market, w.Symbol, d.Bucket), Asset: w.Symbol + "x",
			Collateral: coll.String(), Debt: d.Debt.String(), LLTVBP: maxLTV[d.Market],
		})
	}
	return total, nil
}

// ceilDeposit is ceil(2 * qty * price) as Money.
func ceilDeposit(qty *big.Int, price shared.Price) string {
	n := new(big.Int).Mul(qty, price.Micros())
	n.Mul(n, big.NewInt(2))
	div, rem := new(big.Int).QuoRem(n, big.NewInt(weiPerToken), new(big.Int))
	if rem.Sign() > 0 {
		div.Add(div, big.NewInt(1))
	}
	m, _ := shared.NewMoney(div)
	return m.String()
}

// pricePath is the Friday close at start, then each candle's close at its end, within (start, end].
func pricePath(start, end time.Time, w Weekend, path PerpPath) []scenario.PricePoint {
	pts := []scenario.PricePoint{{At: start, Price: w.FriClose.String()}}
	for _, c := range path.Candles {
		at := c.Start.Add(path.Interval.Duration())
		if at.After(start) && !at.After(end) {
			pts = append(pts, scenario.PricePoint{At: at, Price: c.Close.String()})
		}
	}
	return pts
}

func buildActions(sc *scenario.Scenario, w Weekend, asset string, qty *big.Int, pts []scenario.PricePoint, opts BuildOptions) ([]scenario.Action, error) {
	q, err := shared.NewQuantity(qty)
	if err != nil {
		return nil, err
	}
	acts := []scenario.Action{{
		At: sc.Start, Kind: scenario.ActionPostCommitment, Ref: "c1", Provider: providerID, Asset: asset, Quantity: q.String(),
		DiscountBP: opts.DiscountBP, FeeBP: opts.FeeBP, WindowStart: w.WindowStart, WindowEnd: w.WindowEnd,
	}}
	for _, p := range sc.Positions {
		at, ok, err := breachInstant(p, pts)
		if err != nil {
			return nil, err
		}
		if ok {
			acts = append(acts, scenario.Action{
				At: at, Kind: scenario.ActionSubmitLiquidation, Ref: "s-" + p.ID, Venue: p.Venue, Position: p.ID, Asset: asset,
				Quantity: p.Collateral, MaxDiscountBP: opts.MaxDiscountBP,
			})
		}
	}
	sort.SliceStable(acts, func(i, j int) bool { return acts[i].At.Before(acts[j].At) })
	return acts, nil
}

// breachInstant is the first price point after the first whose price puts the
// position's LTV strictly above its LLTV (Liquidatable, D-94).
func breachInstant(p scenario.Position, pts []scenario.PricePoint) (time.Time, bool, error) {
	coll, err := shared.ParseQuantity(p.Collateral)
	if err != nil {
		return time.Time{}, false, err
	}
	debt, err := shared.ParseMoney(p.Debt)
	if err != nil {
		return time.Time{}, false, err
	}
	lltv, err := shared.NewBasisPoints(p.LLTVBP)
	if err != nil {
		return time.Time{}, false, err
	}
	for _, pt := range pts[1:] {
		price, err := shared.ParsePrice(pt.Price)
		if err != nil {
			return time.Time{}, false, err
		}
		liq, err := Liquidatable(coll, debt, lltv, price)
		if err != nil {
			return time.Time{}, false, err
		}
		if liq {
			return pt.At, true, nil
		}
	}
	return time.Time{}, false, nil
}
