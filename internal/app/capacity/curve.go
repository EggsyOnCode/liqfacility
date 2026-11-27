package capacity

import (
	"context"
	"errors"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// CapacityCurve returns the available capacity of the asset at the instant
// (FR-COM-09). An asset with no commitments has an empty curve.
func (s *Service) CapacityCurve(ctx context.Context, asset shared.AssetID, at time.Time) (app.CapacityCurve, error) {
	if err := s.env.InUniverse(ctx, asset); err != nil {
		return app.CapacityCurve{}, err
	}
	out := app.CapacityCurve{Asset: asset, At: at.UTC()}
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		book, _, err := tx.CapacityBooks().Load(ctx, asset)
		if errors.Is(err, shared.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, t := range book.Curve(at) {
			out.Tiers = append(out.Tiers, app.CapacityTier{Discount: t.Discount, Quantity: t.Quantity, Cumulative: t.Cumulative})
		}
		return nil
	})
	return out, err
}
