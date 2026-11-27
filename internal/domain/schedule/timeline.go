package schedule

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const (
	// lookahead is how far ahead the next change is searched (longest closure
	// is a few days).
	lookahead = 8 * 24 * time.Hour
	// noChangeValidity is the ValidUntil offset when no change is in sight (an
	// open-ended halt, or the end of the calendar data): a short re-evaluation
	// interval (PROVISIONAL D-L1c).
	noChangeValidity = 24 * time.Hour
	// resumptionHour is the New York hour of the overnight resumption (D-08).
	resumptionHour = 20
)

// piece is a stretch [start, end) of a non-Closed phase; everything between
// pieces is Closed.
type piece struct {
	start, end time.Time
	phase      shared.MarketPhase
	trigger    events.ReopeningTrigger
}

// point is an instant at which the phase becomes (phase, trigger).
type point struct {
	at      time.Time
	phase   shared.MarketPhase
	trigger events.ReopeningTrigger
}

// changes returns the point in force at from and the transitions in
// (from, hi], without ValidUntil.
func (m *Market) changes(asset shared.AssetID, from, hi time.Time, halts []Halt) (point, []Transition, error) {
	pts, err := m.points(asset, from, hi, halts)
	if err != nil {
		return point{}, nil, err
	}
	cur := point{phase: shared.MarketPhaseClosed}
	var ts []Transition
	for _, p := range pts {
		if !p.at.After(from) {
			cur = p
			continue
		}
		if p.at.After(hi) {
			break
		}
		ts = append(ts, Transition{At: p.at.UTC(), From: cur.phase, To: p.phase, Trigger: p.trigger})
		cur = p
	}
	if len(ts) == 0 {
		return stateAt(pts, from), nil, nil
	}
	return stateAt(pts, from), ts, nil
}

// stateAt returns the last point at or before t, or Closed.
func stateAt(pts []point, t time.Time) point {
	cur := point{phase: shared.MarketPhaseClosed}
	for _, p := range pts {
		if p.at.After(t) {
			break
		}
		cur = p
	}
	return cur
}

// nextChange is the instant until which the state at the instant holds: the
// first transition after it. While a halt overrides a scheduled Reopening
// window it is capped at the halt's resumption, the instant the suppressed
// window is re-evaluated (PROVISIONAL D-L1c). With no change in sight it is a
// short re-evaluation interval after the instant.
func (m *Market) nextChange(asset shared.AssetID, after time.Time, halts []Halt) (time.Time, error) {
	until := after.Add(noChangeValidity).UTC()
	_, ts, err := m.changes(asset, after, after.Add(lookahead), halts)
	switch {
	case err != nil && !errors.Is(err, shared.ErrNotFound):
		return time.Time{}, err
	case err == nil && len(ts) > 0:
		until = ts[0].At
	}
	end, ok, err := m.suppressedWindowEnd(asset, after, halts)
	if err != nil {
		return time.Time{}, err
	}
	if ok && end.Before(until) {
		until = end
	}
	return until, nil
}

// suppressedWindowEnd returns the resumption of the halt in force at the
// instant when the halt-free schedule would be in a Reopening window.
func (m *Market) suppressedWindowEnd(asset shared.AssetID, at time.Time, halts []Halt) (time.Time, bool, error) {
	for _, iv := range haltIntervals(asset, halts, at, at.Add(lookahead)) {
		if iv.start.After(at) || iv.end.Equal(farFuture) {
			continue
		}
		pts, err := m.points(asset, at, at, nil)
		if err != nil {
			return time.Time{}, false, err
		}
		return iv.end.UTC(), stateAt(pts, at).phase == reopening, nil
	}
	return time.Time{}, false, nil
}

// points builds the phase change points covering every piece that can affect
// the window ending at hi and the instant from.
func (m *Market) points(asset shared.AssetID, from, hi time.Time, halts []Halt) ([]point, error) {
	lo := from.Add(-m.cfg.AuctionDuration - 24*time.Hour)
	b := newBuilder(m)
	base, err := b.basePieces(lo, hi)
	if err != nil {
		return nil, err
	}
	ivs := haltIntervals(asset, halts, lo, hi)
	over, err := b.resumptionPieces(ivs, lo, hi)
	if err != nil {
		return nil, err
	}
	all := append(carve(base, pieceIntervals(over)), over...)
	all = applyHalts(all, ivs)
	return toPoints(normalise(all)), nil
}

// normalise sorts pieces, drops empty ones and merges adjacent pieces of the
// same phase (the first one's trigger wins).
func normalise(ps []piece) []piece {
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].start.Before(ps[j].start) })
	var out []piece
	for _, p := range ps {
		if !p.end.After(p.start) {
			continue
		}
		if n := len(out); n > 0 && out[n-1].phase == p.phase && !out[n-1].end.Before(p.start) {
			if p.end.After(out[n-1].end) {
				out[n-1].end = p.end
			}
			continue
		}
		out = append(out, p)
	}
	return out
}

// toPoints turns ordered pieces into change points, inserting a Closed point
// where a piece is not followed directly by the next one.
func toPoints(ps []piece) []point {
	var pts []point
	for i, p := range ps {
		pts = append(pts, point{at: p.start, phase: p.phase, trigger: p.trigger})
		if i+1 == len(ps) || ps[i+1].start.After(p.end) {
			pts = append(pts, point{at: p.end, phase: shared.MarketPhaseClosed})
		}
	}
	return pts
}

// wrapCalendar annotates a calendar error with the day.
func wrapCalendar(k dayKey, err error) error {
	return fmt.Errorf("schedule: calendar session for %04d-%02d-%02d: %w", k.y, int(k.m), k.d, err)
}
