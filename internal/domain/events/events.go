package events

import (
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Every event below embeds Meta (event ID, aggregate ID, occurrence time) and
// implements DomainEvent. The "Raised by" and "Consumed by" notes follow SRS 3.4
// as amended by D-14, D-22, D-23, D-24 and D-25. Quantities are in token units,
// prices in USD per token, money in USD; no event carries a float.

// ---- Market schedule ----

// MarketPhaseChanged is raised by Market schedule exactly once per phase
// transition of an asset (FR-MKT-05, D-11). Liquidation starts draining on it
// and Auction schedules the reopening auction when To is Reopening. The
// AggregateID is the asset's String form.
type MarketPhaseChanged struct {
	Meta
	// Asset is the asset whose reference-market phase changed.
	Asset shared.AssetID
	// From is the phase before the transition.
	From shared.MarketPhase
	// To is the phase after the transition.
	To shared.MarketPhase
	// Trigger names the reopening event when To is Reopening; empty otherwise.
	Trigger ReopeningTrigger
	// ValidUntil is the instant the new phase is scheduled to end, published to
	// the PhaseOracle as its validUntil (D-25). It is the end of the Reopening
	// window, the session close for Open, and the next scheduled change for Closed.
	ValidUntil time.Time
}

// Name returns NameMarketPhaseChanged.
func (MarketPhaseChanged) Name() string { return NameMarketPhaseChanged }

// ---- Escrow and fees ----

// ProviderRegistered is raised by Escrow when a capital provider or liquidator
// registers (FR-COM-01, D-19). The AggregateID is the provider ID.
type ProviderRegistered struct {
	Meta
	// ProviderID is the new provider's ID.
	ProviderID shared.ProviderID
	// DisplayName is the provider's display name.
	DisplayName string
	// SettlementAddress is the provider's on-chain settlement address.
	SettlementAddress string
}

// Name returns NameProviderRegistered.
func (ProviderRegistered) Name() string { return NameProviderRegistered }

// EscrowDeposited is raised by Escrow when a deposit receipt is recorded in the
// lock ledger (FR-ESC-01).
type EscrowDeposited struct {
	Meta
	// ProviderID is the depositing provider.
	ProviderID shared.ProviderID
	// Amount is the stablecoin amount deposited.
	Amount shared.Money
	// Receipt is the settlement receipt reference of the deposit.
	Receipt string
}

// Name returns NameEscrowDeposited.
func (EscrowDeposited) Name() string { return NameEscrowDeposited }

// EscrowWithdrawn is raised by Escrow when free escrow is withdrawn (FR-ESC-01).
type EscrowWithdrawn struct {
	Meta
	// ProviderID is the withdrawing provider.
	ProviderID shared.ProviderID
	// Amount is the free stablecoin amount withdrawn.
	Amount shared.Money
	// Receipt is the settlement receipt reference of the withdrawal.
	Receipt string
}

// Name returns NameEscrowWithdrawn.
func (EscrowWithdrawn) Name() string { return NameEscrowWithdrawn }

// EscrowLocked is raised by Escrow when the lock ledger records a lock that
// Settlement.Lock already executed (D-24, FR-ESC-02).
type EscrowLocked struct {
	Meta
	// ProviderID owns the locked funds.
	ProviderID shared.ProviderID
	// Amount is the stablecoin amount locked.
	Amount shared.Money
	// Purpose says what the lock backs.
	Purpose LockPurpose
	// Reference is the commitment ID or bid ID the lock backs; with Purpose it
	// is the lock reference passed to Settlement.Lock (D-55).
	Reference string
	// Receipt is the settlement receipt reference of the lock.
	Receipt string
}

// Name returns NameEscrowLocked.
func (EscrowLocked) Name() string { return NameEscrowLocked }

// EscrowUnlocked is raised by Escrow when the lock ledger records the release of
// a lock's remainder on cancellation, expiry, exhaustion, a losing bid or
// compensation (FR-ESC-02, D-55). Amount is what was still locked after fills
// drew on the lock; it is zero when the lock was already released.
type EscrowUnlocked struct {
	Meta
	// ProviderID owns the unlocked funds.
	ProviderID shared.ProviderID
	// Amount is the stablecoin amount released: the lock's remainder.
	Amount shared.Money
	// Purpose says what the lock backed.
	Purpose LockPurpose
	// Reference is the commitment ID or bid ID the lock backed.
	Reference string
	// Receipt is the settlement receipt reference of the unlock.
	Receipt string
}

// Name returns NameEscrowUnlocked.
func (EscrowUnlocked) Name() string { return NameEscrowUnlocked }

// FeeAccrued is raised by Escrow when the FeeLedger records a commitment fee
// at the Posted to Active transition (FR-COM-10, D-17); the fee is owed to the
// provider whether or not the commitment is used.
type FeeAccrued struct {
	Meta
	// ProviderID is the provider owed the fee.
	ProviderID shared.ProviderID
	// CommitmentID is the commitment the fee is for.
	CommitmentID shared.CommitmentID
	// Fee is fee bp x committed quantity x reference price, rounded up (D-13).
	Fee shared.Money
}

// Name returns NameFeeAccrued.
func (FeeAccrued) Name() string { return NameFeeAccrued }

// FeeFinalized is raised by Escrow when a commitment's fee is finalised
// (FR-COM-08): on CommitmentExpired at window end, or on CommitmentExhausted
// when a fully consumed commitment is pruned early (D-54).
type FeeFinalized struct {
	Meta
	// ProviderID is the provider owed the fee.
	ProviderID shared.ProviderID
	// CommitmentID is the commitment the fee is for.
	CommitmentID shared.CommitmentID
	// Fee is the final fee owed.
	Fee shared.Money
}

// Name returns NameFeeFinalized.
func (FeeFinalized) Name() string { return NameFeeFinalized }

// ---- Capacity ----

// CommitmentPosted is raised by Capacity when a commitment is accepted after
// its funds were locked (D-24). Escrow records the lock-ledger entry and
// Liquidation drains the queue. The AggregateID is the asset's String form.
type CommitmentPosted struct {
	Meta
	// Asset is the committed asset.
	Asset shared.AssetID
	// CommitmentID identifies the commitment.
	CommitmentID shared.CommitmentID
	// ProviderID owns the commitment.
	ProviderID shared.ProviderID
	// Window is the capacity window in which the commitment binds.
	Window shared.CapacityWindow
	// Quantity is the committed quantity.
	Quantity shared.Quantity
	// Discount is the commitment's discount factor.
	Discount shared.BasisPoints
	// Fee is the commitment fee in basis points, flat per window (D-21).
	Fee shared.BasisPoints
	// Locked is the escrow locked for the commitment: committed quantity x
	// discounted price at the stress reference price (I3, D-16).
	Locked shared.Money
}

// Name returns NameCommitmentPosted.
func (CommitmentPosted) Name() string { return NameCommitmentPosted }

// CommitmentActivated is raised by Capacity at the Posted to Active transition
// when the window starts (D-17). Escrow records the fee from it.
type CommitmentActivated struct {
	Meta
	// Asset is the committed asset.
	Asset shared.AssetID
	// CommitmentID identifies the commitment.
	CommitmentID shared.CommitmentID
	// ProviderID owns the commitment.
	ProviderID shared.ProviderID
	// ReferencePrice is that tick's reference price, used to price the fee.
	ReferencePrice shared.Price
	// Fee is the fee owed: fee bp x quantity x ReferencePrice, rounded up.
	Fee shared.Money
}

// Name returns NameCommitmentActivated.
func (CommitmentActivated) Name() string { return NameCommitmentActivated }

// CommitmentCancelled is raised by Capacity when a provider cancels a Posted
// commitment before its window starts (FR-COM-04). Escrow unlocks the funds.
type CommitmentCancelled struct {
	Meta
	// Asset is the committed asset.
	Asset shared.AssetID
	// CommitmentID identifies the commitment.
	CommitmentID shared.CommitmentID
	// ProviderID owns the commitment.
	ProviderID shared.ProviderID
}

// Name returns NameCommitmentCancelled.
func (CommitmentCancelled) Name() string { return NameCommitmentCancelled }

// CommitmentExpired is raised by Capacity for a commitment still in the live set
// once its window has ended AND none of its reservation slices is Held (D-60).
// At window end Capacity stops reserving on the commitment and lets its
// Reserved slices lapse by TTL and its Settling slices resolve by receipt or
// failure; the commitment expires when the last of them resolves, or at window
// end itself if there is none. Until then its lock is untouched, so an in-flight
// settlement never meets a released lock. Escrow then releases the lock's
// remainder and finalises the fee (FR-COM-08); the commitment is pruned from the
// live set but stays in event history (D-15). A commitment that was fully
// consumed earlier was already pruned and raised CommitmentExhausted instead (D-54).
type CommitmentExpired struct {
	Meta
	// Asset is the committed asset.
	Asset shared.AssetID
	// CommitmentID identifies the commitment.
	CommitmentID shared.CommitmentID
	// ProviderID owns the commitment.
	ProviderID shared.ProviderID
	// ConsumedQuantity is the quantity filled over the window.
	ConsumedQuantity shared.Quantity
	// ExpiredQuantity is the quantity that lapsed unfilled: the part never
	// reserved plus the slices released after window end (D-60).
	ExpiredQuantity shared.Quantity
}

// Name returns NameCommitmentExpired.
func (CommitmentExpired) Name() string { return NameCommitmentExpired }

// CommitmentExhausted is raised by Capacity when the last unit of a commitment is
// consumed (no available and no held quantity left) before its window ends
// (D-54, D-15). Capacity prunes the commitment from the live set at the same
// time. Escrow releases the remainder of the commitment's lock (the stress-margin
// excess: locked at the stress price, paid at the fill prices) and finalises the
// fee, exactly as for CommitmentExpired. It is raised after the final
// ReservationConsumed, which is itself raised on the leg's settlement receipt, so
// the lock has already been drawn down by every settled fill.
type CommitmentExhausted struct {
	Meta
	// Asset is the committed asset.
	Asset shared.AssetID
	// CommitmentID identifies the commitment.
	CommitmentID shared.CommitmentID
	// ProviderID owns the commitment.
	ProviderID shared.ProviderID
	// ConsumedQuantity is the total quantity filled over the commitment's life;
	// it equals the committed quantity.
	ConsumedQuantity shared.Quantity
}

// Name returns NameCommitmentExhausted.
func (CommitmentExhausted) Name() string { return NameCommitmentExhausted }

// CapacityReserved is raised by Capacity when a reservation covers a request in
// full or in part; Liquidation moves the request to Reserved. A partial
// reservation is followed by CapacityExhausted for the remainder, on which
// Liquidation splits the request into a child (LiquidationSplit, D-49): the
// reserved part stays on the original request, the remainder moves to the child.
// Capacity never reserves on a commitment at or after its window end (D-60).
type CapacityReserved struct {
	Meta
	// Asset is the asset reserved.
	Asset shared.AssetID
	// RequestID is the liquidation request the capacity is held for.
	RequestID shared.RequestID
	// Slices are the per-commitment parts, in price priority (I4).
	Slices []ReservationSlice
	// Quantity is the total reserved quantity.
	Quantity shared.Quantity
	// AverageDiscount is the quantity-weighted average discount, rounded in the
	// facility's favour (FR-COM-06, D-13).
	AverageDiscount shared.BasisPoints
	// ExpiresAt is when the reservation TTL lapses (FR-COM-07).
	ExpiresAt time.Time
}

// Name returns NameCapacityReserved.
func (CapacityReserved) Name() string { return NameCapacityReserved }

// CapacityExhausted is raised by Capacity when a request cannot be reserved in
// full. When Reserved is zero Liquidation queues the request itself; when it is
// positive Liquidation splits off a child for Requested minus Reserved and
// queues the child at the head (FR-LIQ-06, D-49).
type CapacityExhausted struct {
	Meta
	// Asset is the asset requested.
	Asset shared.AssetID
	// RequestID is the liquidation request that did not fit.
	RequestID shared.RequestID
	// Requested is the quantity asked for.
	Requested shared.Quantity
	// Reserved is the part that was reserved; zero when nothing was available.
	Reserved shared.Quantity
}

// Name returns NameCapacityExhausted.
func (CapacityExhausted) Name() string { return NameCapacityExhausted }

// ReservationReleased is raised by Capacity when held capacity returns to its
// commitment, which stays binding until its window ends. It moves no money: the
// commitment's lock is unchanged and is released only by CommitmentCancelled,
// CommitmentExpired or CommitmentExhausted. After the window has ended the
// released quantity does not become available again (ReleaseReasonWindowEnded,
// D-60); the commitment expires once its last slice is resolved.
type ReservationReleased struct {
	Meta
	// Asset is the asset of the reservation.
	Asset shared.AssetID
	// ReservationID identifies the released slice.
	ReservationID shared.ReservationID
	// CommitmentID is the commitment the capacity returns to.
	CommitmentID shared.CommitmentID
	// RequestID is the request the reservation was held for.
	RequestID shared.RequestID
	// Quantity is the released quantity.
	Quantity shared.Quantity
	// Reason says why it was released.
	Reason ReleaseReason
}

// Name returns NameReservationReleased.
func (ReservationReleased) Name() string { return NameReservationReleased }

// ReservationConsumed is raised by Capacity when a held reservation becomes a
// fill (Held to Consumed). It is raised on the settlement receipt of the leg that
// draws on the reservation, not when the fill is decided: the reservation stays
// Held while the request is Settling and is released if the leg fails (D-23, D-49).
type ReservationConsumed struct {
	Meta
	// Asset is the asset of the reservation.
	Asset shared.AssetID
	// ReservationID identifies the consumed slice.
	ReservationID shared.ReservationID
	// CommitmentID is the commitment drawn on.
	CommitmentID shared.CommitmentID
	// RequestID is the request filled.
	RequestID shared.RequestID
	// Quantity is the consumed quantity.
	Quantity shared.Quantity
}

// Name returns NameReservationConsumed.
func (ReservationConsumed) Name() string { return NameReservationConsumed }

// ---- Liquidation ----

// LiquidationRequested is raised by Liquidation when a venue's request is
// accepted and sequenced. Capacity attempts a reservation. The AggregateID is
// the request ID.
type LiquidationRequested struct {
	Meta
	// RequestID identifies the request.
	RequestID shared.RequestID
	// VenueID is the submitting venue.
	VenueID shared.VenueID
	// PositionID is the borrower position the collateral comes from.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// Quantity is the collateral quantity to sell.
	Quantity shared.Quantity
	// MaxDiscount is the venue's maximum acceptable discount.
	MaxDiscount shared.BasisPoints
	// EligibleAt is the eligibility time that defines FIFO order with Sequence (I5).
	EligibleAt time.Time
	// Sequence is the global sequence number of the request.
	Sequence shared.Sequence
	// HealthFactor is the venue-reported health factor; 10 000 is 1.0.
	HealthFactor shared.BasisPoints
	// EstimatedShortfall is the venue's estimated shortfall (FR-LIQ-07 tiebreak).
	EstimatedShortfall shared.Money
}

// Name returns NameLiquidationRequested.
func (LiquidationRequested) Name() string { return NameLiquidationRequested }

// LiquidationQueued is raised by Liquidation whenever a request (or the
// remainder of one) joins the LiquidationQueue. The venue gateway restricts
// withdrawals for the position (FR-LIQ-10); the queue mark lapses at validUntil
// (D-25), which the use case computes.
type LiquidationQueued struct {
	Meta
	// RequestID identifies the request.
	RequestID shared.RequestID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// PositionID is the borrower position to mark queued.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// Quantity is the quantity now queued.
	Quantity shared.Quantity
	// Sequence is the request's sequence, kept when it rejoins at the head.
	Sequence shared.Sequence
	// Reason says why the request entered the queue.
	Reason QueueReason
}

// Name returns NameLiquidationQueued.
func (LiquidationQueued) Name() string { return NameLiquidationQueued }

// LiquidationEnteredAuction is raised by Liquidation when a Queued request is
// included in an auction snapshot (Queued to InAuction).
type LiquidationEnteredAuction struct {
	Meta
	// RequestID identifies the request.
	RequestID shared.RequestID
	// AuctionID is the auction whose sell side now holds the request.
	AuctionID shared.AuctionID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// PositionID is the borrower position.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
}

// Name returns NameLiquidationEnteredAuction.
func (LiquidationEnteredAuction) Name() string { return NameLiquidationEnteredAuction }

// LiquidationSettling is raised by Liquidation when a fill is decided (Reserved
// or InAuction to Settling, D-23). Settlement executes each leg by fill ID.
//
// The decision is one UnitOfWork.Do: it re-checks that every reservation slice
// of the legs is still Held, pins each slice as Settling in the CapacityBook
// (a Settling slice ignores the TTL, FR-COM-07) and moves the request to
// Settling, all committed together with this event (D-63). The pin is part of
// the decision, not a reaction to the event, so the TTL tick can never release a
// slice between the decision and the pin; a decision that finds a slice already
// released fails with ErrInvalidTransition and is retried from the new state.
//
// The legs are the fill after the D-28 debt cap: when the remaining debt is
// smaller than the proceeds of the reserved or auctioned quantity, Legs are
// sized down (the last legs trimmed or dropped), DebtCapped is true and the
// request's Quantity becomes the sum of the legs (D-59). The unused part is not
// requeued: the debt is covered.
type LiquidationSettling struct {
	Meta
	// RequestID identifies the request.
	RequestID shared.RequestID
	// VenueID is the venue the stablecoins go to (settlement routing, D-22).
	VenueID shared.VenueID
	// PositionID is the position the collateral leaves.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// ReferencePrice is the fill's reference price, used for the fill-time health
	// check (D-27) and the on-chain floor check (D-28).
	ReferencePrice shared.Price
	// MaxDiscount is the request's maximum discount, the floor-check parameter.
	MaxDiscount shared.BasisPoints
	// Underwater is true when the fill-time health check found LTV at or above 1
	// at ReferencePrice (D-27); the fill is still allowed to cap loss.
	Underwater bool
	// ExpectedShortfall is the position's debt minus the proceeds of all Legs
	// when Underwater, the bad debt the fill is expected to leave; zero otherwise.
	// The recognised amount arrives on the receipts (LiquidationFilled.Shortfall).
	ExpectedShortfall shared.Money
	// Legs are the fills to settle, one SettlementInstruction each. A request
	// is Settling for all of its legs together; each leg settles or fails on its
	// own, and the request's outcome is decided once every leg is final (D-49).
	Legs []FillLeg
	// DebtCapped is true when the D-28 debt cap sized the fill below the reserved
	// or auctioned quantity (D-59).
	DebtCapped bool
	// UnsoldQuantity is the quantity the debt cap left unsold: the request's
	// quantity before the cap minus the sum of Legs; zero when not DebtCapped.
	// It is not requeued and no child is created (D-59).
	UnsoldQuantity shared.Quantity
	// DroppedFillIDs are the fill IDs of auction legs the debt cap removed
	// entirely; empty otherwise. Escrow treats them as final for bid lock
	// release (D-59). For a commitment fill the reservation slices of dropped or
	// trimmed legs are released by Capacity with ReleaseReasonDebtCapped.
	DroppedFillIDs []shared.FillID
}

// Name returns NameLiquidationSettling.
func (LiquidationSettling) Name() string { return NameLiquidationSettling }

// LiquidationFilled is raised by Liquidation only on the settlement receipt of a
// commitment fill (Settling to Filled, D-23). The venue is notified through
// VenueGateway.Notify.
type LiquidationFilled struct {
	Meta
	// RequestID identifies the request.
	RequestID shared.RequestID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// PositionID is the position the collateral left.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// Legs are the settled fills; legs that failed were split off with the
	// remainder (LiquidationSplit with SplitReasonSettlementFailed).
	Legs []FillLeg
	// Proceeds is the stablecoin total credited to the venue.
	Proceeds shared.Money
	// Shortfall is the bad debt the venue recognised on these legs, the sum of
	// the receipts' BadDebt (FR-LIQ-14, D-53); zero for a position that was not underwater.
	Shortfall shared.Money
}

// Name returns NameLiquidationFilled.
func (LiquidationFilled) Name() string { return NameLiquidationFilled }

// LiquidationAuctioned is raised by Liquidation only on the settlement receipt
// of an auction fill (Settling to Auctioned, D-23).
type LiquidationAuctioned struct {
	Meta
	// RequestID identifies the request.
	RequestID shared.RequestID
	// AuctionID is the auction that cleared the request.
	AuctionID shared.AuctionID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// PositionID is the position the collateral left.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// Legs are the settled fills, all at the clearing price (I8).
	Legs []FillLeg
	// Proceeds is the stablecoin total credited to the venue.
	Proceeds shared.Money
	// Shortfall is the bad debt the venue recognised on these legs, the sum of
	// the receipts' BadDebt (FR-LIQ-14, D-53); zero for a position that was not underwater.
	Shortfall shared.Money
}

// Name returns NameLiquidationAuctioned.
func (LiquidationAuctioned) Name() string { return NameLiquidationAuctioned }

// LiquidationCured is raised by Liquidation when the venue reports a cure
// (FR-LIQ-08). Capacity releases the reservation and the venue gateway is told.
type LiquidationCured struct {
	Meta
	// RequestID identifies the request.
	RequestID shared.RequestID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// PositionID is the cured position.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// From is the state the request was in; never Settling (FR-LIQ-08).
	From shared.RequestState
}

// Name returns NameLiquidationCured.
func (LiquidationCured) Name() string { return NameLiquidationCured }

// LiquidationCancelled is raised by Liquidation when a request is cancelled
// (FR-LIQ-12, D-14). Capacity releases the reservation and the venue gateway is told.
type LiquidationCancelled struct {
	Meta
	// RequestID identifies the request.
	RequestID shared.RequestID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// PositionID is the position.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// From is the state the request was in; never Settling.
	From shared.RequestState
	// Reason is VenueCancelled or LiquidatedElsewhere.
	Reason shared.CancelReason
}

// Name returns NameLiquidationCancelled.
func (LiquidationCancelled) Name() string { return NameLiquidationCancelled }

// LiquidationReturnedToVenue is raised by Liquidation when a request that no
// auction or commitment filled goes back to the venue for normal liquidation
// (FR-LIQ-11, D-14, D-67). The rule is: a request that is Queued, or is about to
// be requeued, while the asset's phase is Open is returned to the venue. It
// applies (a) at the MarketPhaseChanged to Open, to every Queued request of the
// asset, after the auction's AuctionCleared has been handled, and (b) at once, in
// place of LiquidationQueued, to any requeue while the phase is Open
// (SettlementFailed, FillRefused, TTL expiry, split remainders). A returned
// request is final, holds no queue mark (D-65 sibling check applies) and no
// reservation.
type LiquidationReturnedToVenue struct {
	Meta
	// RequestID identifies the request.
	RequestID shared.RequestID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// PositionID is the position the venue may now liquidate normally.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// Quantity is the unfilled quantity returned.
	Quantity shared.Quantity
}

// Name returns NameLiquidationReturnedToVenue.
func (LiquidationReturnedToVenue) Name() string { return NameLiquidationReturnedToVenue }

// LiquidationSplit is raised by Liquidation when part of a request leaves its
// current path and the rest continues on another (D-49). The request is split by
// child: the original request keeps ParentQuantity and its state; a new child
// request carries ChildQuantity with a new ID but the parent's sequence,
// eligibility time, venue, position, asset and maximum discount, so I5 ordering
// and the position's queue mark are unchanged. The child enters the queue at the
// head through LiquidationQueued (QueueReasonPartialFill, QueueReasonAuctionUnfilled
// or QueueReasonSettlementFailed). One request therefore always has exactly one
// state. The AggregateID is the parent request ID.
type LiquidationSplit struct {
	Meta
	// ParentRequestID is the request that keeps ParentQuantity.
	ParentRequestID shared.RequestID
	// ChildRequestID is the new request that carries ChildQuantity.
	ChildRequestID shared.RequestID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// PositionID is the borrower position both requests concern.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// ParentQuantity is the quantity the parent keeps; positive.
	ParentQuantity shared.Quantity
	// ChildQuantity is the quantity moved to the child; positive.
	ChildQuantity shared.Quantity
	// Sequence is the sequence both requests share.
	Sequence shared.Sequence
	// Reason says what caused the split.
	Reason SplitReason
}

// Name returns NameLiquidationSplit.
func (LiquidationSplit) Name() string { return NameLiquidationSplit }

// SettlementFailed is raised by Liquidation once every leg of a Settling request
// is final and at least one leg failed after N retries (FR-LIQ-13, D-23, D-49).
// The failed legs' reservations are released (ReservationReleased) and their
// quantity is requeued at the head keeping the request's sequence, or, when the
// asset's phase is Open by then, returned to the venue instead (D-67). If no leg
// settled, the request itself returns Settling to Queued and RequeuedRequestID is
// the request's own ID. If some legs settled, the request keeps the settled
// quantity and moves to Filled or Auctioned, and the failed quantity moves to a
// child request (LiquidationSplit with SplitReasonSettlementFailed), which is
// RequeuedRequestID. Operators and the venue gateway are told.
type SettlementFailed struct {
	Meta
	// RequestID identifies the request whose legs were settled.
	RequestID shared.RequestID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// FailedFillIDs are the fill IDs whose settlement failed.
	FailedFillIDs []shared.FillID
	// SettledFillIDs are the fill IDs of the same request that did settle; empty
	// when every leg failed.
	SettledFillIDs []shared.FillID
	// RequeuedQuantity is the quantity of the failed legs, now queued at the head.
	RequeuedQuantity shared.Quantity
	// RequeuedRequestID is the request that carries RequeuedQuantity in the
	// queue: RequestID itself when no leg settled, otherwise the child.
	RequeuedRequestID shared.RequestID
	// Attempts is the number of settlement attempts made per failed leg: the
	// first attempt plus Settlement.MaxRetries retries, spaced by
	// Settlement.RetryBackoff on scheduler ticks (D-61).
	Attempts int
	// LastError is the text of the last settlement error.
	LastError string
}

// Name returns NameSettlementFailed.
func (SettlementFailed) Name() string { return NameSettlementFailed }

// FillRefused is raised by Liquidation when the fill-time health check refuses a
// decided fill (FR-LIQ-14, D-27, D-59): the fill's discount (the highest of its
// legs) is at or above 1 minus the position's LTV at ReferencePrice. The fill is
// refused as a whole and never reaches Settling. Capacity releases the legs'
// reservation slices (ReleaseReasonFillRefused); for an auction fill the refused
// legs are final for bid lock release (BidOutcome); and the request returns to the
// queue head with its sequence through LiquidationQueued (QueueReasonFillRefused),
// Reserved to Queued or InAuction to Queued. Liquidation does not retry the request
// before a reference price observed after OccurredAt is available, so a refusal
// cannot loop within one tick. When the asset's phase is Open, the request is
// returned to the venue instead of requeued (D-67). The ReferencePrice is the
// price read at the decision instant (D-69). The venue gateway is told.
type FillRefused struct {
	Meta
	// RequestID identifies the request whose fill was refused.
	RequestID shared.RequestID
	// AuctionID is the auction that produced the fill; empty for a commitment fill.
	AuctionID shared.AuctionID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// PositionID is the position.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// ReferencePrice is the reference price the health check used.
	ReferencePrice shared.Price
	// RefusedLegs are the legs that were refused, with their fill IDs.
	RefusedLegs []FillLeg
	// RefusedFillIDs are the fill IDs of RefusedLegs, for consumers that need only IDs.
	RefusedFillIDs []shared.FillID
	// RefusedQuantity is the total quantity of RefusedLegs, now queued at the head.
	RefusedQuantity shared.Quantity
}

// Name returns NameFillRefused.
func (FillRefused) Name() string { return NameFillRefused }

// ---- Auction ----

// AuctionOpened is raised by Auction when a reopening auction moves from
// Scheduled to Collecting with its sell-side snapshot (FR-AUC-01, FR-AUC-03).
// Liquidation moves the snapshotted requests to InAuction.
type AuctionOpened struct {
	Meta
	// AuctionID identifies the auction.
	AuctionID shared.AuctionID
	// Asset is the auctioned asset.
	Asset shared.AssetID
	// ReferencePrice is the reference price at open; floors derive from it.
	ReferencePrice shared.Price
	// Orders is the sell-side snapshot in queue order.
	Orders []SellOrder
	// CollectUntil is the bid cutoff: open time plus the auction duration.
	CollectUntil time.Time
}

// Name returns NameAuctionOpened.
func (AuctionOpened) Name() string { return NameAuctionOpened }

// BidPlaced is raised by Auction when a registered, escrow-backed bid is
// accepted (FR-AUC-04, D-19).
type BidPlaced struct {
	Meta
	// AuctionID identifies the auction.
	AuctionID shared.AuctionID
	// BidID identifies the bid.
	BidID shared.BidID
	// ProviderID is the bidder: a provider or a registered liquidator.
	ProviderID shared.ProviderID
	// LimitPrice is the highest price the bidder will pay per token.
	LimitPrice shared.Price
	// Quantity is the quantity bid for.
	Quantity shared.Quantity
}

// Name returns NameBidPlaced.
func (BidPlaced) Name() string { return NameBidPlaced }

// AuctionCleared is raised by Auction at cutoff, with or without fills
// (FR-AUC-08). Liquidation moves the filled requests to Settling and requeues
// the unfilled remainders at the head (splitting a partially filled order into a
// child, D-49); Escrow settles the fills and releases bid locks per Bids.
type AuctionCleared struct {
	Meta
	// AuctionID identifies the auction.
	AuctionID shared.AuctionID
	// Asset is the auctioned asset.
	Asset shared.AssetID
	// Outcome records how the auction closed, including why nothing cleared.
	Outcome AuctionOutcome
	// ClearingPrice is the single clearing price (I8); the zero Price when
	// Outcome is not AuctionOutcomeCleared.
	ClearingPrice shared.Price
	// ExecutedQuantity is the total quantity filled.
	ExecutedQuantity shared.Quantity
	// Fills are the fill legs, each with its own fill ID (D-23).
	Fills []FillLeg
	// Unfilled are the unfilled remainders of the sell orders that return to the
	// queue head, in their original order (FR-AUC-07, D-49). A wholly unfilled
	// order appears with its full quantity; a partially filled order appears in
	// Fills and here with only its remaining Quantity (Floor as in the snapshot).
	Unfilled []SellOrder
	// Bids records the outcome of every bid, in time priority, so Escrow can
	// release the bid locks (D-56).
	Bids []BidOutcome
}

// Name returns NameAuctionCleared.
func (AuctionCleared) Name() string { return NameAuctionCleared }

// AuctionOrderWithdrawn is raised by Auction when a sell order is withdrawn from
// an auction that is still collecting because its request was cured or cancelled
// (FR-AUC-03, D-56). It records the state change of the auction's sell side for
// NFR-06. The request's own LiquidationCured or LiquidationCancelled event is
// what Liquidation acts on.
type AuctionOrderWithdrawn struct {
	Meta
	// AuctionID identifies the auction.
	AuctionID shared.AuctionID
	// Asset is the auctioned asset.
	Asset shared.AssetID
	// RequestID is the request whose sell order was withdrawn.
	RequestID shared.RequestID
	// Quantity is the quantity of the withdrawn order.
	Quantity shared.Quantity
	// Reason says whether the request was cured or cancelled.
	Reason WithdrawReason
}

// Name returns NameAuctionOrderWithdrawn.
func (AuctionOrderWithdrawn) Name() string { return NameAuctionOrderWithdrawn }

// ---- Coverage ----

// CoveragePublished is raised by the scheduler (app layer) each time it publishes
// an asset's coverage through VenueGateway.PublishCoverage (FR-COV-05, D-107). The
// AggregateID is the asset's String form.
type CoveragePublished struct {
	Meta
	// Asset is the asset whose coverage was published.
	Asset shared.AssetID
	// CoverageBP is the published coverage in basis points, at most coverage.MaxBP.
	CoverageBP int64
	// Available is the unreserved committed quantity the value was computed from.
	Available shared.Quantity
	// StressSale is the stress sale quantity the value was computed against.
	StressSale shared.Quantity
	// StressPrice is the stressed reference price.
	StressPrice shared.Price
	// WindowStart is the start of the target closed window.
	WindowStart time.Time
	// ValidUntil is the exclusive instant the published value expires (FR-COV-06).
	ValidUntil time.Time
	// Trigger is the trigger key: the transition instant, the interval instant or the
	// triggering event ID (FR-COV-05).
	Trigger string
}

// Name returns NameCoveragePublished.
func (CoveragePublished) Name() string { return NameCoveragePublished }
