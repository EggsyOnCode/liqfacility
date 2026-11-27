package shared

import "fmt"

// RequestState is the lifecycle state of a LiquidationRequest (D-14, D-23):
// ten states, five of them final. Settling sits between a decided fill
// (Reserved or InAuction) and the settlement receipt; Filled and Auctioned are
// entered only on receipt.
type RequestState string

// Request states.
const (
	RequestStatePending         RequestState = "pending"
	RequestStateReserved        RequestState = "reserved"
	RequestStateQueued          RequestState = "queued"
	RequestStateInAuction       RequestState = "in_auction"
	RequestStateSettling        RequestState = "settling"
	RequestStateFilled          RequestState = "filled"
	RequestStateAuctioned       RequestState = "auctioned"
	RequestStateReturnedToVenue RequestState = "returned_to_venue"
	RequestStateCured           RequestState = "cured"
	RequestStateCancelled       RequestState = "cancelled"
)

// IsValid reports whether s is one of the ten request states.
func (s RequestState) IsValid() bool {
	switch s {
	case RequestStatePending, RequestStateReserved, RequestStateQueued, RequestStateInAuction,
		RequestStateSettling, RequestStateFilled, RequestStateAuctioned,
		RequestStateReturnedToVenue, RequestStateCured, RequestStateCancelled:
		return true
	}
	return false
}

// IsFinal reports whether s is a final state: Filled, Auctioned,
// ReturnedToVenue, Cured or Cancelled.
func (s RequestState) IsFinal() bool {
	switch s {
	case RequestStateFilled, RequestStateAuctioned, RequestStateReturnedToVenue,
		RequestStateCured, RequestStateCancelled:
		return true
	}
	return false
}

// String returns the canonical string form.
func (s RequestState) String() string { return string(s) }

// ParseRequestState parses the canonical string form of a request state.
func ParseRequestState(v string) (RequestState, error) {
	s := RequestState(v)
	if !s.IsValid() {
		return "", fmt.Errorf("%w: request state %q", ErrInvalidValue, v)
	}
	return s, nil
}

// CancelReason says why a LiquidationRequest ended in Cancelled (D-14).
type CancelReason string

// Cancel reasons.
const (
	// CancelReasonVenueCancelled means the venue withdrew the request.
	CancelReasonVenueCancelled CancelReason = "venue_cancelled"
	// CancelReasonLiquidatedElsewhere means the position was liquidated or
	// repaid outside the facility.
	CancelReasonLiquidatedElsewhere CancelReason = "liquidated_elsewhere"
)

// IsValid reports whether r is a known cancel reason.
func (r CancelReason) IsValid() bool {
	return r == CancelReasonVenueCancelled || r == CancelReasonLiquidatedElsewhere
}

// String returns the canonical string form.
func (r CancelReason) String() string { return string(r) }

// AuctionState is the state of a ReopeningAuction: Scheduled, then Collecting
// bids from the reopening event, then Cleared at cutoff with or without fills.
type AuctionState string

// Auction states.
const (
	AuctionStateScheduled  AuctionState = "scheduled"
	AuctionStateCollecting AuctionState = "collecting"
	AuctionStateCleared    AuctionState = "cleared"
)

// IsValid reports whether s is a known auction state.
func (s AuctionState) IsValid() bool {
	return s == AuctionStateScheduled || s == AuctionStateCollecting || s == AuctionStateCleared
}

// String returns the canonical string form.
func (s AuctionState) String() string { return string(s) }
