package escrow

import (
	"fmt"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// InstructionForFill builds the instruction for one fill leg (FR-ESC-03, D-22, D-23): Lock is the commitment's
// or the bid's lock (exactly one must be set); Proceeds is quantity x price rounded DOWN (D-13).
func InstructionForFill(in FillInput) (Instruction, error) {
	leg := in.Leg
	if !in.VenueID.IsValid() || !in.PositionID.IsValid() || !in.Asset.IsValid() || !leg.FillID.IsValid() ||
		!leg.ProviderID.IsValid() || !leg.Quantity.IsValid() || leg.Quantity.IsZero() || !leg.Price.IsValid() {
		return Instruction{}, fmt.Errorf("%w: incomplete fill instruction input", shared.ErrInvalidValue)
	}
	lock, err := legLock(leg)
	if err != nil {
		return Instruction{}, err
	}
	proceeds, _ := shared.Notional(leg.Quantity, leg.Price, shared.RoundDown)
	return Instruction{
		FillID: leg.FillID, VenueID: in.VenueID, PositionID: in.PositionID, Asset: in.Asset,
		ProviderID: leg.ProviderID, Lock: lock, Quantity: leg.Quantity, Price: leg.Price, Proceeds: proceeds,
		ReferencePrice: in.ReferencePrice, MaxDiscount: in.MaxDiscount,
	}, nil
}

func legLock(leg events.FillLeg) (LockRef, error) {
	hasC, hasB := leg.CommitmentID != "", leg.BidID != ""
	switch {
	case hasC && !hasB:
		return LockRef{Purpose: events.LockPurposeCommitment, ID: leg.CommitmentID.String()}, nil
	case hasB && !hasC:
		return LockRef{Purpose: events.LockPurposeBid, ID: leg.BidID.String()}, nil
	}
	return LockRef{}, fmt.Errorf("%w: a fill leg needs exactly one of commitment ID and bid ID", shared.ErrInvalidValue)
}
