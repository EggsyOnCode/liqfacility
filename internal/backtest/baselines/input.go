package baselines

import (
	"fmt"
	"math/big"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// LIFBP is Morpho's liquidation incentive factor in basis points for a market
// with liquidation LTV lltv: floor(10000 * 10000 / (10000 - 3000*(10000-lltv)/10000))
// with the inner division in exact arithmetic, capped at 11500. For example lltv
// 7500 gives 10810 and lltv 8600 gives 10438; lltv 0 gives 10000 * 10000 / 7000 capped to 11500.
func LIFBP(lltv shared.BasisPoints) int64 {
	const (
		denom  = shared.BasisPointsDenominator
		capBP  = 11500
		beta   = 3000
		scaled = denom * denom * denom // 1e12
	)
	den := denom*denom - beta*(denom-lltv.Value())
	return min(scaled/den, capBP)
}

// FeedResume is the Sunday 20:00 America/New_York instant of the weekend that
// contains windowStart (the first such instant strictly after windowStart).
// Fri 2026-02-06T21:00Z gives 2026-02-09T01:00:00Z; Fri 2026-07-17T20:00Z gives 2026-07-20T00:00:00Z.
func FeedResume(windowStart time.Time) time.Time {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		loc = time.UTC
	}
	local := windowStart.In(loc)
	for d := 0; d < 8; d++ {
		c := time.Date(local.Year(), local.Month(), local.Day()+d, 20, 0, 0, 0, loc)
		if c.Weekday() == time.Sunday && c.After(windowStart) {
			return c.UTC()
		}
	}
	return windowStart
}

// PricePoint is the reference price from At until the next point.
type PricePoint struct {
	At    time.Time
	Price shared.Price
}

// Position is one borrower position replayed on a weekend. Collateral is a token
// quantity; Debt is in USD.
type Position struct {
	ID       string
	Market   string
	Quantity shared.Quantity
	Debt     shared.Money
	LLTV     shared.BasisPoints
}

// InitialLTVBP is Debt * 10000 / (Quantity * friClose), rounded down.
func (p Position) InitialLTVBP(friClose shared.Price) (int64, error) {
	if !friClose.IsValid() || !p.Quantity.IsValid() || p.Quantity.IsZero() || !p.Debt.IsValid() {
		return 0, invalid("initial LTV of position %q needs a positive quantity, a debt and a price", p.ID)
	}
	// value micros = units * priceMicros / 10^QuantityDecimals
	num := new(big.Int).Mul(p.Debt.Micros(), big.NewInt(shared.BasisPointsDenominator))
	num.Mul(num, pow10(shared.QuantityDecimals))
	den := new(big.Int).Mul(p.Quantity.Units(), friClose.Micros())
	return num.Quo(num, den).Int64(), nil
}

func pow10(n uint32) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// Input is the scenario input shared by all five strategies (FR-BL-07). Run
// functions never modify it.
type Input struct {
	Name        string
	Symbol      string
	WindowStart time.Time // Friday close
	WindowEnd   time.Time // Monday open
	FriClose    shared.Price
	MonOpen     shared.Price
	// Path is the perp-reconstructed reference, ascending by At; the price at t
	// is the last point with At <= t, FriClose before the first point. Empty when
	// the weekend has no perp data.
	Path []PricePoint
	// ResumeAt is the instant the reference feed resumes after the closure; zero
	// means FeedResume(WindowStart), the Sunday 20:00 New York of a weekend. A
	// weeknight closure sets 20:00 New York of its close date, the start of the
	// overnight session (PROVISIONAL D-101).
	ResumeAt  time.Time
	Positions []Position
	Curve     impact.Curve
	// Scenario and Root drive Strategy D through runner.Run; nil Scenario means D is not run.
	Scenario *scenario.Scenario
	Root     string
}

// resume is the feed resumption instant of the input.
func (in Input) resume() time.Time {
	if !in.ResumeAt.IsZero() {
		return in.ResumeAt
	}
	return FeedResume(in.WindowStart)
}

// weeknightResume is 20:00 New York of the close date of a weeknight closure.
func weeknightResume(closeDate time.Time) time.Time {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		loc = time.UTC
	}
	return time.Date(closeDate.Year(), closeDate.Month(), closeDate.Day(), 20, 0, 0, 0, loc).UTC()
}

// PriceAt returns the perp-reconstructed reference price at t: the Price of the
// last Path point with At <= t, FriClose before the first point or with an empty Path.
func (in Input) PriceAt(t time.Time) shared.Price {
	i := sort.Search(len(in.Path), func(i int) bool { return in.Path[i].At.After(t) })
	if i == 0 {
		return in.FriClose
	}
	return in.Path[i-1].Price
}

// InputFromWeekend builds the Input of one real weekend. Path holds, per candle,
// a point at the candle Start with its Open and, after the last candle, a point
// at Start+interval with its Close; empty when !w.HasPerp. Quantity of each
// position is Collateral / FriClose in token units rounded UP, so that the
// collateral is worth exactly its USD amount at the Friday close and the
// bucket at the liquidation LTV is not liquidatable by rounding dust
// (PROVISIONAL D-L15-04); lltv maps a market id
// to its liquidation LTV, a missing market is shared.ErrNotFound.
func InputFromWeekend(w runner.Weekend, p runner.PerpPath, pos []runner.BucketPosition, lltv map[string]shared.BasisPoints, c impact.Curve) (Input, error) {
	in := Input{
		Name: fmt.Sprintf("%s %s", w.Symbol, w.FriDate.Format("2006-01-02")), Symbol: w.Symbol,
		WindowStart: w.WindowStart, WindowEnd: w.WindowEnd, FriClose: w.FriClose, MonOpen: w.MonOpen, Curve: c,
	}
	if w.HasPerp {
		in.Path = weekendPath(p)
	}
	if w.Weeknight {
		in.ResumeAt = weeknightResume(w.FriDate)
	}
	for _, b := range pos {
		l, ok := lltv[b.Market]
		if !ok {
			return Input{}, fmt.Errorf("%w: liquidation LTV of market %q", shared.ErrNotFound, b.Market)
		}
		q, err := runner.CollateralQuantity(b.Collateral, w.FriClose)
		if err != nil {
			return Input{}, err
		}
		in.Positions = append(in.Positions, Position{
			ID: fmt.Sprintf("%s/%s/%d", b.Market, b.Asset, b.Bucket), Market: b.Market, Quantity: q, Debt: b.Debt, LLTV: l,
		})
	}
	return in, nil
}

func weekendPath(p runner.PerpPath) []PricePoint {
	out := make([]PricePoint, 0, len(p.Candles)+1)
	for _, c := range p.Candles {
		out = append(out, PricePoint{At: c.Start, Price: c.Open})
	}
	if n := len(p.Candles); n > 0 {
		last := p.Candles[n-1]
		out = append(out, PricePoint{At: last.Start.Add(p.Interval.Duration()), Price: last.Close})
	}
	return out
}

// InputFromScenario builds the Input of a synthetic scenario for symbol (the
// scenario asset symbol, for example "TSLAx"): WindowStart is the first price
// point instant, WindowEnd is sc.End, FriClose the first price, MonOpen the last
// entry of sc.Opens[symbol], Path sc.Prices[symbol], Positions those of sc.Positions
// whose Asset is symbol (collateral is already a quantity, LLTV from lltv_bp),
// Scenario sc and Root root. An unknown symbol or a symbol without prices or
// opens is shared.ErrNotFound.
func InputFromScenario(sc *scenario.Scenario, root, symbol string, c impact.Curve) (Input, error) {
	if sc == nil {
		return Input{}, invalid("nil scenario")
	}
	prices, opens := sc.Prices[symbol], sc.Opens[symbol]
	if symbol == "" || len(prices) == 0 || len(opens) == 0 {
		return Input{}, fmt.Errorf("%w: scenario %q has no prices and opens for %q", shared.ErrNotFound, sc.Name, symbol)
	}
	path := make([]PricePoint, 0, len(prices))
	for _, p := range prices {
		price, err := shared.ParsePrice(p.Price)
		if err != nil {
			return Input{}, err
		}
		path = append(path, PricePoint{At: p.At, Price: price})
	}
	open, err := shared.ParsePrice(opens[len(opens)-1].Price)
	if err != nil {
		return Input{}, err
	}
	pos, err := scenarioPositions(sc, symbol)
	if err != nil {
		return Input{}, err
	}
	return Input{
		Name: sc.Name, Symbol: symbol, WindowStart: path[0].At, WindowEnd: sc.End,
		FriClose: path[0].Price, MonOpen: open, Path: path, Positions: pos, Curve: c, Scenario: sc, Root: root,
	}, nil
}

func scenarioPositions(sc *scenario.Scenario, symbol string) ([]Position, error) {
	var out []Position
	for _, p := range sc.Positions {
		if p.Asset != symbol {
			continue
		}
		q, err := shared.ParseQuantity(p.Collateral)
		if err != nil {
			return nil, err
		}
		d, err := shared.ParseMoney(p.Debt)
		if err != nil {
			return nil, err
		}
		l, err := shared.NewBasisPoints(p.LLTVBP)
		if err != nil {
			return nil, err
		}
		out = append(out, Position{ID: p.ID, Market: p.Venue, Quantity: q, Debt: d, LLTV: l})
	}
	return out, nil
}

// validate checks the parts of the input every strategy needs.
func (in Input) validate() error {
	if !in.FriClose.IsValid() || !in.MonOpen.IsValid() {
		return invalid("input %q needs a Friday close and a Monday open price", in.Name)
	}
	if !in.WindowEnd.After(in.WindowStart) {
		return invalid("input %q window %s..%s is empty", in.Name, in.WindowStart, in.WindowEnd)
	}
	if !in.Curve.Asset().IsValid() {
		return invalid("input %q has no impact curve", in.Name)
	}
	for i, p := range in.Path {
		if !p.Price.IsValid() || (i > 0 && !p.At.After(in.Path[i-1].At)) {
			return invalid("input %q path point %d", in.Name, i)
		}
	}
	for _, p := range in.Positions {
		if !p.Quantity.IsValid() || !p.Debt.IsValid() {
			return invalid("input %q position %q", in.Name, p.ID)
		}
	}
	return nil
}
