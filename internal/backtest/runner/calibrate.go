package runner

import (
	"math/big"
)

// StressCalibration is the per-asset stress drop of D-130 (4) and the closure that set it.
type StressCalibration struct {
	Symbol string
	// DropBP is ceil(WorstPPM x multiplier / 1000 / 100), floored at the floor and capped at 9999.
	DropBP int64
	// WorstPPM is the worst observed downside move over the closures of the asset, in ppm; 0 when there is none.
	WorstPPM int64
	// Closure names the closure that set it ("TSLA 2026-03-03", "night TSLA 2026-03-03"); "" without a downside move.
	Closure string
	// Criterion says which move was the worst: the Monday/next-open gap or the perp drawdown; CriterionNone without one.
	Criterion StressCriterion
	// Floored is true when the floor, not the observed move, set DropBP.
	Floored bool
}

// CalibrateStress is the calibrated stress drop of symbol (D-130 (4)): multiplierPermille/1000 times the worst observed
// downside closure move over the closures of that symbol (weekends and weeknights), floored at floorBP and rounded UP to a
// whole bp. The downside measure is the one of the D-99 stress tag (Classification.Severity): the worse of the Monday
// (next-open) gap and, with perp data, the perp drawdown, downside only. Ties go to the earlier date, then to the weekend
// before the weeknight, so the result does not depend on the order of closures. An empty symbol, a multiplier below 1 or a
// floor outside 1..9999 is shared.ErrInvalidValue. A symbol without a downside move is at the floor.
func CalibrateStress(symbol string, closures []Weekend, multiplierPermille, floorBP int64) (StressCalibration, error) {
	if symbol == "" {
		return StressCalibration{}, invalid("calibration needs a symbol")
	}
	if multiplierPermille < 1 || floorBP < 1 || floorBP > bpDenominator-1 {
		return StressCalibration{}, invalid("calibration multiplier %d permille or floor %d bp out of range", multiplierPermille, floorBP)
	}
	out := StressCalibration{Symbol: symbol, Criterion: CriterionNone}
	var best *Weekend
	for i := range closures {
		w := &closures[i]
		if w.Symbol != symbol {
			continue
		}
		c := Classification{Symbol: w.Symbol, FriDate: w.FriDate, GapPPM: w.GapPPM, DrawdownPPM: w.DrawdownPPM, HasPerp: w.HasPerp}
		sev := c.Severity()
		if sev == 0 {
			continue
		}
		if best == nil || sev > out.WorstPPM || (sev == out.WorstPPM && earlier(*w, *best)) {
			best, out.WorstPPM = w, sev
			out.Criterion = worstCriterion(*w)
		}
	}
	drop := int64(0)
	if best != nil {
		out.Closure = closureName(*best)
		n := new(big.Int).Mul(big.NewInt(out.WorstPPM), big.NewInt(multiplierPermille))
		den := big.NewInt(1000 * 100)
		q, r := new(big.Int).QuoRem(n, den, new(big.Int))
		if r.Sign() > 0 {
			q.Add(q, big.NewInt(1))
		}
		drop = min(q.Int64(), int64(bpDenominator-1))
	}
	out.DropBP, out.Floored = max(drop, floorBP), drop < floorBP
	return out, nil
}

func earlier(a, b Weekend) bool {
	if !a.FriDate.Equal(b.FriDate) {
		return a.FriDate.Before(b.FriDate)
	}
	return !a.Weeknight && b.Weeknight
}

func worstCriterion(w Weekend) StressCriterion {
	gap, dd := int64(0), int64(0)
	if w.GapPPM < 0 {
		gap = -w.GapPPM
	}
	if w.HasPerp && w.DrawdownPPM < 0 {
		dd = -w.DrawdownPPM
	}
	switch {
	case gap > dd:
		return CriterionMondayGap
	case dd > gap:
		return CriterionPerpDrawdown
	}
	return CriterionGapAndPerpDD
}

func closureName(w Weekend) string {
	name := w.Symbol + " " + w.FriDate.Format("2006-01-02")
	if w.Weeknight {
		return "night " + name
	}
	return name
}
