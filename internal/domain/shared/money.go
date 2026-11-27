package shared

import (
	"fmt"
	"math/big"
)

// MoneyDecimals is the fixed scale of Money (USD).
const MoneyDecimals uint32 = 6

// Money is a signed USD amount at 6 decimals. Immutable. The Go zero value
// Money{} is INVALID (a nil big.Int, distinct from a zero amount): Add and Sub
// reject it, Sign reports 0, and Cmp orders it below every valid value. Wherever
// an interface says an amount is "zero" (Shortfall, BadDebt, Amount, ...), the
// producer sets ZeroMoney(), never the unset value (D-62).
type Money struct{ v *big.Int }

// ZeroMoney returns a valid Money of exactly zero. Use it, not Money{}, for
// every amount that is zero (D-62).
func ZeroMoney() Money { return Money{v: new(big.Int)} }

// NewMoney builds Money from micro-dollars.
func NewMoney(micros *big.Int) (Money, error) {
	if micros == nil {
		return Money{}, fmt.Errorf("%w: nil money", ErrInvalidValue)
	}
	return Money{v: new(big.Int).Set(micros)}, nil
}

// ParseMoney parses an exact signed decimal with at most 6 fractional digits.
func ParseMoney(s string) (Money, error) {
	v, err := parseDecimal(s, MoneyDecimals, true)
	if err != nil {
		return Money{}, err
	}
	return NewMoney(v)
}

// MoneyFromDecimal converts an external decimal to Money, rounding per mode (D-12).
func MoneyFromDecimal(units *big.Int, decimals uint32, mode RoundingMode) (Money, error) {
	v, err := rescale(units, decimals, MoneyDecimals, mode)
	if err != nil {
		return Money{}, err
	}
	return NewMoney(v)
}

// Micros returns a copy of the micro-dollar value.
func (m Money) Micros() *big.Int { return cloneOrNil(m.v) }

// String renders the amount with 6 decimals.
func (m Money) String() string { return formatDecimal(m.v, MoneyDecimals) }

// IsValid reports whether m was built by a constructor.
func (m Money) IsValid() bool { return m.v != nil }

// IsZero reports whether m is a valid zero amount; false for the invalid value.
func (m Money) IsZero() bool { return m.v != nil && m.v.Sign() == 0 }

// Sign returns -1, 0 or +1 (0 for an invalid value).
func (m Money) Sign() int {
	if m.v == nil {
		return 0
	}
	return m.v.Sign()
}

// Equal reports value equality.
func (m Money) Equal(o Money) bool { return m.Cmp(o) == 0 }

// Cmp compares m with o, returning -1, 0 or +1.
func (m Money) Cmp(o Money) int { return cmpNil(m.v, o.v) }

// Add returns m + o.
func (m Money) Add(o Money) (Money, error) {
	if !m.IsValid() || !o.IsValid() {
		return Money{}, fmt.Errorf("%w: invalid money operand", ErrInvalidValue)
	}
	return Money{v: new(big.Int).Add(m.v, o.v)}, nil
}

// Sub returns m - o.
func (m Money) Sub(o Money) (Money, error) {
	if !m.IsValid() || !o.IsValid() {
		return Money{}, fmt.Errorf("%w: invalid money operand", ErrInvalidValue)
	}
	return Money{v: new(big.Int).Sub(m.v, o.v)}, nil
}

// Neg returns -m.
func (m Money) Neg() (Money, error) {
	if !m.IsValid() {
		return Money{}, fmt.Errorf("%w: invalid money operand", ErrInvalidValue)
	}
	return Money{v: new(big.Int).Neg(m.v)}, nil
}

// ScaleBP returns m x bp / 10000 rounded per mode.
func (m Money) ScaleBP(bp BasisPoints, mode RoundingMode) (Money, error) {
	if err := mode.check(); err != nil {
		return Money{}, err
	}
	if !m.IsValid() {
		return Money{}, fmt.Errorf("%w: invalid money operand", ErrInvalidValue)
	}
	num := new(big.Int).Mul(m.v, big.NewInt(bp.v))
	return Money{v: divRound(num, big.NewInt(BasisPointsDenominator), mode)}, nil
}

// Notional returns quantity x price as Money (6dp), rounded per mode.
func Notional(q Quantity, p Price, mode RoundingMode) (Money, error) {
	if err := mode.check(); err != nil {
		return Money{}, err
	}
	if !q.IsValid() || !p.IsValid() {
		return Money{}, fmt.Errorf("%w: invalid notional operand", ErrInvalidValue)
	}
	num := new(big.Int).Mul(q.v, p.v)
	return Money{v: divRound(num, pow10(QuantityDecimals), mode)}, nil
}

// QuantityForMoney returns money / price as a Quantity (18dp), rounded per
// mode. Money must be non-negative.
func QuantityForMoney(m Money, p Price, mode RoundingMode) (Quantity, error) {
	if err := mode.check(); err != nil {
		return Quantity{}, err
	}
	if !m.IsValid() || !p.IsValid() {
		return Quantity{}, fmt.Errorf("%w: invalid operand", ErrInvalidValue)
	}
	if m.v.Sign() < 0 {
		return Quantity{}, fmt.Errorf("%w: money must be non-negative", ErrInvalidValue)
	}
	num := new(big.Int).Mul(m.v, pow10(QuantityDecimals))
	return Quantity{v: divRound(num, p.v, mode)}, nil
}
