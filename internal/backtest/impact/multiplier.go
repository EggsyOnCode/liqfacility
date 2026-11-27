package impact

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Multiplier scales a measured impact in permille (500 = 0.5x, 1000 = 1x,
// 2000 = 2x; D-33). The zero value is invalid.
type Multiplier struct{ permille int64 }

// MaxMultiplierPermille bounds a multiplier (100x).
const MaxMultiplierPermille int64 = 100_000

// NewMultiplier validates 0 < permille <= MaxMultiplierPermille, else ErrInvalidValue.
func NewMultiplier(permille int64) (Multiplier, error) {
	if permille <= 0 || permille > MaxMultiplierPermille {
		return Multiplier{}, fmt.Errorf("%w: multiplier %d permille out of range 1..%d", shared.ErrInvalidValue, permille, MaxMultiplierPermille)
	}
	return Multiplier{permille: permille}, nil
}

// Permille returns the multiplier in permille.
func (m Multiplier) Permille() int64 { return m.permille }

// String renders "0.5x", "1x", "2x", "1.5x", "0.25x" (trailing zeros trimmed).
func (m Multiplier) String() string {
	whole := m.permille / 1000
	frac := fmt.Sprintf("%03d", m.permille%1000)
	frac = strings.TrimRight(frac, "0")
	if frac == "" {
		return strconv.FormatInt(whole, 10) + "x"
	}
	return strconv.FormatInt(whole, 10) + "." + frac + "x"
}

// IsValid reports whether the multiplier was built by NewMultiplier.
func (m Multiplier) IsValid() bool { return m.permille > 0 && m.permille <= MaxMultiplierPermille }

// DefaultSweep is the 0.5x, 1x, 2x sweep of D-33, in that order.
func DefaultSweep() []Multiplier {
	return []Multiplier{{permille: 500}, {permille: 1000}, {permille: 2000}}
}

// SweepFromPermille builds a sweep from config.Backtest.ImpactSweepPermille.
// The list must be non-empty, every entry valid, and strictly ascending,
// otherwise ErrInvalidValue.
func SweepFromPermille(permille []int) ([]Multiplier, error) {
	if len(permille) == 0 {
		return nil, fmt.Errorf("%w: empty impact sweep", shared.ErrInvalidValue)
	}
	out := make([]Multiplier, 0, len(permille))
	for i, p := range permille {
		m, err := NewMultiplier(int64(p))
		if err != nil {
			return nil, err
		}
		if i > 0 && m.permille <= out[i-1].permille {
			return nil, fmt.Errorf("%w: impact sweep must be strictly ascending", shared.ErrInvalidValue)
		}
		out = append(out, m)
	}
	return out, nil
}
