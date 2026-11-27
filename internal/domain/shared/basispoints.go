package shared

import "fmt"

// BasisPointsDenominator is 100% in basis points.
const BasisPointsDenominator int64 = 10_000

// BasisPoints is an integer in 0..10000.
type BasisPoints struct{ v int64 }

// NewBasisPoints validates v is within 0..10000.
func NewBasisPoints(v int64) (BasisPoints, error) {
	if v < 0 || v > BasisPointsDenominator {
		return BasisPoints{}, fmt.Errorf("%w: basis points %d out of range 0..%d", ErrInvalidValue, v, BasisPointsDenominator)
	}
	return BasisPoints{v: v}, nil
}

// Value returns the integer basis-point count.
func (b BasisPoints) Value() int64 { return b.v }

// Complement returns 10000 - b.
func (b BasisPoints) Complement() BasisPoints { return BasisPoints{v: BasisPointsDenominator - b.v} }

// Equal reports value equality.
func (b BasisPoints) Equal(o BasisPoints) bool { return b.v == o.v }

// Cmp compares b with o, returning -1, 0 or +1.
func (b BasisPoints) Cmp(o BasisPoints) int {
	switch {
	case b.v < o.v:
		return -1
	case b.v > o.v:
		return 1
	}
	return 0
}
