package schedule

import (
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// SessionSource gives the regular session of a calendar day (FR-MKT-02, D-10).
// It is the domain-side view of ports.MarketCalendar.Session without a context,
// so the phase function stays pure. ok is false on a non-trading day; on a half
// day close is the early close. day is any instant; the calendar day is the one
// containing it in the reference zone. An error is propagated unchanged
// (wrapped) by the Market methods.
type SessionSource interface {
	Session(day time.Time) (open, close time.Time, ok bool, err error)
}

// Config is the input of NewMarket: everything the phase function depends on
// besides asset, instant and halts (FR-MKT-06, D-06).
type Config struct {
	// Location is the injected reference-market zone (America/New_York).
	Location *time.Location
	// AuctionDuration is the length of the Reopening phase (D-07); must be > 0.
	AuctionDuration time.Duration
	// Sessions is the calendar data.
	Sessions SessionSource
}

// Market is the immutable Market schedule: a pure phase function (FR-MKT-06).
type Market struct{ cfg Config }

// NewMarket validates cfg. A nil Location, a non-positive AuctionDuration or a
// nil Sessions wraps shared.ErrInvalidValue.
func NewMarket(cfg Config) (*Market, error) {
	panic("unimplemented")
}

// PhaseState is the phase at an instant.
type PhaseState struct {
	// Phase is the market phase (D-07).
	Phase shared.MarketPhase
	// Trigger is the reopening event that started a Reopening phase; empty
	// for Open and Closed.
	Trigger events.ReopeningTrigger
	// ValidUntil is the next instant at which the phase can change given the
	// supplied halts: the instant of the next Transition (D-25). For a phase
	// under a halt with no known resumption it is after the queried instant.
	ValidUntil time.Time
}

// PhaseAt returns the phase of asset at the instant, a pure function of
// (asset, at, calendar, halts) (FR-MKT-01, FR-MKT-06). halts may hold halts of
// any asset; only those of asset count. Invalid asset or zero at wraps
// shared.ErrInvalidValue. The input slice is never modified.
func (m *Market) PhaseAt(asset shared.AssetID, at time.Time, halts []Halt) (PhaseState, error) {
	panic("unimplemented")
}

// Transition is one phase change (FR-MKT-05, D-11).
type Transition struct {
	// At is the UTC instant of the change.
	At time.Time
	// From and To are the phases before and after.
	From, To shared.MarketPhase
	// Trigger names the reopening event when To is Reopening; empty otherwise (D-67 c).
	Trigger events.ReopeningTrigger
	// ValidUntil is the instant of the next transition; see PhaseState.ValidUntil.
	ValidUntil time.Time
}

// Transitions lists, deterministically and in ascending order, the phase
// transitions of asset in the half-open window (from, to] (D-11): the
// transition at from belongs to the previous window, the one at to to this one.
// Adjacent windows therefore neither overlap nor leave a gap. The first
// transition's From equals PhaseAt(from). from > to wraps shared.ErrInvalidValue;
// from == to yields no transitions.
func (m *Market) Transitions(asset shared.AssetID, from, to time.Time, halts []Halt) ([]Transition, error) {
	panic("unimplemented")
}

// Event builds the MarketPhaseChanged event of the transition. The event ID is
// deterministic (the same transition gives the same ID, different transitions
// of an asset differ), AggregateID is asset.String(), OccurredAt is At.
func (t Transition) Event(asset shared.AssetID) (events.MarketPhaseChanged, error) {
	panic("unimplemented")
}

// Advance is Transitions followed by Event for each transition: the events the
// schedule raises for the window (from, to], in order (FR-MKT-05).
func (m *Market) Advance(asset shared.AssetID, from, to time.Time, halts []Halt) ([]events.Event, error) {
	panic("unimplemented")
}
