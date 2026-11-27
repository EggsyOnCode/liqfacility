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
	panic("unimplemented")
}

// StressQuantity returns one position's stress sale quantity at stressPrice,
// rounded UP (FR-COV-02, FR-COV-03): 0 when the position is not liquidatable at
// stressPrice, its full collateral when underwater, its restore-to-target quantity
// otherwise. It returns shared.ErrInvalidValue for invalid inputs.
func StressQuantity(p Position, stressPrice shared.Price, targetBufferBP shared.BasisPoints) (shared.Quantity, error) {
	panic("unimplemented")
}
