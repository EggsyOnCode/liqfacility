package kit

import (
	"fmt"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Config holds the typed tunables the application layer needs. cmd maps
// internal/config.Config onto it; app never imports config.
type Config struct {
	// Location is the market time zone (America/New_York), injected into the schedule (D-06).
	Location *time.Location
	// ReservationTTL is the lifetime of a Held reservation (FR-COM-07).
	ReservationTTL time.Duration
	// MaxWindow is the maximum capacity window length (FR-COM-02).
	MaxWindow time.Duration
	// LeadTime is the minimum time between posting and window start (FR-COM-02).
	LeadTime time.Duration
	// StressMarginBP is the stress margin added to the reference price in I3 (D-16).
	StressMarginBP int
	// StressMarginBPByAsset overrides StressMarginBP per asset symbol.
	StressMarginBPByAsset map[string]int
	// StalenessLimit is the maximum age of a reference price (FR-LIQ-05, D-16).
	StalenessLimit time.Duration
	// EligibilitySlot is the queue slot of the FR-LIQ-07 tiebreak.
	EligibilitySlot time.Duration
	// ShortfallTiebreak enables the FR-LIQ-07 tiebreak.
	ShortfallTiebreak bool
	// TargetBufferBP is liquidation.target_buffer_bp (D-95, FR-LIQ-16): a fill restores the position to
	// LTV (LLTV - TargetBufferBP). The zero value is a zero buffer (restore to the LLTV).
	TargetBufferBP int
	// UnderwaterLTVBP is liquidation.underwater_ltv_bp (D-27, D-95): at or above this LTV a fill sells everything.
	// The zero value disables restore sizing (legacy D-28 sizing only).
	UnderwaterLTVBP int
	// DefaultDiscountCapBP is the market discount cap when the venue has no entry (FR-LIQ-14).
	DefaultDiscountCapBP int
	// DiscountCapBPByMarket maps a venue ID to its discount cap (FR-LIQ-14).
	DiscountCapBPByMarket map[string]int
	// AuctionDuration is the bid collection period and the Reopening phase length (FR-AUC-02, D-07).
	AuctionDuration time.Duration
	// IndicativeInterval is the indicative publication interval (FR-AUC-02, D-66).
	IndicativeInterval time.Duration
	// SettlementMaxRetries is N of FR-LIQ-13: a leg makes at most 1 + N attempts (D-61).
	SettlementMaxRetries int
	// SettlementRetryBackoff is the delay between settlement attempts (D-61).
	SettlementRetryBackoff time.Duration
	// PhaseValidUntilMargin is added to the next transition instant to form the
	// PhaseOracle validUntil, and is the lifetime of a queue mark (D-25, D-65).
	PhaseValidUntilMargin time.Duration
	// MaxConflictRetries is the number of retries of a use case after ErrConflict (NFR-04).
	MaxConflictRetries int
	// ReconciliationInterval is the interval of the reconciliation job (D-58).
	ReconciliationInterval time.Duration
	// CoverageStressDropBP is coverage.stress_drop_bp (FR-COV-02, FR-COV-11): in [1, 9999] when coverage is on.
	CoverageStressDropBP int
	// CoveragePublishInterval is coverage.publish_interval (FR-COV-05). The zero value switches coverage
	// publication off (no trigger publishes); a negative value is invalid.
	CoveragePublishInterval time.Duration
	// CoverageValidUntilMargin is coverage.valid_until_margin (FR-COV-06): positive when coverage is on.
	CoverageValidUntilMargin time.Duration
	// CoverageVenues are the venues whose positions (VenueGateway.Positions) count toward every asset's stress
	// sale, in the order given (FR-COV-01, D-107 e).
	CoverageVenues []shared.VenueID
	// LiquidationLTVBPByMarket maps a venue ID to the market's liquidation threshold in basis points (lltvBoost on
	// RefVenue). When present it overrides PositionView.LiquidationThreshold for that venue's positions, and
	// validation checks the market's discount cap against it (D-106).
	LiquidationLTVBPByMarket map[string]int
}

// Deps are the driven ports the facility is built from.
type Deps struct {
	// UoW runs the use cases' transactions and publishes the outbox after commit.
	UoW ports.UnitOfWork
	// Settlement moves money and tokens.
	Settlement ports.Settlement
	// Venue is the venue gateway: phase publishing, queue marks, positions, notifications.
	Venue ports.VenueGateway
	// Prices is the reference price feed.
	Prices ports.PriceFeed
	// Calendar is the market calendar.
	Calendar ports.MarketCalendar
	// Halts is the halt feed.
	Halts ports.HaltFeed
	// Assets is the asset universe.
	Assets ports.AssetUniverse
	// Clock is the only source of time.
	Clock ports.Clock
	// IDs issues identifiers (requests, commitments, bids, auctions, fills, reservations, events).
	IDs ports.IDGenerator
	// Sequences issues the global request sequence.
	Sequences ports.SequenceSource
	// CoverageObserver receives coverage outcomes for metrics (FR-COV-12); optional.
	CoverageObserver CoverageObserver
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", shared.ErrInvalidValue, fmt.Sprintf(format, args...))
}

// Validate returns an error wrapping shared.ErrInvalidValue when a tunable is
// missing or out of range.
func (c Config) Validate() error {
	positive := []struct {
		name string
		d    time.Duration
	}{
		{"reservation ttl", c.ReservationTTL}, {"max window", c.MaxWindow}, {"staleness limit", c.StalenessLimit},
		{"auction duration", c.AuctionDuration}, {"indicative interval", c.IndicativeInterval},
		{"phase valid-until margin", c.PhaseValidUntilMargin}, {"reconciliation interval", c.ReconciliationInterval},
	}
	for _, p := range positive {
		if p.d <= 0 {
			return invalid("%s must be positive", p.name)
		}
	}
	switch {
	case c.Location == nil:
		return invalid("a time zone is required")
	case c.LeadTime < 0 || c.SettlementRetryBackoff < 0:
		return invalid("lead time and settlement backoff must not be negative")
	case c.MaxConflictRetries < 0 || c.SettlementMaxRetries < 0:
		return invalid("retry counts must not be negative")
	case c.StressMarginBP < 0 || c.DefaultDiscountCapBP < 0:
		return invalid("basis point settings must not be negative")
	case c.ShortfallTiebreak && c.EligibilitySlot <= 0:
		return invalid("the shortfall tiebreak needs a positive eligibility slot")
	}
	if err := c.validateCoverage(); err != nil {
		return err
	}
	return c.validateCaps()
}

// validateCoverage checks the coverage tunables (FR-COV-11); a zero publish interval switches coverage off and
// the other keys are then not looked at.
func (c Config) validateCoverage() error {
	switch {
	case c.CoveragePublishInterval < 0:
		return invalid("coverage publish interval must not be negative")
	case c.CoveragePublishInterval == 0:
		return nil
	case c.CoverageStressDropBP < 1 || c.CoverageStressDropBP > 9999:
		return invalid("coverage stress drop %d bp is outside [1, 9999]", c.CoverageStressDropBP)
	case c.CoverageValidUntilMargin <= 0:
		return invalid("coverage valid-until margin must be positive")
	}
	return nil
}

// validateCaps applies D-106 to every market whose liquidation threshold is configured: its discount cap d must
// leave the restore target T = LLTV - buffer below 1 - d, that is d < 10000 - T.
func (c Config) validateCaps() error {
	markets := make([]string, 0, len(c.LiquidationLTVBPByMarket))
	for m := range c.LiquidationLTVBPByMarket {
		markets = append(markets, m)
	}
	sort.Strings(markets)
	for _, m := range markets {
		limit := c.DefaultDiscountCapBP
		if v, ok := c.DiscountCapBPByMarket[m]; ok {
			limit = v
		}
		if bound := 10000 - (c.LiquidationLTVBPByMarket[m] - c.TargetBufferBP); limit >= bound {
			return invalid("market %s: the discount cap %d bp must be below %d bp (10000 - (LLTV - target buffer), D-106)", m, limit, bound)
		}
	}
	return nil
}

// Validate returns an error wrapping shared.ErrInvalidValue when a port is missing.
func (d Deps) Validate() error {
	missing := []struct {
		name   string
		absent bool
	}{
		{"unit of work", d.UoW == nil}, {"settlement", d.Settlement == nil}, {"venue gateway", d.Venue == nil},
		{"price feed", d.Prices == nil}, {"calendar", d.Calendar == nil}, {"halt feed", d.Halts == nil},
		{"asset universe", d.Assets == nil}, {"clock", d.Clock == nil}, {"id generator", d.IDs == nil},
		{"sequence source", d.Sequences == nil},
	}
	for _, m := range missing {
		if m.absent {
			return invalid("%s is required", m.name)
		}
	}
	return nil
}
