package schedule

import (
	"fmt"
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
	if cfg.Location == nil {
		return nil, fmt.Errorf("%w: schedule needs a location", shared.ErrInvalidValue)
	}
	if cfg.AuctionDuration <= 0 {
		return nil, fmt.Errorf("%w: auction duration must be positive", shared.ErrInvalidValue)
	}
	if cfg.Sessions == nil {
		return nil, fmt.Errorf("%w: schedule needs calendar sessions", shared.ErrInvalidValue)
	}
	return &Market{cfg: cfg}, nil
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
	if !asset.IsValid() || at.IsZero() {
		return PhaseState{}, fmt.Errorf("%w: phase query needs an asset and an instant", shared.ErrInvalidValue)
	}
	cur, _, err := m.changes(asset, at, at, halts)
	if err != nil {
		return PhaseState{}, err
	}
	until, err := m.nextChange(asset, at, halts)
	if err != nil {
		return PhaseState{}, err
	}
	return PhaseState{Phase: cur.phase, Trigger: cur.trigger, ValidUntil: until}, nil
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
//
// Halt look-back (PROVISIONAL D-90): callers pass every halt returned by
// HaltFeed.HaltsBetween(from - reopening_auction_duration, to). A halt that
// resumed at or before from still shapes the window, because its Reopening
// window runs to resumption + auction duration: such halts determine the phase
// at from and the Reopening->Open transition inside (from, to].
func (m *Market) Transitions(asset shared.AssetID, from, to time.Time, halts []Halt) ([]Transition, error) {
	if !asset.IsValid() || from.IsZero() || to.IsZero() || from.After(to) {
		return nil, fmt.Errorf("%w: transitions need an asset and a window with from <= to", shared.ErrInvalidValue)
	}
	if from.Equal(to) {
		return nil, nil
	}
	_, ts, err := m.changes(asset, from, to, halts)
	if err != nil {
		return nil, err
	}
	for i := range ts {
		if ts[i].ValidUntil, err = m.nextChange(asset, ts[i].At, halts); err != nil {
			return nil, err
		}
	}
	return ts, nil
}

// Event builds the MarketPhaseChanged event of the transition. The event ID is
// deterministic (the same transition gives the same ID, different transitions
// of an asset differ), AggregateID is asset.String(), OccurredAt is At.
func (t Transition) Event(asset shared.AssetID) (events.MarketPhaseChanged, error) {
	if !asset.IsValid() || !t.From.IsValid() || !t.To.IsValid() || !t.Trigger.IsValid() {
		return events.MarketPhaseChanged{}, fmt.Errorf("%w: phase event needs an asset and valid phases", shared.ErrInvalidValue)
	}
	id := "market-phase:" + asset.String() + ":" + t.At.UTC().Format(time.RFC3339Nano)
	meta, err := events.NewMeta(id, asset.String(), t.At)
	if err != nil {
		return events.MarketPhaseChanged{}, err
	}
	return events.MarketPhaseChanged{
		Meta: meta, Asset: asset, From: t.From, To: t.To, Trigger: t.Trigger, ValidUntil: t.ValidUntil.UTC(),
	}, nil
}

// Advance is Transitions followed by Event for each transition: the events the
// schedule raises for the window (from, to], in order (FR-MKT-05).
func (m *Market) Advance(asset shared.AssetID, from, to time.Time, halts []Halt) ([]events.Event, error) {
	ts, err := m.Transitions(asset, from, to, halts)
	if err != nil {
		return nil, err
	}
	out := make([]events.Event, 0, len(ts))
	for _, t := range ts {
		e, err := t.Event(asset)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}
