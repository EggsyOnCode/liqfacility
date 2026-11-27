package liquidation

import "github.com/EggsyOnCode/liqfacility/internal/domain/shared"

// RestoreSizing carries the facts that size a fill to restore a position's
// health (D-95, FR-LIQ-16).
type RestoreSizing struct {
	// Collateral is the position's collateral quantity at fill time; must be positive.
	Collateral shared.Quantity
	// LLTVBP is the position's liquidation LTV in basis points (1..10000).
	LLTVBP int64
	// TargetBufferBP is liquidation.target_buffer_bp: the fill restores LTV to LLTVBP - TargetBufferBP.
	// Must satisfy 0 <= TargetBufferBP < LLTVBP.
	TargetBufferBP int64
	// UnderwaterLTVBP is liquidation.underwater_ltv_bp (D-27): at or above this LTV the position is underwater.
	UnderwaterLTVBP int64
}

// Restore is the sizing result.
type Restore struct {
	// Quantity is the collateral quantity to sell, at most the position's collateral.
	Quantity shared.Quantity
	// Full is true when the whole collateral is sold: the position is underwater,
	// restoring is impossible at the fill price, or restoring needs more than the collateral.
	Full bool
}

// RestoreQuantity returns the smallest quantity q, rounded up to the token unit,
// whose sale at fillPrice brings the position's LTV to the target
// T = LLTVBP - TargetBufferBP at the reference price (D-95, FR-LIQ-16):
//
//	(debt - q*fillPrice) / ((collateral - q) * reference) = T / 10000
//	q = (debt - T*collateral*reference) / (fillPrice - T*reference)
//
// in exact arithmetic. Rules, in this order: a position at or above
// UnderwaterLTVBP (debt*10000 >= collateral*reference*UnderwaterLTVBP) is a full
// sale; a position already at or below the target needs no sale (Quantity zero,
// Full false); a fillPrice at or below T*reference makes restoring impossible
// (full sale); a q above the collateral is a full sale. An invalid price,
// collateral or debt, a non-positive reference or fill price, or a sizing
// outside the ranges above is shared.ErrInvalidValue.
func RestoreQuantity(s RestoreSizing, debt shared.Money, reference, fillPrice shared.Price) (Restore, error) {
	panic("unimplemented")
}
