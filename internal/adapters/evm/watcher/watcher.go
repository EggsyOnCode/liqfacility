package watcher

import (
	"context"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// DefaultConfirmations is N when Config.Confirmations is zero: 10 blocks on Base (FR-LIQ-15, D-26).
const DefaultConfirmations uint64 = 10

// CursorStore persists the watcher's block cursor so a restart neither repeats nor skips events. The cursor is the
// last block whose events were fully handled.
type CursorStore interface {
	// Load returns the cursor; found is false when none was saved yet.
	Load(ctx context.Context) (block uint64, found bool, err error)
	// Save persists the cursor.
	Save(ctx context.Context, block uint64) error
}

// NewFileCursor returns a CursorStore that keeps the cursor in a file (written atomically); a missing file means no
// cursor yet. An unreadable or malformed file is an error that wraps shared.ErrInvalidValue.
func NewFileCursor(path string) CursorStore { panic("unimplemented") }

// Venue binds a venue ID to the RefVenue contract whose events the watcher follows. A venue ID may own several
// RefVenue contracts (one per asset); they are listed as separate Venue entries with the same ID.
type Venue struct {
	ID       shared.VenueID
	RefVenue common.Address
}

// Config configures the watcher.
type Config struct {
	// Client reads logs, the head block and position health.
	Client *ethclient.Client
	// Liquidation is the driving port the watcher calls: FindByPosition, Cure and Cancel (D-26, D-58).
	Liquidation app.LiquidationService
	// Cursor persists progress.
	Cursor CursorStore
	// Venues are the contracts to follow; at least one, no duplicate contract address.
	Venues []Venue
	// Confirmations is N: an event in block B is acted on once the head is at least B+N. Zero means DefaultConfirmations.
	Confirmations uint64
	// StartBlock is the first block scanned when no cursor was saved yet.
	StartBlock uint64
	// PollInterval is the pause between passes of Run; zero means two seconds.
	PollInterval time.Duration
}

// Watcher is the driving evm adapter that turns RefVenue events and position state into Cure and Cancel commands.
//
// Rules (FR-LIQ-15, D-26, D-58, D-68):
//   - A pass reads the head H and handles the blocks after the cursor up to H-N. Nothing newer is touched, so an event
//     that is reorganised out before N blocks sit on it is never acted on.
//   - Cured(positionId), and a Repaid or CollateralSupplied event after which RefVenue.isHealthy holds at the confirmed
//     head, cure every live request of the position; Liquidated(...) cancels every live request with
//     shared.CancelReasonLiquidatedElsewhere. The position ID is "0x" plus the lower-case hex of the borrower address
//     (the low 20 bytes of the on-chain bytes32), resolved with LiquidationService.FindByPosition.
//   - Live means Pending, Reserved, Queued or InAuction. Final states are skipped. A request in Settling holds the cursor
//     (the event is retried on the next pass) until Liquidation resolves it.
//   - shared.ErrInvalidTransition from Cure or Cancel (a request InAuction after its auction cleared, D-68) and any other
//     error hold the cursor before the event; the pass returns the error and the next pass retries with the same
//     idempotency key.
//   - The idempotency key of a command is a pure function of the event (venue ID, transaction hash, log index, request
//     ID, command), so retries and restarts repeat the same key.
//   - The cursor is saved after each fully handled block range, only when everything up to it succeeded.
type Watcher struct{}

// New validates the config and builds the watcher. A nil Client, Liquidation or Cursor, no venues, a duplicate contract
// address or a blank venue ID is shared.ErrInvalidValue.
func New(cfg Config) (*Watcher, error) { panic("unimplemented") }

// Poll runs one pass and returns the first error; progress up to the failing event is kept in the cursor.
func (w *Watcher) Poll(ctx context.Context) error { panic("unimplemented") }

// Run polls every PollInterval until ctx is done and then returns nil. A pass that fails is retried on the next tick
// (the cursor holds before the failing event); it never ends Run.
func (w *Watcher) Run(ctx context.Context) error { panic("unimplemented") }
