package main

import (
	"context"
	"errors"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/boot"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// system is the wired process: the shared composition plus the clock the
// ticker reads.
type system struct {
	*boot.System

	clock ports.Clock
}

// facilityConfig maps the process configuration onto the application tunables.
// A time zone that cannot be loaded returns an error wrapping shared.ErrInvalidValue.
func facilityConfig(cfg config.Config) (facility.Config, error) { return boot.FacilityConfig(cfg) }

// compose wires config -> in-memory adapters -> services (NFR-11) through
// boot.Compose with the system's no-halt feed.
func compose(cfg config.Config, clock ports.Clock) (*system, error) {
	return composeObserved(cfg, clock, nil)
}

// composeObserved is compose with the coverage observer of FR-COV-12 (the Prometheus metrics) wired into the
// scheduler; main uses it so the coverage series are fed.
func composeObserved(cfg config.Config, clock ports.Clock, obs kit.CoverageObserver) (*system, error) {
	b, err := boot.Compose(cfg, clock, boot.Options{CoverageObserver: obs})
	if err != nil {
		return nil, err
	}
	return &system{System: b, clock: clock}, nil
}

// runTicker calls Scheduler.Tick with the clock's now every interval until ctx
// is cancelled and then returns nil; a Tick error is returned at once.
func (s *system) runTicker(ctx context.Context, interval time.Duration) error {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			if err := s.Facility.Scheduler.Tick(ctx, s.clock.Now()); err != nil {
				if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
					return nil // cancelled in the middle of a tick: the same clean stop as between ticks
				}
				return err
			}
		}
	}
}
