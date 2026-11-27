package watcher

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/bindings"
	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// DefaultConfirmations is N when Config.Confirmations is zero: 10 blocks on Base (FR-LIQ-15, D-26).
const DefaultConfirmations uint64 = 10

const defaultPollInterval = 2 * time.Second

// CursorStore persists the watcher's block cursor so a restart neither repeats nor skips events. The cursor is the
// last block whose events were fully handled.
type CursorStore interface {
	// Load returns the cursor; found is false when none was saved yet.
	Load(ctx context.Context) (block uint64, found bool, err error)
	// Save persists the cursor.
	Save(ctx context.Context, block uint64) error
}

// Venue binds a venue ID to the RefVenue contract whose events the watcher follows. A venue ID may own several
// RefVenue contracts (one per asset); they are listed as separate Venue entries with the same ID.
type Venue struct {
	ID       shared.VenueID
	RefVenue common.Address
}

// MorphoVenue binds a venue ID to one Morpho Blue market whose Liquidate events the watcher follows (FR-MOR-04, D-26). Morpho
// has no queue mark, so a position can be liquidated by anyone at any time; a Liquidate(id, caller, borrower, ...) event of
// the market (indexed id equal to MarketID, emitted by the Morpho contract) cancels every live request of the borrower's
// position with shared.CancelReasonLiquidatedElsewhere, after the same N confirmations as every other event.
type MorphoVenue struct {
	ID       shared.VenueID
	Morpho   common.Address
	MarketID [32]byte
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
	// MorphoVenues are the Morpho Blue markets to follow; Venues and MorphoVenues together need at least one entry.
	MorphoVenues []MorphoVenue
	// Confirmations is N: an event in block B is acted on once the head is at least B+N. Zero means DefaultConfirmations.
	Confirmations uint64
	// StartBlock is the first block scanned when no cursor was saved yet.
	StartBlock uint64
	// PollInterval is the pause between passes of Run; zero means two seconds.
	PollInterval time.Duration
	// OnError, when set, receives the error of every failed pass of Run (the pass is retried on the next tick).
	OnError func(error)
}

// Watcher is the driving evm adapter that turns RefVenue events and position state into Cure and Cancel commands.
//
// Rules (FR-LIQ-15, D-26, D-58, D-68):
//   - A pass reads the head H and handles the blocks after the cursor up to H-N. Nothing newer is touched, so an event
//     that is reorganised out before N blocks sit on it is never acted on.
//   - Cured(positionId), and a Repaid or CollateralSupplied event that turned the position from unhealthy to healthy
//     (and it is healthy at the confirmed head), cure every live request of the position; Liquidated(...) cancels every
//     live request with shared.CancelReasonLiquidatedElsewhere. The position ID is "0x" plus the lower-case hex of the
//     borrower address (the low 20 bytes of the on-chain bytes32), resolved with LiquidationService.FindByPosition.
//     A Repaid or CollateralSupplied event in the transaction that also emitted Cured for the position is covered by Cured.
//   - Live means Pending, Reserved, Queued or InAuction. Final states are skipped. A request in Settling holds the cursor
//     (the event is retried on the next pass) until Liquidation resolves it.
//   - shared.ErrInvalidTransition from Cure or Cancel (a request InAuction after its auction cleared, D-68) and any other
//     error hold the cursor before the event; the pass returns the error and the next pass retries with the same
//     idempotency key.
//   - The idempotency key of a command is a pure function of the event (venue ID, transaction hash, log index, request
//     ID, command), so retries and restarts repeat the same key.
//   - The cursor is saved after each fully handled block range, only when everything up to it succeeded.
type Watcher struct {
	cfg     Config
	n       uint64
	venues  map[common.Address]shared.VenueID
	addrs   []common.Address
	topics  topicSet
	decoder *bindings.RefVenueFilterer
	morpho  []MorphoVenue
	// adapters caches, per (Morpho market, caller), whether the caller of a Liquidate is the facility's own adapter.
	adapters map[adapterKey]bool

	mu sync.Mutex
}

// adapterKey names a caller of Liquidate on one Morpho market.
type adapterKey struct {
	market [32]byte
	caller common.Address
}

// morphoLiquidateTopic is the ID of Morpho Blue's Liquidate(bytes32 indexed id, address indexed caller, address indexed
// borrower, uint256 repaidAssets, uint256 repaidShares, uint256 seizedAssets, uint256 badDebtAssets, uint256 badDebtShares).
var morphoLiquidateTopic = crypto.Keccak256Hash([]byte("Liquidate(bytes32,address,address,uint256,uint256,uint256,uint256,uint256)"))

// topicSet holds the event IDs the watcher follows.
type topicSet struct {
	cured, repaid, collateral, liquidated common.Hash
}

func (t topicSet) all() []common.Hash {
	return []common.Hash{t.cured, t.repaid, t.collateral, t.liquidated}
}

// New validates the config and builds the watcher. A nil Client, Liquidation or Cursor, no venues, a duplicate contract
// address or a blank venue ID is shared.ErrInvalidValue.
func New(cfg Config) (*Watcher, error) {
	if cfg.Client == nil || cfg.Liquidation == nil || cfg.Cursor == nil || len(cfg.Venues)+len(cfg.MorphoVenues) == 0 {
		return nil, fmt.Errorf("%w: watcher needs a client, a liquidation service, a cursor and at least one venue", shared.ErrInvalidValue)
	}
	w := &Watcher{cfg: cfg, n: cfg.Confirmations, venues: map[common.Address]shared.VenueID{}, adapters: map[adapterKey]bool{}}
	if w.n == 0 {
		w.n = DefaultConfirmations
	}
	for _, v := range cfg.Venues {
		if !v.ID.IsValid() {
			return nil, fmt.Errorf("%w: blank venue ID for contract %s", shared.ErrInvalidValue, v.RefVenue)
		}
		if _, dup := w.venues[v.RefVenue]; dup {
			return nil, fmt.Errorf("%w: contract %s is listed twice", shared.ErrInvalidValue, v.RefVenue)
		}
		w.venues[v.RefVenue] = v.ID
		w.addrs = append(w.addrs, v.RefVenue)
	}
	if err := w.addMorpho(cfg.MorphoVenues); err != nil {
		return nil, err
	}
	a, err := bindings.RefVenueMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("watcher: RefVenue ABI: %w", err)
	}
	w.topics = topicSet{a.Events["Cured"].ID, a.Events["Repaid"].ID, a.Events["CollateralSupplied"].ID, a.Events["Liquidated"].ID}
	if w.decoder, err = bindings.NewRefVenueFilterer(common.Address{}, cfg.Client); err != nil {
		return nil, fmt.Errorf("watcher: RefVenue decoder: %w", err)
	}
	return w, nil
}

// addMorpho validates the Morpho venues: a venue ID is required and a (contract, market) pair is listed once.
func (w *Watcher) addMorpho(venues []MorphoVenue) error {
	type key struct {
		morpho common.Address
		market [32]byte
	}
	seen := map[key]bool{}
	for _, v := range venues {
		if !v.ID.IsValid() {
			return fmt.Errorf("%w: blank venue ID for Morpho market %x", shared.ErrInvalidValue, v.MarketID)
		}
		k := key{v.Morpho, v.MarketID}
		if seen[k] {
			return fmt.Errorf("%w: Morpho market %x of %s is listed twice", shared.ErrInvalidValue, v.MarketID, v.Morpho)
		}
		seen[k] = true
	}
	w.morpho = append([]MorphoVenue(nil), venues...)
	return nil
}

// event is one followed log with the venue it belongs to and the borrower it concerns.
type event struct {
	venue    shared.VenueID
	contract common.Address
	log      types.Log
	topic    common.Hash
	borrower common.Address
}

// errHeld reports an event held back by a request that is still settling.
var errHeld = errors.New("watcher: event held until the settling request resolves")

// Poll runs one pass and returns the first error; progress up to the failing event is kept in the cursor.
func (w *Watcher) Poll(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	head, err := w.cfg.Client.BlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("watcher: head block: %w", err)
	}
	if head < w.n {
		return nil
	}
	to := head - w.n
	from, err := w.firstBlock(ctx)
	if err != nil {
		return err
	}
	if from > to {
		return nil
	}
	evs, err := w.events(ctx, from, to)
	if err != nil {
		return err
	}
	covered := w.coveredByCured(evs)
	for _, ev := range evs {
		if err := w.handle(ctx, ev, to, covered); err != nil {
			w.keepProgress(ctx, from, ev.log.BlockNumber)
			return err
		}
	}
	return w.cfg.Cursor.Save(ctx, to)
}

// firstBlock is the block after the cursor, or StartBlock when no cursor was saved.
func (w *Watcher) firstBlock(ctx context.Context) (uint64, error) {
	block, found, err := w.cfg.Cursor.Load(ctx)
	if err != nil {
		return 0, fmt.Errorf("watcher: loading cursor: %w", err)
	}
	if !found {
		return w.cfg.StartBlock, nil
	}
	return block + 1, nil
}

// keepProgress saves the block before a failed event's block when the blocks before it were handled completely.
func (w *Watcher) keepProgress(ctx context.Context, from, failed uint64) {
	if failed > from {
		_ = w.cfg.Cursor.Save(ctx, failed-1)
	}
}

// Run polls every PollInterval until ctx is done and then returns nil. A pass that fails is retried on the next tick
// (the cursor holds before the failing event); it never ends Run.
func (w *Watcher) Run(ctx context.Context) error {
	interval := w.cfg.PollInterval
	if interval <= 0 {
		interval = defaultPollInterval
	}
	for {
		if err := w.Poll(ctx); err != nil && ctx.Err() == nil && w.cfg.OnError != nil {
			w.cfg.OnError(err)
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

// events reads and orders the followed logs of the block range.
func (w *Watcher) events(ctx context.Context, from, to uint64) ([]event, error) {
	out, err := w.refEvents(ctx, from, to)
	if err != nil {
		return nil, err
	}
	for _, mv := range w.morpho {
		evs, err := w.morphoEvents(ctx, mv, from, to)
		if err != nil {
			return nil, err
		}
		out = append(out, evs...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].log.BlockNumber != out[j].log.BlockNumber {
			return out[i].log.BlockNumber < out[j].log.BlockNumber
		}
		return out[i].log.Index < out[j].log.Index
	})
	return out, nil
}

// refEvents reads the followed RefVenue logs of the block range.
func (w *Watcher) refEvents(ctx context.Context, from, to uint64) ([]event, error) {
	if len(w.addrs) == 0 {
		return nil, nil
	}
	logs, err := w.cfg.Client.FilterLogs(ctx, ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(from), ToBlock: new(big.Int).SetUint64(to),
		Addresses: w.addrs, Topics: [][]common.Hash{w.topics.all()},
	})
	if err != nil {
		return nil, fmt.Errorf("watcher: logs %d-%d: %w", from, to, err)
	}
	out := make([]event, 0, len(logs))
	for _, l := range logs {
		venue, ok := w.venues[l.Address]
		if !ok || len(l.Topics) < 2 || l.Removed {
			continue
		}
		out = append(out, event{venue: venue, contract: l.Address, log: l, topic: l.Topics[0], borrower: common.BytesToAddress(l.Topics[1].Bytes())})
	}
	return out, nil
}

// morphoEvents reads the Liquidate events of one Morpho Blue market (indexed id equal to the market ID). Whoever called
// Liquidate, the borrower (third topic) lost collateral to a liquidation the facility did not make, so each is reported
// with the cancel topic of the RefVenue Liquidated event.
func (w *Watcher) morphoEvents(ctx context.Context, mv MorphoVenue, from, to uint64) ([]event, error) {
	logs, err := w.cfg.Client.FilterLogs(ctx, ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(from), ToBlock: new(big.Int).SetUint64(to),
		Addresses: []common.Address{mv.Morpho},
		Topics:    [][]common.Hash{{morphoLiquidateTopic}, {common.Hash(mv.MarketID)}},
	})
	if err != nil {
		return nil, fmt.Errorf("watcher: Morpho logs %d-%d: %w", from, to, err)
	}
	out := make([]event, 0, len(logs))
	for _, l := range logs {
		if len(l.Topics) < 4 || l.Removed {
			continue
		}
		own, err := w.isFacilityAdapter(ctx, mv, common.BytesToAddress(l.Topics[2].Bytes()))
		if err != nil {
			return nil, err
		}
		if own {
			continue
		}
		out = append(out, event{venue: mv.ID, contract: l.Address, log: l, topic: w.topics.liquidated, borrower: common.BytesToAddress(l.Topics[3].Bytes())})
	}
	return out, nil
}

// isFacilityAdapter reports whether the caller of a Liquidate is a MorphoClosedMarketAdapter bound to this Morpho market.
// A position the adapter liquidates is a facility fill (above the LLTV the adapter releases collateral through Morpho's
// own liquidation), not a liquidation elsewhere. An account without code, or a contract that is not such an adapter,
// answers false.
func (w *Watcher) isFacilityAdapter(ctx context.Context, mv MorphoVenue, caller common.Address) (bool, error) {
	key := adapterKey{mv.MarketID, caller}
	if own, ok := w.adapters[key]; ok {
		return own, nil
	}
	code, err := w.cfg.Client.CodeAt(ctx, caller, nil)
	if err != nil {
		return false, fmt.Errorf("watcher: code of %s: %w", caller, err)
	}
	own := false
	if len(code) > 0 {
		own = w.adapterOf(ctx, mv, caller)
	}
	w.adapters[key] = own
	return own, nil
}

// adapterOf asks a contract for the Morpho Blue address and market ID of a MorphoClosedMarketAdapter; a revert or a
// mismatch is false.
func (w *Watcher) adapterOf(ctx context.Context, mv MorphoVenue, caller common.Address) bool {
	c, err := bindings.NewMorphoClosedMarketAdapterCaller(caller, w.cfg.Client)
	if err != nil {
		return false
	}
	opts := &bind.CallOpts{Context: ctx}
	morpho, err := c.Morpho(opts)
	if err != nil || morpho != mv.Morpho {
		return false
	}
	id, err := c.MarketId(opts)
	return err == nil && id == mv.MarketID
}

type txPosition struct {
	tx       common.Hash
	borrower common.Address
}

// coveredByCured collects the (transaction, position) pairs that emitted Cured.
func (w *Watcher) coveredByCured(evs []event) map[txPosition]bool {
	covered := map[txPosition]bool{}
	for _, ev := range evs {
		if ev.topic == w.topics.cured {
			covered[txPosition{ev.log.TxHash, ev.borrower}] = true
		}
	}
	return covered
}

// command names the action an event leads to; it is part of the idempotency key.
type command string

const (
	commandCure   command = "cure"
	commandCancel command = "cancel"
)

// handle turns one confirmed event into commands for the live requests of its position.
func (w *Watcher) handle(ctx context.Context, ev event, confirmed uint64, covered map[txPosition]bool) error {
	switch ev.topic {
	case w.topics.cured:
		return w.act(ctx, ev, commandCure, nil)
	case w.topics.liquidated:
		return w.act(ctx, ev, commandCancel, nil)
	default: // Repaid or CollateralSupplied
		if covered[txPosition{ev.log.TxHash, ev.borrower}] {
			return nil
		}
		return w.act(ctx, ev, commandCure, func() (bool, error) { return w.becameHealthy(ctx, ev, confirmed) })
	}
}

// becameHealthy: the position was unhealthy before the event's block, is healthy after it and is still healthy at the
// confirmed head. The first two comparisons keep an old event of a position that is healthy now from curing anything.
func (w *Watcher) becameHealthy(ctx context.Context, ev event, confirmed uint64) (bool, error) {
	if ev.log.BlockNumber == 0 {
		return false, nil
	}
	rv, err := bindings.NewRefVenueCaller(ev.contract, w.cfg.Client)
	if err != nil {
		return false, fmt.Errorf("watcher: RefVenue caller: %w", err)
	}
	healthyAt := func(block uint64) (bool, error) {
		ok, err := rv.IsHealthy(&bind.CallOpts{Context: ctx, BlockNumber: new(big.Int).SetUint64(block)}, ev.borrower)
		if err != nil {
			return false, fmt.Errorf("watcher: isHealthy at block %d: %w", block, err)
		}
		return ok, nil
	}
	before, err := healthyAt(ev.log.BlockNumber - 1)
	if err != nil || before {
		return false, err
	}
	for _, block := range []uint64{ev.log.BlockNumber, confirmed} {
		after, err := healthyAt(block)
		if err != nil || !after {
			return false, err
		}
	}
	return true, nil
}

// act issues cmd for every live request of the event's position. A request still settling holds the event. The
// optional condition is evaluated only when the position has requests that could be affected.
func (w *Watcher) act(ctx context.Context, ev event, cmd command, condition func() (bool, error)) error {
	views, err := w.cfg.Liquidation.FindByPosition(ctx, ev.venue, positionID(ev.borrower))
	if err != nil {
		return fmt.Errorf("watcher: requests of %s/%s: %w", ev.venue, positionID(ev.borrower), err)
	}
	var live []app.RequestView
	held := false
	for _, v := range views {
		switch {
		case v.State == shared.RequestStateSettling:
			held = true
		case isLive(v.State):
			live = append(live, v)
		}
	}
	if len(live) == 0 && !held {
		return nil
	}
	if condition != nil {
		ok, err := condition()
		if err != nil || !ok {
			return err
		}
	}
	for _, v := range live {
		if err := w.issue(ctx, ev, cmd, v); err != nil {
			return err
		}
	}
	if held {
		return fmt.Errorf("%w: %s/%s, event %s:%d", errHeld, ev.venue, positionID(ev.borrower), ev.log.TxHash, ev.log.Index)
	}
	return nil
}

func (w *Watcher) issue(ctx context.Context, ev event, cmd command, v app.RequestView) error {
	key := idempotencyKey(ev, cmd, v.RequestID)
	var err error
	if cmd == commandCure {
		err = w.cfg.Liquidation.Cure(ctx, app.CureLiquidation{IdempotencyKey: key, VenueID: ev.venue, RequestID: v.RequestID})
	} else {
		err = w.cfg.Liquidation.Cancel(ctx, app.CancelLiquidation{
			IdempotencyKey: key, VenueID: ev.venue, RequestID: v.RequestID, Reason: shared.CancelReasonLiquidatedElsewhere,
		})
	}
	if err != nil {
		return fmt.Errorf("watcher: %s of request %s: %w", cmd, v.RequestID, err)
	}
	return nil
}

// isLive reports the states a Cure or Cancel can still act on.
func isLive(s shared.RequestState) bool {
	switch s {
	case shared.RequestStatePending, shared.RequestStateReserved, shared.RequestStateQueued, shared.RequestStateInAuction:
		return true
	default:
		return false
	}
}

// positionID is the domain position ID of a borrower address: "0x" and its lower-case hex.
func positionID(borrower common.Address) shared.PositionID {
	return shared.PositionID(strings.ToLower(borrower.Hex()))
}

// idempotencyKey is a pure function of the event, the request and the command.
func idempotencyKey(ev event, cmd command, id shared.RequestID) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("evm-watcher|%s|%s|%d|%s|%s", ev.venue, ev.log.TxHash.Hex(), ev.log.Index, id, cmd)))
	return "evmw-" + hex.EncodeToString(sum[:])
}
