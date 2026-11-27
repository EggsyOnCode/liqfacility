package ports

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/auction"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Repositories: one per aggregate root, with optimistic concurrency (NFR-04).
//
// Common contract:
//   - Load returns an independent copy of the aggregate and the version it was
//     stored at. Changes to the copy reach the store only through Save.
//   - Load returns an error wrapping shared.ErrNotFound when nothing is stored.
//   - Save persists the aggregate if and only if the stored version equals
//     expectedVersion, then increments it. expectedVersion 0 means "must not
//     exist yet" (creation). A mismatch returns an error wrapping
//     shared.ErrConflict, and the use case retries (at most 3 times, NFR-04).
//   - Repositories are reached through Tx inside UnitOfWork.Do so that
//     aggregates and outbox events commit atomically.

// CapacityBookRepo stores CapacityBooks keyed by asset only; the capacity
// window is a commitment attribute, not a key (D-15).
type CapacityBookRepo interface {
	// Load returns the book of the asset and its stored version.
	Load(ctx context.Context, asset shared.AssetID) (*capacity.Book, uint64, error)
	// Save stores the book under optimistic concurrency control.
	Save(ctx context.Context, b *capacity.Book, asset shared.AssetID, expectedVersion uint64) error
}

// RequestRepo stores LiquidationRequests keyed by request ID.
type RequestRepo interface {
	// Load returns the request and its stored version.
	Load(ctx context.Context, id shared.RequestID) (*liquidation.Request, uint64, error)
	// Save stores the request under optimistic concurrency control.
	Save(ctx context.Context, r *liquidation.Request, id shared.RequestID, expectedVersion uint64) error
	// ByAsset lists the IDs of the asset's requests currently in any of the given
	// states (all states when none are given), in (eligibility time, sequence)
	// order; a parent and its child share both, so they follow in creation order.
	// Callers Load each ID to act on it. The Scheduler uses it with
	// RequestStateSettling to find settlement legs that are due for an attempt,
	// including after a restart (D-61).
	ByAsset(ctx context.Context, asset shared.AssetID, states ...shared.RequestState) ([]shared.RequestID, error)
	// ByPosition lists the IDs of every request ever submitted for the venue
	// position, children included (D-49), oldest first. Use cases use it inside a
	// Tx; driving adapters such as the evm watcher reach it through
	// LiquidationService.FindByPosition.
	ByPosition(ctx context.Context, venue shared.VenueID, pos shared.PositionID) ([]shared.RequestID, error)
}

// QueueRepo stores LiquidationQueues keyed by asset.
type QueueRepo interface {
	// Load returns the asset's queue and its stored version.
	Load(ctx context.Context, asset shared.AssetID) (*liquidation.Queue, uint64, error)
	// Save stores the queue under optimistic concurrency control.
	Save(ctx context.Context, q *liquidation.Queue, asset shared.AssetID, expectedVersion uint64) error
}

// AuctionRepo stores ReopeningAuctions keyed by auction ID.
type AuctionRepo interface {
	// Load returns the auction and its stored version.
	Load(ctx context.Context, id shared.AuctionID) (*auction.Auction, uint64, error)
	// Save stores the auction under optimistic concurrency control.
	Save(ctx context.Context, a *auction.Auction, id shared.AuctionID, expectedVersion uint64) error
	// Open returns the asset's auction that is Scheduled or Collecting, with its
	// ID and version, or an error wrapping shared.ErrNotFound when none is open.
	Open(ctx context.Context, asset shared.AssetID) (*auction.Auction, shared.AuctionID, uint64, error)
}

// ProviderAccountRepo stores ProviderAccounts (the lock ledger) keyed by provider ID.
type ProviderAccountRepo interface {
	// Load returns the account and its stored version.
	Load(ctx context.Context, id shared.ProviderID) (*escrow.ProviderAccount, uint64, error)
	// Save stores the account under optimistic concurrency control.
	Save(ctx context.Context, a *escrow.ProviderAccount, id shared.ProviderID, expectedVersion uint64) error
	// List returns every registered provider ID, ascending by ID string
	// (bytewise), so reconciliation reports are deterministic (NFR-02); the
	// reconciliation job (FR-ESC-04) iterates it.
	List(ctx context.Context) ([]shared.ProviderID, error)
}

// IdempotencyStore remembers the outcome of a command by key so that repeating
// the command returns the original result with no new side effects (NFR-05,
// FR-API-03). It is part of Tx so the record commits with the command's effects.
type IdempotencyStore interface {
	// Lookup returns the stored result for (scope, key) and whether one exists.
	// scope is the command name, so equal keys on different commands do not clash.
	Lookup(ctx context.Context, scope, key string) (result []byte, found bool, err error)
	// Record stores the result for (scope, key). Recording an existing key with a
	// different result returns an error wrapping shared.ErrConflict.
	Record(ctx context.Context, scope, key string, result []byte) error
}

// AssetPhaseState is what the scheduler last did for one asset (D-11, D-58).
type AssetPhaseState struct {
	// Asset is the asset.
	Asset shared.AssetID
	// Phase is the last phase the scheduler emitted for the asset.
	Phase shared.MarketPhase
	// ValidUntil is the validUntil last published to the PhaseOracle with Phase.
	ValidUntil time.Time
	// PublishedAt is the UTC instant of that publication; the scheduler republishes
	// before ValidUntil lapses and refreshes queue marks on the same schedule.
	PublishedAt time.Time
	// CoverageTriggers is the set of coverage trigger keys already published for the
	// asset, ascending and without duplicates, so each trigger publishes exactly
	// once across restarts (FR-COV-05, D-107). Nil until the first publication.
	CoverageTriggers []string
}

// SchedulerState is the scheduler's persisted progress (FR-MKT-05, D-11, D-58):
// the cursor, the last published phase and validUntil per asset, and the last
// reconciliation. Restarting from it emits every transition exactly once.
type SchedulerState struct {
	// Cursor is the last instant fully processed; Tick processes (Cursor, now].
	// The zero time means the scheduler never ran: the first Tick records the phase
	// at now for every asset and publishes it, and emits no transition.
	Cursor time.Time
	// Assets holds the per-asset state, ascending by asset (NFR-02).
	Assets []AssetPhaseState
	// LastReconciledAt is the UTC instant the reconciliation job last ran; zero if never.
	LastReconciledAt time.Time
}

// SchedulerStateRepo stores the single SchedulerState under optimistic
// concurrency (NFR-04). Unlike the aggregate repos, Load of a store that has
// never been saved returns the zero SchedulerState with version 0 and no error;
// Save with expectedVersion 0 creates it.
type SchedulerStateRepo interface {
	// Load returns the state and its stored version.
	Load(ctx context.Context) (SchedulerState, uint64, error)
	// Save stores the state if and only if the stored version equals
	// expectedVersion, then increments it; a mismatch returns an error wrapping
	// shared.ErrConflict.
	Save(ctx context.Context, s SchedulerState, expectedVersion uint64) error
}
