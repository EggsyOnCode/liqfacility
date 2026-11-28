package scheduler

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Coverage publication (FR-COV-01, FR-COV-05, FR-COV-06, FR-COV-12; PROVISIONAL D-113..D-117).

const (
	keyTransition = "transition:"
	keyInterval   = "interval:"
	keyEvent      = "event:"
	// keepKeys is how long transition and interval keys stay in the persisted state: a trigger of that kind can
	// only be due again inside (cursor, now], so older keys are dead weight.
	keepKeys = 48 * time.Hour
	// scanStep and scanLimit bound the search of the schedule for the target closed window.
	scanStep  = 4 * 24 * time.Hour
	scanLimit = 28 * 24 * time.Hour
)

func (s *Service) coverageOn() bool { return s.env.Cfg.CoveragePublishInterval > 0 }

func (s *Service) market(ctx context.Context) (*schedule.Market, error) {
	return schedule.NewMarket(schedule.Config{
		Location: s.env.Cfg.Location, AuctionDuration: s.env.Cfg.AuctionDuration, Sessions: sessions{ctx: ctx, cal: s.env.Calendar},
	})
}

// coverageTick publishes the coverage of every asset whose transition-into-Closed or interval trigger is due at
// now (FR-COV-05 a, b). known says which assets the scheduler already knew before this tick: a first tick emits
// no transition.
func (s *Service) coverageTick(ctx context.Context, market *schedule.Market, cursor time.Time, known map[shared.AssetID]bool, assets []shared.AssetID, now time.Time) error {
	if !s.coverageOn() {
		return nil
	}
	for _, asset := range assets {
		as, _, err := s.assetState(ctx, asset)
		if err != nil {
			return err
		}
		have := keySet(as.CoverageTriggers)
		var due []string
		primary := ""
		if known[asset] && !cursor.IsZero() {
			trs, err := s.transitions(ctx, market, asset, cursor, now)
			if err != nil {
				return err
			}
			for _, tr := range trs {
				if k := keyTransition + tr.At.UTC().Format(time.RFC3339); tr.To == shared.MarketPhaseClosed && !have[k] {
					due, primary = append(due, k), k
				}
			}
		}
		if k := keyInterval + s.intervalInstant(now).Format(time.RFC3339); !have[k] {
			due = append(due, k)
			if primary == "" {
				primary = k
			}
		}
		if len(due) == 0 {
			continue
		}
		if err := s.publishCoverage(ctx, market, asset, now, primary, due); err != nil {
			return err
		}
	}
	return nil
}

// transitions lists the asset's phase transitions in (from, to].
func (s *Service) transitions(ctx context.Context, market *schedule.Market, asset shared.AssetID, from, to time.Time) ([]schedule.Transition, error) {
	halts, err := s.halts(ctx, from, to)
	if err != nil {
		return nil, err
	}
	return market.Transitions(asset, from, to, halts)
}

// intervalInstant is the latest multiple of coverage.publish_interval since the Unix epoch not after now.
func (s *Service) intervalInstant(now time.Time) time.Time {
	step := int64(s.env.Cfg.CoveragePublishInterval)
	n := now.UnixNano()
	return time.Unix(0, n-((n%step)+step)%step).UTC()
}

// Handle reacts to the capacity events that trigger a coverage publication (FR-COV-05 c). It implements the
// scheduler's side of the facility's event fan-out.
func (s *Service) Handle(ctx context.Context, ev events.DomainEvent) error {
	if !s.coverageOn() {
		return nil
	}
	var asset shared.AssetID
	switch e := ev.(type) {
	case events.CommitmentPosted:
		asset = e.Asset
	case events.CommitmentExhausted:
		asset = e.Asset
	case events.CommitmentExpired:
		asset = e.Asset
	default:
		return nil
	}
	if err := s.env.InUniverse(ctx, asset); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil
		}
		return err
	}
	as, known, err := s.assetState(ctx, asset)
	if err != nil || !known {
		return err // the scheduler has not seen the asset yet: its first tick publishes
	}
	key := keyEvent + ev.EventID()
	if keySet(as.CoverageTriggers)[key] {
		return nil
	}
	market, err := s.market(ctx)
	if err != nil {
		return err
	}
	return s.publishCoverage(ctx, market, asset, s.env.Now(), key, []string{key})
}

// window is the target closed window of a coverage value (PROVISIONAL D-113).
type window struct {
	start time.Time
	// end is the first instant of the window's end (the transition into Open); zero when unknown.
	end time.Time
	// at is the instant the capacity is evaluated at.
	at time.Time
}

// targetWindow finds the closed window coverage is computed for: the current one in Closed and Reopening, the
// next one while Open.
func (s *Service) targetWindow(ctx context.Context, market *schedule.Market, asset shared.AssetID, now time.Time) (window, error) {
	halts, err := s.halts(ctx, now.Add(-scanLimit), now.Add(scanLimit))
	if err != nil {
		return window{}, err
	}
	ps, err := market.PhaseAt(asset, now, halts)
	if err != nil {
		return window{}, err
	}
	if ps.Phase == shared.MarketPhaseOpen {
		start, ok, err := s.scanForward(market, asset, now, halts, func(t schedule.Transition) bool { return t.From == shared.MarketPhaseOpen })
		if err != nil || !ok {
			return window{start: now, at: now}, err
		}
		end, _, err := s.scanForward(market, asset, start, halts, func(t schedule.Transition) bool { return t.To == shared.MarketPhaseOpen })
		return window{start: start, end: end, at: start}, err
	}
	w := window{start: now, at: now}
	for hi := now; now.Sub(hi) < scanLimit; hi = hi.Add(-scanStep) {
		trs, err := market.Transitions(asset, hi.Add(-scanStep), hi, halts)
		if err != nil {
			return window{}, err
		}
		found := false
		for i := len(trs) - 1; i >= 0; i-- {
			if trs[i].From == shared.MarketPhaseOpen {
				w.start, found = trs[i].At.UTC(), true
				break
			}
		}
		if found {
			break
		}
	}
	w.end, _, err = s.scanForward(market, asset, now, halts, func(t schedule.Transition) bool { return t.To == shared.MarketPhaseOpen })
	return w, err
}

// scanForward returns the instant of the first transition after from that satisfies match.
func (s *Service) scanForward(market *schedule.Market, asset shared.AssetID, from time.Time, halts []schedule.Halt, match func(schedule.Transition) bool) (time.Time, bool, error) {
	for lo := from; lo.Sub(from) < scanLimit; lo = lo.Add(scanStep) {
		trs, err := market.Transitions(asset, lo, lo.Add(scanStep), halts)
		if err != nil {
			return time.Time{}, false, err
		}
		for _, t := range trs {
			if match(t) {
				return t.At.UTC(), true, nil
			}
		}
	}
	return time.Time{}, false, nil
}

// publishCoverage computes the asset's coverage and publishes it (FR-COV-01, FR-COV-06). A stale price or a failed
// position read publishes nothing, counts a skip and records no key, so the trigger is retried later; a failed
// publication is an error and records no key either.
func (s *Service) publishCoverage(ctx context.Context, market *schedule.Market, asset shared.AssetID, now time.Time, primary string, due []string) error {
	win, err := s.targetWindow(ctx, market, asset, now)
	if err != nil {
		return err
	}
	obs, err := s.env.Reference(ctx, asset, now)
	if errors.Is(err, shared.ErrStalePrice) || errors.Is(err, shared.ErrNotFound) {
		s.skipped(asset, kit.CoverageSkipStalePrice)
		return nil
	}
	if err != nil {
		return err
	}
	positions, ok, err := s.coveragePositions(ctx, asset)
	if err != nil {
		return err
	}
	if !ok {
		s.skipped(asset, kit.CoverageSkipPositionRead)
		return nil
	}
	available, err := s.available(ctx, asset, win.at)
	if err != nil {
		return err
	}
	drop, e1 := shared.NewBasisPoints(int64(s.env.Cfg.CoverageStressDropBP))
	buffer, e2 := shared.NewBasisPoints(int64(s.env.Cfg.TargetBufferBP))
	if err := errors.Join(e1, e2); err != nil {
		return err
	}
	res, err := coverage.Compute(coverage.Input{Reference: obs.Price, StressDropBP: drop, TargetBufferBP: buffer, Available: available, Positions: positions})
	if err != nil {
		return fmt.Errorf("coverage of %s: %w", asset, err)
	}
	until := now.Add(s.env.Cfg.CoveragePublishInterval + s.env.Cfg.CoverageValidUntilMargin).UTC()
	if !win.end.IsZero() && win.end.Before(until) {
		until = win.end
	}
	if err := s.env.Venue.PublishCoverage(ctx, asset, res.CoverageBP, until); err != nil {
		return err
	}
	if err := s.recordCoverage(ctx, asset, now, primary, due, res, win, until); err != nil {
		return err
	}
	if s.env.CoverageObserver != nil {
		s.env.CoverageObserver.CoveragePublished(asset, res.CoverageBP)
	}
	return nil
}

func (s *Service) skipped(asset shared.AssetID, reason string) {
	if s.env.CoverageObserver != nil {
		s.env.CoverageObserver.CoverageSkipped(asset, reason)
	}
}

// recordCoverage persists the due keys and raises CoveragePublished in one transaction.
func (s *Service) recordCoverage(ctx context.Context, asset shared.AssetID, now time.Time, primary string, due []string, res coverage.Result, win window, until time.Time) error {
	meta, err := events.NewMeta(s.env.IDs.New(), asset.String(), now)
	if err != nil {
		return err
	}
	ev := events.CoveragePublished{
		Meta: meta, Asset: asset, CoverageBP: res.CoverageBP, Available: res.Available, StressSale: res.StressSale,
		StressPrice: res.StressPrice, WindowStart: win.start.UTC(), ValidUntil: until, Trigger: primary,
	}
	return s.env.Do(ctx, func(tx ports.Tx) error {
		st, ver, err := tx.SchedulerState().Load(ctx)
		if err != nil {
			return err
		}
		for i := range st.Assets {
			if st.Assets[i].Asset == asset {
				st.Assets[i].CoverageTriggers = mergeKeys(st.Assets[i].CoverageTriggers, due, now)
			}
		}
		if err := tx.SchedulerState().Save(ctx, st, ver); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, ev)
	})
}

// coveragePositions reads the asset's positions on every configured venue and maps them to the domain's inputs.
// ok is false when a read failed: no partial value is ever computed.
func (s *Service) coveragePositions(ctx context.Context, asset shared.AssetID) ([]coverage.Position, bool, error) {
	cfg := s.env.Cfg
	var out []coverage.Position
	for _, venue := range cfg.CoverageVenues {
		views, err := s.env.Venue.Positions(ctx, venue, asset)
		if err != nil {
			return nil, false, nil
		}
		limit := cfg.DefaultDiscountCapBP
		if v, ok := cfg.DiscountCapBPByMarket[venue.String()]; ok {
			limit = v
		}
		dc, e1 := shared.NewBasisPoints(int64(limit))
		override, hasOverride := cfg.LiquidationLTVBPByMarket[venue.String()]
		ov, e2 := shared.NewBasisPoints(int64(override))
		if hasOverride {
			e1 = errors.Join(e1, e2)
		}
		if e1 != nil {
			return nil, false, e1
		}
		for _, pv := range views {
			lltv := pv.LiquidationThreshold
			if hasOverride {
				lltv = ov
			}
			out = append(out, coverage.Position{Collateral: pv.Collateral, Debt: pv.Debt, LiquidationLTV: lltv, DiscountCap: dc})
		}
	}
	return out, true, nil
}

// available is the unreserved quantity (committed - reserved - consumed) of the asset's commitments whose window
// contains at (FR-COV-01), rounded down by construction (integer units).
func (s *Service) available(ctx context.Context, asset shared.AssetID, at time.Time) (shared.Quantity, error) {
	sum := new(big.Int)
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		book, _, err := kit.LoadBook(ctx, tx, s.env.Cfg, asset)
		if err != nil {
			return err
		}
		for _, c := range book.Commitments() {
			if c.State != capacity.CommitmentStatePosted && c.State != capacity.CommitmentStateActive {
				continue
			}
			if at.Before(c.Window.Start()) || !at.Before(c.Window.End()) {
				continue
			}
			free := new(big.Int).Sub(c.Quantity.Units(), c.Reserved.Units())
			free.Sub(free, c.Consumed.Units())
			if free.Sign() > 0 {
				sum.Add(sum, free)
			}
		}
		return nil
	})
	if err != nil {
		return shared.Quantity{}, err
	}
	return shared.NewQuantity(sum)
}

func keySet(keys []string) map[string]bool {
	m := make(map[string]bool, len(keys))
	for _, k := range keys {
		m[k] = true
	}
	return m
}

// mergeKeys adds the new keys, drops the transition and interval keys older than keepKeys and returns the set
// ascending without duplicates.
func mergeKeys(old, add []string, now time.Time) []string {
	seen := keySet(old)
	out := append([]string(nil), old...)
	for _, k := range add {
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	kept := out[:0]
	for _, k := range out {
		if !expired(k, now) {
			kept = append(kept, k)
		}
	}
	sort.Strings(kept)
	return kept
}

func expired(key string, now time.Time) bool {
	for _, p := range []string{keyTransition, keyInterval} {
		if rest, ok := strings.CutPrefix(key, p); ok {
			t, err := time.Parse(time.RFC3339, rest)
			return err == nil && now.Sub(t) > keepKeys
		}
	}
	return false
}
