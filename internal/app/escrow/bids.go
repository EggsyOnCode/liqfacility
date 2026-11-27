package escrow

import (
	"context"
	"errors"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// afterResolution reacts to a request whose legs are all final: the settled legs
// are drawn from their locks in the ledger, then bid locks with no leg left in
// flight are released (D-56).
func (s *Service) afterResolution(ctx context.Context, id shared.RequestID, at time.Time) error {
	bids, err := s.syncFills(ctx, id, at)
	if err != nil || !bids {
		return err
	}
	return s.releaseBidLocks(ctx, at)
}

// afterAuctionStep releases bid locks after an auction leg was refused or dropped.
func (s *Service) afterAuctionStep(ctx context.Context, auction bool, at time.Time) error {
	if !auction {
		return nil
	}
	return s.releaseBidLocks(ctx, at)
}

// syncFills draws the proceeds of every settled leg of the request from its lock
// in the ledger (FR-ESC-03, D-55). It is idempotent per fill ID. It reports
// whether a settled leg was paid from a bid lock.
func (s *Service) syncFills(ctx context.Context, id shared.RequestID, at time.Time) (bool, error) {
	var legs []events.FillLeg
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		req, _, err := tx.Requests().Load(ctx, id)
		if errors.Is(err, shared.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, l := range req.Legs() {
			if att, ok := req.LegAttempt(l.FillID); ok && att.State == liquidation.LegStateSettled {
				legs = append(legs, l)
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	bids := false
	for _, l := range legs {
		proceeds, err := shared.Notional(l.Quantity, l.Price, shared.RoundDown)
		if err != nil {
			return bids, err
		}
		ref := commitmentRef(l.CommitmentID)
		if l.BidID != "" {
			ref, bids = bidRef(l.BidID), true
		}
		if proceeds.Sign() <= 0 {
			continue
		}
		err = s.withAccount(ctx, l.ProviderID, func(a *escrow.ProviderAccount) ([]events.DomainEvent, error) {
			return a.RecordFillSettled(ref, l.FillID, proceeds, at)
		})
		if err != nil {
			return bids, err
		}
	}
	return bids, nil
}

// bidScan is what releaseBidLocks learns from the repositories.
type bidScan struct {
	busy     map[string]bool
	toSync   []shared.RequestID
	deferred bool
}

// scanBids finds the bids that still matter: bids of an open auction, bids with a
// leg in flight, and requests whose settled legs are not yet drawn. While an
// auction has cleared but Liquidation has not yet decided every order (D-68) the
// scan defers, because the legs of the undecided orders are not visible yet.
func (s *Service) scanBids(ctx context.Context, tx ports.Tx, assets []shared.AssetID) (bidScan, error) {
	sc := bidScan{busy: map[string]bool{}}
	for _, asset := range assets {
		a, _, _, err := tx.Auctions().Open(ctx, asset)
		if err == nil {
			for _, b := range a.Bids() {
				sc.busy[b.ID.String()] = true
			}
		} else if !errors.Is(err, shared.ErrNotFound) {
			return sc, err
		}
		undecided, err := s.undecided(ctx, tx, asset)
		if err != nil {
			return sc, err
		}
		sc.deferred = sc.deferred || undecided
		if err := s.scanSettling(ctx, tx, asset, &sc); err != nil {
			return sc, err
		}
	}
	return sc, nil
}

// undecided reports whether a request of the asset sits InAuction although its auction has cleared.
func (s *Service) undecided(ctx context.Context, tx ports.Tx, asset shared.AssetID) (bool, error) {
	ids, err := tx.Requests().ByAsset(ctx, asset, shared.RequestStateInAuction)
	if err != nil {
		return false, err
	}
	for _, id := range ids {
		req, _, err := tx.Requests().Load(ctx, id)
		if err != nil {
			return false, err
		}
		aid, _ := req.AuctionID()
		a, _, err := tx.Auctions().Load(ctx, aid)
		if err != nil {
			return false, err
		}
		if a.State() != shared.AuctionStateCollecting {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) scanSettling(ctx context.Context, tx ports.Tx, asset shared.AssetID, sc *bidScan) error {
	ids, err := tx.Requests().ByAsset(ctx, asset, shared.RequestStateSettling)
	if err != nil {
		return err
	}
	for _, id := range ids {
		req, _, err := tx.Requests().Load(ctx, id)
		if err != nil {
			return err
		}
		for _, l := range req.Legs() {
			if l.BidID == "" {
				continue
			}
			att, _ := req.LegAttempt(l.FillID)
			if att.State == liquidation.LegStatePending {
				sc.busy[l.BidID.String()] = true
			} else if att.State == liquidation.LegStateSettled {
				sc.toSync = append(sc.toSync, id)
			}
		}
	}
	return nil
}

type bidLock struct {
	provider shared.ProviderID
	ref      escrow.LockRef
}

// releaseBidLocks releases every bid lock whose bid is out of its auction and has
// no leg in flight: a losing bid at once, a filled bid once its legs settled,
// failed, were refused or dropped (FR-AUC-04, D-56, D-59).
func (s *Service) releaseBidLocks(ctx context.Context, at time.Time) error {
	assets, err := s.env.Assets.Assets(ctx)
	if err != nil {
		return err
	}
	var sc bidScan
	err = s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		var err error
		sc, err = s.scanBids(ctx, tx, assets)
		return err
	})
	if err != nil || sc.deferred {
		return err
	}
	for _, id := range sc.toSync {
		if _, err := s.syncFills(ctx, id, at); err != nil {
			return err
		}
	}
	var locks []bidLock
	err = s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		ids, err := tx.Providers().List(ctx)
		if err != nil {
			return err
		}
		for _, id := range ids {
			a, _, err := tx.Providers().Load(ctx, id)
			if err != nil {
				return err
			}
			for _, l := range a.Locks() {
				if l.Ref.Purpose == events.LockPurposeBid && !l.Released && !sc.busy[l.Ref.ID] {
					locks = append(locks, bidLock{provider: id, ref: l.Ref})
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, l := range locks {
		if err := s.release(ctx, l.provider, l.ref, "", at); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
