// Package coverage computes how well committed capacity covers the sale a stress
// move would trigger (FR-COV-01..04, D-107). It is a pure function package that
// imports only domain/shared; the app layer gathers its inputs.
//
// Semantics, fixed at the Stage 0 freeze:
//
//   - coverage_bp = floor(Available x 10000 / StressSale), capped at MaxBP; with
//     StressSale = 0 the value is MaxBP (FR-COV-01).
//   - The stress price is Reference x (10000 - StressDropBP) / 10000, rounded DOWN
//     (FR-COV-02, FR-COV-03).
//   - A position contributes 0 unless its LTV at the stress price is above its
//     LiquidationLTV. A liquidatable position contributes its restore-to-target
//     quantity (FR-LIQ-16) at the stress price and its DiscountCap, rounded UP; a
//     position underwater at the stress price (LTV >= 1) contributes its full
//     collateral (FR-COV-02, FR-COV-04).
//   - Coverage is never overstated: capacity rounds DOWN, each position's stress
//     quantity rounds UP, the stress price rounds DOWN and the ratio is floored
//     (FR-COV-03), so coverage_bp x StressSale <= Available x 10000 below MaxBP.
//   - Invalid inputs, including TargetBufferBP >= 10000 - DiscountCap, are
//     shared.ErrInvalidValue.
package coverage

import (
	"fmt"
	"math/big"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// MaxBP is the ceiling of every coverage value, 100x (FR-COV-01). It fits the
// uint32 stored on-chain.
const MaxBP = 1_000_000

// Position is one borrower position as the stress computation sees it.
type Position struct {
	// Collateral is the collateral quantity.
	Collateral shared.Quantity
	// Debt is the outstanding debt in USD.
	Debt shared.Money
	// LiquidationLTV is the market's liquidation threshold (lltvBoost on RefVenue,
	// the market LLTV on Morpho).
	LiquidationLTV shared.BasisPoints
	// DiscountCap is the market's discount cap used for the restore-to-target sale.
	DiscountCap shared.BasisPoints
}

// Input is everything Compute needs, gathered by the app layer.
type Input struct {
	// Reference is the latest reference price (PriceFeed.Latest).
	Reference shared.Price
	// StressDropBP is the stress drop, in [1, 9999] (coverage.stress_drop_bp).
	StressDropBP shared.BasisPoints
	// TargetBufferBP is the restore buffer (liquidation.target_buffer_bp, FR-LIQ-16).
	TargetBufferBP shared.BasisPoints
	// Available is the unreserved committed quantity (committed - reserved - consumed)
	// of the commitments active at the evaluation instant, rounded down.
	Available shared.Quantity
	// Positions are the asset's positions on every venue.
	Positions []Position
}

// Result is the outcome of Compute.
type Result struct {
	// CoverageBP is the coverage in basis points, at most MaxBP.
	CoverageBP int64
	// StressPrice is the stressed reference price, rounded down.
	StressPrice shared.Price
	// StressSale is the summed stress sale quantity, each position rounded up.
	StressSale shared.Quantity
	// Available echoes Input.Available.
	Available shared.Quantity
}

// Compute returns the coverage of in (FR-COV-01..03). It returns shared.ErrInvalidValue
// for invalid inputs.
func Compute(in Input) (Result, error) {
	if !in.Reference.IsValid() {
		return Result{}, fmt.Errorf("%w: reference price", shared.ErrInvalidValue)
	}
	if d := in.StressDropBP.Value(); d < 1 || d > shared.BasisPointsDenominator-1 {
		return Result{}, fmt.Errorf("%w: stress drop %d bp outside 1..9999", shared.ErrInvalidValue, d)
	}
	if !in.Available.IsValid() {
		return Result{}, fmt.Errorf("%w: available quantity", shared.ErrInvalidValue)
	}
	num := new(big.Int).Mul(in.Reference.Micros(), big.NewInt(in.StressDropBP.Complement().Value()))
	num.Quo(num, big.NewInt(shared.BasisPointsDenominator))
	stress, err := shared.NewPrice(num)
	if err != nil || !stress.IsValid() {
		return Result{}, fmt.Errorf("%w: stress price rounds to zero", shared.ErrInvalidValue)
	}
	sale := new(big.Int)
	for i, p := range in.Positions {
		q, err := StressQuantity(p, stress, in.TargetBufferBP)
		if err != nil {
			return Result{}, fmt.Errorf("position %d: %w", i, err)
		}
		sale.Add(sale, q.Units())
	}
	saleQ, err := shared.NewQuantity(sale)
	if err != nil {
		return Result{}, err
	}
	cov := int64(MaxBP)
	if sale.Sign() > 0 {
		r := new(big.Int).Mul(in.Available.Units(), big.NewInt(shared.BasisPointsDenominator))
		r.Quo(r, sale)
		if r.IsInt64() && r.Int64() < MaxBP {
			cov = r.Int64()
		}
	}
	return Result{CoverageBP: cov, StressPrice: stress, StressSale: saleQ, Available: in.Available}, nil
}

// StressQuantity returns one position's stress sale quantity at stressPrice,
// rounded UP (FR-COV-02, FR-COV-03): 0 when the position is not liquidatable at
// stressPrice, its full collateral when underwater, its restore-to-target quantity
// otherwise. It returns shared.ErrInvalidValue for invalid inputs.
func StressQuantity(p Position, stressPrice shared.Price, targetBufferBP shared.BasisPoints) (shared.Quantity, error) {
	if !p.Collateral.IsValid() || !p.Debt.IsValid() || p.Debt.Sign() < 0 || !stressPrice.IsValid() {
		return shared.Quantity{}, fmt.Errorf("%w: position or price", shared.ErrInvalidValue)
	}
	const den = shared.BasisPointsDenominator
	lltv, disc := p.LiquidationLTV.Value(), p.DiscountCap.Value()
	if lltv < 1 || lltv >= den {
		return shared.Quantity{}, fmt.Errorf("%w: liquidation LTV %d bp", shared.ErrInvalidValue, lltv)
	}
	target := lltv - targetBufferBP.Value()
	if target <= 0 || target >= den-disc {
		return shared.Quantity{}, fmt.Errorf("%w: target %d bp not in (0, %d)", shared.ErrInvalidValue, target, den-disc)
	}
	coll := p.Collateral.Units()
	sp := stressPrice.Micros()
	// Debt and collateral value on a common 1e-18 micro-USD scale.
	d := new(big.Int).Mul(p.Debt.Micros(), scale18)
	v := new(big.Int).Mul(coll, sp)
	bigDen := big.NewInt(den)
	if new(big.Int).Mul(d, bigDen).Cmp(new(big.Int).Mul(big.NewInt(lltv), v)) <= 0 {
		return shared.ZeroQuantity(), nil
	}
	if d.Cmp(v) >= 0 {
		return p.Collateral, nil
	}
	// qty = (1e4 D - T V) / ((1e4 - disc - T) sp), rounded up.
	num := new(big.Int).Mul(bigDen, d)
	num.Sub(num, new(big.Int).Mul(big.NewInt(target), v))
	q := ceilDiv(num, new(big.Int).Mul(big.NewInt(den-disc-target), sp))
	// Proceeds capped at the debt (D-28).
	if c := ceilDiv(new(big.Int).Mul(bigDen, d), new(big.Int).Mul(sp, big.NewInt(den-disc))); c.Cmp(q) < 0 {
		q = c
	}
	if coll.Cmp(q) < 0 {
		q = coll
	}
	return shared.NewQuantity(q)
}

var scale18 = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)

func ceilDiv(n, d *big.Int) *big.Int {
	q, r := new(big.Int).QuoRem(n, d, new(big.Int))
	if r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	return q
}
