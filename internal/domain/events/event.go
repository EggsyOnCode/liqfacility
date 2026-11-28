package events

import (
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// DomainEvent is a past-tense fact raised by an aggregate. Events carry an
// event ID, the ID of the aggregate that raised them, the UTC instant they
// occurred (taken from the injected Clock, never from time.Now) and a typed
// payload. They are collected by the aggregate's behaviour methods and
// dispatched after the aggregate is persisted (outbox pattern), never from
// inside a domain method.
type DomainEvent interface {
	// EventID is the unique identifier of this event occurrence.
	EventID() string
	// AggregateID identifies the aggregate root that raised the event: the asset
	// for a CapacityBook, LiquidationQueue and Market phase, the request ID for a
	// LiquidationRequest, the auction ID for a ReopeningAuction, the provider ID
	// for a ProviderAccount.
	AggregateID() string
	// OccurredAt is the UTC instant at which the fact became true.
	OccurredAt() time.Time
	// Name is the stable event name, one of the Name constants.
	Name() string
}

// Event is the name used by the aggregate code convention of SRS 6.4
// (`[]events.Event`); it is an alias of DomainEvent.
type Event = DomainEvent

// Meta is the envelope common to every event: event ID, aggregate ID and
// occurrence time. Every event struct embeds it, which gives the event its
// EventID, AggregateID and OccurredAt methods. The zero Meta is invalid.
type Meta struct {
	eventID     string
	aggregateID string
	occurredAt  time.Time
}

// NewMeta builds the envelope of an event. Both IDs must be non-empty and the
// instant non-zero; it is stored in UTC.
func NewMeta(eventID, aggregateID string, occurredAt time.Time) (Meta, error) {
	if eventID == "" || aggregateID == "" || occurredAt.IsZero() {
		return Meta{}, fmt.Errorf("%w: event meta needs event id, aggregate id and time", shared.ErrInvalidValue)
	}
	return Meta{eventID: eventID, aggregateID: aggregateID, occurredAt: occurredAt.UTC()}, nil
}

// EventID returns the unique event identifier.
func (m Meta) EventID() string { return m.eventID }

// AggregateID returns the ID of the aggregate that raised the event.
func (m Meta) AggregateID() string { return m.aggregateID }

// OccurredAt returns the UTC instant at which the event occurred.
func (m Meta) OccurredAt() time.Time { return m.occurredAt }

// IsValid reports whether m was built by NewMeta.
func (m Meta) IsValid() bool {
	return m.eventID != "" && m.aggregateID != "" && !m.occurredAt.IsZero()
}

// Event names, as returned by DomainEvent.Name. They are the type names.
const (
	NameMarketPhaseChanged         = "MarketPhaseChanged"
	NameProviderRegistered         = "ProviderRegistered"
	NameEscrowDeposited            = "EscrowDeposited"
	NameEscrowWithdrawn            = "EscrowWithdrawn"
	NameEscrowLocked               = "EscrowLocked"
	NameEscrowUnlocked             = "EscrowUnlocked"
	NameFeeAccrued                 = "FeeAccrued"
	NameFeeFinalized               = "FeeFinalized"
	NameCommitmentPosted           = "CommitmentPosted"
	NameCommitmentActivated        = "CommitmentActivated"
	NameCommitmentCancelled        = "CommitmentCancelled"
	NameCommitmentExpired          = "CommitmentExpired"
	NameCommitmentExhausted        = "CommitmentExhausted"
	NameCapacityReserved           = "CapacityReserved"
	NameCapacityExhausted          = "CapacityExhausted"
	NameReservationReleased        = "ReservationReleased"
	NameReservationConsumed        = "ReservationConsumed"
	NameLiquidationRequested       = "LiquidationRequested"
	NameLiquidationQueued          = "LiquidationQueued"
	NameLiquidationEnteredAuction  = "LiquidationEnteredAuction"
	NameLiquidationSettling        = "LiquidationSettling"
	NameLiquidationFilled          = "LiquidationFilled"
	NameLiquidationAuctioned       = "LiquidationAuctioned"
	NameLiquidationCured           = "LiquidationCured"
	NameLiquidationCancelled       = "LiquidationCancelled"
	NameLiquidationReturnedToVenue = "LiquidationReturnedToVenue"
	NameLiquidationSplit           = "LiquidationSplit"
	NameSettlementFailed           = "SettlementFailed"
	NameFillRefused                = "FillRefused"
	NameAuctionOpened              = "AuctionOpened"
	NameBidPlaced                  = "BidPlaced"
	NameAuctionCleared             = "AuctionCleared"
	NameAuctionOrderWithdrawn      = "AuctionOrderWithdrawn"
	NameCoveragePublished          = "CoveragePublished"
)

// AllNames lists every event name once, in declaration order. It is the
// registry that serialisation adapters and the event-completeness test use.
func AllNames() []string {
	return []string{
		NameMarketPhaseChanged, NameProviderRegistered, NameEscrowDeposited, NameEscrowWithdrawn,
		NameEscrowLocked, NameEscrowUnlocked, NameFeeAccrued, NameFeeFinalized,
		NameCommitmentPosted, NameCommitmentActivated, NameCommitmentCancelled, NameCommitmentExpired,
		NameCommitmentExhausted,
		NameCapacityReserved, NameCapacityExhausted, NameReservationReleased, NameReservationConsumed,
		NameLiquidationRequested, NameLiquidationQueued, NameLiquidationEnteredAuction,
		NameLiquidationSettling, NameLiquidationFilled, NameLiquidationAuctioned,
		NameLiquidationCured, NameLiquidationCancelled, NameLiquidationReturnedToVenue,
		NameLiquidationSplit, NameSettlementFailed, NameFillRefused, NameAuctionOpened, NameBidPlaced, NameAuctionCleared,
		NameAuctionOrderWithdrawn, NameCoveragePublished,
	}
}

// ReopeningTrigger says which reopening event started a Reopening phase
// (FR-MKT-04, D-07, D-09). It is empty on transitions that do not enter
// Reopening.
type ReopeningTrigger string

// Reopening triggers.
const (
	// ReopeningTriggerNone is the empty trigger for transitions that do not enter Reopening.
	ReopeningTriggerNone ReopeningTrigger = ""
	// ReopeningTriggerRegularOpen is the 09:30 regular open on a trading day.
	ReopeningTriggerRegularOpen ReopeningTrigger = "regular_open"
	// ReopeningTriggerWeekendResumption is the Sunday or holiday-eve 20:00 overnight resumption.
	ReopeningTriggerWeekendResumption ReopeningTrigger = "weekend_resumption"
	// ReopeningTriggerHaltResumption is an in-session trading-halt resumption.
	ReopeningTriggerHaltResumption ReopeningTrigger = "halt_resumption"
)

// IsValid reports whether t is a known trigger, including the empty one.
func (t ReopeningTrigger) IsValid() bool {
	switch t {
	case ReopeningTriggerNone, ReopeningTriggerRegularOpen, ReopeningTriggerWeekendResumption,
		ReopeningTriggerHaltResumption:
		return true
	}
	return false
}

// QueueReason says why a LiquidationRequest entered the LiquidationQueue.
type QueueReason string

// Queue reasons.
const (
	// QueueReasonQueueBusy means the queue was non-empty, so the request joined the tail (FR-LIQ-03).
	QueueReasonQueueBusy QueueReason = "queue_busy"
	// QueueReasonNoCapacity means no committed capacity was available (FR-LIQ-04).
	QueueReasonNoCapacity QueueReason = "no_capacity"
	// QueueReasonPartialFill means the unreserved remainder of a partial reservation was queued at the head (FR-LIQ-06).
	QueueReasonPartialFill QueueReason = "partial_fill"
	// QueueReasonReservationExpired means the reservation TTL lapsed and the request returned to the head (FR-COM-07).
	QueueReasonReservationExpired QueueReason = "reservation_expired"
	// QueueReasonAuctionUnfilled means an auction sell order did not fill and returned to the head (FR-AUC-07).
	// Every queue reason applies only while the asset's phase is not Open; in Open the request goes to ReturnedToVenue instead (D-67).
	QueueReasonAuctionUnfilled QueueReason = "auction_unfilled"
	// QueueReasonSettlementFailed means settlement failed after N retries and the request returned to the head (FR-LIQ-13).
	QueueReasonSettlementFailed QueueReason = "settlement_failed"
	// QueueReasonFillRefused means the fill-time health check refused the fill and the request returned to the head (FR-LIQ-14, D-59).
	QueueReasonFillRefused QueueReason = "fill_refused"
)

// IsValid reports whether r is a known queue reason.
func (r QueueReason) IsValid() bool {
	switch r {
	case QueueReasonQueueBusy, QueueReasonNoCapacity, QueueReasonPartialFill,
		QueueReasonReservationExpired, QueueReasonAuctionUnfilled, QueueReasonSettlementFailed,
		QueueReasonFillRefused:
		return true
	}
	return false
}

// IsHead reports whether a request queued for this reason rejoins at the queue
// head keeping its original sequence rather than at the tail.
func (r QueueReason) IsHead() bool {
	return r.IsValid() && r != QueueReasonQueueBusy && r != QueueReasonNoCapacity
}

// ReleaseReason says why a Reservation was released.
type ReleaseReason string

// Release reasons.
const (
	// ReleaseReasonCured means the venue cured the request (FR-LIQ-08).
	ReleaseReasonCured ReleaseReason = "cured"
	// ReleaseReasonCancelled means the venue cancelled the request (FR-LIQ-12).
	ReleaseReasonCancelled ReleaseReason = "cancelled"
	// ReleaseReasonTTLExpired means the reservation TTL lapsed (FR-COM-07).
	ReleaseReasonTTLExpired ReleaseReason = "ttl_expired"
	// ReleaseReasonSettlementFailed means settlement failed after N retries (FR-LIQ-13).
	ReleaseReasonSettlementFailed ReleaseReason = "settlement_failed"
	// ReleaseReasonFillRefused means the fill-time health check refused the fill, so the held slice returned to its commitment (FR-LIQ-14, D-59).
	ReleaseReasonFillRefused ReleaseReason = "fill_refused"
	// ReleaseReasonDebtCapped means the fill was sized down to the remaining debt (D-28), so the part of the slice the fill did not use returned to its commitment (D-59).
	ReleaseReasonDebtCapped ReleaseReason = "debt_capped"
	// ReleaseReasonWindowEnded means a held slice was released after its commitment's window ended; the quantity lapses with the commitment instead of returning to availability (FR-COM-08, D-60).
	ReleaseReasonWindowEnded ReleaseReason = "window_ended"
)

// IsValid reports whether r is a known release reason.
func (r ReleaseReason) IsValid() bool {
	switch r {
	case ReleaseReasonCured, ReleaseReasonCancelled, ReleaseReasonTTLExpired, ReleaseReasonSettlementFailed,
		ReleaseReasonFillRefused, ReleaseReasonDebtCapped, ReleaseReasonWindowEnded:
		return true
	}
	return false
}

// LockPurpose says what an escrow lock backs.
type LockPurpose string

// Lock purposes.
const (
	// LockPurposeCommitment backs a Commitment (invariant I3, FR-COM-03).
	LockPurposeCommitment LockPurpose = "commitment"
	// LockPurposeBid backs an auction bid (FR-AUC-04, FR-ESC-02).
	LockPurposeBid LockPurpose = "bid"
)

// IsValid reports whether p is a known lock purpose.
func (p LockPurpose) IsValid() bool { return p == LockPurposeCommitment || p == LockPurposeBid }

// AuctionOutcome records how a ReopeningAuction closed (FR-AUC-08).
type AuctionOutcome string

// Auction outcomes.
const (
	// AuctionOutcomeCleared means a clearing price was found and fills were allocated.
	AuctionOutcomeCleared AuctionOutcome = "cleared"
	// AuctionOutcomeNoOrders means the sell side was empty at cutoff (every order cured or cancelled).
	AuctionOutcomeNoOrders AuctionOutcome = "no_orders"
	// AuctionOutcomeNoBids means no bid was placed.
	AuctionOutcomeNoBids AuctionOutcome = "no_bids"
	// AuctionOutcomeNoCrossing means bids and sell floors never crossed, so no price clears.
	AuctionOutcomeNoCrossing AuctionOutcome = "no_crossing"
)

// IsValid reports whether o is a known outcome.
func (o AuctionOutcome) IsValid() bool {
	switch o {
	case AuctionOutcomeCleared, AuctionOutcomeNoOrders, AuctionOutcomeNoBids, AuctionOutcomeNoCrossing:
		return true
	}
	return false
}

// FillLeg is one fill: a quantity of a request's collateral bought by one
// provider at one price, identified by its fill ID (D-23). A request filled
// from several commitments, or from several auction bids, has several legs; each
// leg is settled by its own SettlementInstruction.
type FillLeg struct {
	// FillID is the unique on-chain fill ID of this leg.
	FillID shared.FillID
	// RequestID is the liquidation request the leg fills.
	RequestID shared.RequestID
	// ProviderID is the capital provider or registered liquidator that buys the collateral.
	ProviderID shared.ProviderID
	// CommitmentID is the commitment the leg draws on; set for a commitment fill,
	// empty for an auction fill. Its lock is the leg's lock reference (D-55).
	CommitmentID shared.CommitmentID
	// ReservationID is the reservation slice the leg consumes; set for a
	// commitment fill, empty for an auction fill (D-63). Capacity consumes or
	// releases the slice by this ID when the leg settles or fails.
	ReservationID shared.ReservationID
	// BidID is the bid the leg fills; set for an auction fill, empty for a
	// commitment fill. Its lock is the leg's lock reference (D-55, D-56).
	BidID shared.BidID
	// Quantity is the collateral quantity sold in this leg.
	Quantity shared.Quantity
	// Price is the execution price per token: the discounted price for a
	// commitment fill, the uniform clearing price for an auction fill (I8).
	Price shared.Price
}

// ReservationSlice is the part of a reservation drawn from one Commitment.
type ReservationSlice struct {
	// ReservationID identifies the held slice.
	ReservationID shared.ReservationID
	// CommitmentID is the commitment the slice draws from.
	CommitmentID shared.CommitmentID
	// ProviderID owns the commitment.
	ProviderID shared.ProviderID
	// Quantity is the quantity held on the commitment.
	Quantity shared.Quantity
	// Discount is the commitment's discount factor.
	Discount shared.BasisPoints
}

// SellOrder is one entry of an auction's sell-side snapshot (FR-AUC-03).
type SellOrder struct {
	// RequestID is the queued liquidation request.
	RequestID shared.RequestID
	// Quantity is the quantity offered for sale.
	Quantity shared.Quantity
	// Floor is the minimum price: reference price x (10 000 - maximum discount) / 10 000, rounded up.
	Floor shared.Price
}

// BidOutcome is the result of one bid at auction clearing (D-56). Escrow releases
// the bid's lock (locked at limit price x quantity, drawn down by the legs at the
// clearing price) as follows: a bid with FilledQuantity zero is released at once;
// a bid with fills is released once each of its legs is final, so the release
// never starts before the settlement draws on the lock. A leg is final when it
// settled (LiquidationFilled or LiquidationAuctioned), failed
// (SettlementFailed.FailedFillIDs), was refused (FillRefused.RefusedFillIDs) or
// was dropped by the debt cap (LiquidationSettling.DroppedFillIDs, D-59). A leg
// trimmed by the debt cap stays a leg; the lock's undrawn rest is what Unlock
// releases.
type BidOutcome struct {
	// BidID identifies the bid.
	BidID shared.BidID
	// ProviderID is the bidder.
	ProviderID shared.ProviderID
	// Quantity is the quantity bid for.
	Quantity shared.Quantity
	// FilledQuantity is the quantity filled across the bid's legs; zero for a losing bid.
	FilledQuantity shared.Quantity
}

// SplitReason says why a LiquidationRequest was split into a parent and a child (D-49).
type SplitReason string

// Split reasons.
const (
	// SplitReasonPartialReservation means capacity covered only part of the request (FR-LIQ-06).
	SplitReasonPartialReservation SplitReason = "partial_reservation"
	// SplitReasonPartialAuctionFill means an auction filled only part of the sell order (FR-AUC-07).
	SplitReasonPartialAuctionFill SplitReason = "partial_auction_fill"
	// SplitReasonSettlementFailed means some legs settled and others failed after N retries (FR-LIQ-13).
	SplitReasonSettlementFailed SplitReason = "settlement_failed"
)

// IsValid reports whether r is a known split reason.
func (r SplitReason) IsValid() bool {
	switch r {
	case SplitReasonPartialReservation, SplitReasonPartialAuctionFill, SplitReasonSettlementFailed:
		return true
	}
	return false
}

// WithdrawReason says why a sell order was withdrawn from a collecting auction (FR-AUC-03).
type WithdrawReason string

// Withdraw reasons.
const (
	// WithdrawReasonCured means the request was cured (FR-LIQ-08).
	WithdrawReasonCured WithdrawReason = "cured"
	// WithdrawReasonCancelled means the request was cancelled (FR-LIQ-12).
	WithdrawReasonCancelled WithdrawReason = "cancelled"
)

// IsValid reports whether r is a known withdraw reason.
func (r WithdrawReason) IsValid() bool {
	return r == WithdrawReasonCured || r == WithdrawReasonCancelled
}
