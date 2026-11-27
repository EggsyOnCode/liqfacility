package auction

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// result is the outcome of the price search: the clearing price in micros and
// the executed quantity; ok is false when nothing executes.
type result struct {
	ok    bool
	price int64
	exec  *big.Int
}

// candidate is the best interval found so far.
type candidate struct {
	exec, imbalance *big.Int
	dist            int64
	price           int64
}

func (c *candidate) better(exec, imbalance *big.Int, dist int64) bool {
	if c.exec == nil {
		return true
	}
	if k := exec.Cmp(c.exec); k != 0 {
		return k > 0
	}
	if k := imbalance.Cmp(c.imbalance); k != 0 {
		return k < 0
	}
	return dist < c.dist
}

func absDiff(a, b int64) int64 {
	if a > b {
		return a - b
	}
	return b - a
}

// nearest is the price of [lo, hi] closest to ref.
func nearest(ref, lo, hi int64) int64 {
	switch {
	case ref < lo:
		return lo
	case ref > hi:
		return hi
	}
	return ref
}

// search finds the clearing price over the 1-micro price grid (FR-AUC-05, D-L5-04):
// the maximum executed quantity, then the smallest imbalance, then the price
// closest to ref (the lower one when two are equally close). Supply and demand are
// piecewise constant between the curve steps (supply rises at a floor, demand falls
// just above a limit), so one merge sweep over the presorted floors (ascending) and
// limits (descending, walked from the end) visits every distinct plateau.
func search(byFloor []*sellOrder, byLimit []*bid, ref int64) result {
	if len(byFloor) == 0 || len(byLimit) == 0 {
		return result{}
	}
	supply, demand := new(big.Int), new(big.Int)
	for _, b := range byLimit {
		demand.Add(demand, b.qty)
	}
	var best candidate
	fi, li := 0, len(byLimit)-1
	for fi < len(byFloor) || li >= 0 {
		p := nextStep(byFloor, byLimit, fi, li)
		for ; fi < len(byFloor) && byFloor[fi].floor == p; fi++ {
			supply.Add(supply, byFloor[fi].qty)
		}
		for ; li >= 0 && byLimit[li].limit+1 == p; li-- {
			demand.Sub(demand, byLimit[li].qty)
		}
		if (fi == len(byFloor) && li < 0) || demand.Sign() == 0 || supply.Sign() == 0 {
			continue
		}
		hi := nextStep(byFloor, byLimit, fi, li) - 1
		best.offer(supply, demand, nearest(ref, p, hi), ref)
	}
	if best.exec == nil {
		return result{}
	}
	return result{ok: true, price: best.price, exec: best.exec}
}

// nextStep is the lowest price at which the curves change next.
func nextStep(byFloor []*sellOrder, byLimit []*bid, fi, li int) int64 {
	p := int64(math.MaxInt64)
	if fi < len(byFloor) {
		p = byFloor[fi].floor
	}
	if li >= 0 && byLimit[li].limit+1 < p {
		p = byLimit[li].limit + 1
	}
	return p
}

// offer considers the plateau with the given supply and demand, priced at `at`.
func (c *candidate) offer(supply, demand *big.Int, at, ref int64) {
	small, imb := supply, new(big.Int)
	if supply.Cmp(demand) > 0 {
		small = demand
	}
	if c.exec != nil && small.Cmp(c.exec) < 0 {
		return
	}
	imb.Sub(supply, demand).Abs(imb)
	if d := absDiff(at, ref); c.better(small, imb, d) {
		*c = candidate{exec: new(big.Int).Set(small), imbalance: imb, dist: d, price: at}
	}
}

func (a *Auction) refMicros() int64 { return a.ref.Micros().Int64() }

func (a *Auction) indicative(now time.Time) (Indicative, error) {
	if a.state != shared.AuctionStateCollecting {
		return Indicative{}, fmt.Errorf("%w: auction %s is %s, not collecting", shared.ErrInvalidTransition, a.id, a.state)
	}
	if now.Before(a.openedAt) {
		return Indicative{}, fmt.Errorf("%w: %s is before the open instant", shared.ErrInvalidValue, now.UTC().Format(time.RFC3339Nano))
	}
	pub := a.boundary(now)
	seen := make([]*bid, 0, len(a.bids))
	for _, b := range a.byLimit {
		if !b.view.PlacedAt.After(pub) {
			seen = append(seen, b)
		}
	}
	r := search(a.byFloor, seen, a.refMicros())
	if !r.ok {
		return Indicative{Volume: shared.ZeroQuantity(), PublishedAt: pub}, nil
	}
	return Indicative{HasIndicative: true, Price: priceOf(r.price), Volume: quantityOf(r.exec), PublishedAt: pub}, nil
}

func (a *Auction) clear(now time.Time) ([]events.Event, error) {
	if a.state != shared.AuctionStateCollecting {
		return nil, fmt.Errorf("%w: auction %s is %s, not collecting", shared.ErrInvalidTransition, a.id, a.state)
	}
	if now.Before(a.until) {
		return nil, fmt.Errorf("%w: auction %s collects until %s", shared.ErrInvalidTransition, a.id, a.until.Format(time.RFC3339Nano))
	}
	r := search(a.byFloor, a.byLimit, a.refMicros())
	ev := events.AuctionCleared{
		AuctionID: a.id, Asset: a.asset, Outcome: a.zeroOutcome(), ExecutedQuantity: shared.ZeroQuantity(),
	}
	filled := make([]big.Int, len(a.bids))
	left := make([]big.Int, len(a.orders))
	for i, o := range a.orders {
		left[i].Set(o.qty)
	}
	if r.ok {
		ev.Outcome, ev.ClearingPrice, ev.ExecutedQuantity = events.AuctionOutcomeCleared, priceOf(r.price), quantityOf(r.exec)
		ev.Fills = a.allocate(r.price, left, filled)
	}
	ev.Unfilled = a.unfilled(left)
	ev.Bids = a.outcomes(filled)
	ev.Meta = a.meta(now)
	a.state = shared.AuctionStateCleared
	return []events.Event{ev}, nil
}

// zeroOutcome is the outcome of a clear that executes nothing (D-L5-05).
func (a *Auction) zeroOutcome() events.AuctionOutcome {
	switch {
	case len(a.orders) == 0:
		return events.AuctionOutcomeNoOrders
	case len(a.bids) == 0:
		return events.AuctionOutcomeNoBids
	}
	return events.AuctionOutcomeNoCrossing
}

// allocate pairs the sell orders with floor <= price, in queue order, with the
// bids with limit >= price, by limit descending then arrival (FR-AUC-06). It
// reduces left and raises filled, and returns the legs.
func (a *Auction) allocate(price int64, left, filled []big.Int) []events.FillLeg {
	elig := a.byLimit[:sort.Search(len(a.byLimit), func(i int) bool { return a.byLimit[i].limit < price })]
	legs := make([]events.FillLeg, 0, len(a.orders)+len(elig))
	px := priceOf(price)
	take, room := new(big.Int), new(big.Int)
	bi := 0
	for oi, o := range a.orders {
		if o.floor > price {
			continue
		}
		for left[oi].Sign() > 0 && bi < len(elig) {
			b := elig[bi]
			room.Sub(b.qty, &filled[b.idx])
			if room.Sign() == 0 {
				bi++
				continue
			}
			take.Set(&left[oi])
			if room.Cmp(take) < 0 {
				take.Set(room)
			}
			left[oi].Sub(&left[oi], take)
			filled[b.idx].Add(&filled[b.idx], take)
			legs = append(legs, events.FillLeg{
				FillID:    shared.FillID(a.id.String() + "#f" + strconv.Itoa(len(legs)+1)),
				RequestID: o.view.RequestID, ProviderID: b.view.Provider, BidID: b.view.ID,
				Quantity: quantityOf(take), Price: px,
			})
		}
	}
	return legs
}

// unfilled lists the orders with a remainder, in queue order (FR-AUC-07).
func (a *Auction) unfilled(left []big.Int) []events.SellOrder {
	var out []events.SellOrder
	for i, o := range a.orders {
		if left[i].Sign() > 0 {
			out = append(out, events.SellOrder{RequestID: o.view.RequestID, Quantity: quantityOf(&left[i]), Floor: o.view.Floor})
		}
	}
	return out
}

// outcomes reports every bid in arrival order (D-56).
func (a *Auction) outcomes(filled []big.Int) []events.BidOutcome {
	out := make([]events.BidOutcome, len(a.bids))
	for i, b := range a.bids {
		out[i] = events.BidOutcome{
			BidID: b.view.ID, ProviderID: b.view.Provider, Quantity: b.view.Quantity, FilledQuantity: quantityOf(&filled[i]),
		}
	}
	return out
}
