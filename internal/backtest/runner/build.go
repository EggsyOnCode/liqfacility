package runner

import (
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/config"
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
func DefaultBuildOptions() BuildOptions { panic("unimplemented") }

// BuildWeekend loads the weekend of symbol (for example "NVDA") whose Friday is
// friDate ("2006-01-02") from dir (the testdata/weekends layout: weekends.csv,
// paths/<SYMBOL>_<friDate>.csv, positions.yaml) and calls BuildScenario. A
// malformed friDate, or a weekend without a perp path (HasPerp false), is
// shared.ErrInvalidValue; a weekend row that does not exist is shared.ErrNotFound;
// an unreadable file is an error.
func BuildWeekend(dir, symbol, friDate string, opts BuildOptions) (*scenario.Scenario, error) {
	panic("unimplemented")
}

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
//     whose price p satisfies debt*1e18*10000 >= collateral(units)*p(micros)*lltvBP
//     (integer arithmetic), one submit_liquidation {At: that instant, Ref
//     "s-"+position ID, Venue, Position, Asset, Quantity: the full collateral,
//     MaxDiscountBP}. A position that never satisfies it gets no action. Ties at
//     one instant keep position order.
//   - No Stale, Halts or other providers.
func BuildScenario(w Weekend, path PerpPath, pf PositionsFile, opts BuildOptions) (*scenario.Scenario, error) {
	panic("unimplemented")
}
