package facility

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// unimplemented is the red-phase stand-in for every service; the implementer
// replaces it with the sub-package implementations and deletes this file.
type unimplemented struct{}

func (unimplemented) RegisterProvider(context.Context, app.RegisterProvider) (shared.ProviderID, error) {
	return "", ErrUnimplemented
}

func (unimplemented) PostCommitment(context.Context, app.PostCommitment) (shared.CommitmentID, error) {
	return "", ErrUnimplemented
}

func (unimplemented) CancelCommitment(context.Context, app.CancelCommitment) error {
	return ErrUnimplemented
}

func (unimplemented) CapacityCurve(context.Context, shared.AssetID, time.Time) (app.CapacityCurve, error) {
	return app.CapacityCurve{}, ErrUnimplemented
}

func (unimplemented) Submit(context.Context, app.SubmitLiquidation) (shared.RequestID, error) {
	return "", ErrUnimplemented
}

func (unimplemented) Cure(context.Context, app.CureLiquidation) error { return ErrUnimplemented }

func (unimplemented) Cancel(context.Context, app.CancelLiquidation) error { return ErrUnimplemented }

func (unimplemented) Status(context.Context, shared.RequestID) (app.RequestView, error) {
	return app.RequestView{}, ErrUnimplemented
}

func (unimplemented) FindByPosition(context.Context, shared.VenueID, shared.PositionID) ([]app.RequestView, error) {
	return nil, ErrUnimplemented
}

func (unimplemented) PlaceBid(context.Context, app.PlaceBid) (shared.BidID, error) {
	return "", ErrUnimplemented
}

func (unimplemented) Indicative(context.Context, shared.AssetID) (app.IndicativeView, error) {
	return app.IndicativeView{}, ErrUnimplemented
}

func (unimplemented) Deposit(context.Context, app.Deposit) error { return ErrUnimplemented }

func (unimplemented) Withdraw(context.Context, app.Withdraw) error { return ErrUnimplemented }

func (unimplemented) Balance(context.Context, shared.ProviderID) (app.BalanceView, error) {
	return app.BalanceView{}, ErrUnimplemented
}

func (unimplemented) Reconcile(context.Context) (app.ReconciliationReport, error) {
	return app.ReconciliationReport{}, ErrUnimplemented
}

func (unimplemented) RunDue(context.Context, time.Time) error { return ErrUnimplemented }

func (unimplemented) Tick(context.Context, time.Time) error { return ErrUnimplemented }
