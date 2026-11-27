package liquidation

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// dueLeg is a settlement leg whose next attempt is due, with what its
// instruction needs.
type dueLeg struct {
	request     shared.RequestID
	venue       shared.VenueID
	position    shared.PositionID
	asset       shared.AssetID
	maxDiscount shared.BasisPoints
	leg         events.FillLeg
}

// RunDue attempts every settlement leg whose next attempt is due at or before
// now (D-61): per leg it asks FillSettled, executes outside any transaction and
// records the receipt or the failed attempt in a transaction. Requests are taken
// in (eligibility time, sequence) order and legs in fill ID order.
func (s *Service) RunDue(ctx context.Context, now time.Time) error {
	assets, err := s.env.Assets.Assets(ctx)
	if err != nil {
		return err
	}
	for _, asset := range assets {
		var ids []shared.RequestID
		err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
			var err error
			ids, err = tx.Requests().ByAsset(ctx, asset, shared.RequestStateSettling)
			return err
		})
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := s.settleDue(ctx, id, now); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) settleDue(ctx context.Context, id shared.RequestID, now time.Time) error {
	var due []dueLeg
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		req, _, err := tx.Requests().Load(ctx, id)
		if err != nil {
			return err
		}
		legs := map[shared.FillID]events.FillLeg{}
		for _, l := range req.Legs() {
			legs[l.FillID] = l
		}
		for _, fid := range req.DueLegs(now) {
			due = append(due, dueLeg{
				request: id, venue: req.Venue(), position: req.Position(), asset: req.Asset(),
				maxDiscount: req.MaxDiscount(), leg: legs[fid],
			})
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, d := range due {
		if err := s.attempt(ctx, d, now); err != nil {
			return err
		}
	}
	return nil
}

// attempt makes one settlement attempt of a leg and records its outcome.
func (s *Service) attempt(ctx context.Context, d dueLeg, now time.Time) error {
	ins, err := s.instruction(ctx, d)
	if err != nil {
		return s.recordFailed(ctx, d, err.Error(), now)
	}
	done, err := s.env.Settlement.FillSettled(ctx, ins.FillID)
	var rc ports.SettlementReceipt
	switch {
	case err != nil:
	case done:
		rc = ports.SettlementReceipt{Reference: "already-settled", FillID: ins.FillID, SettledAt: now, AlreadySettled: true, Amount: ins.Proceeds, BadDebt: shared.ZeroMoney()}
	default:
		rc, err = s.env.Settlement.Execute(ctx, ins)
	}
	if err != nil {
		return s.recordFailed(ctx, d, err.Error(), now)
	}
	return s.recordSettled(ctx, d, rc, now)
}

// instruction builds the settlement instruction of a leg (FR-ESC-03). The
// reference price is informational (D-69b): the latest observation, or the
// leg's own price when none is available.
func (s *Service) instruction(ctx context.Context, d dueLeg) (ports.SettlementInstruction, error) {
	ref := d.leg.Price
	if obs, err := s.env.Prices.Latest(ctx, d.asset); err == nil {
		ref = obs.Price
	}
	in, err := escrow.InstructionForFill(escrow.FillInput{
		VenueID: d.venue, PositionID: d.position, Asset: d.asset, Leg: d.leg, ReferencePrice: ref, MaxDiscount: d.maxDiscount,
	})
	if err != nil {
		return ports.SettlementInstruction{}, err
	}
	return ports.SettlementInstruction{
		FillID: in.FillID, VenueID: in.VenueID, PositionID: in.PositionID, Asset: in.Asset, ProviderID: in.ProviderID,
		Lock: ports.LockRef{Purpose: in.Lock.Purpose, ID: in.Lock.ID}, Quantity: in.Quantity, Price: in.Price,
		Proceeds: in.Proceeds, ReferencePrice: in.ReferencePrice, MaxDiscount: in.MaxDiscount,
	}, nil
}

// recordSettled stores a leg's receipt: the request moves on, and a commitment
// leg consumes its slice (FR-COM-06, D-23, D-49).
func (s *Service) recordSettled(ctx context.Context, d dueLeg, rc ports.SettlementReceipt, now time.Time) error {
	bad := rc.BadDebt
	if !bad.IsValid() {
		bad = shared.ZeroMoney()
	}
	at := rc.SettledAt
	if at.IsZero() {
		at = now
	}
	return s.record(ctx, d, now, func(req *liquidation.Request, phase shared.MarketPhase, b *bookState) (*liquidation.Request, []events.DomainEvent, error) {
		child, evs, err := req.RecordSettled(liquidation.LegReceipt{FillID: d.leg.FillID, Amount: rc.Amount, BadDebt: bad, SettledAt: at.UTC()}, phase, now)
		if err != nil || d.leg.ReservationID == "" {
			return child, evs, err
		}
		bev, err := b.book.Consume(d.leg.ReservationID, d.leg.Quantity, now)
		return child, append(bev, evs...), err
	})
}

// recordFailed stores a failed attempt; when it is the leg's last, the slices of
// the failed legs are released (FR-LIQ-13, D-23, D-61).
func (s *Service) recordFailed(ctx context.Context, d dueLeg, text string, now time.Time) error {
	policy := liquidation.RetryPolicy{MaxRetries: s.env.Cfg.SettlementMaxRetries, Backoff: s.env.Cfg.SettlementRetryBackoff}
	return s.record(ctx, d, now, func(req *liquidation.Request, phase shared.MarketPhase, b *bookState) (*liquidation.Request, []events.DomainEvent, error) {
		slices := map[shared.FillID]shared.ReservationID{}
		for _, l := range req.Legs() {
			slices[l.FillID] = l.ReservationID
		}
		child, evs, err := req.RecordFailed(d.leg.FillID, text, policy, phase, now)
		if err != nil {
			return child, evs, err
		}
		failed, ok := kit.First[events.SettlementFailed](evs)
		if !ok {
			return child, evs, nil
		}
		var rel []events.DomainEvent
		for _, fid := range failed.FailedFillIDs {
			if rid := slices[fid]; rid != "" {
				bev, err := b.book.Release(rid, events.ReleaseReasonSettlementFailed, now)
				if err != nil {
					return nil, nil, err
				}
				rel = append(rel, bev...)
			}
		}
		return child, append(evs, rel...), nil
	})
}

// record runs one leg outcome in a transaction. An outcome that no longer
// applies (the leg or request already resolved) is ignored.
func (s *Service) record(ctx context.Context, d dueLeg, now time.Time, op func(*liquidation.Request, shared.MarketPhase, *bookState) (*liquidation.Request, []events.DomainEvent, error)) error {
	return s.env.Do(ctx, func(tx ports.Tx) error {
		req, rv, err := tx.Requests().Load(ctx, d.request)
		if err != nil {
			return err
		}
		phase, err := kit.PhaseOf(ctx, tx, d.asset)
		if err != nil {
			return err
		}
		var b *bookState
		if d.leg.ReservationID != "" {
			if b, err = s.loadBook(ctx, tx, d.asset); err != nil {
				return err
			}
		}
		child, evs, err := op(req, phase, b)
		if err != nil {
			return ignoreTransition(err)
		}
		if b != nil {
			if err := b.save(ctx, tx); err != nil {
				return err
			}
		}
		q, qv, err := kit.LoadQueue(ctx, tx, s.env.Cfg, d.asset)
		if err != nil {
			return err
		}
		if err := tx.Requests().Save(ctx, req, d.request, rv); err != nil {
			return err
		}
		if child != nil {
			if err := tx.Requests().Save(ctx, child, child.ID(), 0); err != nil {
				return err
			}
		}
		if err := kit.SyncQueue(q, req, child); err != nil {
			return err
		}
		if err := tx.Queues().Save(ctx, q, d.asset, qv); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, evs...)
	})
}
