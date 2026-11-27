package scenario

import (
	"time"
)

// Scenario is a loaded scenario file (FR-BT-02): assets, price paths for the
// 24/7 reference and the official opens, positions, commitments and bids
// (actions), venue actions, halts and the clock schedule.
type Scenario struct {
	// Path is the file the scenario was loaded from (set by Load, not in the file).
	Path string `yaml:"-"`
	// Name is the scenario's name.
	Name string `yaml:"name"`
	// Description is one sentence taken from srs 9.4.
	Description string `yaml:"description"`
	// Start is the first instant of the run (the fakeclock's initial time), UTC.
	Start time.Time `yaml:"start"`
	// End is the last instant of the run (inclusive), UTC.
	End time.Time `yaml:"end"`
	// Tick is the fixed Scheduler.Tick cadence.
	Tick time.Duration `yaml:"tick"`
	// Calendar is the market calendar file, relative to the repository root.
	Calendar string `yaml:"calendar"`
	// Assets are the served assets.
	Assets []Asset `yaml:"assets"`
	// Providers are the capital providers and liquidators, registered and funded in order.
	Providers []Provider `yaml:"providers"`
	// Venues are the lending venues that submit liquidations.
	Venues []Venue `yaml:"venues"`
	// Prices is the 24/7 reference price path per asset symbol, ascending by instant.
	Prices map[string][]PricePoint `yaml:"prices"`
	// Stale lists the intervals in which the reference feed publishes nothing.
	Stale []StaleInterval `yaml:"stale"`
	// Opens is the official regular-open price per asset symbol and session.
	Opens map[string][]OpenPrice `yaml:"opens"`
	// Halts are single-stock trading halts.
	Halts []Halt `yaml:"halts"`
	// Positions are the borrower positions that exist on the venues from the start.
	Positions []Position `yaml:"positions"`
	// Actions are the commands issued through the HTTP API, ascending by instant.
	Actions []Action `yaml:"actions"`
}

// Asset is a served asset.
type Asset struct {
	Symbol  string `yaml:"symbol"`
	Chain   string `yaml:"chain"`
	Address string `yaml:"address"`
}

// Provider is a capital provider or liquidator; ID is a scenario label.
type Provider struct {
	ID                string `yaml:"id"`
	DisplayName       string `yaml:"display_name"`
	SettlementAddress string `yaml:"settlement_address"`
	// Deposit is the escrow deposited at setup, a decimal Money string.
	Deposit string `yaml:"deposit"`
	// APIKey is the plain key the driver sends; the system is configured with its hash.
	APIKey string `yaml:"api_key"`
}

// Venue is a lending venue.
type Venue struct {
	ID     string `yaml:"id"`
	APIKey string `yaml:"api_key"`
}

// PricePoint is one point of a step price path: the price holds from At on.
type PricePoint struct {
	At    time.Time `yaml:"at"`
	Price string    `yaml:"price"`
}

// StaleInterval is a feed outage of one asset: from <= t < to.
type StaleInterval struct {
	Asset string    `yaml:"asset"`
	From  time.Time `yaml:"from"`
	To    time.Time `yaml:"to"`
}

// OpenPrice is the official regular-open price of one trading session.
type OpenPrice struct {
	// Session is the trading day, YYYY-MM-DD in New York.
	Session string `yaml:"session"`
	Price   string `yaml:"price"`
}

// Halt is a trading halt of one asset; Resumption is optional.
type Halt struct {
	Asset      string    `yaml:"asset"`
	Start      time.Time `yaml:"start"`
	Resumption time.Time `yaml:"resumption"`
}

// Position is a borrower position on a venue.
type Position struct {
	Venue      string `yaml:"venue"`
	ID         string `yaml:"id"`
	Asset      string `yaml:"asset"`
	Collateral string `yaml:"collateral"`
	Debt       string `yaml:"debt"`
	LLTVBP     int64  `yaml:"lltv_bp"`
}

// ActionKind names the command an Action issues.
type ActionKind string

// The action kinds.
const (
	ActionPostCommitment    ActionKind = "post_commitment"
	ActionCancelCommitment  ActionKind = "cancel_commitment"
	ActionSubmitLiquidation ActionKind = "submit_liquidation"
	ActionCure              ActionKind = "cure"
	ActionCancelLiquidation ActionKind = "cancel_liquidation"
	ActionPlaceBid          ActionKind = "place_bid"
	ActionDeposit           ActionKind = "deposit"
	ActionWithdraw          ActionKind = "withdraw"
)

// Action is one command at one instant. Only the fields of its kind are used.
type Action struct {
	At   time.Time  `yaml:"at"`
	Kind ActionKind `yaml:"kind"`
	// Ref labels the action's result (commitment, request or bid); unique in a scenario.
	Ref string `yaml:"ref"`
	// Target is the Ref of the earlier action a cure, cancel_liquidation or cancel_commitment acts on.
	Target string `yaml:"target"`
	// Credential overrides the principal's API key: "provider:<id>", "venue:<id>" or "none".
	Credential string `yaml:"credential"`
	// Replay sends the identical request twice with the same Idempotency-Key.
	Replay bool `yaml:"replay"`

	Provider string `yaml:"provider"`
	Venue    string `yaml:"venue"`
	Asset    string `yaml:"asset"`
	Position string `yaml:"position"`

	Quantity string `yaml:"quantity"`
	Amount   string `yaml:"amount"`
	// DiscountBP, FeeBP, WindowStart and WindowEnd are the post_commitment terms.
	DiscountBP  int64     `yaml:"discount_bp"`
	FeeBP       int64     `yaml:"fee_bp"`
	WindowStart time.Time `yaml:"window_start"`
	WindowEnd   time.Time `yaml:"window_end"`
	// MaxDiscountBP, HealthFactorBP, EstimatedShortfall and EligibleAt are the submit_liquidation terms.
	MaxDiscountBP      int64     `yaml:"max_discount_bp"`
	HealthFactorBP     int64     `yaml:"health_factor_bp"`
	EstimatedShortfall string    `yaml:"estimated_shortfall"`
	EligibleAt         time.Time `yaml:"eligible_at"`
	// LimitPrice is the place_bid limit.
	LimitPrice string `yaml:"limit_price"`
	// Reason is the cancel_liquidation reason: venue_cancelled or liquidated_elsewhere.
	Reason string `yaml:"reason"`
}

// Load reads and validates a scenario file. A file that cannot be read wraps
// the underlying error (fs.ErrNotExist for a missing file). Invalid content
// wraps shared.ErrInvalidValue: malformed YAML; unknown YAML fields; End not
// after Start; Tick not positive; an action instant outside [Start, End] or not
// Start plus a whole number of Ticks, or actions not in ascending instant order;
// an unknown action kind; a provider, venue, asset or position that an action,
// position, stale interval, halt or price path names without declaring it; a
// duplicate action Ref or provider, venue or position id; a Target that is not
// the Ref of an earlier action of the matching kind; a non-positive or malformed
// price, or a price path that is not ascending by instant; a stale interval or
// halt that is empty or ends before it starts; a credential that is not
// "provider:<id>", "venue:<id>" or "none", or names an undeclared principal.
// Official opens may lie outside [Start, End].
