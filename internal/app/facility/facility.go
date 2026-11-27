// Package facility assembles the application services of the facility from the
// driven ports: it builds the Capacity, Liquidation, Auction, Escrow and
// Scheduler use cases of the sub-packages and the cross-context event handlers
// of SRS 3.4 and 6.3 rule 2 into one value that the composition root and the
// tests use. Contexts never call each other directly; they react to the events
// that the UnitOfWork publishes after commit, and Handle is the single
// subscriber that fans each event out to the contexts in a fixed order (NFR-02).
package facility

import (
	"context"
	"errors"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// ErrUnimplemented is returned by every use case until the lane implements it.
var ErrUnimplemented = errors.New("facility: unimplemented")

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
}

// Facility is the assembled application layer.
type Facility struct {
	// Capacity is the CapacityService.
	Capacity app.CapacityService
	// Liquidation is the LiquidationService.
	Liquidation app.LiquidationService
	// Auction is the AuctionService.
	Auction app.AuctionService
	// Escrow is the EscrowService.
	Escrow app.EscrowService
	// Scheduler is the Scheduler.
	Scheduler app.Scheduler
	// Settlement is the SettlementDriver implemented by Liquidation (D-61).
	Settlement app.SettlementDriver
}

// New assembles the facility. It validates cfg and the deps and returns an error
// wrapping shared.ErrInvalidValue when one is missing or non-positive.
func New(_ Deps, _ Config) (*Facility, error) {
	u := unimplemented{}
	return &Facility{Capacity: u, Liquidation: u, Auction: u, Escrow: u, Scheduler: u, Settlement: u}, nil
}

// Handle is the single event subscriber: wire it with bus.Subscribe so that every
// event published after a commit reaches the contexts that consume it. It returns
// an error only for infrastructure failures; an event no context consumes is not
// an error.
func (f *Facility) Handle(_ context.Context, _ events.DomainEvent) error {
	return ErrUnimplemented
}
