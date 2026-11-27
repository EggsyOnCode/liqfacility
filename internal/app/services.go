package app

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// CapacityService is the driving port of the Capacity use cases (SRS 7.1).
// Commands carry an IdempotencyKey; repeating one returns the original result
// with no new side effects (NFR-05). Failures are the domain errors of
// shared/errors.go, which adapters map to transport codes.
type CapacityService interface {
	// RegisterProvider registers a capital provider or a liquidator and returns
	// its ID (FR-COM-01, D-19). It calls Settlement.RegisterProvider with the
	// settlement address, so the settlement layer can resolve the provider (D-64).
	RegisterProvider(ctx context.Context, cmd RegisterProvider) (shared.ProviderID, error)
	// PostCommitment locks the required escrow through Settlement.Lock, waits for
	// the receipt and then posts the commitment; if posting fails it unlocks as
	// compensation (FR-COM-03, FR-ESC-06, D-24). It returns shared.ErrStalePrice
	// when the reference price is stale (D-16) and shared.ErrInsufficientEscrow
	// when escrow does not cover invariant I3.
	PostCommitment(ctx context.Context, cmd PostCommitment) (shared.CommitmentID, error)
	// CancelCommitment cancels a Posted commitment and unlocks its escrow
	// (FR-COM-04). After the window starts it returns shared.ErrWindowBinding.
	CancelCommitment(ctx context.Context, cmd CancelCommitment) error
	// CapacityCurve returns the available capacity of the asset at the instant:
	// cumulative quantity per discount tier (FR-COM-09).
	CapacityCurve(ctx context.Context, asset shared.AssetID, at time.Time) (CapacityCurve, error)
}

// LiquidationService is the driving port of the Liquidation use cases (SRS 7.1).
// The evm watcher is also a caller of Cure and Cancel (D-26).
type LiquidationService interface {
	// Submit accepts a venue's liquidation request and returns its ID
	// (FR-LIQ-01). It returns shared.ErrMarketOpen while the asset's phase is
	// Open (FR-LIQ-02).
	Submit(ctx context.Context, cmd SubmitLiquidation) (shared.RequestID, error)
	// Cure removes a request from the queue or releases its reservation because
	// the borrower repaid or added collateral (FR-LIQ-08). A request in Settling
	// or a final state returns shared.ErrInvalidTransition; a request of another
	// venue returns shared.ErrNotFound (NFR-07, D-66). A request InAuction can be
	// cured only while its auction is Collecting; once the auction has cleared
	// (AuctionRepo.Open no longer returns it) until Liquidation's fill decision
	// resolves the request, Cure returns shared.ErrInvalidTransition (D-68). The
	// venue-side watcher treats that as retryable.
	Cure(ctx context.Context, cmd CureLiquidation) error
	// Cancel cancels a request with a reason (FR-LIQ-12, D-14). It is allowed from
	// Pending, Reserved, Queued and InAuction; any other state returns
	// shared.ErrInvalidTransition; a request of another venue returns
	// shared.ErrNotFound (NFR-07, D-66). As for Cure, a request InAuction after
	// its auction has cleared is not cancellable and returns
	// shared.ErrInvalidTransition (D-68), so every leg of AuctionCleared.Fills
	// reaches Settling, FillRefused or DroppedFillIDs and every filled bid lock is
	// released (FR-AUC-04, D-56).
	Cancel(ctx context.Context, cmd CancelLiquidation) error
	// Status returns the current view of a request, or shared.ErrNotFound.
	Status(ctx context.Context, id shared.RequestID) (RequestView, error)
	// FindByPosition returns the views of every request ever submitted for the
	// venue position, children of splits included (D-49), oldest first; empty
	// when there are none. The evm watcher uses it to map a position ID from a
	// chain event to the live (non-final) requests it must Cure or Cancel (FR-LIQ-15, D-58).
	FindByPosition(ctx context.Context, venue shared.VenueID, pos shared.PositionID) ([]RequestView, error)
}

// AuctionService is the driving port of the Reopening auction use cases (SRS 7.1).
type AuctionService interface {
	// PlaceBid places a bid in the asset's open auction (FR-AUC-04, D-19). The bid
	// must be fully backed by free escrow; otherwise shared.ErrInsufficientEscrow.
	PlaceBid(ctx context.Context, cmd PlaceBid) (shared.BidID, error)
	// Indicative returns the asset's open auction with its indicative clearing
	// price and volume (FR-AUC-02), or shared.ErrNotFound when none is open. The
	// view is computed on read, with no stored publication and no scheduler work
	// (D-66): the instant is the latest interval boundary (auction open plus a
	// whole number of auction.indicative_interval) at or before the clock's now;
	// the price and volume are those that would clear with the bids placed at or
	// before that boundary. IndicativeView.PublishedAt is that boundary, so equal
	// state and clock give equal views (NFR-02).
	Indicative(ctx context.Context, asset shared.AssetID) (IndicativeView, error)
}

// EscrowService is the driving port of the Escrow use cases (SRS 7.1).
type EscrowService interface {
	// Deposit records a deposit into the provider's escrow (FR-ESC-01).
	Deposit(ctx context.Context, cmd Deposit) error
	// Withdraw withdraws free (unlocked) escrow only (FR-ESC-01); otherwise it
	// returns shared.ErrInsufficientEscrow.
	Withdraw(ctx context.Context, cmd Withdraw) error
	// Balance returns the provider's escrow balances, or shared.ErrNotFound.
	Balance(ctx context.Context, p shared.ProviderID) (BalanceView, error)
	// Reconcile runs the reconciliation job (FR-ESC-04, D-24, D-58): for every
	// registered provider it compares the lock ledger's total and locked balances
	// with Settlement.Balances and reports each difference as a break. It never
	// changes a balance or a ledger entry. The Scheduler calls it at the configured
	// reconciliation interval and records the run in SchedulerState; operators and
	// the CLI may call it at any time.
	Reconcile(ctx context.Context) (ReconciliationReport, error)
}

// SettlementDriver is the cross-lane port by which the Scheduler runs
// settlement (D-61). Liquidation implements it; the Scheduler calls it on every
// Tick. Settlement retry is tick-driven, never a sleep: ports.Clock has only Now,
// and a sleeping retry would be nondeterministic in the backtest.
//
// Each Settling request keeps, per leg, the number of attempts made and the
// instant the next attempt is due (Request aggregate state, lane L3). The first
// attempt is due at the decision instant; after a failed attempt the next is due
// Settlement.RetryBackoff later, until the leg has made 1 + Settlement.MaxRetries
// attempts, when it is failed (SettlementFailed, D-49). Because the state is
// persisted, Settling requests resume after a restart without special handling.
type SettlementDriver interface {
	// RunDue attempts every settlement leg whose next attempt is due at or before
	// now, across all assets of ports.AssetUniverse, in (eligibility time,
	// sequence, fill ID) order. Per leg it first asks Settlement.FillSettled, then
	// Settlement.Execute outside any Tx, then records the receipt or the failed
	// attempt in a Tx. It returns an error only for infrastructure failures that
	// stop the run; a failed leg is recorded state, not an error.
	RunDue(ctx context.Context, now time.Time) error
}

// Scheduler is driven by the clock: phase transitions, TTL expiry, window
// expiry, settlement retry and auction open and close. It persists a SchedulerState (the cursor,
// the last published phase and validUntil per asset) through
// ports.SchedulerStateRepo, so that Tick after a restart emits each transition
// exactly once (FR-MKT-05, D-11). It ticks the assets of ports.AssetUniverse and
// reads halts with ports.HaltFeed.HaltsBetween(cursor, now), so halts and
// resumptions between ticks are never missed (D-51, D-58).
type Scheduler interface {
	// Tick processes everything due in (cursor, now]: phase transitions and
	// reopening events, republication of the phase and refresh of queue marks
	// (MarkQueued for every position that has a live request) before their
	// validUntil lapses (D-25, D-65), TTL expiry of Reserved slices, window end
	// (which stops reservations and expires a commitment once none of its slices
	// is Held, D-60), settlement attempts that are due and resumption of Settling
	// requests after a restart (SettlementDriver.RunDue, D-61), auction open and
	// close, and the reconciliation job when scheduler.reconciliation_interval has
	// elapsed. It never sleeps and never calls the wall clock: every instant is
	// now or a value derived from it.
	//
	// Order (D-67, D-69; the golden reports of FR-BT-04 depend on it). Assets are
	// processed in ascending AssetID order. Within an asset, the instants in
	// (cursor, now] are processed in ascending order, and at one instant: (1) the
	// auction due to close clears and, because the EventPublisher is synchronous,
	// Liquidation's reactions (fill decisions, requeues) complete; (2) the phase
	// transition is applied and published, and Liquidation's return-to-venue sweep
	// on a transition to Open completes (D-67); (3) a transition into Reopening
	// opens its auction. After all instants: (4) TTL expiry of Reserved slices;
	// (5) window end and commitment expiry; (6) SettlementDriver.RunDue, so a leg
	// decided in this tick is first attempted in this tick; (7) phase
	// republication and queue-mark refresh; (8) the reconciliation job. Then the
	// cursor is persisted.
	Tick(ctx context.Context, now time.Time) error
}
