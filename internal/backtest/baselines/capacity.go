package baselines

import (
	"math/big"
	"sort"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// ---- the stress sale formula of D-130 (3) ----

// StressSaleParams are the market and stress parameters of the analytic stress sale.
type StressSaleParams struct {
	// LLTVBP is the liquidation threshold of the market (lltvBoost on RefVenue).
	LLTVBP int64
	// BufferBP is liquidation.target_buffer_bp: the restore target is T = LLTV - buffer.
	BufferBP int64
	// DropBP is the instant price drop x.
	DropBP int64
	// DiscountBP is the discount d at which the sale is filled (the venue's discount cap for the coverage).
	DiscountBP int64
}

// StressSale is the sale that restores a position to the target after the drop, as shares in parts per million, rounded up.
type StressSale struct {
	// QuantityPPM is the share of the position's collateral quantity sold: proceeds / ((1-d)(1-x)), at most 100%.
	QuantityPPM int64
	// ProceedsPPM is the proceeds as a share of the pre-drop collateral value: (L - T(1-x)) / (1 - T/(1-d)), capped at the
	// debt L; for a full-collateral sale the proceeds are (1-x)(1-d).
	ProceedsPPM int64
	// Breached is true when the position is above its LLTV after the drop.
	Breached bool
	// Full is true when the sale is the whole collateral: the position is underwater (L/(1-x) >= 1) or the restore
	// quantity exceeds the collateral.
	Full bool
}

const ppm = 1_000_000

// StressSaleOf is the stress sale of one position at LTV ltvBP (debt over collateral value before the drop), as the
// coverage computation sees it (FR-COV-02, D-28, D-130 (3)). With L the LTV, x the drop, d the discount and T = LLTV - buffer,
// the proceeds needed to bring the position back to T are (L - T(1-x)) / (1 - T/(1-d)) of the pre-drop collateral value and
// the quantity share is proceeds / ((1-d)(1-x)). A position not above its LLTV after the drop sells nothing (equality is not a
// breach); one with L/(1-x) >= 1 sells its full collateral. The proceeds are capped at the debt and the quantity at the whole
// collateral. A ltvBP outside 1..10000, an LLTV outside 1..9999, a drop outside 1..9999, a discount outside 0..9999 or a target
// outside (0, 10000 - d) is shared.ErrInvalidValue.
func StressSaleOf(ltvBP int64, p StressSaleParams) (StressSale, error) {
	const den = shared.BasisPointsDenominator
	l, lltv, x, d := ltvBP, p.LLTVBP, p.DropBP, p.DiscountBP
	t := lltv - p.BufferBP
	switch {
	case l < 1 || l > den:
		return StressSale{}, invalid("stress sale: LTV %d bp", l)
	case lltv < 1 || lltv >= den:
		return StressSale{}, invalid("stress sale: LLTV %d bp", lltv)
	case x < 1 || x > den-1:
		return StressSale{}, invalid("stress sale: drop %d bp outside 1..9999", x)
	case d < 0 || d > den-1:
		return StressSale{}, invalid("stress sale: discount %d bp outside 0..9999", d)
	case p.BufferBP < 0 || t <= 0 || t >= den-d:
		return StressSale{}, invalid("stress sale: target %d bp not in (0, %d)", t, den-d)
	}
	// Breached after the drop iff L/(1-x) > LLTV, i.e. L x 10^4 > LLTV x (10^4 - x).
	if l*den <= lltv*(den-x) {
		return StressSale{}, nil
	}
	fullProceeds := ceilRatio(big.NewInt((den-x)*(den-d)), big.NewInt(den*den/ppm)) // (1-x)(1-d) in ppm
	full := StressSale{QuantityPPM: ppm, ProceedsPPM: fullProceeds, Breached: true, Full: true}
	if l >= den-x {
		return full, nil
	}
	// Quantity share q = (10^4 L - T (10^4 - x)) / ((10^4 - x)(10^4 - d - T)); proceeds P = q (1-x)(1-d).
	num := big.NewInt(den*l - t*(den-x))
	qDen := big.NewInt((den - x) * (den - d - t))
	q := ceilRatio(new(big.Int).Mul(num, big.NewInt(ppm)), qDen)
	// The debt cap: q <= L x 10^4 / ((10^4 - x)(10^4 - d)).
	cap := ceilRatio(big.NewInt(l*den*ppm), big.NewInt((den-x)*(den-d)))
	if cap < q {
		q = cap
	}
	if q >= ppm {
		return full, nil
	}
	// P = num (10^4 - d) / (100 (10^4 - d - T)) ppm, capped at the debt L x 100 ppm.
	proceeds := ceilRatio(new(big.Int).Mul(num, big.NewInt(den-d)), big.NewInt(100*(den-d-t)))
	proceeds = min(proceeds, l*100)
	return StressSale{QuantityPPM: q, ProceedsPPM: proceeds, Breached: true}, nil
}

// ceilRatio is ceil(n / d) for positive d, as an int64.
func ceilRatio(n, d *big.Int) int64 {
	q, r := new(big.Int).QuoRem(n, d, new(big.Int))
	if r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	return q.Int64()
}

// BookBucket is a group of equal positions of the stylized book: collateral value (the weight) at one LTV.
type BookBucket struct {
	Collateral shared.Money
	LTVBP      int64
}

// AnalyticRequiredCapacityBP is the analytic required capacity of D-130 (c): the stress sale of StressSaleOf integrated over
// the book, weighted by collateral value, as basis points of the book's total collateral, rounded up. An empty book, one
// without collateral or an invalid bucket is shared.ErrInvalidValue.
func AnalyticRequiredCapacityBP(book []BookBucket, p StressSaleParams) (int64, error) {
	if len(book) == 0 {
		return 0, invalid("analytic required capacity: empty book")
	}
	sum, total := new(big.Int), new(big.Int)
	for _, b := range book {
		if !b.Collateral.IsValid() || b.Collateral.Sign() < 0 {
			return 0, invalid("analytic required capacity: bucket collateral")
		}
		s, err := StressSaleOf(b.LTVBP, p)
		if err != nil {
			return 0, err
		}
		sum.Add(sum, new(big.Int).Mul(b.Collateral.Micros(), big.NewInt(s.QuantityPPM)))
		total.Add(total, b.Collateral.Micros())
	}
	if total.Sign() == 0 {
		return 0, invalid("analytic required capacity: the book has no collateral")
	}
	return ceilRatio(sum, new(big.Int).Mul(total, big.NewInt(ppm/shared.BasisPointsDenominator))), nil
}

// RequiredCapacityBP is the simulated required capacity of D-130 (c): the stress sale of coverage.Compute on the actual
// positions at the window start over their total collateral, in basis points rounded up (capped at 10000). p.CapacityBP is
// ignored: the sale does not depend on the committed capacity.
func RequiredCapacityBP(in Input, p CoverageParams) (int64, error) {
	p.CapacityBP = shared.BasisPointsDenominator
	res, err := CoverageOf(in, p)
	if err != nil {
		return 0, err
	}
	total := new(big.Int)
	for _, pos := range in.Positions {
		total.Add(total, pos.Quantity.Units())
	}
	if total.Sign() == 0 {
		return 0, invalid("required capacity: no collateral")
	}
	n := new(big.Int).Mul(res.StressSale.Units(), big.NewInt(shared.BasisPointsDenominator))
	return min(ceilRatio(n, total), shared.BasisPointsDenominator), nil
}

// ---- the 1 - d line (D-130 (7)) ----

// HealthLineBP is the LTV, in bp, at or above which a fill at discount discountBP cannot improve a position's health: selling
// collateral worth c repays c(1-d) of the debt, so the LTV falls iff D/V < 1 - d. It is 10000 - discountBP.
func HealthLineBP(discountBP int64) int64 { return shared.BasisPointsDenominator - discountBP }

// CriticalDropBP is the instant price drop, rounded up to a bp, that takes a position at LTV lltvBP to the health line of
// discountBP: x = 1 - L/(1-d), i.e. ceil(10^4 (1-d-L) / (1-d)). It is 0 for a position already on or above the line.
func CriticalDropBP(lltvBP, discountBP int64) int64 {
	line := HealthLineBP(discountBP)
	if lltvBP >= line || line <= 0 {
		return 0
	}
	return ceilRatio(big.NewInt((line-lltvBP)*shared.BasisPointsDenominator), big.NewInt(line))
}

// ---- required capacity (D-130 (5)) ----

// CapacityLevel is one committed capacity level of a required-capacity search: the candidates at one lltvBoost (one per
// discount) and how many of the Scenarios had the coverage gate open at the window start.
type CapacityLevel struct {
	CapacityBP int64
	Opened     int
	Scenarios  int
	Cands      []Candidate
}

// GateOpen is true when the gate opened in every scenario, and there is one (D-130 (a)).
func (l CapacityLevel) GateOpen() bool { return l.Scenarios > 0 && l.Opened == l.Scenarios }

// RequiredCapacity is the lowest capacity level at which the gate opened and the three headline conditions held.
type RequiredCapacity struct {
	// Achievable is false when no level qualifies ("not achievable").
	Achievable bool
	CapacityBP int64
	// Headline is the qualifying cell (the lowest discount that qualifies at the level).
	Headline Headline
	// Opened and Scenarios are the gate's scenario counts at the chosen level.
	Opened, Scenarios int
}

// SelectRequiredCapacity picks the lowest capacity level whose gate opened in every scenario and at which a candidate
// qualifies (zero bad debt, aggregate provider P&L above 0 at the gate hedging cost, D's borrower cost including fees below A's
// bonus); among the qualifying discounts the lowest is chosen, as in SelectHeadline. The order of levels does not matter. An
// empty hedge list is shared.ErrInvalidValue.
func SelectRequiredCapacity(levels []CapacityLevel, hedges []shared.BasisPoints, gate shared.BasisPoints) (RequiredCapacity, error) {
	if len(hedges) == 0 {
		return RequiredCapacity{}, invalid("required capacity needs at least one hedging cost to show")
	}
	ordered := append([]CapacityLevel(nil), levels...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].CapacityBP < ordered[j].CapacityBP })
	for _, l := range ordered {
		if !l.GateOpen() {
			continue
		}
		cands := make([]Candidate, len(l.Cands))
		copy(cands, l.Cands)
		for i := range cands {
			cands[i].GateClosed = false
		}
		h, err := SelectHeadline(l.CapacityBP, cands, hedges, gate)
		if err != nil {
			return RequiredCapacity{}, err
		}
		if h.Achievable {
			return RequiredCapacity{Achievable: true, CapacityBP: l.CapacityBP, Headline: h, Opened: l.Opened, Scenarios: l.Scenarios}, nil
		}
	}
	return RequiredCapacity{}, nil
}
