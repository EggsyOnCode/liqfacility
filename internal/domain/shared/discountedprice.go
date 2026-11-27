package shared

import (
	"fmt"
	"math/big"
)

// DiscountedPrice is reference x (10000 - discount) / 10000 rounded down. It
// keeps the reference and discount it was derived from. The zero value is invalid.
type DiscountedPrice struct {
	ref  Price
	disc BasisPoints
	out  Price
}

// NewDiscountedPrice derives the discounted price; the result must be > 0.
func NewDiscountedPrice(ref Price, discount BasisPoints) (DiscountedPrice, error) {
	if !ref.IsValid() {
		return DiscountedPrice{}, fmt.Errorf("%w: invalid reference price", ErrInvalidValue)
	}
	num := new(big.Int).Mul(ref.v, big.NewInt(discount.Complement().v))
	out, err := NewPrice(divRound(num, big.NewInt(BasisPointsDenominator), RoundDown))
	if err != nil {
		return DiscountedPrice{}, fmt.Errorf("%w: discounted price rounds to zero", ErrInvalidValue)
	}
	return DiscountedPrice{ref: ref, disc: discount, out: out}, nil
}

// Price returns the discounted price.
func (d DiscountedPrice) Price() Price { return d.out }

// Reference returns the reference price.
func (d DiscountedPrice) Reference() Price { return d.ref }

// Discount returns the discount in basis points.
func (d DiscountedPrice) Discount() BasisPoints { return d.disc }

// IsValid reports whether d was built by NewDiscountedPrice.
func (d DiscountedPrice) IsValid() bool { return d.out.IsValid() }

// Equal reports value equality.
func (d DiscountedPrice) Equal(o DiscountedPrice) bool {
	return d.ref.Equal(o.ref) && d.disc.Equal(o.disc) && d.out.Equal(o.out)
}
