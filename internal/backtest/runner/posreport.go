package runner

import (
	"fmt"
	"math/big"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// ResidualFacts is what is left of a position after its liquidations, valued at the open price (D-97).
type ResidualFacts struct {
	// Debt and Collateral are the position's debt and collateral before any liquidation.
	Debt       shared.Money
	Collateral shared.Quantity
	// Repaid and Seized are the debt repaid and the collateral quantity taken by the liquidations.
	Repaid shared.Money
	Seized shared.Quantity
	// LLTV is the position's liquidation LTV and Open the reference price at the Monday open.
	LLTV shared.BasisPoints
	Open shared.Price
}

// Residual is the position at the open: the debt left (zero when the collateral is
// gone, the remainder being bad debt), its LTV in basis points rounded down and
// whether it is still liquidatable at the open price (LTV above the LLTV, D-94).
type Residual struct {
	Debt           shared.Money
	LTVBP          int64
	Liquidatable   bool
	CollateralLeft shared.Quantity
}

// ResidualAtOpen computes what is left of a position at the open price.
func ResidualAtOpen(f ResidualFacts) (Residual, error) {
	left, err := f.Collateral.Sub(f.Seized)
	if err != nil {
		left = shared.ZeroQuantity()
	}
	debt, err := f.Debt.Sub(f.Repaid)
	if err != nil || debt.Sign() < 0 || left.IsZero() {
		debt = shared.ZeroMoney()
	}
	r := Residual{Debt: debt, CollateralLeft: left}
	if debt.Sign() == 0 {
		return r, nil
	}
	if r.Liquidatable, err = Liquidatable(left, debt, f.LLTV, f.Open); err != nil {
		return Residual{}, err
	}
	value := new(big.Int).Mul(left.Units(), f.Open.Micros())
	num := new(big.Int).Mul(debt.Micros(), big.NewInt(bpDenominator))
	num.Mul(num, big.NewInt(weiPerToken))
	r.LTVBP = num.Quo(num, value).Int64()
	return r, nil
}

// ExposureUSDHours is the debt times the hours from trigger to open, floor(micros * seconds / 3600);
// zero without a trigger or when the open is not after it (D-97).
func ExposureUSDHours(debt shared.Money, trigger, open time.Time) (shared.Money, error) {
	if trigger.IsZero() || !open.After(trigger) {
		return shared.ZeroMoney(), nil
	}
	secs := int64(open.Sub(trigger) / time.Second)
	v := new(big.Int).Mul(debt.Micros(), big.NewInt(secs))
	return shared.NewMoney(v.Quo(v, big.NewInt(3600)))
}

// StatusOf is the end state of a position: unresolved when it is still above its
// LLTV at the open, liquidated when something was sold, healthy otherwise.
func StatusOf(r Residual, seized shared.Quantity) PositionStatus {
	switch {
	case r.Liquidatable:
		return PositionUnresolved
	case !seized.IsZero():
		return PositionLiquidated
	}
	return PositionHealthy
}

// openInstant is the regular open (09:30 New York) of the first official open session of the asset, with its price.
func openOf(sc *scenario.Scenario, symbol string) (time.Time, shared.Price, bool, error) {
	opens := sc.Opens[symbol]
	if len(opens) == 0 {
		return time.Time{}, shared.Price{}, false, nil
	}
	day, err := time.Parse("2006-01-02", opens[0].Session)
	if err != nil {
		return time.Time{}, shared.Price{}, false, invalid("open session %q", opens[0].Session)
	}
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		return time.Time{}, shared.Price{}, false, err
	}
	price, err := shared.ParsePrice(opens[0].Price)
	if err != nil {
		return time.Time{}, shared.Price{}, false, err
	}
	return time.Date(day.Year(), day.Month(), day.Day(), openHour, openMinute, 0, 0, ny).UTC(), price, true, nil
}

// positionReports is the per-position breakdown of the scenario's positions, in scenario order (D-97).
func (d *driver) positionReports() ([]PositionReport, error) {
	out := make([]PositionReport, 0, len(d.sc.Positions))
	for _, p := range d.sc.Positions {
		r, err := d.positionReport(p)
		if err != nil {
			return nil, fmt.Errorf("backtest: position report %s: %w", p.ID, err)
		}
		out = append(out, r)
	}
	return out, nil
}

func (d *driver) positionReport(p scenario.Position) (PositionReport, error) {
	coll, err := shared.ParseQuantity(p.Collateral)
	if err != nil {
		return PositionReport{}, err
	}
	debt, err := shared.ParseMoney(p.Debt)
	if err != nil {
		return PositionReport{}, err
	}
	lltv, err := shared.NewBasisPoints(p.LLTVBP)
	if err != nil {
		return PositionReport{}, err
	}
	before, _, err := startLTV(p, d.startRefs[p.Asset])
	if err != nil {
		return PositionReport{}, err
	}
	t := d.tally.position(shared.VenueID(p.Venue), shared.PositionID(p.ID))
	rep := PositionReport{
		ID: p.ID, Market: p.Venue, LTVBeforeBP: before, TriggerAt: t.trigger, Quantity: t.qty, Price: t.ref,
		Slippage: shared.ZeroMoney(), BadDebt: t.bad, Status: PositionHealthy, DebtAtOpen: debt, Exposure: shared.ZeroMoney(),
	}
	if rep.Penalty, err = shared.NewMoney(new(big.Int).Set(t.penalty)); err != nil {
		return PositionReport{}, err
	}
	openAt, open, ok, err := openOf(d.sc, p.Asset)
	if err != nil || !ok {
		return rep, err
	}
	res, err := ResidualAtOpen(ResidualFacts{Debt: debt, Collateral: coll, Repaid: t.proceeds, Seized: t.qty, LLTV: lltv, Open: open})
	if err != nil {
		return PositionReport{}, err
	}
	rep.LTVAtOpenBP, rep.DebtAtOpen, rep.Status = res.LTVBP, res.Debt, StatusOf(res, t.qty)
	if rep.Status == PositionUnresolved {
		rep.Exposure, err = ExposureUSDHours(res.Debt, t.trigger, openAt)
	}
	return rep, err
}
