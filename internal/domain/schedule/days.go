package schedule

import "time"

// dayKey is a calendar day of the reference zone.
type dayKey struct {
	y int
	m time.Month
	d int
}

func keyOf(t time.Time, loc *time.Location) dayKey {
	y, m, d := t.In(loc).Date()
	return dayKey{y, m, d}
}

// at returns the instant hour:00 of the day in loc.
func (k dayKey) at(hour int, loc *time.Location) time.Time {
	return time.Date(k.y, k.m, k.d, hour, 0, 0, 0, loc)
}

func (k dayKey) next(loc *time.Location) dayKey { return keyOf(k.at(12, loc).AddDate(0, 0, 1), loc) }

func (k dayKey) after(o dayKey) bool {
	if k.y != o.y {
		return k.y > o.y
	}
	if k.m != o.m {
		return k.m > o.m
	}
	return k.d > o.d
}

func (k dayKey) weekday(loc *time.Location) time.Weekday { return k.at(12, loc).Weekday() }

// daySession is the regular session of one day.
type daySession struct {
	open, close time.Time
	ok          bool
}

// builder reads each calendar day at most once per computation.
type builder struct {
	m     *Market
	cache map[dayKey]daySession
}

func newBuilder(m *Market) *builder { return &builder{m: m, cache: map[dayKey]daySession{}} }

func (b *builder) session(k dayKey) (daySession, error) {
	if s, ok := b.cache[k]; ok {
		return s, nil
	}
	o, c, ok, err := b.m.cfg.Sessions.Session(k.at(12, b.m.cfg.Location))
	if err != nil {
		return daySession{}, wrapCalendar(k, err)
	}
	s := daySession{open: o.UTC(), close: c.UTC(), ok: ok}
	b.cache[k] = s
	return s, nil
}

// basePieces lists the halt-free Reopening and Open pieces of the days
// containing lo through hi.
func (b *builder) basePieces(lo, hi time.Time) ([]piece, error) {
	loc := b.m.cfg.Location
	last := keyOf(hi, loc)
	var out []piece
	for k := keyOf(lo, loc); !k.after(last); k = k.next(loc) {
		ps, err := b.dayPieces(k)
		if err != nil {
			return nil, err
		}
		out = append(out, ps...)
	}
	return out, nil
}

func (b *builder) dayPieces(k dayKey) ([]piece, error) {
	s, err := b.session(k)
	if err != nil {
		return nil, err
	}
	if s.ok {
		return b.sessionPieces(s), nil
	}
	return b.resumptionPiece(k)
}

// sessionPieces is the regular-open Reopening window then Open until close.
func (b *builder) sessionPieces(s daySession) []piece {
	end := minTime(s.open.Add(b.m.cfg.AuctionDuration), s.close)
	return []piece{
		{start: s.open, end: end, phase: reopening, trigger: triggerOpen},
		{start: end, end: s.close, phase: open},
	}
}

// resumptionPiece is the 20:00 weekend or holiday-evening Reopening window
// (PROVISIONAL D-L1a): the day is not a trading day, not a Saturday, and the
// next day trades. The window ends at the duration or the next open.
func (b *builder) resumptionPiece(k dayKey) ([]piece, error) {
	loc := b.m.cfg.Location
	if k.weekday(loc) == time.Saturday {
		return nil, nil
	}
	ns, err := b.session(k.next(loc))
	if err != nil || !ns.ok {
		return nil, err
	}
	start := k.at(resumptionHour, loc).UTC()
	end := minTime(start.Add(b.m.cfg.AuctionDuration), ns.open)
	return []piece{{start: start, end: end, phase: reopening, trigger: triggerWeekend}}, nil
}

func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}
