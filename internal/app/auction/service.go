// Package auction implements the Reopening auction use cases of the application
// layer (SRS 7.1, FR-AUC-01..08): opening an auction at each reopening event for
// an asset with a queue, bids backed by locked escrow, the indicative view and
// the clear at the cutoff. Liquidation reacts to AuctionCleared, Escrow releases
// the bid locks (D-56).
package auction

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/auction"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Service implements app.AuctionService, the auction opening on a phase change
// and the scheduler-driven clear.
type Service struct {
	env *kit.Env
}

var _ app.AuctionService = (*Service)(nil)

// New builds the service over the shared environment.
func New(env *kit.Env) *Service { return &Service{env: env} }

func (s *Service) auctionConfig() auction.Config {
	return auction.Config{Duration: s.env.Cfg.AuctionDuration, IndicativeInterval: s.env.Cfg.IndicativeInterval}
}

const scopeBid = "PlaceBid"

// PlaceBid places a bid in the asset's open auction (FR-AUC-04, D-19). It
// validates against a copy of the auction, locks the full backing through
// Settlement.Lock outside any transaction, places the bid and unlocks as
// compensation when placing fails (D-L9-05).
func (s *Service) PlaceBid(ctx context.Context, cmd app.PlaceBid) (shared.BidID, error) {
	if cmd.IdempotencyKey == "" || !cmd.Quantity.IsValid() || cmd.Quantity.IsZero() || !cmd.LimitPrice.IsValid() {
		return "", fmt.Errorf("%w: a bid needs a key, a positive quantity and a limit price", shared.ErrInvalidValue)
	}
	if err := s.env.InUniverse(ctx, cmd.Asset); err != nil {
		return "", err
	}
	now := s.env.Now()
	var id shared.BidID
	var need shared.Money
	cached := false
	err := s.env.Do(ctx, func(tx ports.Tx) error {
		prev, found, err := kit.Lookup[shared.BidID](ctx, tx, scopeBid, cmd.IdempotencyKey)
		if err != nil || found {
			id, cached = prev, found
			return err
		}
		if id == "" {
			id = shared.BidID(s.env.IDs.New())
		}
		acct, _, err := tx.Providers().Load(ctx, cmd.ProviderID)
		if err != nil {
			return err
		}
		a, _, _, err := tx.Auctions().Open(ctx, cmd.Asset)
		if err != nil {
			return err
		}
		if _, err = a.PlaceBid(bidSpec(id, cmd), acct.Free(), now); err != nil {
			return err
		}
		need, err = shared.Notional(cmd.Quantity, cmd.LimitPrice, shared.RoundUp)
		return err
	})
	if err != nil || cached {
		return idOr(id, err), err
	}
	ref := ports.LockRef{Purpose: events.LockPurposeBid, ID: id.String()}
	if _, err := s.env.Settlement.Lock(ctx, ref, cmd.ProviderID, need); err != nil {
		return "", err
	}
	if err := s.place(ctx, cmd, id, now); err != nil {
		if _, uerr := s.env.Settlement.Unlock(ctx, ref); uerr != nil {
			err = errors.Join(err, uerr)
		}
		return "", err
	}
	return id, nil
}

func idOr(id shared.BidID, err error) shared.BidID {
	if err != nil {
		return ""
	}
	return id
}

func bidSpec(id shared.BidID, cmd app.PlaceBid) auction.BidSpec {
	return auction.BidSpec{ID: id, Provider: cmd.ProviderID, LimitPrice: cmd.LimitPrice, Quantity: cmd.Quantity}
}

func (s *Service) place(ctx context.Context, cmd app.PlaceBid, id shared.BidID, now time.Time) error {
	return s.env.Do(ctx, func(tx ports.Tx) error {
		acct, _, err := tx.Providers().Load(ctx, cmd.ProviderID)
		if err != nil {
			return err
		}
		a, aid, ver, err := tx.Auctions().Open(ctx, cmd.Asset)
		if err != nil {
			return err
		}
		evs, err := a.PlaceBid(bidSpec(id, cmd), acct.Free(), now)
		if err != nil {
			return err
		}
		if err := tx.Auctions().Save(ctx, a, aid, ver); err != nil {
			return err
		}
		if err := kit.Record(ctx, tx, scopeBid, cmd.IdempotencyKey, id); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, evs...)
	})
}

// Indicative returns the open auction's indicative clearing price and volume,
// computed on read at the latest interval boundary (FR-AUC-02, D-66).
func (s *Service) Indicative(ctx context.Context, asset shared.AssetID) (app.IndicativeView, error) {
	now := s.env.Now()
	var out app.IndicativeView
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		a, id, _, err := tx.Auctions().Open(ctx, asset)
		if err != nil {
			return err
		}
		ind, err := a.Indicative(now)
		if err != nil {
			return err
		}
		out = app.IndicativeView{
			AuctionID: id, Asset: asset, State: a.State(), ReferencePrice: a.ReferencePrice(),
			HasIndicative: ind.HasIndicative, IndicativePrice: ind.Price, IndicativeVolume: ind.Volume,
			CollectUntil: a.CollectUntil(), PublishedAt: ind.PublishedAt,
		}
		return nil
	})
	return out, err
}

// Handle opens the auction of an asset that enters the Reopening phase (FR-AUC-01).
func (s *Service) Handle(ctx context.Context, ev events.DomainEvent) error {
	if e, ok := ev.(events.MarketPhaseChanged); ok && e.To == shared.MarketPhaseReopening {
		return s.open(ctx, e.Asset, e.OccurredAt())
	}
	return nil
}

// open snapshots the asset's queue into a new auction at the instant and moves
// the queued requests to InAuction (FR-AUC-01, FR-AUC-03). An empty queue, an
// already open auction or a missing reference price opens nothing.
func (s *Service) open(ctx context.Context, asset shared.AssetID, at time.Time) error {
	obs, err := s.env.Prices.Latest(ctx, asset)
	if errors.Is(err, shared.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	var id shared.AuctionID
	return s.env.Do(ctx, func(tx ports.Tx) error {
		if _, _, _, err := tx.Auctions().Open(ctx, asset); err == nil || !errors.Is(err, shared.ErrNotFound) {
			return err
		}
		q, qv, err := tx.Queues().Load(ctx, asset)
		if errors.Is(err, shared.ErrNotFound) || (err == nil && q.Len() == 0) {
			return nil
		}
		if err != nil {
			return err
		}
		if id == "" {
			id = shared.AuctionID(s.env.IDs.New())
		}
		return s.openWith(ctx, tx, id, q, qv, obs.Price, at)
	})
}

func (s *Service) openWith(ctx context.Context, tx ports.Tx, id shared.AuctionID, q *liquidation.Queue, qv uint64, ref shared.Price, at time.Time) error {
	snapshot := q.Snapshot()
	reqs := make([]*liquidation.Request, len(snapshot))
	versions := make([]uint64, len(snapshot))
	orders := make([]auction.QueuedOrder, len(snapshot))
	for i, e := range snapshot {
		r, v, err := tx.Requests().Load(ctx, e.ID())
		if err != nil {
			return err
		}
		reqs[i], versions[i] = r, v
		orders[i] = auction.QueuedOrder{RequestID: r.ID(), Quantity: r.Quantity(), MaxDiscount: r.MaxDiscount()}
	}
	asset := q.Asset()
	a, err := auction.New(id, asset, s.auctionConfig())
	if err != nil {
		return err
	}
	evs, err := a.Open(at, ref, orders)
	if err != nil {
		return err
	}
	for i, r := range reqs {
		rev, err := r.EnterAuction(id, at)
		if err != nil {
			return err
		}
		evs = append(evs, rev...)
		if err := tx.Requests().Save(ctx, r, r.ID(), versions[i]); err != nil {
			return err
		}
	}
	if err := kit.SyncQueue(q, reqs...); err != nil {
		return err
	}
	if err := tx.Queues().Save(ctx, q, asset, qv); err != nil {
		return err
	}
	if err := tx.Auctions().Save(ctx, a, id, 0); err != nil {
		return err
	}
	return tx.Outbox().Append(ctx, evs...)
}

// DueAt returns the cutoff of the asset's open auction and true, or false when none is open.
func (s *Service) DueAt(ctx context.Context, asset shared.AssetID) (time.Time, bool, error) {
	var at time.Time
	found := false
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		a, _, _, err := tx.Auctions().Open(ctx, asset)
		if errors.Is(err, shared.ErrNotFound) {
			return nil
		}
		if err == nil {
			at, found = a.CollectUntil(), true
		}
		return err
	})
	return at, found, err
}

// ClearDue clears the asset's open auction when its cutoff is at or before the
// instant (FR-AUC-05..08). AuctionCleared leaves the aggregate out of
// Collecting in the same transaction (D-68).
func (s *Service) ClearDue(ctx context.Context, asset shared.AssetID, at time.Time) error {
	return s.env.Do(ctx, func(tx ports.Tx) error {
		a, id, ver, err := tx.Auctions().Open(ctx, asset)
		if errors.Is(err, shared.ErrNotFound) {
			return nil
		}
		if err != nil || at.Before(a.CollectUntil()) {
			return err
		}
		evs, err := a.Clear(at)
		if err != nil {
			return err
		}
		if err := tx.Auctions().Save(ctx, a, id, ver); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, evs...)
	})
}
