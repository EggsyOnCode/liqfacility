package schedule

import (
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const (
	open           = shared.MarketPhaseOpen
	reopening      = shared.MarketPhaseReopening
	triggerOpen    = events.ReopeningTriggerRegularOpen
	triggerWeekend = events.ReopeningTriggerWeekendResumption
	triggerHalt    = events.ReopeningTriggerHaltResumption
)

// farFuture is the end of a halt without a known resumption.
var farFuture = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)

// interval is the half-open stretch [start, end).
type interval struct{ start, end time.Time }

func (iv interval) overlaps(s, e time.Time) bool { return iv.start.Before(e) && iv.end.After(s) }

// haltIntervals returns the halts of asset that can matter for [lo, hi] as
// sorted, merged intervals: overlapping or adjacent halts become one, so the
// asset resumes once, at the last end.
func haltIntervals(asset shared.AssetID, halts []Halt, lo, hi time.Time) []interval {
	var ivs []interval
	for _, h := range halts {
		iv, ok := haltInterval(asset, h)
		if ok && iv.end.After(lo) && !iv.start.After(hi) {
			ivs = append(ivs, iv)
		}
	}
	sort.Slice(ivs, func(i, j int) bool { return ivs[i].start.Before(ivs[j].start) })
	return mergeIntervals(ivs)
}

func haltInterval(asset shared.AssetID, h Halt) (interval, bool) {
	if h.Asset != asset || h.Start.IsZero() {
		return interval{}, false
	}
	end := farFuture
	if !h.Resumption.IsZero() {
		end = h.Resumption
	}
	if !end.After(h.Start) {
		return interval{}, false
	}
	return interval{start: h.Start.UTC(), end: end.UTC()}, true
}

func mergeIntervals(ivs []interval) []interval {
	var out []interval
	for _, iv := range ivs {
		if n := len(out); n > 0 && !iv.start.After(out[n-1].end) {
			if iv.end.After(out[n-1].end) {
				out[n-1].end = iv.end
			}
			continue
		}
		out = append(out, iv)
	}
	return out
}

// resumptionPieces builds the halt-resumption Reopening windows: a resumption
// strictly inside a regular session (after the open, before the close) starts
// a window clipped at the close. Resumptions at the open, at or after the
// close, or on non-trading days raise none (D-09, PROVISIONAL D-L1b).
func (b *builder) resumptionPieces(ivs []interval, lo, hi time.Time) ([]piece, error) {
	var out []piece
	for _, iv := range ivs {
		if iv.end.Equal(farFuture) || !iv.end.After(lo) || iv.end.After(hi) {
			continue
		}
		s, err := b.session(keyOf(iv.end, b.m.cfg.Location))
		if err != nil {
			return nil, err
		}
		if s.ok && iv.end.After(s.open) && iv.end.Before(s.close) {
			end := minTime(iv.end.Add(b.m.cfg.AuctionDuration), s.close)
			out = append(out, piece{start: iv.end, end: end, phase: reopening, trigger: triggerHalt})
		}
	}
	return out, nil
}

func pieceIntervals(ps []piece) []interval {
	out := make([]interval, len(ps))
	for i, p := range ps {
		out[i] = interval{p.start, p.end}
	}
	return out
}

// carve removes the intervals from every piece, splitting where needed.
func carve(ps []piece, ivs []interval) []piece {
	var out []piece
	for _, p := range ps {
		out = append(out, subtract(p, ivs)...)
	}
	return out
}

// subtract returns what remains of p outside the sorted, disjoint intervals.
func subtract(p piece, ivs []interval) []piece {
	var out []piece
	cur := p.start
	for _, iv := range ivs {
		if !iv.overlaps(cur, p.end) {
			continue
		}
		if iv.start.After(cur) {
			out = append(out, piece{start: cur, end: iv.start, phase: p.phase, trigger: p.trigger})
		}
		cur = iv.end
	}
	if cur.Before(p.end) {
		out = append(out, piece{start: cur, end: p.end, phase: p.phase, trigger: p.trigger})
	}
	return out
}

// applyHalts sets the halted stretches Closed. An Open piece loses the halted
// stretches. A Reopening window is an event: it is dropped if the halt is in
// force at its start and truncated at a later halt start; it never resumes
// after a halt (a resumption raises its own window).
func applyHalts(ps []piece, ivs []interval) []piece {
	var out []piece
	for _, p := range ps {
		if p.phase == open {
			out = append(out, subtract(p, ivs)...)
			continue
		}
		out = append(out, truncateAtHalt(p, ivs))
	}
	return out
}

func truncateAtHalt(p piece, ivs []interval) piece {
	for _, iv := range ivs {
		if !iv.overlaps(p.start, p.end) {
			continue
		}
		if iv.start.After(p.start) {
			p.end = iv.start
		} else {
			p.end = p.start
		}
		return p
	}
	return p
}
