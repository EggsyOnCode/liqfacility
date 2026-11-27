package baselines

import (
	"math/big"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// decision is one instant at which a strategy looks at the book at a price.
type decision struct {
	at    time.Time
	price shared.Price
}

// plan is what distinguishes the baselines: when they look, at which price,
// how the seized sale is sliced into the depth, and which debts they see.
type plan struct {
	decisions []decision
	// sliceBP is the share of the seized sale that hits the depth per slice (10000: one slice).
	sliceBP int64
	// extra is the time the slices add to the resolution time after the last decision.
	extra     time.Duration
	positions []Position
}

// liquidation is one executed Morpho-style liquidation, in micros and units.
type liquidation struct {
	seized, repaid, shortfall *big.Int
	quantity                  *big.Int
}

// sim holds the fixed parts of one run.
type sim struct {
	in  Input
	cfg Config
	pl  plan
}

// totals accumulates the metrics of one run.
type totals struct {
	seized, bonus, proceeds, loss, pnl *big.Int
	volume                             *big.Int
	fills, peak, unresolved            int
	last                               time.Time
	any                                bool
}

func newTotals() *totals {
	return &totals{seized: new(big.Int), bonus: new(big.Int), proceeds: new(big.Int), loss: new(big.Int), pnl: new(big.Int), volume: new(big.Int)}
}

// breached reports whether the LTV at price is strictly above the position's LLTV (Morpho: healthy while borrowed <= max borrow).
func breached(p Position, price shared.Price) (bool, error) {
	v, err := shared.Notional(p.Quantity, price, shared.RoundDown)
	if err != nil {
		return false, err
	}
	lhs := new(big.Int).Mul(p.Debt.Micros(), big.NewInt(shared.BasisPointsDenominator))
	rhs := new(big.Int).Mul(v.Micros(), big.NewInt(p.LLTV.Value()))
	return lhs.Cmp(rhs) > 0, nil
}

// seize computes what the liquidator seizes and repays at price: collateral
// worth min(value, debt*LIF), repaying the debt, or seized/LIF when the
// collateral runs out (the remainder is the shortfall).
func seize(p Position, price shared.Price) (liquidation, error) {
	v, err := shared.Notional(p.Quantity, price, shared.RoundDown)
	if err != nil {
		return liquidation{}, err
	}
	lif := big.NewInt(LIFBP(p.LLTV))
	denom := big.NewInt(shared.BasisPointsDenominator)
	debt, value := p.Debt.Micros(), v.Micros()
	target := new(big.Int).Mul(debt, lif)
	target.Quo(target, denom)
	l := liquidation{}
	if target.Cmp(value) <= 0 {
		l.seized, l.repaid = target, debt
		seizedMoney, err := shared.NewMoney(target)
		if err != nil {
			return liquidation{}, err
		}
		q, err := shared.QuantityForMoney(seizedMoney, price, shared.RoundDown)
		if err != nil {
			return liquidation{}, err
		}
		l.quantity = q.Units()
		if l.quantity.Cmp(p.Quantity.Units()) > 0 {
			l.quantity = p.Quantity.Units()
		}
	} else {
		l.seized = value
		l.repaid = new(big.Int).Mul(value, denom)
		l.repaid.Quo(l.repaid, lif)
		l.quantity = p.Quantity.Units()
	}
	l.shortfall = new(big.Int).Sub(debt, l.repaid)
	return l, nil
}

// sell sends the seized collateral through the impact curve and returns the proceeds.
func (s sim) sell(l liquidation) (*big.Int, error) {
	sale, err := shared.NewMoney(l.seized)
	if err != nil {
		return nil, err
	}
	slice := new(big.Int).Mul(l.seized, big.NewInt(s.pl.sliceBP))
	slice.Quo(slice, big.NewInt(shared.BasisPointsDenominator))
	if slice.Sign() <= 0 {
		slice.SetInt64(1)
	}
	sliceMoney, err := shared.NewMoney(slice)
	if err != nil {
		return nil, err
	}
	r, err := s.in.Curve.Evaluate(sliceMoney, s.cfg.Multiplier)
	if err != nil {
		return nil, err
	}
	filled, err := sale.ScaleBP(r.FilledFraction, shared.RoundDown)
	if err != nil {
		return nil, err
	}
	proceeds, err := filled.ScaleBP(r.Impact.Complement(), shared.RoundDown)
	if err != nil {
		return nil, err
	}
	return proceeds.Micros(), nil
}

// act applies the liquidator's rule: liquidate only if the bonus is strictly above impact cost plus gas.
func (s sim) act(l liquidation, proceeds *big.Int) bool {
	bonus := new(big.Int).Sub(l.seized, l.repaid)
	cost := new(big.Int).Sub(l.seized, proceeds)
	cost.Add(cost, s.cfg.Gas.Micros())
	return bonus.Cmp(cost) > 0
}

// record adds one executed liquidation to the totals.
func (s sim) record(t *totals, l liquidation, proceeds *big.Int) error {
	seized, err := shared.NewMoney(l.seized)
	if err != nil {
		return err
	}
	hedge, err := seized.ScaleBP(s.cfg.HedgeCostBP, shared.RoundDown)
	if err != nil {
		return err
	}
	bonus := new(big.Int).Sub(l.seized, l.repaid)
	slippage := new(big.Int).Sub(l.seized, proceeds)
	t.seized.Add(t.seized, l.seized)
	t.bonus.Add(t.bonus, bonus)
	t.proceeds.Add(t.proceeds, proceeds)
	t.loss.Add(t.loss, bonus).Add(t.loss, slippage)
	pnl := new(big.Int).Sub(proceeds, l.repaid)
	pnl.Sub(pnl, s.cfg.Gas.Micros()).Sub(pnl, hedge.Micros())
	t.pnl.Add(t.pnl, pnl)
	t.volume.Add(t.volume, l.quantity)
	t.fills++
	return nil
}

// run executes the plan: at each decision every position not yet decided that
// is liquidatable is liquidated once, if the liquidator acts.
func (s sim) run() (Outcome, error) {
	n := len(s.pl.positions)
	decided := make([]bool, n)
	badDebt := make([]*big.Int, n)
	t := newTotals()
	for _, d := range s.pl.decisions {
		executed := 0
		for i, p := range s.pl.positions {
			if decided[i] {
				continue
			}
			ok, err := breached(p, d.price)
			if err != nil {
				return Outcome{}, err
			}
			if !ok {
				continue
			}
			decided[i] = true
			done, err := s.liquidate(t, p, d.price, &badDebt[i])
			if err != nil {
				return Outcome{}, err
			}
			if done {
				executed++
				t.last, t.any = d.at, true
			}
		}
		t.peak = max(t.peak, executed)
	}
	return s.outcome(t, badDebt)
}

// liquidate settles one breached position; false means the liquidator did not act.
func (s sim) liquidate(t *totals, p Position, price shared.Price, bad **big.Int) (bool, error) {
	l, err := seize(p, price)
	if err != nil {
		return false, err
	}
	if l.seized.Sign() <= 0 {
		t.unresolved++
		return false, nil
	}
	proceeds, err := s.sell(l)
	if err != nil {
		return false, err
	}
	if !s.act(l, proceeds) {
		t.unresolved++
		return false, nil
	}
	*bad = l.shortfall
	return true, s.record(t, l, proceeds)
}

// monOpenShortfall is max(0, debt - value at the Monday open) of a position left unliquidated.
func (s sim) monOpenShortfall(p Position) (*big.Int, error) {
	v, err := shared.Notional(p.Quantity, s.in.MonOpen, shared.RoundDown)
	if err != nil {
		return nil, err
	}
	short := new(big.Int).Sub(p.Debt.Micros(), v.Micros())
	if short.Sign() < 0 {
		short.SetInt64(0)
	}
	return short, nil
}

// outcome folds the totals and the per-position bad debt into an Outcome.
func (s sim) outcome(t *totals, badDebt []*big.Int) (Outcome, error) {
	bad := new(big.Int)
	outcomes := make([]runner.PositionOutcome, len(s.pl.positions))
	for i, p := range s.pl.positions {
		if badDebt[i] == nil {
			sh, err := s.monOpenShortfall(p)
			if err != nil {
				return Outcome{}, err
			}
			badDebt[i] = sh
		}
		bad.Add(bad, badDebt[i])
		ltv, err := p.InitialLTVBP(s.in.FriClose)
		if err != nil {
			return Outcome{}, err
		}
		bm, err := shared.NewMoney(badDebt[i])
		if err != nil {
			return Outcome{}, err
		}
		outcomes[i] = runner.PositionOutcome{LTVBP: ltv, BadDebt: bm}
	}
	return s.assemble(t, bad, runner.HighestLTVZeroBadDebt(outcomes))
}

func (s sim) assemble(t *totals, bad *big.Int, highest int64) (Outcome, error) {
	o := Outcome{Multiplier: s.cfg.Multiplier, FillCount: t.fills, PeakQueue: t.peak, Unresolved: t.unresolved, HighestLTVZeroBadDebtBP: highest}
	var err error
	if o.BadDebt, err = shared.NewMoney(bad); err != nil {
		return Outcome{}, err
	}
	if o.FillVolume, err = shared.NewQuantity(t.volume); err != nil {
		return Outcome{}, err
	}
	if o.FillNotional, err = shared.NewMoney(t.proceeds); err != nil {
		return Outcome{}, err
	}
	if o.BorrowerLoss, err = shared.NewMoney(t.loss); err != nil {
		return Outcome{}, err
	}
	if o.ProviderPnL, err = shared.NewMoney(t.pnl); err != nil {
		return Outcome{}, err
	}
	if t.seized.Sign() > 0 {
		d := new(big.Int).Mul(t.bonus, big.NewInt(shared.BasisPointsDenominator))
		o.AvgDiscountBP = d.Quo(d, t.seized).Int64()
	}
	if t.any {
		o.TimeToResolution = t.last.Add(s.pl.extra).Sub(s.in.WindowStart)
	}
	return o, nil
}
