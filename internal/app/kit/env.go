package kit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// ErrDelivery marks an error raised by an event handler after the transaction
// that appended the event committed. The use case that committed has succeeded;
// the failed reaction is repaired by later ticks and reported by reconciliation
// (outbox pattern, at-least-once delivery).
var ErrDelivery = errors.New("event delivery failed after commit")

// Env is what every use-case package is built from.
type Env struct {
	Deps
	Cfg Config
}

// NewEnv validates the dependencies and the configuration.
func NewEnv(d Deps, c Config) (*Env, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &Env{Deps: d, Cfg: c}, nil
}

// Now is the clock's instant in UTC.
func (e *Env) Now() time.Time { return e.Clock.Now().UTC() }

// Do runs fn in one UnitOfWork transaction and retries the whole function when
// the transaction reports ErrConflict, at most Cfg.MaxConflictRetries times
// (NFR-04). An ErrDelivery error means the transaction committed, so it is not
// an error of the use case and is never retried.
func (e *Env) Do(ctx context.Context, fn func(tx ports.Tx) error) error {
	var err error
	for attempt := 0; attempt <= e.Cfg.MaxConflictRetries; attempt++ {
		err = e.UoW.Do(ctx, fn)
		if errors.Is(err, ErrDelivery) {
			return nil
		}
		if !errors.Is(err, shared.ErrConflict) {
			return err
		}
	}
	return err
}

// Lookup returns the result recorded for (scope, key), decoded into T.
func Lookup[T any](ctx context.Context, tx ports.Tx, scope, key string) (T, bool, error) {
	var out T
	raw, found, err := tx.Idempotency().Lookup(ctx, scope, key)
	if err != nil || !found {
		return out, false, err
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, false, fmt.Errorf("decode the recorded result of %s %q: %w", scope, key, err)
	}
	return out, true, nil
}

// Record stores the result of a command under (scope, key) in the transaction.
func Record(ctx context.Context, tx ports.Tx, scope, key string, result any) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("encode the result of %s %q: %w", scope, key, err)
	}
	return tx.Idempotency().Record(ctx, scope, key, raw)
}

// PhaseOf is the phase the Scheduler last applied to the asset (D-67a). An
// asset the scheduler never ticked is Open, which fails safe (D-L9-02).
func PhaseOf(ctx context.Context, tx ports.Tx, asset shared.AssetID) (shared.MarketPhase, error) {
	st, _, err := tx.SchedulerState().Load(ctx)
	if err != nil {
		return "", err
	}
	for _, a := range st.Assets {
		if a.Asset == asset {
			return a.Phase, nil
		}
	}
	return shared.MarketPhaseOpen, nil
}

// InUniverse returns an error wrapping shared.ErrNotFound unless the asset is served (D-58).
func (e *Env) InUniverse(ctx context.Context, asset shared.AssetID) error {
	assets, err := e.Assets.Assets(ctx)
	if err != nil {
		return err
	}
	for _, a := range assets {
		if a == asset {
			return nil
		}
	}
	return fmt.Errorf("%w: asset %s is not served", shared.ErrNotFound, asset)
}

// Reference reads the asset's reference price and fails with shared.ErrStalePrice
// when it is older than the staleness limit at now (D-16).
func (e *Env) Reference(ctx context.Context, asset shared.AssetID, now time.Time) (ports.PriceObservation, error) {
	obs, err := e.Prices.Latest(ctx, asset)
	if err != nil {
		return ports.PriceObservation{}, err
	}
	if now.Sub(obs.ObservedAt) > e.Cfg.StalenessLimit {
		return ports.PriceObservation{}, fmt.Errorf("%w: %s observed at %s, now %s", shared.ErrStalePrice, asset, obs.ObservedAt.Format(time.RFC3339), now.Format(time.RFC3339))
	}
	return obs, nil
}

// StressPrice is the price of invariant I3: the latest price raised by the
// asset's stress margin, rounded up so a lock never undershoots (D-16, D-13).
func (e *Env) StressPrice(asset shared.AssetID, latest shared.Price) (shared.Price, error) {
	margin := e.Cfg.StressMarginBP
	if m, ok := e.Cfg.StressMarginBPByAsset[asset.Symbol()]; ok {
		margin = m
	}
	num := new(big.Int).Mul(latest.Micros(), big.NewInt(int64(shared.BasisPointsDenominator)+int64(margin)))
	den := big.NewInt(shared.BasisPointsDenominator)
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	if r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	return shared.NewPrice(q)
}

// LoadBook returns the asset's CapacityBook and its version; an asset with no
// book yet gets a new empty one at version 0 (D-15).
func LoadBook(ctx context.Context, tx ports.Tx, cfg Config, asset shared.AssetID) (*capacity.Book, uint64, error) {
	b, v, err := tx.CapacityBooks().Load(ctx, asset)
	if errors.Is(err, shared.ErrNotFound) {
		nb, nerr := capacity.NewBook(asset, capacity.Config{ReservationTTL: cfg.ReservationTTL, MaxWindow: cfg.MaxWindow, LeadTime: cfg.LeadTime})
		return nb, 0, nerr
	}
	return b, v, err
}

// LoadQueue returns the asset's LiquidationQueue and its version; an asset with
// no queue yet gets a new empty one at version 0.
func LoadQueue(ctx context.Context, tx ports.Tx, cfg Config, asset shared.AssetID) (*liquidation.Queue, uint64, error) {
	q, v, err := tx.Queues().Load(ctx, asset)
	if errors.Is(err, shared.ErrNotFound) {
		nq, nerr := liquidation.NewQueue(asset, liquidation.QueueConfig{ShortfallTiebreak: cfg.ShortfallTiebreak, Slot: cfg.EligibilitySlot})
		return nq, 0, nerr
	}
	return q, v, err
}

// SyncQueue makes the queue agree with the states of the given requests: a
// Queued request is enqueued if absent, any other request is removed if present.
// Nil requests are skipped.
func SyncQueue(q *liquidation.Queue, reqs ...*liquidation.Request) error {
	for _, r := range reqs {
		if r == nil {
			continue
		}
		has, queued := q.Contains(r.ID()), r.State() == shared.RequestStateQueued
		switch {
		case queued && !has:
			e, err := liquidation.EntryOf(r)
			if err != nil {
				return err
			}
			if err := q.Enqueue(e); err != nil {
				return err
			}
		case !queued && has:
			if _, err := q.Remove(r.ID()); err != nil {
				return err
			}
		}
	}
	return nil
}

// First returns the first event of type T in evs.
func First[T events.DomainEvent](evs []events.DomainEvent) (T, bool) {
	for _, e := range evs {
		if v, ok := e.(T); ok {
			return v, true
		}
	}
	var zero T
	return zero, false
}
