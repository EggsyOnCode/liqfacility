package scenario

import (
	"strings"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Report is the canonical outcome of one scenario run (FR-BT-03 precursor).
// Money, price and quantity fields are the domain's decimal strings (Money and
// Price with 6 decimals, Quantity with 18).
type Report struct {
	Scenario string    `json:"scenario"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	// API lists every call the driver made for setup and for actions, in order.
	// Polling GETs for the queue samples are not listed.
	API []APICall `json:"api"`
	// Events is the event log in commit order.
	Events []EventRecord `json:"events"`
	// Requests lists every liquidation request of the scenario's positions,
	// children included, ascending by Ref bytewise (see RequestRecord.Ref).
	Requests []RequestRecord `json:"requests"`
	// Fills lists every settled leg in event order.
	Fills []FillRecord `json:"fills"`
	// QueueSizes holds, per asset in ascending symbol order, a first sample at
	// Start and then one sample after each tick at which that asset's size
	// differs from its previous sample. The size is the number of scenario
	// requests (children included) of the asset in state Queued or InAuction.
	QueueSizes []QueueSample `json:"queue_sizes"`
	// PeakQueue is the largest sampled queue size per asset symbol (0 when never queued).
	PeakQueue map[string]int `json:"peak_queue"`
	// Auctions lists the auctions in order of opening.
	Auctions []AuctionRecord `json:"auctions"`
	// Providers lists the final escrow balances of the scenario's providers in file order.
	Providers []ProviderRecord `json:"providers"`
	// BadDebt is the sum of the shortfalls of every filled and auctioned request.
	BadDebt string `json:"bad_debt"`
}

// APICall is one HTTP call of the driver.
type APICall struct {
	Seq    int       `json:"seq"`
	At     time.Time `json:"at"`
	Method string    `json:"method"`
	// Path is the request path as sent, with identifiers filled in.
	Path string `json:"path"`
	// Ref is the action's Ref, or "setup:<provider id>" for registration and deposit.
	Ref string `json:"ref"`
	// Credential is the principal whose key was sent: "provider:<id>", "venue:<id>" or "none".
	Credential string `json:"credential"`
	// IdempotencyKey is the header sent; empty for a GET.
	IdempotencyKey string `json:"idempotency_key"`
	// Replay marks the second send of an action with replay: true.
	Replay bool `json:"replay"`
	Status int  `json:"status"`
	// Code is the API's stable error code ("market_open", "forbidden", ...); empty on success.
	Code string `json:"code"`
}

// EventRecord is one domain event.
type EventRecord struct {
	// Seq counts the events of the run from 1 without gaps.
	Seq int       `json:"seq"`
	At  time.Time `json:"at"`
	// Name is the event's Name().
	Name string `json:"name"`
	// Asset is the asset symbol, empty for events without an asset.
	Asset string `json:"asset"`
	// Ref is the scenario label of what the event is about: the request (a
	// child is "<parent ref>/c<n>" with n counting the children of that parent
	// in creation order from 1, a grandchild "<parent ref>/c1/c1"), the
	// commitment (CommitmentPosted, CommitmentActivated, CommitmentExpired,
	// CommitmentExhausted, FeeAccrued, FeeFinalized, CommitmentCancelled), the
	// bid (BidPlaced), or, for EscrowLocked and EscrowUnlocked, the label of the
	// lock reference (commitment or bid). Empty when the event has none
	// (MarketPhaseChanged, AuctionOpened, AuctionCleared, deposits, ...).
	Ref string `json:"ref"`
	// Detail holds the event's payload as strings. Keys the scenarios rely on:
	//   MarketPhaseChanged: from, to, trigger ("" when none)
	//   CommitmentPosted, CommitmentActivated, FeeAccrued, FeeFinalized: provider (and fee for FeeAccrued, FeeFinalized)
	//   CommitmentExpired: provider, consumed_quantity, expired_quantity
	//   ReservationReleased: reason, quantity
	//   LiquidationQueued: reason, quantity
	//   LiquidationReturnedToVenue: quantity
	//   LiquidationFilled, LiquidationAuctioned: proceeds, shortfall
	//   LiquidationCured: from. LiquidationCancelled: from, reason
	//   LiquidationSplit: child (the child's ref), reason
	//   AuctionOpened: reference_price. AuctionCleared: outcome, clearing_price, executed_quantity
	//   AuctionOrderWithdrawn: reason
	//   EscrowLocked, EscrowUnlocked: provider, amount, purpose
	Detail map[string]string `json:"detail"`
}

// RequestRecord is the final state of one request.
type RequestRecord struct {
	// Ref is the scenario label of a submitted request, or the label of a child.
	Ref          string `json:"ref"`
	Position     string `json:"position"`
	Asset        string `json:"asset"`
	State        string `json:"state"`
	CancelReason string `json:"cancel_reason"`
	Quantity     string `json:"quantity"`
	Filled       string `json:"filled_quantity"`
	Shortfall    string `json:"shortfall"`
	// Sequence is the request's global sequence number (a child keeps its parent's).
	Sequence uint64 `json:"sequence"`
}

// FillSource says where a fill's capacity came from.
type FillSource string

// The fill sources.
const (
	FillSourceCommitment FillSource = "commitment"
	FillSourceAuction    FillSource = "auction"
)

// FillRecord is one settled leg of LiquidationFilled or LiquidationAuctioned.
type FillRecord struct {
	At       time.Time  `json:"at"`
	Ref      string     `json:"ref"`
	Source   FillSource `json:"source"`
	Provider string     `json:"provider"`
	Quantity string     `json:"quantity"`
	Price    string     `json:"price"`
}

// QueueSample is a queue size of one asset.
type QueueSample struct {
	At    time.Time `json:"at"`
	Asset string    `json:"asset"`
	Size  int       `json:"size"`
}

// AuctionRecord is one reopening auction from its opening to its clear.
type AuctionRecord struct {
	Asset          string    `json:"asset"`
	OpenedAt       time.Time `json:"opened_at"`
	ClearedAt      time.Time `json:"cleared_at"`
	ReferencePrice string    `json:"reference_price"`
	// Orders is the number of sell orders at opening.
	Orders           int    `json:"orders"`
	Outcome          string `json:"outcome"`
	ClearingPrice    string `json:"clearing_price"`
	ExecutedQuantity string `json:"executed_quantity"`
	// Unfilled lists the refs of the requests whose order was not filled completely.
	Unfilled []string `json:"unfilled"`
}

// ProviderRecord is a provider's final balance.
type ProviderRecord struct {
	ID          string `json:"id"`
	Total       string `json:"total"`
	Locked      string `json:"locked"`
	Free        string `json:"free"`
	AccruedFees string `json:"accrued_fees"`
}

// Options configures Run.
type Options struct {
	// Root is the repository root against which Scenario.Calendar resolves.
	Root string
	// NewBackend, when set, replaces the simulated settlement layer and venue (see Backend); nil runs fully in memory.
	// Run calls it once, after it has created the scenario's fake clock, and passes that clock so the backend's adapters
	// read the scenario's time; an error from it makes Run return that error.
	NewBackend func(clock ports.Clock) (*Backend, error)
}

// GoldenPath is the golden report file of a scenario file: the scenario path
// with its ".yaml" extension replaced by ".golden.json".
func GoldenPath(scenarioPath string) string {
	return strings.TrimSuffix(scenarioPath, ".yaml") + ".golden.json"
}
