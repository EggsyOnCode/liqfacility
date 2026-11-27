package shared

import (
	"fmt"
	"math"
)

// Sequence is a strictly monotonic uint64 counter; 0 is invalid so the first
// issued value is 1.
type Sequence struct{ v uint64 }

// NewSequence validates v > 0.
func NewSequence(v uint64) (Sequence, error) {
	if v == 0 {
		return Sequence{}, fmt.Errorf("%w: sequence must be positive", ErrInvalidValue)
	}
	return Sequence{v: v}, nil
}

// Value returns the counter value.
func (s Sequence) Value() uint64 { return s.v }

// IsValid reports whether s is non-zero.
func (s Sequence) IsValid() bool { return s.v != 0 }

// Next returns s + 1, refusing invalid input and wraparound.
func (s Sequence) Next() (Sequence, error) {
	if s.v == 0 || s.v == math.MaxUint64 {
		return Sequence{}, fmt.Errorf("%w: sequence cannot advance from %d", ErrInvalidValue, s.v)
	}
	return Sequence{v: s.v + 1}, nil
}

// Cmp compares s with o, returning -1, 0 or +1.
func (s Sequence) Cmp(o Sequence) int {
	switch {
	case s.v < o.v:
		return -1
	case s.v > o.v:
		return 1
	}
	return 0
}

// Equal reports value equality.
func (s Sequence) Equal(o Sequence) bool { return s.v == o.v }
