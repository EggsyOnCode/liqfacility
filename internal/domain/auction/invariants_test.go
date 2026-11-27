package auction

import (
	"fmt"
	"math/big"
	"strconv"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Invariant property tests for the reopening auction (SRS 3.5 I8, I9; SRS 9.3
// "Auction"). They drive random command sequences (Open, PlaceBid, Withdraw, clock
// ticks, Indicative reads, Clear) against the aggregate and assert the invariant
// after every step, using only the public API and an independent model.
//
// Units: quantities are whole tokens, prices are integer micros.

type invOrder struct {
	id    string
	qty   int64
	floor int64 // micros
}

type invBid struct {
	id    string
	limit int64 // micros
	qty   int64
	at    time.Time
}

type invModel struct {
	ref    int64
	orders []invOrder // current sell side, queue order
	bids   []invBid   // arrival order
	now    time.Time
}

// invTB is the part of testing.TB that *rapid.T also provides.
type invTB interface {
	Helper()
	Fatal(args ...any)
}

var invQtyScale = new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shared.QuantityDecimals)), nil)

func invTokens(q shared.Quantity) int64 {
	u := q.Units()
	if u == nil {
		return -1
	}
	r := new(big.Int)
	d, m := new(big.Int).QuoRem(u, invQtyScale, r)
	if m.Sign() != 0 {
		return -1 // not a whole number of tokens
	}
	return d.Int64()
}

func invQty(tb invTB, n int64) shared.Quantity {
	tb.Helper()
	q, err := shared.ParseQuantity(strconv.FormatInt(n, 10))
	if err != nil {
		tb.Fatal(err)
	}
	return q
}

func invPrice(tb invTB, micros int64) shared.Price {
	tb.Helper()
	p, err := shared.NewPrice(big.NewInt(micros))
	if err != nil {
		tb.Fatal(err)
	}
	return p
}

func invMicros(p shared.Price) int64 {
	m := p.Micros()
	if m == nil {
		return -1
	}
	return m.Int64()
}

// invFloor is ref x (10000 - disc) / 10000 rounded up (FR-AUC-03, D-13).
func invFloor(ref, disc int64) int64 {
	n := ref * (10000 - disc)
	return (n + 9999) / 10000
}

// invExecAt is the quantity executable at the single price p.
func (m *invModel) execAt(p int64, bidsUpTo *time.Time) int64 {
	var supply, demand int64
	for _, o := range m.orders {
		if o.floor <= p {
			supply += o.qty
		}
	}
	for _, b := range m.bids {
		if bidsUpTo != nil && b.at.After(*bidsUpTo) {
			continue
		}
		if b.limit >= p {
			demand += b.qty
		}
	}
	if supply < demand {
		return supply
	}
	return demand
}

// maxExec is the maximum executable quantity over all single prices. The
// executable quantity is piecewise constant and changes only at a floor or a
// limit, so those are the only candidate prices.
func (m *invModel) maxExec(bidsUpTo *time.Time) int64 {
	var best int64
	for _, o := range m.orders {
		if e := m.execAt(o.floor, bidsUpTo); e > best {
			best = e
		}
	}
	for _, b := range m.bids {
		if bidsUpTo != nil && b.at.After(*bidsUpTo) {
			continue
		}
		if e := m.execAt(b.limit, bidsUpTo); e > best {
			best = e
		}
	}
	return best
}

func (m *invModel) order(id string) (invOrder, bool) {
	for _, o := range m.orders {
		if o.id == id {
			return o, true
		}
	}
	return invOrder{}, false
}

// invChecks selects which invariant a run asserts.
type invChecks struct {
	step  func(rt *rapid.T, m *invModel, a *Auction)
	final func(rt *rapid.T, m *invModel, a *Auction, c events.AuctionCleared)
}

// invRun generates a queue, opens the auction and runs a random command sequence,
// asserting step after every command and final after Clear.
func invRun(rt *rapid.T, chk invChecks) {
	ref := rapid.Int64Range(1_000_000, 500_000_000).Draw(rt, "ref")
	n := rapid.IntRange(1, 8).Draw(rt, "orders")
	m := &invModel{ref: ref, now: t0}
	var queue []QueuedOrder
	for i := 0; i < n; i++ {
		disc := rapid.Int64Range(0, 9999).Draw(rt, "disc")
		q := rapid.Int64Range(1, 50).Draw(rt, "oqty")
		id := fmt.Sprintf("r%d", i)
		queue = append(queue, QueuedOrder{RequestID: rid(id), Quantity: invQty(rt, q), MaxDiscount: invBPS(rt, disc)})
		m.orders = append(m.orders, invOrder{id: id, qty: q, floor: invFloor(ref, disc)})
	}
	a, err := New(shared.AuctionID(aucID), testAsset(), cfg)
	if err != nil {
		rt.Fatalf("New: %v", err)
	}
	if _, err := a.Open(t0, invPrice(rt, ref), queue); err != nil {
		rt.Fatalf("Open: %v", err)
	}
	chk.step(rt, m, a)

	lo, hi := ref/2, ref*2
	nbid := 0
	steps := rapid.IntRange(0, 25).Draw(rt, "steps")
	for i := 0; i < steps; i++ {
		switch rapid.IntRange(0, 3).Draw(rt, "action") {
		case 0: // bid
			spec := BidSpec{
				ID:         bidID(fmt.Sprintf("b%d", nbid)),
				Provider:   pid(fmt.Sprintf("p%d", rapid.IntRange(0, 3).Draw(rt, "prov"))),
				LimitPrice: invPrice(rt, rapid.Int64Range(lo, hi).Draw(rt, "limit")),
				Quantity:   invQty(rt, rapid.Int64Range(1, 60).Draw(rt, "bqty")),
			}
			if _, err := a.PlaceBid(spec, ample, m.now); err != nil {
				rt.Fatalf("PlaceBid: %v", err)
			}
			m.bids = append(m.bids, invBid{id: string(spec.ID), limit: invMicros(spec.LimitPrice), qty: invTokens(spec.Quantity), at: m.now})
			nbid++
		case 1: // cure or cancel a random order
			if len(m.orders) == 0 {
				continue
			}
			idx := rapid.IntRange(0, len(m.orders)-1).Draw(rt, "wd")
			reason := rapid.SampledFrom([]events.WithdrawReason{events.WithdrawReasonCured, events.WithdrawReasonCancelled}).Draw(rt, "reason")
			if _, err := a.Withdraw(rid(m.orders[idx].id), reason, m.now); err != nil {
				rt.Fatalf("Withdraw: %v", err)
			}
			m.orders = append(m.orders[:idx:idx], m.orders[idx+1:]...)
		case 2: // clock tick, never reaching the cutoff
			d := time.Duration(rapid.IntRange(1, 240).Draw(rt, "tick")) * time.Second
			if m.now.Add(d).Before(cutoff) {
				m.now = m.now.Add(d)
			}
		case 3: // read only: indicative at the current clock is checked by step
		}
		chk.step(rt, m, a)
	}

	// Clear at the cutoff or some time after it.
	at := cutoff.Add(time.Duration(rapid.IntRange(0, 600).Draw(rt, "late")) * time.Second)
	evs, err := a.Clear(at)
	if err != nil {
		rt.Fatalf("Clear: %v", err)
	}
	if len(evs) != 1 {
		rt.Fatalf("Clear raised %d events, want exactly 1", len(evs))
	}
	c, ok := evs[0].(events.AuctionCleared)
	if !ok {
		rt.Fatalf("Clear raised %T, want AuctionCleared", evs[0])
	}
	if a.State() != shared.AuctionStateCleared {
		rt.Fatalf("state after Clear = %v, want Cleared", a.State())
	}
	chk.final(rt, m, a, c)
}

// indicativeBoundary is the latest boundary at or before now.
func indicativeBoundary(now time.Time) time.Time {
	k := now.Sub(t0) / cfg.IndicativeInterval
	return t0.Add(k * cfg.IndicativeInterval)
}

func invNoStep(*rapid.T, *invModel, *Auction) {}

// I8: every fill of one auction executes at the one clearing price, after any
// sequence of bids, withdrawals and clock ticks.
func TestI8_UniformPriceEveryFillAtClearingPrice(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		invRun(rt, invChecks{
			step: func(rt *rapid.T, m *invModel, a *Auction) {
				ind, err := a.Indicative(m.now)
				if err != nil {
					rt.Fatalf("Indicative: %v", err)
				}
				if ind.HasIndicative && !ind.Price.IsValid() {
					rt.Fatalf("indicative reports a price but Price is invalid")
				}
				if !ind.HasIndicative && ind.Price.IsValid() {
					rt.Fatalf("no indicative but Price is set: %v", ind.Price)
				}
			},
			final: func(rt *rapid.T, m *invModel, a *Auction, c events.AuctionCleared) {
				if c.Outcome != events.AuctionOutcomeCleared {
					if len(c.Fills) != 0 || c.ClearingPrice.IsValid() {
						rt.Fatalf("outcome %s must have no fills and an unset price", c.Outcome)
					}
					return
				}
				if !c.ClearingPrice.IsValid() {
					rt.Fatalf("cleared outcome without a valid clearing price")
				}
				if len(c.Fills) == 0 {
					rt.Fatalf("cleared outcome without fills")
				}
				seen := map[string]bool{}
				for _, f := range c.Fills {
					if !f.Price.Equal(c.ClearingPrice) {
						rt.Fatalf("fill %s at %s, clearing price %s (I8)", f.FillID, f.Price, c.ClearingPrice)
					}
					if seen[string(f.FillID)] || f.FillID == "" {
						rt.Fatalf("fill ID %q empty or repeated (D-46)", f.FillID)
					}
					seen[string(f.FillID)] = true
				}
			},
		})
	})
}

// I9: no fill executes below its sell order's floor (ref x (10000 - maxDiscount)
// / 10000 rounded up), and the floors the aggregate holds are the formula's.
func TestI9_FloorProtectionNoFillBelowFloor(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		invRun(rt, invChecks{
			step: func(rt *rapid.T, m *invModel, a *Auction) {
				got := a.Orders()
				if len(got) != len(m.orders) {
					rt.Fatalf("Orders has %d entries, model %d", len(got), len(m.orders))
				}
				for i, o := range got {
					w := m.orders[i]
					if string(o.RequestID) != w.id || invTokens(o.Quantity) != w.qty || invMicros(o.Floor) != w.floor {
						rt.Fatalf("order %d = %s:%s@%s, want %s:%d@%d", i, o.RequestID, o.Quantity, o.Floor, w.id, w.qty, w.floor)
					}
				}
				ind, err := a.Indicative(m.now)
				if err != nil {
					rt.Fatalf("Indicative: %v", err)
				}
				if ind.HasIndicative {
					// The indicative price must be one at which at least one
					// remaining order could be sold above its floor.
					p := invMicros(ind.Price)
					ok := false
					for _, o := range m.orders {
						if o.floor <= p {
							ok = true
						}
					}
					if !ok {
						rt.Fatalf("indicative price %d below every floor", p)
					}
				}
			},
			final: func(rt *rapid.T, m *invModel, a *Auction, c events.AuctionCleared) {
				for _, f := range c.Fills {
					o, ok := m.order(string(f.RequestID))
					if !ok {
						rt.Fatalf("fill %s for request %s that is not on the sell side (withdrawn or unknown)", f.FillID, f.RequestID)
					}
					if invMicros(f.Price) < o.floor {
						rt.Fatalf("fill %s at %d below floor %d of %s (I9)", f.FillID, invMicros(f.Price), o.floor, o.id)
					}
				}
				// A buyer never pays above its limit either.
				limits := map[string]int64{}
				for _, b := range m.bids {
					limits[b.id] = b.limit
				}
				for _, f := range c.Fills {
					if invMicros(f.Price) > limits[string(f.BidID)] {
						rt.Fatalf("fill %s at %d above bid limit %d", f.FillID, invMicros(f.Price), limits[string(f.BidID)])
					}
				}
			},
		})
	})
}

// SRS 9.3: the executed volume equals the maximum achievable at any single
// price, for the cleared auction and for every indicative read.
func TestAuctionProperty_ExecutedVolumeIsMaximumAtAnySinglePrice(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		invRun(rt, invChecks{
			step: func(rt *rapid.T, m *invModel, a *Auction) {
				ind, err := a.Indicative(m.now)
				if err != nil {
					rt.Fatalf("Indicative: %v", err)
				}
				b := indicativeBoundary(m.now)
				if !ind.PublishedAt.Equal(b) {
					rt.Fatalf("PublishedAt = %v, want boundary %v", ind.PublishedAt, b)
				}
				want := m.maxExec(&b)
				if got := invTokens(ind.Volume); got != want {
					rt.Fatalf("indicative volume = %d, want max %d", got, want)
				}
				if ind.HasIndicative != (want > 0) {
					rt.Fatalf("HasIndicative = %v with max volume %d", ind.HasIndicative, want)
				}
				if ind.HasIndicative {
					if e := m.execAt(invMicros(ind.Price), &b); e != want {
						rt.Fatalf("indicative price %d executes %d, max is %d", invMicros(ind.Price), e, want)
					}
				}
			},
			final: func(rt *rapid.T, m *invModel, a *Auction, c events.AuctionCleared) {
				want := m.maxExec(nil)
				if got := invTokens(c.ExecutedQuantity); got != want {
					rt.Fatalf("ExecutedQuantity = %d, max achievable at a single price = %d", got, want)
				}
				var sum int64
				perOrder := map[string]int64{}
				perBid := map[string]int64{}
				for _, f := range c.Fills {
					q := invTokens(f.Quantity)
					if q <= 0 {
						rt.Fatalf("fill %s has non-positive quantity %s", f.FillID, f.Quantity)
					}
					sum += q
					perOrder[string(f.RequestID)] += q
					perBid[string(f.BidID)] += q
				}
				if sum != want {
					rt.Fatalf("fills sum to %d, max achievable = %d", sum, want)
				}
				if want == 0 {
					if c.Outcome == events.AuctionOutcomeCleared || len(c.Fills) != 0 {
						rt.Fatalf("nothing executable but outcome %s with %d fills", c.Outcome, len(c.Fills))
					}
					return
				}
				if c.Outcome != events.AuctionOutcomeCleared {
					rt.Fatalf("volume %d executable but outcome %s", want, c.Outcome)
				}
				// The clearing price itself achieves the maximum.
				if e := m.execAt(invMicros(c.ClearingPrice), nil); e != want {
					rt.Fatalf("clearing price %d executes %d, max is %d", invMicros(c.ClearingPrice), e, want)
				}
				// No overfill of any order or bid, and orders partition into filled + unfilled.
				for _, o := range m.orders {
					if perOrder[o.id] > o.qty {
						rt.Fatalf("order %s filled %d of %d", o.id, perOrder[o.id], o.qty)
					}
				}
				for _, b := range m.bids {
					if perBid[b.id] > b.qty {
						rt.Fatalf("bid %s filled %d of %d", b.id, perBid[b.id], b.qty)
					}
				}
				unf := map[string]int64{}
				for _, u := range c.Unfilled {
					unf[string(u.RequestID)] += invTokens(u.Quantity)
				}
				for _, o := range m.orders {
					if perOrder[o.id]+unf[o.id] != o.qty {
						rt.Fatalf("order %s: filled %d + unfilled %d != %d", o.id, perOrder[o.id], unf[o.id], o.qty)
					}
				}
			},
		})
	})
}

func invBPS(tb invTB, v int64) shared.BasisPoints {
	tb.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		tb.Fatal(err)
	}
	return b
}
