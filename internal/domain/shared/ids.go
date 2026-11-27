package shared

import "fmt"

// Identifiers are opaque non-empty strings issued by the IDGenerator port (or,
// for PositionID and VenueID, by the lending venue). Distinct named types stop a
// RequestID being passed where a FillID is expected. The zero value (empty
// string) is invalid and rejected by every constructor (NFR-08).

func newID[T ~string](kind, s string) (T, error) {
	if s == "" {
		return "", fmt.Errorf("%w: empty %s id", ErrInvalidValue, kind)
	}
	return T(s), nil
}

// ProviderID identifies a capital provider or registered liquidator (a ProviderAccount).
type ProviderID string

// NewProviderID validates that s is non-empty.
func NewProviderID(s string) (ProviderID, error) { return newID[ProviderID]("provider", s) }

// IsValid reports whether id is non-empty.
func (id ProviderID) IsValid() bool { return id != "" }

// String returns the identifier text.
func (id ProviderID) String() string { return string(id) }

// CommitmentID identifies a Commitment within a CapacityBook.
type CommitmentID string

// NewCommitmentID validates that s is non-empty.
func NewCommitmentID(s string) (CommitmentID, error) { return newID[CommitmentID]("commitment", s) }

// IsValid reports whether id is non-empty.
func (id CommitmentID) IsValid() bool { return id != "" }

// String returns the identifier text.
func (id CommitmentID) String() string { return string(id) }

// ReservationID identifies a Reservation slice held against one Commitment.
type ReservationID string

// NewReservationID validates that s is non-empty.
func NewReservationID(s string) (ReservationID, error) { return newID[ReservationID]("reservation", s) }

// IsValid reports whether id is non-empty.
func (id ReservationID) IsValid() bool { return id != "" }

// String returns the identifier text.
func (id ReservationID) String() string { return string(id) }

// RequestID identifies a LiquidationRequest.
type RequestID string

// NewRequestID validates that s is non-empty.
func NewRequestID(s string) (RequestID, error) { return newID[RequestID]("liquidation request", s) }

// IsValid reports whether id is non-empty.
func (id RequestID) IsValid() bool { return id != "" }

// String returns the identifier text.
func (id RequestID) String() string { return string(id) }

// PositionID identifies a borrower Position at one lending venue. The type only
// requires non-empty text; the text form is the venue's. For the evm venues
// (RefVenue and the Morpho adapter, D-48) it is the borrower address: "0x" plus
// 40 hex digits, lower-case when the facility produces it, any case accepted on
// input and normalised to lower case by the evm adapter, which rejects other
// text with ErrInvalidValue (D-64). The on-chain positionId is that address
// left-padded to 32 bytes. simledger venues use any non-empty text.
type PositionID string

// NewPositionID validates that s is non-empty.
func NewPositionID(s string) (PositionID, error) { return newID[PositionID]("position", s) }

// IsValid reports whether id is non-empty.
func (id PositionID) IsValid() bool { return id != "" }

// String returns the identifier text.
func (id PositionID) String() string { return string(id) }

// VenueID identifies a lending venue; carried on every SettlementInstruction so the evm adapter can route the fill (D-22).
type VenueID string

// NewVenueID validates that s is non-empty.
func NewVenueID(s string) (VenueID, error) { return newID[VenueID]("venue", s) }

// IsValid reports whether id is non-empty.
func (id VenueID) IsValid() bool { return id != "" }

// String returns the identifier text.
func (id VenueID) String() string { return string(id) }

// BidID identifies a bid in a reopening auction.
type BidID string

// NewBidID validates that s is non-empty.
func NewBidID(s string) (BidID, error) { return newID[BidID]("bid", s) }

// IsValid reports whether id is non-empty.
func (id BidID) IsValid() bool { return id != "" }

// String returns the identifier text.
func (id BidID) String() string { return string(id) }

// AuctionID identifies a ReopeningAuction.
type AuctionID string

// NewAuctionID validates that s is non-empty.
func NewAuctionID(s string) (AuctionID, error) { return newID[AuctionID]("auction", s) }

// IsValid reports whether id is non-empty.
func (id AuctionID) IsValid() bool { return id != "" }

// String returns the identifier text.
func (id AuctionID) String() string { return string(id) }

// FillID identifies a Fill; it is also the on-chain fill ID that makes settlement idempotent (D-23).
type FillID string

// NewFillID validates that s is non-empty.
func NewFillID(s string) (FillID, error) { return newID[FillID]("fill", s) }

// IsValid reports whether id is non-empty.
func (id FillID) IsValid() bool { return id != "" }

// String returns the identifier text.
func (id FillID) String() string { return string(id) }
