package shared

import (
	"fmt"
	"math/big"
)

// QuantityDecimals is the fixed scale of Quantity.
const QuantityDecimals uint32 = 18

// Quantity is a token amount at 18 decimals, non-negative. Immutable. The Go
// zero value Quantity{} is INVALID (a nil big.Int, distinct from a zero
// quantity): IsZero is false for it, Add and Sub reject it and Cmp orders it
// below every valid value. Wherever an interface says a quantity is "zero"
// (Reserved, FilledQuantity, ...), the producer sets ZeroQuantity(), never the
// unset value (D-62).
type Quantity struct{ v *big.Int }

// ZeroQuantity returns a valid Quantity of exactly zero. Use it, not
// Quantity{}, for every quantity that is zero (D-62).
func ZeroQuantity() Quantity { return Quantity{v: new(big.Int)} }

// NewQuantity builds a Quantity from base units; units must be >= 0.
func NewQuantity(units *big.Int) (Quantity, error) {
	if units == nil || units.Sign() < 0 {
		return Quantity{}, fmt.Errorf("%w: quantity must be non-negative", ErrInvalidValue)
	}
	return Quantity{v: new(big.Int).Set(units)}, nil
}

// ParseQuantity parses an exact decimal with at most 18 fractional digits.
func ParseQuantity(s string) (Quantity, error) {
	v, err := parseDecimal(s, QuantityDecimals, false)
	if err != nil {
		return Quantity{}, err
	}
	return NewQuantity(v)
}

// QuantityFromDecimal converts an external decimal to a Quantity, rounding per mode (D-12).
func QuantityFromDecimal(units *big.Int, decimals uint32, mode RoundingMode) (Quantity, error) {
	v, err := rescale(units, decimals, QuantityDecimals, mode)
	if err != nil {
		return Quantity{}, err
	}
	return NewQuantity(v)
}

// Units returns a copy of the base-unit value.
func (q Quantity) Units() *big.Int { return cloneOrNil(q.v) }

// String renders the quantity with 18 decimals.
func (q Quantity) String() string { return formatDecimal(q.v, QuantityDecimals) }

// IsValid reports whether q was built by a constructor.
func (q Quantity) IsValid() bool { return q.v != nil && q.v.Sign() >= 0 }

// IsZero reports whether q is a valid zero quantity.
func (q Quantity) IsZero() bool { return q.IsValid() && q.v.Sign() == 0 }

// Equal reports value equality.
func (q Quantity) Equal(o Quantity) bool { return q.Cmp(o) == 0 }

// Cmp compares q with o, returning -1, 0 or +1.
func (q Quantity) Cmp(o Quantity) int { return cmpNil(q.v, o.v) }

// Add returns q + o.
func (q Quantity) Add(o Quantity) (Quantity, error) {
	if !q.IsValid() || !o.IsValid() {
		return Quantity{}, fmt.Errorf("%w: invalid quantity operand", ErrInvalidValue)
	}
	return Quantity{v: new(big.Int).Add(q.v, o.v)}, nil
}

// Sub returns q - o; the result must be non-negative.
func (q Quantity) Sub(o Quantity) (Quantity, error) {
	if !q.IsValid() || !o.IsValid() {
		return Quantity{}, fmt.Errorf("%w: invalid quantity operand", ErrInvalidValue)
	}
	d := new(big.Int).Sub(q.v, o.v)
	if d.Sign() < 0 {
		return Quantity{}, fmt.Errorf("%w: quantity subtraction would be negative", ErrInvalidValue)
	}
	return Quantity{v: d}, nil
}

// ScaleBP returns q x bp / 10000 rounded per mode.
func (q Quantity) ScaleBP(bp BasisPoints, mode RoundingMode) (Quantity, error) {
	if err := mode.check(); err != nil {
		return Quantity{}, err
	}
	if !q.IsValid() {
		return Quantity{}, fmt.Errorf("%w: invalid quantity operand", ErrInvalidValue)
	}
	num := new(big.Int).Mul(q.v, big.NewInt(bp.v))
	return Quantity{v: divRound(num, big.NewInt(BasisPointsDenominator), mode)}, nil
}
