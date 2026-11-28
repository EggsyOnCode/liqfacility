// Package facility assembles the application services of the facility from the
// driven ports: it builds the Capacity, Liquidation, Auction, Escrow and
// Scheduler use cases of the sub-packages and the cross-context event handlers
// of SRS 3.4 and 6.3 rule 2 into one value that the composition root and the
// tests use. Contexts never call each other directly; they react to the events
// that the UnitOfWork publishes after commit, and Handle is the single
// subscriber that fans each event out to the contexts in a fixed order (NFR-02).
package facility

import (
	"context"
	"errors"
	"fmt"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/auction"
	"github.com/EggsyOnCode/liqfacility/internal/app/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/app/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/app/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/app/scheduler"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
)

// Config holds the typed tunables the application layer needs. cmd maps
// internal/config.Config onto it; app never imports config.
type Config = kit.Config

// Deps are the driven ports the facility is built from.
type Deps = kit.Deps

// Facility is the assembled application layer.
type Facility struct {
	// Capacity is the CapacityService.
	Capacity app.CapacityService
	// Liquidation is the LiquidationService.
	Liquidation app.LiquidationService
	// Auction is the AuctionService.
	Auction app.AuctionService
	// Escrow is the EscrowService.
	Escrow app.EscrowService
	// Scheduler is the Scheduler.
	Scheduler app.Scheduler
	// Settlement is the SettlementDriver implemented by Liquidation (D-61).
	Settlement app.SettlementDriver

	handlers []namedHandler
}

// namedHandler is one context's reaction to events.
type namedHandler struct {
	context string
	handle  func(context.Context, events.DomainEvent) error
}

// New assembles the facility. It validates cfg and the deps and returns an error
// wrapping shared.ErrInvalidValue when one is missing or non-positive.
func New(d Deps, c Config) (*Facility, error) {
	env, err := kit.NewEnv(d, c)
	if err != nil {
		return nil, err
	}
	cpt, esc, auc, liq := capacity.New(env), escrow.New(env), auction.New(env), liquidation.New(env)
	sched := scheduler.New(env, scheduler.Parts{Capacity: cpt, Auctions: auc, Liquidity: liq, Settlement: liq, Escrow: esc})
	return &Facility{
		Capacity: cpt, Liquidation: liq, Auction: auc, Escrow: esc, Settlement: liq, Scheduler: sched,
		// The order is fixed (NFR-02): Liquidation decides a cleared auction before
		// Escrow looks at the bid locks (D-56, D-68).
		handlers: []namedHandler{{"liquidation", liq.Handle}, {"escrow", esc.Handle}, {"auction", auc.Handle}, {"coverage", sched.Handle}},
	}, nil
}

// Handle is the single event subscriber: wire it with bus.Subscribe so that every
// event published after a commit reaches the contexts that consume it. It returns
// an error only for infrastructure failures; an event no context consumes is not
// an error. Every error wraps kit.ErrDelivery: the transaction that raised the
// event has committed (outbox pattern).
func (f *Facility) Handle(ctx context.Context, ev events.DomainEvent) error {
	var errs []error
	for _, h := range f.handlers {
		if err := h.handle(ctx, ev); err != nil {
			errs = append(errs, fmt.Errorf("%w: %s handling %s: %w", kit.ErrDelivery, h.context, ev.Name(), err))
		}
	}
	return errors.Join(errs...)
}
