package shared

import (
	"fmt"
	"math/big"
)

// RoundingMode is an explicit rounding direction (D-13). RoundDown rounds
// toward negative infinity (floor); RoundUp rounds toward positive infinity
// (ceiling). The zero value is invalid: there is no implicit default.
type RoundingMode string

// Rounding modes.
const (
	RoundDown RoundingMode = "round_down"
	RoundUp   RoundingMode = "round_up"
)

// IsValid reports whether m is a known rounding mode.
func (m RoundingMode) IsValid() bool { return m == RoundDown || m == RoundUp }

// String returns the canonical string form.
func (m RoundingMode) String() string { return string(m) }

// ParseRoundingMode parses the canonical string form of a rounding mode.
func ParseRoundingMode(s string) (RoundingMode, error) {
	m := RoundingMode(s)
	if !m.IsValid() {
		return "", fmt.Errorf("%w: rounding mode %q", ErrInvalidValue, s)
	}
	return m, nil
}

func (m RoundingMode) check() error {
	if !m.IsValid() {
		return fmt.Errorf("%w: rounding mode %q", ErrInvalidValue, string(m))
	}
	return nil
}

// divRound returns num/den rounded per mode. den must be positive and mode
// valid. Inputs are not modified.
func divRound(num, den *big.Int, mode RoundingMode) *big.Int {
	q, r := new(big.Int).DivMod(num, den, new(big.Int)) // Euclidean: floor for den > 0
	if mode == RoundUp && r.Sign() != 0 {
		q.Add(q, big.NewInt(1))
	}
	return q
}

// maxDecimals bounds external decimal scales so exponentiation stays cheap.
const maxDecimals = 255

func pow10(n uint32) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// rescale converts units at `decimals` places to `target` places, rounding per mode.
func rescale(units *big.Int, decimals, target uint32, mode RoundingMode) (*big.Int, error) {
	if err := mode.check(); err != nil {
		return nil, err
	}
	if units == nil {
		return nil, fmt.Errorf("%w: nil amount", ErrInvalidValue)
	}
	if decimals > maxDecimals {
		return nil, fmt.Errorf("%w: decimals %d exceeds %d", ErrInvalidValue, decimals, maxDecimals)
	}
	num := new(big.Int).Mul(units, pow10(target))
	return divRound(num, pow10(decimals), mode), nil
}

// parseDecimal parses a strict decimal string (optional leading '-' if
// signed, digits, optional '.' with 1..scale digits) into an integer scaled
// by 10^scale. No rounding, exponent, whitespace or separators are accepted.
func parseDecimal(s string, scale uint32, signed bool) (*big.Int, error) {
	bad := func() (*big.Int, error) { return nil, fmt.Errorf("%w: malformed decimal %q", ErrInvalidValue, s) }
	neg := false
	if signed && len(s) > 0 && s[0] == '-' {
		neg = true
		s = s[1:]
	}
	intPart, frac := s, ""
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			intPart, frac = s[:i], s[i+1:]
			if frac == "" {
				return bad()
			}
			break
		}
	}
	if intPart == "" || uint32(len(frac)) > scale { //nolint:gosec // len bounded by string size, scale small
		return bad()
	}
	digits := intPart + frac
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return bad()
		}
	}
	v, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return bad()
	}
	v.Mul(v, pow10(scale-uint32(len(frac)))) //nolint:gosec // len(frac) <= scale
	if neg {
		v.Neg(v)
	}
	return v, nil
}

// formatDecimal renders v (scaled by 10^scale) with exactly scale fractional digits.
func formatDecimal(v *big.Int, scale uint32) string {
	if v == nil {
		return "<invalid>"
	}
	abs := new(big.Int).Abs(v)
	str := abs.String()
	for uint32(len(str)) <= scale { //nolint:gosec // len small
		str = "0" + str
	}
	cut := len(str) - int(scale)
	out := str[:cut] + "." + str[cut:]
	if v.Sign() < 0 {
		out = "-" + out
	}
	return out
}

func cloneOrNil(v *big.Int) *big.Int {
	if v == nil {
		return nil
	}
	return new(big.Int).Set(v)
}
