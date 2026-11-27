package shared

import "fmt"

// MarketPhase is the reference-market state.
type MarketPhase string

// Market phases.
const (
	MarketPhaseOpen      MarketPhase = "open"
	MarketPhaseClosed    MarketPhase = "closed"
	MarketPhaseReopening MarketPhase = "reopening"
)

// IsValid reports whether p is a known phase.
func (p MarketPhase) IsValid() bool {
	switch p {
	case MarketPhaseOpen, MarketPhaseClosed, MarketPhaseReopening:
		return true
	}
	return false
}

// String returns the canonical string form.
func (p MarketPhase) String() string { return string(p) }

// ParseMarketPhase parses the canonical string form.
func ParseMarketPhase(s string) (MarketPhase, error) {
	p := MarketPhase(s)
	if !p.IsValid() {
		return "", fmt.Errorf("%w: market phase %q", ErrInvalidValue, s)
	}
	return p, nil
}
