package shared

import (
	"fmt"
	"math/big"
)

// PriceDecimals is the fixed scale of Price (USD per token).
const PriceDecimals uint32 = 6

// Price is USD per token at 6 decimals, strictly positive. Immutable; the
// zero value is invalid.
type Price struct{ v *big.Int }

// NewPrice builds a Price from micro-dollars; micros must be > 0.
func NewPrice(micros *big.Int) (Price, error) {
	if micros == nil || micros.Sign() <= 0 {
		return Price{}, fmt.Errorf("%w: price must be positive", ErrInvalidValue)
	}
	return Price{v: new(big.Int).Set(micros)}, nil
}

// ParsePrice parses an exact decimal with at most 6 fractional digits.
func ParsePrice(s string) (Price, error) {
	v, err := parseDecimal(s, PriceDecimals, false)
	if err != nil {
		return Price{}, err
	}
	return NewPrice(v)
}

// PriceFromDecimal converts an external decimal (units at `decimals` places)
// to a Price, rounding per mode (D-12). The result must be > 0.
func PriceFromDecimal(units *big.Int, decimals uint32, mode RoundingMode) (Price, error) {
	v, err := rescale(units, decimals, PriceDecimals, mode)
	if err != nil {
		return Price{}, err
	}
	return NewPrice(v)
}

// Micros returns a copy of the micro-dollar value.
func (p Price) Micros() *big.Int { return cloneOrNil(p.v) }

// String renders the price with 6 decimals.
func (p Price) String() string { return formatDecimal(p.v, PriceDecimals) }

// IsValid reports whether p was built by a constructor.
func (p Price) IsValid() bool { return p.v != nil && p.v.Sign() > 0 }

// Equal reports value equality.
func (p Price) Equal(o Price) bool { return p.Cmp(o) == 0 }

// Cmp compares p with o, returning -1, 0 or +1.
func (p Price) Cmp(o Price) int {
	if p.v == nil || o.v == nil {
		return cmpNil(p.v, o.v)
	}
	return p.v.Cmp(o.v)
}

// cmpNil orders nil (invalid) below any value.
func cmpNil(a, b *big.Int) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return a.Cmp(b)
}
