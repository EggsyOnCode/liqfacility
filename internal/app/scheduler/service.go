// Package scheduler implements app.Scheduler (SRS 4.1, D-11, D-52, D-67): it
// turns clock ticks into phase transitions with an exactly-once cursor, opens and
// clears the reopening auctions at their instants, applies time to the capacity
// books, runs due settlements, republishes the phase before its validUntil
// lapses, refreshes queue marks and runs the reconciliation job.
package scheduler

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Capacity is what the scheduler needs of the Capacity context.
type Capacity interface {
	// Activate activates the commitments whose window started, at the tick's reference price.
	Activate(ctx context.Context, asset shared.AssetID, now time.Time) error
	// Expire releases lapsed reservations and expires commitments past their window.
	Expire(ctx context.Context, asset shared.AssetID, now time.Time) error
}

// Auctions is what the scheduler needs of the Auction context.
type Auctions interface {
	// DueAt returns the cutoff of the asset's open auction.
	DueAt(ctx context.Context, asset shared.AssetID) (time.Time, bool, error)
	// ClearDue clears the asset's open auction at the instant when its cutoff has passed.
	ClearDue(ctx context.Context, asset shared.AssetID, at time.Time) error
}

// Liquidity is what the scheduler needs of the Liquidation context.
type Liquidity interface {
	// Drain serves the asset's queue while capacity lasts.
	Drain(ctx context.Context, asset shared.AssetID, now time.Time) error
	// RetryFills retries the fill decision of the asset's Reserved requests.
	RetryFills(ctx context.Context, asset shared.AssetID, now time.Time) error
	// RefreshMarks extends the queue marks of the asset's live requests.
	RefreshMarks(ctx context.Context, asset shared.AssetID, now time.Time) error
}

// Parts are the contexts the scheduler drives.
type Parts struct {
	// Capacity is the Capacity context.
	Capacity Capacity
	// Auctions is the Auction context.
	Auctions Auctions
	// Liquidity is the Liquidation context.
	Liquidity Liquidity
	// Settlement runs the due settlement legs (D-61).
	Settlement app.SettlementDriver
	// Escrow runs the reconciliation job (D-58).
	Escrow app.EscrowService
}

// Service implements app.Scheduler.
type Service struct {
	env *kit.Env
	p   Parts
}

var _ app.Scheduler = (*Service)(nil)

// New builds the scheduler over the shared environment and the contexts it drives.
func New(env *kit.Env, p Parts) *Service { return &Service{env: env, p: p} }

// sessions adapts the context-taking calendar port to the pure schedule's view.
type sessions struct {
	ctx context.Context
	cal ports.MarketCalendar
}

func (s sessions) Session(day time.Time) (time.Time, time.Time, bool, error) {
	return s.cal.Session(s.ctx, day)
}

// Tick processes everything due in (cursor, now] in the order of D-67 and then
// persists the cursor.
func (s *Service) Tick(ctx context.Context, now time.Time) error {
	now = now.UTC()
	st, err := s.state(ctx)
	if err != nil {
		return err
	}
	if !st.Cursor.IsZero() && now.Before(st.Cursor) {
		return fmt.Errorf("%w: tick at %s is before the cursor %s", shared.ErrInvalidValue, now.Format(time.RFC3339), st.Cursor.Format(time.RFC3339))
	}
	assets, err := s.env.Assets.Assets(ctx)
	if err != nil {
		return err
	}
	market, err := schedule.NewMarket(schedule.Config{
		Location: s.env.Cfg.Location, AuctionDuration: s.env.Cfg.AuctionDuration, Sessions: sessions{ctx: ctx, cal: s.env.Calendar},
	})
	if err != nil {
		return err
	}
	known := make(map[shared.AssetID]bool, len(st.Assets))
	for _, a := range st.Assets {
		known[a.Asset] = true
	}
	if err := s.phases(ctx, market, st.Cursor, assets, now); err != nil {
		return err
	}
	for _, asset := range assets {
		if err := s.maintain(ctx, asset, now); err != nil {
			return err
		}
	}
	if err := s.coverageTick(ctx, market, st.Cursor, known, assets, now); err != nil {
		return err
	}
	if err := s.p.Settlement.RunDue(ctx, now); err != nil {
		return err
	}
	for _, asset := range assets {
		if err := s.refresh(ctx, market, asset, now); err != nil {
			return err
		}
	}
	reconciled, err := s.reconcile(ctx, st, now)
	if err != nil {
		return err
	}
	return s.finish(ctx, now, reconciled)
}

func (s *Service) state(ctx context.Context) (ports.SchedulerState, error) {
	var st ports.SchedulerState
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		var err error
		st, _, err = tx.SchedulerState().Load(ctx)
		return err
	})
	return st, err
}

func (s *Service) assetState(ctx context.Context, asset shared.AssetID) (ports.AssetPhaseState, bool, error) {
	st, err := s.state(ctx)
	if err != nil {
		return ports.AssetPhaseState{}, false, err
	}
	for _, a := range st.Assets {
		if a.Asset == asset {
			return a, true, nil
		}
	}
	return ports.AssetPhaseState{}, false, nil
}

// halts reads the halts that shape the window (from, to], looking back one
// auction duration (D-90).
func (s *Service) halts(ctx context.Context, from, to time.Time) ([]schedule.Halt, error) {
	return s.env.Halts.HaltsBetween(ctx, from.Add(-s.env.Cfg.AuctionDuration), to)
}

// finish persists the cursor and the reconciliation instant (D-52).
func (s *Service) finish(ctx context.Context, now time.Time, reconciled bool) error {
	return s.env.Do(ctx, func(tx ports.Tx) error {
		st, ver, err := tx.SchedulerState().Load(ctx)
		if err != nil {
			return err
		}
		if now.After(st.Cursor) {
			st.Cursor = now
		}
		if reconciled {
			st.LastReconciledAt = now
		}
		return tx.SchedulerState().Save(ctx, st, ver)
	})
}

// reconcile runs the reconciliation job when its interval has elapsed (D-58).
func (s *Service) reconcile(ctx context.Context, st ports.SchedulerState, now time.Time) (bool, error) {
	if !st.LastReconciledAt.IsZero() && now.Sub(st.LastReconciledAt) < s.env.Cfg.ReconciliationInterval {
		return false, nil
	}
	_, err := s.p.Escrow.Reconcile(ctx)
	return err == nil, err
}

// upsert stores the asset's state in ascending asset order (NFR-02).
func upsert(list []ports.AssetPhaseState, a ports.AssetPhaseState) []ports.AssetPhaseState {
	out := make([]ports.AssetPhaseState, 0, len(list)+1)
	for _, x := range list {
		if x.Asset != a.Asset {
			out = append(out, x)
		}
	}
	out = append(out, a)
	sort.Slice(out, func(i, j int) bool { return out[i].Asset.String() < out[j].Asset.String() })
	return out
}
