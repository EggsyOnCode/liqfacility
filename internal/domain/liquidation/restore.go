package liquidation

import (
	"fmt"
	"math/big"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

var (
	bpDen    = big.NewInt(shared.BasisPointsDenominator)
	tokenE18 = new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shared.QuantityDecimals)), nil)
)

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
	if err := s.validate(debt, reference, fillPrice); err != nil {
		return Restore{}, err
	}
	c, d, r, f := s.Collateral.Units(), debt.Micros(), reference.Micros(), fillPrice.Micros()
	// scaled is debt*10000*10^18, comparable with units*priceMicros*bp (the collateral value in the same scale).
	scaled := new(big.Int).Mul(d, new(big.Int).Mul(bpDen, tokenE18))
	value := new(big.Int).Mul(c, r)
	target := big.NewInt(s.LLTVBP - s.TargetBufferBP)
	switch {
	case scaled.Cmp(new(big.Int).Mul(value, big.NewInt(s.UnderwaterLTVBP))) >= 0:
		return Restore{Quantity: s.Collateral, Full: true}, nil
	case scaled.Cmp(new(big.Int).Mul(value, target)) <= 0:
		return Restore{Quantity: shared.ZeroQuantity()}, nil
	}
	denom := new(big.Int).Sub(new(big.Int).Mul(bpDen, f), new(big.Int).Mul(target, r))
	if denom.Sign() <= 0 {
		return Restore{Quantity: s.Collateral, Full: true}, nil
	}
	num := new(big.Int).Sub(scaled, new(big.Int).Mul(target, value))
	q, rem := new(big.Int).QuoRem(num, denom, new(big.Int))
	if rem.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	if q.Cmp(c) > 0 {
		return Restore{Quantity: s.Collateral, Full: true}, nil
	}
	qty, err := shared.NewQuantity(q)
	if err != nil {
		return Restore{}, err
	}
	return Restore{Quantity: qty}, nil
}

func (s RestoreSizing) validate(debt shared.Money, reference, fillPrice shared.Price) error {
	switch {
	case !reference.IsValid() || !fillPrice.IsValid():
		return fmt.Errorf("%w: restore sizing needs positive reference and fill prices", shared.ErrInvalidValue)
	case !s.Collateral.IsValid() || s.Collateral.IsZero():
		return fmt.Errorf("%w: restore sizing needs a positive collateral", shared.ErrInvalidValue)
	case !debt.IsValid() || debt.Sign() <= 0:
		return fmt.Errorf("%w: restore sizing needs a positive debt", shared.ErrInvalidValue)
	case s.LLTVBP < 1 || s.LLTVBP > shared.BasisPointsDenominator:
		return fmt.Errorf("%w: LLTV %d outside 1..10000", shared.ErrInvalidValue, s.LLTVBP)
	case s.TargetBufferBP < 0 || s.TargetBufferBP >= s.LLTVBP:
		return fmt.Errorf("%w: target buffer %d outside 0..LLTV-1", shared.ErrInvalidValue, s.TargetBufferBP)
	case s.UnderwaterLTVBP < 1:
		return fmt.Errorf("%w: underwater line %d must be positive", shared.ErrInvalidValue, s.UnderwaterLTVBP)
	}
	return nil
}
