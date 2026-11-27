package capacity

import (
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// This file declares the exported types of the aggregate API the L2 tests specify (SRS 3.2, 5.2).
//
// Conventions common to all behaviour methods:
//   - The caller passes `now` (the injected Clock); the aggregate never reads
//     the wall clock.
//   - A behaviour method returns the events it raised, in a deterministic order,
//     and nil/empty events with a non-nil error when it fails. A failed call
//     leaves the aggregate unchanged.
//   - Every event has AggregateID == asset.String(), OccurredAt == now (UTC) and
//     a non-empty EventID that is unique within the book and derived
//     deterministically from the book's own history (same calls, same IDs).
//   - Errors wrap the shared sentinels (errors.Is).

// CommitmentState is the lifecycle state of a Commitment (SRS 5.2).
type CommitmentState string

// Commitment states. Expired and Cancelled commitments, like fully consumed
// ones, are pruned from the live set (D-15), so a view with those states is
// never returned by Commitment or Commitments; the constants exist for events
// consumers and for completeness of the state machine.
const (
	CommitmentStatePosted    CommitmentState = "posted"
	CommitmentStateActive    CommitmentState = "active"
	CommitmentStateExpired   CommitmentState = "expired"
	CommitmentStateCancelled CommitmentState = "cancelled"
)

// ReservationState is the lifecycle state of a Reservation slice (SRS 5.2,
// D-63): Held to Settling by Pin, Settling to Consumed by Consume, and Held or
// Settling to Released by Release (or Tick for the TTL).
type ReservationState string

// Reservation states.
const (
	ReservationStateHeld     ReservationState = "held"
	ReservationStateSettling ReservationState = "settling"
	ReservationStateConsumed ReservationState = "consumed"
	ReservationStateReleased ReservationState = "released"
)

// Config holds the book's tunables.
type Config struct {
	// ReservationTTL is how long a Held slice lives before Tick releases it (FR-COM-07, default 15m).
	ReservationTTL time.Duration
	// MaxWindow is the longest permitted capacity window (FR-COM-02).
	MaxWindow time.Duration
	// LeadTime is the minimum time between posting and window start (FR-COM-02, default 1h).
	LeadTime time.Duration
}

// CommitmentSpec is the input of Post. Locked is the escrow the use case locked
// for the commitment: committed quantity x discounted price at the stress
// reference price (I3, D-16); the book does not compute it, it validates it is
// a positive amount and echoes it in CommitmentPosted.
type CommitmentSpec struct {
	ID       shared.CommitmentID
	Provider shared.ProviderID
	Window   shared.CapacityWindow
	Quantity shared.Quantity
	Discount shared.BasisPoints
	Fee      shared.BasisPoints
	Locked   shared.Money
}

// CommitmentView is a read-only snapshot of a live Commitment.
type CommitmentView struct {
	ID       shared.CommitmentID
	Provider shared.ProviderID
	Window   shared.CapacityWindow
	Quantity shared.Quantity
	Discount shared.BasisPoints
	Fee      shared.BasisPoints
	Locked   shared.Money
	State    CommitmentState
	PostedAt time.Time
	// Reserved is the quantity on Held and Settling slices.
	Reserved shared.Quantity
	// Consumed is the quantity on Consumed slices.
	Consumed shared.Quantity
	// Available is Quantity - Reserved - Consumed while the commitment is Active
	// and before window end; zero otherwise (Posted, or at/after window end).
	Available shared.Quantity
}

// ReservationView is a read-only snapshot of a Reservation slice.
type ReservationView struct {
	ID         shared.ReservationID
	Commitment shared.CommitmentID
	Request    shared.RequestID
	// Quantity is the slice quantity; after Pin with a smaller fill quantity it is the pinned quantity.
	Quantity  shared.Quantity
	State     ReservationState
	CreatedAt time.Time
	ExpiresAt time.Time
}

// CurveTier is one discount tier of the capacity curve (FR-COM-09).
type CurveTier struct {
	Discount   shared.BasisPoints
	Quantity   shared.Quantity
	Cumulative shared.Quantity
}
