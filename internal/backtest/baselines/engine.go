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
	// partial makes a liquidation repay only what restores the position to
	// LLTV - cfg.TargetBufferBP (A-partial, D-96); full liquidation otherwise.
	partial bool
	// slippageToBorrower adds the impact cost to the borrower loss (B sells on the borrower's behalf, D-94 (4)).
	slippageToBorrower bool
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

// posState follows one position through the decisions of a run.
type posState struct {
	orig, cur Position
	// decided is set when the position needs no further look: the liquidator
	// walked away, or the position was liquidated in full.
	decided bool
	bad     *big.Int
	trigger time.Time
	ref     shared.Price
	// qty, repaid, seized, proceeds are the totals over the position's liquidations.
	qty, repaid, seized, proceeds *big.Int
}

func newPosState(p Position) *posState {
	return &posState{orig: p, cur: p, qty: new(big.Int), repaid: new(big.Int), seized: new(big.Int), proceeds: new(big.Int)}
}

// seizeFull computes what the liquidator seizes and repays at price: collateral
// worth min(value, debt*LIF), repaying the debt, or seized/LIF when the
// collateral runs out (the remainder is the shortfall).
func seizeFull(p Position, price shared.Price) (liquidation, error) {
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
		if l.quantity, err = quantityFor(p, target, price); err != nil {
			return liquidation{}, err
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

// quantityFor is the token quantity worth seizedMicros at price, rounded down and capped at the position's collateral.
func quantityFor(p Position, seizedMicros *big.Int, price shared.Price) (*big.Int, error) {
	m, err := shared.NewMoney(seizedMicros)
	if err != nil {
		return nil, err
	}
	q, err := shared.QuantityForMoney(m, price, shared.RoundDown)
	if err != nil {
		return nil, err
	}
	if u := q.Units(); u.Cmp(p.Quantity.Units()) <= 0 {
		return u, nil
	}
	return p.Quantity.Units(), nil
}

// seizeRestoring computes the partial liquidation at Morpho's LIF that brings the
// position to LTV T = LLTV - buffer (D-96):
//
//	R = (D - T*V) / (1 - T*LIF), seized = R*LIF
//
// with R rounded up so the target is reached. ok is false when restoring is
// impossible (1 - T*LIF <= 0, R at or above the debt, or seized above the
// collateral value): the caller liquidates in full.
func seizeRestoring(p Position, price shared.Price, buffer shared.BasisPoints) (liquidation, bool, error) {
	v, err := shared.Notional(p.Quantity, price, shared.RoundDown)
	if err != nil {
		return liquidation{}, false, err
	}
	target := max(p.LLTV.Value()-buffer.Value(), 0)
	lif := LIFBP(p.LLTV)
	denom := big.NewInt(shared.BasisPointsDenominator)
	den := new(big.Int).Sub(new(big.Int).Mul(denom, denom), big.NewInt(target*lif))
	if den.Sign() <= 0 {
		return liquidation{}, false, nil
	}
	num := new(big.Int).Mul(p.Debt.Micros(), denom)
	num.Sub(num, new(big.Int).Mul(big.NewInt(target), v.Micros()))
	num.Mul(num, denom)
	r, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if rem.Sign() > 0 {
		r.Add(r, big.NewInt(1))
	}
	if r.Sign() <= 0 || r.Cmp(p.Debt.Micros()) >= 0 {
		return liquidation{}, false, nil
	}
	seized := new(big.Int).Mul(r, big.NewInt(lif))
	seized.Quo(seized, denom)
	if seized.Cmp(v.Micros()) > 0 {
		return liquidation{}, false, nil
	}
	q, err := quantityFor(p, seized, price)
	if err != nil {
		return liquidation{}, false, err
	}
	return liquidation{seized: seized, repaid: r, shortfall: new(big.Int), quantity: q}, true, nil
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

// record adds one executed liquidation to the totals and to the position. The
// borrower's loss is the penalty (seized value minus debt repaid); only B adds
// the slippage (D-94 (4)).
func (s sim) record(t *totals, ps *posState, l liquidation, proceeds *big.Int) error {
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
	t.loss.Add(t.loss, bonus)
	if s.pl.slippageToBorrower {
		t.loss.Add(t.loss, slippage)
	}
	pnl := new(big.Int).Sub(proceeds, l.repaid)
	pnl.Sub(pnl, s.cfg.Gas.Micros()).Sub(pnl, hedge.Micros())
	t.pnl.Add(t.pnl, pnl)
	t.volume.Add(t.volume, l.quantity)
	t.fills++
	ps.qty.Add(ps.qty, l.quantity)
	ps.repaid.Add(ps.repaid, l.repaid)
	ps.seized.Add(ps.seized, l.seized)
	ps.proceeds.Add(ps.proceeds, proceeds)
	return nil
}

// run executes the plan: at each decision every position not yet decided that
// is liquidatable is liquidated, if the liquidator acts (once, except under the
// partial plan, where a restored position is looked at again).
func (s sim) run() (Outcome, error) {
	states := make([]*posState, len(s.pl.positions))
	for i, p := range s.pl.positions {
		states[i] = newPosState(p)
	}
	t := newTotals()
	for _, d := range s.pl.decisions {
		executed := 0
		for _, ps := range states {
			if ps.decided {
				continue
			}
			ok, err := runner.Liquidatable(ps.cur.Quantity, ps.cur.Debt, ps.cur.LLTV, d.price)
			if err != nil {
				return Outcome{}, err
			}
			if !ok {
				continue
			}
			if ps.trigger.IsZero() {
				ps.trigger, ps.ref = d.at, d.price
			}
			done, err := s.liquidate(t, ps, d.price)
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
	return s.outcome(t, states)
}

// liquidate settles one breached position; false means the liquidator did not act.
func (s sim) liquidate(t *totals, ps *posState, price shared.Price) (bool, error) {
	l, partial, err := s.size(ps.cur, price)
	if err != nil {
		return false, err
	}
	if l.seized.Sign() <= 0 {
		t.unresolved++
		ps.decided = true
		return false, nil
	}
	proceeds, err := s.sell(l)
	if err != nil {
		return false, err
	}
	if !s.act(l, proceeds) {
		t.unresolved++
		ps.decided = true
		return false, nil
	}
	if err := s.record(t, ps, l, proceeds); err != nil {
		return false, err
	}
	if !partial {
		ps.bad, ps.decided = l.shortfall, true
		return true, nil
	}
	return true, s.shrink(ps, l)
}

// size is the liquidation of the position at price: the restoring one under the
// partial plan when it is possible, the full one otherwise.
func (s sim) size(p Position, price shared.Price) (liquidation, bool, error) {
	if s.pl.partial {
		l, ok, err := seizeRestoring(p, price, s.cfg.TargetBufferBP)
		if err != nil || ok {
			return l, ok, err
		}
	}
	l, err := seizeFull(p, price)
	return l, false, err
}

// shrink takes a partial liquidation off the position's current collateral and debt.
func (s sim) shrink(ps *posState, l liquidation) error {
	q, err := shared.NewQuantity(new(big.Int).Sub(ps.cur.Quantity.Units(), l.quantity))
	if err != nil {
		return err
	}
	d, err := shared.NewMoney(new(big.Int).Sub(ps.cur.Debt.Micros(), l.repaid))
	if err != nil {
		return err
	}
	ps.cur.Quantity, ps.cur.Debt = q, d
	return nil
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

// outcome folds the totals and the per-position state into an Outcome.
func (s sim) outcome(t *totals, states []*posState) (Outcome, error) {
	bad := new(big.Int)
	outcomes := make([]runner.PositionOutcome, len(states))
	rows := make([]runner.PositionReport, len(states))
	exposure := new(big.Int)
	for i, ps := range states {
		if ps.bad == nil {
			sh, err := s.monOpenShortfall(ps.cur)
			if err != nil {
				return Outcome{}, err
			}
			ps.bad = sh
		}
		bad.Add(bad, ps.bad)
		row, err := s.row(ps)
		if err != nil {
			return Outcome{}, err
		}
		rows[i] = row
		exposure.Add(exposure, row.Exposure.Micros())
		bm, err := shared.NewMoney(ps.bad)
		if err != nil {
			return Outcome{}, err
		}
		outcomes[i] = runner.PositionOutcome{LTVBP: row.LTVBeforeBP, BadDebt: bm}
	}
	o, err := s.assemble(t, bad, runner.HighestLTVZeroBadDebt(outcomes))
	if err != nil {
		return Outcome{}, err
	}
	o.Positions = rows
	if o.UnresolvedExposure, err = shared.NewMoney(exposure); err != nil {
		return Outcome{}, err
	}
	return o, nil
}

// row is the breakdown of one position (D-97): what was done to it and what is left at the Monday open.
func (s sim) row(ps *posState) (runner.PositionReport, error) {
	before, err := ps.orig.InitialLTVBP(s.in.FriClose)
	if err != nil {
		return runner.PositionReport{}, err
	}
	qty, err := shared.NewQuantity(ps.qty)
	if err != nil {
		return runner.PositionReport{}, err
	}
	penalty, err := shared.NewMoney(new(big.Int).Sub(ps.seized, ps.repaid))
	if err != nil {
		return runner.PositionReport{}, err
	}
	slippage, err := shared.NewMoney(new(big.Int).Sub(ps.seized, ps.proceeds))
	if err != nil {
		return runner.PositionReport{}, err
	}
	bad, err := shared.NewMoney(ps.bad)
	if err != nil {
		return runner.PositionReport{}, err
	}
	repaid, err := shared.NewMoney(ps.repaid)
	if err != nil {
		return runner.PositionReport{}, err
	}
	res, err := runner.ResidualAtOpen(runner.ResidualFacts{
		Debt: ps.orig.Debt, Collateral: ps.orig.Quantity, Repaid: repaid, Seized: qty, LLTV: ps.orig.LLTV, Open: s.in.MonOpen,
	})
	if err != nil {
		return runner.PositionReport{}, err
	}
	row := runner.PositionReport{
		ID: ps.orig.ID, Market: ps.orig.Market, LTVBeforeBP: before, TriggerAt: ps.trigger, Quantity: qty, Price: ps.ref,
		Penalty: penalty, Slippage: slippage, BadDebt: bad, Status: runner.StatusOf(res, qty),
		LTVAtOpenBP: res.LTVBP, DebtAtOpen: res.Debt, Exposure: shared.ZeroMoney(),
	}
	if row.Status == runner.PositionUnresolved {
		row.Exposure, err = runner.ExposureUSDHours(res.Debt, ps.trigger, s.in.WindowEnd)
	}
	return row, err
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
	if o.FillVolumeUSD, err = shared.NewMoney(t.seized); err != nil {
		return Outcome{}, err
	}
	repaid := new(big.Int).Sub(t.seized, t.bonus)
	if o.DebtRepaid, err = shared.NewMoney(repaid); err != nil {
		return Outcome{}, err
	}
	if o.BorrowerLoss, err = shared.NewMoney(t.loss); err != nil {
		return Outcome{}, err
	}
	o.LossPerRepaidBP = lossPerRepaidBP(t.loss, repaid)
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

// lossPerRepaidBP is floor(loss * 10000 / repaid), zero when nothing was repaid (D-97).
func lossPerRepaidBP(loss, repaid *big.Int) int64 {
	if repaid.Sign() <= 0 {
		return 0
	}
	v := new(big.Int).Mul(loss, big.NewInt(shared.BasisPointsDenominator))
	return v.Quo(v, repaid).Int64()
}
