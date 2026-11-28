package runner

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// defaultHealthFactorBP is the health factor of a submit_liquidation that gives none (the L11 driver's default).
const defaultHealthFactorBP = 9000

// actionLog remembers the ids that earlier actions created.
type actionLog struct {
	actions  map[string]scenario.Action
	requests map[string]shared.RequestID
	commits  map[string]shared.CommitmentID
}

func newActionLog() actionLog {
	return actionLog{actions: map[string]scenario.Action{}, requests: map[string]shared.RequestID{}, commits: map[string]shared.CommitmentID{}}
}

// registerProvider registers and funds one scenario provider.
func (d *driver) registerProvider(ctx context.Context, p scenario.Provider) error {
	id, err := d.sys.Facility.Capacity.RegisterProvider(ctx, app.RegisterProvider{
		IdempotencyKey: "setup-register-" + p.ID, DisplayName: p.DisplayName, SettlementAddress: p.SettlementAddress,
	})
	if err != nil {
		return fmt.Errorf("backtest: registering provider %s: %w", p.ID, err)
	}
	d.providers[p.ID] = id
	amount, err := shared.ParseMoney(p.Deposit)
	if err != nil {
		return fmt.Errorf("backtest: deposit of provider %s: %w", p.ID, err)
	}
	if err := d.sys.Facility.Escrow.Deposit(ctx, app.Deposit{IdempotencyKey: "setup-deposit-" + p.ID, ProviderID: id, Amount: amount}); err != nil {
		return fmt.Errorf("backtest: funding provider %s: %w", p.ID, err)
	}
	return nil
}

// act runs one action through the application services. A credential override
// models an API authentication probe and is skipped; a refusal by the
// application is skipped; anything else stops the run.
func (d *driver) act(ctx context.Context, a scenario.Action) error {
	if a.Credential != "" {
		return nil
	}
	d.acts.actions[a.Ref] = a
	err := d.dispatch(ctx, a)
	if err == nil || isRefusal(err) {
		return nil
	}
	return fmt.Errorf("backtest: action %s: %w", a.Ref, err)
}

var refusals = []error{
	shared.ErrMarketOpen, shared.ErrWindowBinding, shared.ErrInsufficientEscrow, shared.ErrInvalidTransition,
	shared.ErrStalePrice, shared.ErrConflict, shared.ErrInvalidValue, shared.ErrNotFound,
}

func isRefusal(err error) bool {
	for _, r := range refusals {
		if errors.Is(err, r) {
			return true
		}
	}
	return false
}

func (d *driver) dispatch(ctx context.Context, a scenario.Action) error {
	switch a.Kind {
	case scenario.ActionPostCommitment:
		return d.postCommitment(ctx, a)
	case scenario.ActionCancelCommitment:
		return d.cancelCommitment(ctx, a)
	case scenario.ActionSubmitLiquidation:
		return d.submit(ctx, a)
	case scenario.ActionCure, scenario.ActionCancelLiquidation:
		return d.reviseRequest(ctx, a)
	case scenario.ActionPlaceBid:
		return d.placeBid(ctx, a)
	case scenario.ActionDeposit, scenario.ActionWithdraw:
		return d.moveEscrow(ctx, a)
	}
	return fmt.Errorf("%w: action kind %q", shared.ErrInvalidValue, a.Kind)
}

func (d *driver) postCommitment(ctx context.Context, a scenario.Action) error {
	qty, err := shared.ParseQuantity(a.Quantity)
	if err != nil {
		return err
	}
	disc, err := shared.NewBasisPoints(a.DiscountBP)
	if err != nil {
		return err
	}
	fee, err := shared.NewBasisPoints(a.FeeBP)
	if err != nil {
		return err
	}
	win, err := shared.NewCapacityWindow(a.WindowStart, a.WindowEnd, d.sys.Config.MaxWindow)
	if err != nil {
		// D-140: a window the config cannot hold is a setup error, never an ordinary refusal; the
		// sentinel is dropped on purpose so the run fails instead of silently making no fills.
		return fmt.Errorf("commitment window %s..%s exceeds capacity.max_window %s or is invalid: %v",
			a.WindowStart.Format(time.RFC3339), a.WindowEnd.Format(time.RFC3339), d.sys.Config.MaxWindow, err)
	}
	id, err := d.sys.Facility.Capacity.PostCommitment(ctx, app.PostCommitment{
		IdempotencyKey: "scn-" + a.Ref, ProviderID: d.providers[a.Provider], Asset: d.assets[a.Asset],
		Window: win, Quantity: qty, Discount: disc, Fee: fee,
	})
	if err == nil {
		d.acts.commits[a.Ref] = id
	}
	return err
}

func (d *driver) cancelCommitment(ctx context.Context, a scenario.Action) error {
	target, ok := d.acts.actions[a.Target]
	id, known := d.acts.commits[a.Target]
	if !ok || !known {
		return nil
	}
	return d.sys.Facility.Capacity.CancelCommitment(ctx, app.CancelCommitment{
		IdempotencyKey: "scn-" + a.Ref, ProviderID: d.providers[target.Provider], Asset: d.assets[target.Asset], CommitmentID: id,
	})
}

func (d *driver) submit(ctx context.Context, a scenario.Action) error {
	cmd, err := d.submitCommand(a)
	if err != nil {
		return err
	}
	id, err := d.sys.Facility.Liquidation.Submit(ctx, cmd)
	if err == nil {
		d.acts.requests[a.Ref] = id
	}
	return err
}

func (d *driver) submitCommand(a scenario.Action) (app.SubmitLiquidation, error) {
	qty, err := shared.ParseQuantity(a.Quantity)
	if err != nil {
		return app.SubmitLiquidation{}, err
	}
	maxDisc, err := shared.NewBasisPoints(a.MaxDiscountBP)
	if err != nil {
		return app.SubmitLiquidation{}, err
	}
	health := a.HealthFactorBP
	if health == 0 {
		health = defaultHealthFactorBP
	}
	hf, err := shared.NewBasisPoints(health)
	if err != nil {
		return app.SubmitLiquidation{}, err
	}
	est := shared.ZeroMoney()
	if a.EstimatedShortfall != "" {
		if est, err = shared.ParseMoney(a.EstimatedShortfall); err != nil {
			return app.SubmitLiquidation{}, err
		}
	}
	eligible := a.EligibleAt
	if eligible.IsZero() {
		eligible = a.At
	}
	return app.SubmitLiquidation{
		IdempotencyKey: "scn-" + a.Ref, VenueID: shared.VenueID(a.Venue), PositionID: shared.PositionID(a.Position),
		Asset: d.assets[a.Asset], Quantity: qty, MaxDiscount: maxDisc, EligibleAt: eligible.UTC(), HealthFactor: hf, EstimatedShortfall: est,
	}, nil
}

// reviseRequest cures or cancels the request an earlier submit_liquidation created.
func (d *driver) reviseRequest(ctx context.Context, a scenario.Action) error {
	id, ok := d.acts.requests[a.Target]
	if !ok {
		return nil
	}
	venue := a.Venue
	if venue == "" {
		venue = d.acts.actions[a.Target].Venue
	}
	if a.Kind == scenario.ActionCure {
		return d.sys.Facility.Liquidation.Cure(ctx, app.CureLiquidation{IdempotencyKey: "scn-" + a.Ref, VenueID: shared.VenueID(venue), RequestID: id})
	}
	return d.sys.Facility.Liquidation.Cancel(ctx, app.CancelLiquidation{
		IdempotencyKey: "scn-" + a.Ref, VenueID: shared.VenueID(venue), RequestID: id, Reason: shared.CancelReason(a.Reason),
	})
}

func (d *driver) placeBid(ctx context.Context, a scenario.Action) error {
	limit, err := shared.ParsePrice(a.LimitPrice)
	if err != nil {
		return err
	}
	qty, err := shared.ParseQuantity(a.Quantity)
	if err != nil {
		return err
	}
	_, err = d.sys.Facility.Auction.PlaceBid(ctx, app.PlaceBid{
		IdempotencyKey: "scn-" + a.Ref, ProviderID: d.providers[a.Provider], Asset: d.assets[a.Asset], LimitPrice: limit, Quantity: qty,
	})
	return err
}

func (d *driver) moveEscrow(ctx context.Context, a scenario.Action) error {
	amount, err := shared.ParseMoney(a.Amount)
	if err != nil {
		return err
	}
	key, p := "scn-"+a.Ref, d.providers[a.Provider]
	if a.Kind == scenario.ActionDeposit {
		return d.sys.Facility.Escrow.Deposit(ctx, app.Deposit{IdempotencyKey: key, ProviderID: p, Amount: amount})
	}
	return d.sys.Facility.Escrow.Withdraw(ctx, app.Withdraw{IdempotencyKey: key, ProviderID: p, Amount: amount})
}
