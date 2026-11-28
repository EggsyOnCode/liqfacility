package scheduler

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// maintain applies time to the asset's capacity book and queue: activation, the
// retry of fill decisions, TTL and window expiry, and the drain of the queue
// (D-67 steps 4 and 5).
func (s *Service) maintain(ctx context.Context, asset shared.AssetID, now time.Time) error {
	for _, step := range []func(context.Context, shared.AssetID, time.Time) error{
		s.p.Capacity.Activate, s.p.Liquidity.RetryFills, s.p.Capacity.Expire, s.p.Liquidity.Drain,
	} {
		if err := step(ctx, asset, now); err != nil {
			return err
		}
	}
	return nil
}

// record stores and publishes the phase at now without a transition: the first
// tick of an asset (FR-MKT-05, D-52).
func (s *Service) record(ctx context.Context, market *schedule.Market, asset shared.AssetID, now time.Time) error {
	halts, err := s.halts(ctx, now, now)
	if err != nil {
		return err
	}
	ps, err := market.PhaseAt(asset, now, halts)
	if err != nil {
		return err
	}
	return s.publish(ctx, asset, ps.Phase, ps.ValidUntil, now, nil)
}

// pending is the transitions of one asset still to be applied in a tick.
type pending struct {
	asset shared.AssetID
	trs   []schedule.Transition
}

// phases records the phase of the assets the scheduler sees for the first time
// and applies the transitions in (cursor, now] of the others (D-67 steps 1 to 3).
func (s *Service) phases(ctx context.Context, market *schedule.Market, cursor time.Time, assets []shared.AssetID, now time.Time) error {
	var todo []*pending
	for _, asset := range assets {
		_, known, err := s.assetState(ctx, asset)
		if err != nil {
			return err
		}
		if cursor.IsZero() || !known {
			if err := s.record(ctx, market, asset, now); err != nil {
				return err
			}
			continue
		}
		halts, err := s.halts(ctx, cursor, now)
		if err != nil {
			return err
		}
		trs, err := market.Transitions(asset, cursor, now, halts)
		if err != nil {
			return err
		}
		todo = append(todo, &pending{asset: asset, trs: trs})
	}
	return s.advance(ctx, todo, now)
}

// advance walks the instants of the tick in ascending order. At one instant every
// auction due to close clears first, then the transitions are applied; both in
// ascending asset order. A transition into Reopening opens its auction through
// the MarketPhaseChanged handler (D-67 c), so an auction opened by this tick that
// is already due clears in a later round.
func (s *Service) advance(ctx context.Context, todo []*pending, now time.Time) error {
	for {
		due, at, ok, err := s.nextInstant(ctx, todo, now)
		if err != nil || !ok {
			return err
		}
		for _, p := range todo {
			if d, open := due[p.asset]; open && !d.After(at) {
				if err := s.p.Auctions.ClearDue(ctx, p.asset, at); err != nil {
					return err
				}
			}
		}
		for _, p := range todo {
			if len(p.trs) > 0 && p.trs[0].At.Equal(at) {
				tr := p.trs[0]
				p.trs = p.trs[1:]
				if err := s.apply(ctx, p.asset, tr); err != nil {
					return err
				}
			}
		}
	}
}

// nextInstant is the earliest instant not after now at which an asset has a
// transition or an open auction to clear, with the cutoffs of the open auctions.
func (s *Service) nextInstant(ctx context.Context, todo []*pending, now time.Time) (map[shared.AssetID]time.Time, time.Time, bool, error) {
	due := map[shared.AssetID]time.Time{}
	var at time.Time
	found := false
	consider := func(t time.Time) {
		if !found || t.Before(at) {
			at, found = t, true
		}
	}
	for _, p := range todo {
		if len(p.trs) > 0 {
			consider(p.trs[0].At)
		}
		d, open, err := s.p.Auctions.DueAt(ctx, p.asset)
		if err != nil {
			return nil, time.Time{}, false, err
		}
		if open && !d.After(now) {
			due[p.asset] = d
			consider(d)
		}
	}
	return due, at, found, nil
}

// apply publishes and persists one transition together with its event. A
// transition already persisted (a restart in the middle of a tick) is skipped, so
// each one is emitted once (FR-MKT-05).
func (s *Service) apply(ctx context.Context, asset shared.AssetID, tr schedule.Transition) error {
	st, known, err := s.assetState(ctx, asset)
	if err != nil {
		return err
	}
	if known && !tr.At.After(st.PublishedAt) {
		return nil
	}
	ev, err := tr.Event(asset)
	if err != nil {
		return err
	}
	return s.publish(ctx, asset, tr.To, tr.ValidUntil, tr.At, ev)
}

// publish tells the PhaseOracle the phase with its validUntil (D-25) and stores
// it as the asset's state, with the event of the transition if there is one. A
// failed publication leaves the stored state alone, so the next tick retries.
func (s *Service) publish(ctx context.Context, asset shared.AssetID, phase shared.MarketPhase, validUntil, at time.Time, ev events.DomainEvent) error {
	until := validUntil.Add(s.env.Cfg.PhaseValidUntilMargin).UTC()
	if err := s.env.Venue.PublishPhase(ctx, asset, phase, until); err != nil {
		return err
	}
	return s.env.Do(ctx, func(tx ports.Tx) error {
		st, ver, err := tx.SchedulerState().Load(ctx)
		if err != nil {
			return err
		}
		var keys []string
		for _, a := range st.Assets {
			if a.Asset == asset {
				keys = a.CoverageTriggers // the coverage keys survive a phase publication (FR-COV-05)
			}
		}
		st.Assets = upsert(st.Assets, ports.AssetPhaseState{Asset: asset, Phase: phase, ValidUntil: until, PublishedAt: at.UTC(), CoverageTriggers: keys})
		if err := tx.SchedulerState().Save(ctx, st, ver); err != nil {
			return err
		}
		if ev == nil {
			return nil
		}
		return tx.Outbox().Append(ctx, ev)
	})
}

// refresh republishes the phase before its validUntil lapses and refreshes the
// queue marks of the asset (D-25, D-65; D-67 step 7).
func (s *Service) refresh(ctx context.Context, market *schedule.Market, asset shared.AssetID, now time.Time) error {
	st, known, err := s.assetState(ctx, asset)
	if err != nil {
		return err
	}
	if known && st.ValidUntil.Sub(now) <= s.env.Cfg.PhaseValidUntilMargin {
		halts, err := s.halts(ctx, now, now)
		if err != nil {
			return err
		}
		ps, err := market.PhaseAt(asset, now, halts)
		if err != nil {
			return err
		}
		if err := s.publish(ctx, asset, st.Phase, ps.ValidUntil, now, nil); err != nil {
			return err
		}
	}
	return s.p.Liquidity.RefreshMarks(ctx, asset, now)
}
