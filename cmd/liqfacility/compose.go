package main

import (
	"context"
	"errors"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/membus"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/memstore"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/pricefeed/staticfeed"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/simledger"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/simvenue"
	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

var errUnimplemented = errors.New("liqfacility: unimplemented")

// system is the wired process: the in-memory adapters and the facility on top.
type system struct {
	// Facility is the application layer.
	Facility *facility.Facility
	// Store is the in-memory persistence and unit of work.
	Store *memstore.Store
	// Bus is the synchronous event bus; the facility's Handle is subscribed to it.
	Bus *membus.Bus
	// Ledger is the simulated settlement layer.
	Ledger *simledger.Ledger
	// Venue is the simulated venue gateway.
	Venue *simvenue.Venue
	// Prices is the reference price feed.
	Prices *staticfeed.Feed
}

// facilityConfig maps the process configuration onto the application tunables.
// A time zone that cannot be loaded returns an error wrapping shared.ErrInvalidValue.
func facilityConfig(_ config.Config) (facility.Config, error) {
	return facility.Config{}, errUnimplemented
}

// compose wires config -> in-memory adapters -> services (NFR-11): the calendar
// from cfg.Market.CalendarFile, the asset universe from cfg.Assets in ascending
// asset order, memstore with membus, simledger wrapped by the simulated venue,
// and the facility's event handler subscribed to the bus.
func compose(_ config.Config, _ ports.Clock) (*system, error) { return nil, errUnimplemented }

// runTicker calls Scheduler.Tick with the clock's now every interval until ctx
// is cancelled and then returns nil; a Tick error is returned at once.
func (s *system) runTicker(_ context.Context, _ time.Duration) error { return errUnimplemented }
