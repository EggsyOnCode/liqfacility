package auction

import (
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// This file declares the exported API of the ReopeningAuction aggregate that the
// L5 tests specify (SRS 3.2, 5.2, FR-AUC-01..08). Bodies delegate to auction.go, bid.go and clearing.go.
//
// Conventions common to all behaviour methods (as for capacity.Book):
//   - The caller passes `now` (the injected Clock); the aggregate never reads
//     the wall clock.
//   - A behaviour method returns the events it raised, in a deterministic
//     order, and nil events with a non-nil error when it fails. A failed call
//     leaves the aggregate unchanged.
//   - Every event has AggregateID == the auction ID, OccurredAt == now (UTC) and
//     a non-empty EventID, unique within the auction and derived
//     deterministically from its history (same calls, same IDs).
//   - Errors wrap the shared sentinels (errors.Is).
//   - Lifecycle: New gives Scheduled; Open gives Collecting; Clear gives Cleared.

// Config holds the auction tunables.
type Config struct {
	// Duration is the collection period (FR-AUC-02, D-07): CollectUntil is the
	// open instant plus Duration. Must be positive.
	Duration time.Duration
	// IndicativeInterval is the spacing of the indicative boundaries (FR-AUC-02,
	// D-66d). Must be positive.
	IndicativeInterval time.Duration
}

// QueuedOrder is one entry of the queue snapshot handed to Open: a queued
// liquidation request with the maximum discount its venue accepts (FR-AUC-03).
type QueuedOrder struct {
	// RequestID is the queued liquidation request.
	RequestID shared.RequestID
	// Quantity is the quantity to sell; positive.
	Quantity shared.Quantity
	// MaxDiscount is the request's maximum acceptable discount.
	MaxDiscount shared.BasisPoints
}

// BidSpec is the input of PlaceBid (FR-AUC-04).
type BidSpec struct {
	// ID identifies the bid; unique within the auction.
	ID shared.BidID
	// Provider is the bidder (a provider or a registered liquidator, D-19). That
	// the provider is registered is checked by the use case, not the aggregate.
	Provider shared.ProviderID
	// LimitPrice is the highest price per token the bidder will pay.
	LimitPrice shared.Price
	// Quantity is the quantity bid for; positive.
	Quantity shared.Quantity
}

// BidView is a read-only snapshot of an accepted bid.
type BidView struct {
	ID         shared.BidID
	Provider   shared.ProviderID
	LimitPrice shared.Price
	Quantity   shared.Quantity
	// PlacedAt is the instant PlaceBid accepted the bid (time priority).
	PlacedAt time.Time
}

// Indicative is the indicative clearing price and volume computed on read
// (FR-AUC-02, D-66d).
type Indicative struct {
	// HasIndicative is false when no price would clear; then Price is the
	// invalid zero Price and Volume is shared.ZeroQuantity() (D-62).
	HasIndicative bool
	// Price is the price that would clear with the bids placed at or before PublishedAt.
	Price shared.Price
	// Volume is the quantity that would execute at Price.
	Volume shared.Quantity
	// PublishedAt is the latest indicative boundary (open plus a whole number of
	// IndicativeIntervals) at or before the instant asked for.
	PublishedAt time.Time
}

// New builds a Scheduled auction (one per asset per reopening event). The ID and
// asset must be valid and both config durations positive; otherwise the error
// wraps shared.ErrInvalidValue.
func New(id shared.AuctionID, asset shared.AssetID, cfg Config) (*Auction, error) {
	return newAuction(id, asset, cfg)
}

// Open moves Scheduled to Collecting at `now` with the queue snapshot (FR-AUC-01,
// FR-AUC-03). Each sell order's floor is ref x (10 000 - MaxDiscount) / 10 000
// rounded up (shared.RoundUp, D-13). It raises one AuctionOpened (Orders in the
// given queue order, CollectUntil = now + Duration). Errors: not Scheduled ->
// ErrInvalidTransition; an invalid ref, an empty queue, a non-positive quantity,
// an invalid request ID or a floor that would be zero (MaxDiscount of 10 000) ->
// ErrInvalidValue; a repeated request ID -> ErrConflict.
func (a *Auction) Open(now time.Time, ref shared.Price, queue []QueuedOrder) ([]events.Event, error) {
	return a.open(now, ref, queue)
}

// PlaceBid accepts a bid while Collecting and before CollectUntil (FR-AUC-04).
// freeEscrow is the bidder's free escrow as the use case read it: the bid must be
// fully backed, i.e. freeEscrow >= shared.Notional(Quantity, LimitPrice, RoundUp),
// else ErrInsufficientEscrow. It raises one BidPlaced. Errors: not Collecting or
// now >= CollectUntil -> ErrInvalidTransition; an invalid ID, provider, price,
// freeEscrow, or a zero quantity -> ErrInvalidValue; a repeated bid ID -> ErrConflict.
func (a *Auction) PlaceBid(spec BidSpec, freeEscrow shared.Money, now time.Time) ([]events.Event, error) {
	return a.placeBid(spec, freeEscrow, now)
}

// Withdraw removes the request's sell order from a Collecting auction because the
// request was cured or cancelled (FR-AUC-03, D-14, D-56). It raises one
// AuctionOrderWithdrawn. Errors: not Collecting (including Cleared, D-68) ->
// ErrInvalidTransition; an invalid reason -> ErrInvalidValue; a request with no
// order in the sell side (unknown or already withdrawn) -> ErrNotFound.
func (a *Auction) Withdraw(req shared.RequestID, reason events.WithdrawReason, now time.Time) ([]events.Event, error) {
	return a.withdraw(req, reason, now)
}

// Clear moves Collecting to Cleared at or after CollectUntil (FR-AUC-05..08). It
// raises exactly one AuctionCleared, with or without fills. Errors: not
// Collecting -> ErrInvalidTransition; now < CollectUntil -> ErrInvalidTransition.
func (a *Auction) Clear(now time.Time) ([]events.Event, error) {
	return a.clear(now)
}

// Indicative computes, without changing the aggregate, the price and volume that
// would clear with the bids placed at or before the latest indicative boundary at
// or before `now` (D-66d). Errors: not Collecting -> ErrInvalidTransition; now
// before the open instant -> ErrInvalidValue.
func (a *Auction) Indicative(now time.Time) (Indicative, error) {
	return a.indicative(now)
}

// ID returns the auction ID.
func (a *Auction) ID() shared.AuctionID { return a.id }

// Asset returns the auctioned asset.
func (a *Auction) Asset() shared.AssetID { return a.asset }

// State returns the lifecycle state.
func (a *Auction) State() shared.AuctionState { return a.state }

// ReferencePrice returns the reference price at open; the invalid zero Price while Scheduled.
func (a *Auction) ReferencePrice() shared.Price { return a.ref }

// CollectUntil returns the bid cutoff; the zero time while Scheduled.
func (a *Auction) CollectUntil() time.Time { return a.until }

// Orders returns the current sell side in queue order (withdrawn orders removed,
// quantities and floors as in the snapshot); a fresh slice on every call.
func (a *Auction) Orders() []events.SellOrder { return a.orderViews() }

// Bids returns the accepted bids in arrival order; a fresh slice on every call.
func (a *Auction) Bids() []BidView { return a.bidViews() }

// Clone returns an independent deep copy (repositories hand out copies on Load).
func (a *Auction) Clone() *Auction { return a.clone() }
