package liquidation

import (
	"context"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Status returns the current view of a request, or shared.ErrNotFound.
func (s *Service) Status(ctx context.Context, id shared.RequestID) (app.RequestView, error) {
	var out app.RequestView
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		r, _, err := tx.Requests().Load(ctx, id)
		if err != nil {
			return err
		}
		out = viewOf(r)
		return nil
	})
	return out, err
}

// FindByPosition returns the views of every request ever submitted for the venue
// position, children included, oldest first (FR-LIQ-15, D-49, D-58).
func (s *Service) FindByPosition(ctx context.Context, venue shared.VenueID, pos shared.PositionID) ([]app.RequestView, error) {
	out := []app.RequestView{}
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		ids, err := tx.Requests().ByPosition(ctx, venue, pos)
		if err != nil {
			return err
		}
		for _, id := range ids {
			r, _, err := tx.Requests().Load(ctx, id)
			if err != nil {
				return err
			}
			out = append(out, viewOf(r))
		}
		return nil
	})
	return out, err
}

// viewOf is the read model of a request.
func viewOf(r *liquidation.Request) app.RequestView {
	parent, _ := r.ParentID()
	reason, _ := r.CancelReason()
	filled := shared.ZeroQuantity()
	var fills []shared.FillID
	for _, l := range r.Legs() {
		fills = append(fills, l.FillID)
		if att, ok := r.LegAttempt(l.FillID); ok && att.State == liquidation.LegStateSettled {
			filled, _ = filled.Add(l.Quantity)
		}
	}
	return app.RequestView{
		RequestID: r.ID(), ParentRequestID: parent, VenueID: r.Venue(), PositionID: r.Position(), Asset: r.Asset(),
		State: r.State(), CancelReason: reason, Quantity: r.Quantity(), FilledQuantity: filled, MaxDiscount: r.MaxDiscount(),
		EligibleAt: r.EligibleAt(), Sequence: r.Sequence(), Shortfall: r.Shortfall(), FillIDs: fills, UpdatedAt: r.UpdatedAt(),
	}
}
