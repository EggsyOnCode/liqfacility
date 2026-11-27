package auction

import (
	"fmt"
	"math/big"
	"sort"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Property tests for I8 (uniform price), I9 (floor protection), FR-AUC-05 (volume
// maximization and tie-breaks), FR-AUC-06 (allocation order) and FR-AUC-07 (unfilled
// orders), against an independent brute-force oracle over the 1-micro price grid.
//
// The reference price is 0.012345 (12 345 micros); limits range over 1..13 000 micros,
// so the oracle can sweep every grid price.

const (
	propRefMicros = 12345
	propMaxMicros = 13000
)

type propOrder struct {
	id    string
	qty   int64 // whole tokens
	floor int64 // micros
	live  bool
}

type propBid struct {
	id    string
	qty   int64
	limit int64
}

func ceilFloorMicros(disc int64) int64 {
	num := int64(propRefMicros) * (10000 - disc)
	return (num + 9999) / 10000
}

func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// oracleBest sweeps every grid price and returns the best (exec, imbalance, distance) triple.
func oracleBest(orders []propOrder, bids []propBid) (exec, imb, dist int64) {
	exec, imb, dist = 0, 0, 0
	first := true
	for p := int64(1); p <= propMaxMicros; p++ {
		e, i, d := triple(orders, bids, p)
		if first || e > exec || (e == exec && (i < imb || (i == imb && d < dist))) {
			exec, imb, dist, first = e, i, d, false
		}
	}
	return
}

func triple(orders []propOrder, bids []propBid, p int64) (exec, imb, dist int64) {
	var s, d int64
	for _, o := range orders {
		if o.live && o.floor <= p {
			s += o.qty
		}
	}
	for _, b := range bids {
		if b.limit >= p {
			d += b.qty
		}
	}
	e := s
	if d < e {
		e = d
	}
	return e, abs64(s - d), abs64(p - propRefMicros)
}

type propLeg struct {
	order, bid string
	qty        int64
}

// oracleAllocate matches live eligible orders in queue order against eligible bids by
// (limit desc, arrival), up to the executed quantity.
func oracleAllocate(orders []propOrder, bids []propBid, p, exec int64) []propLeg {
	var elig []propBid
	for _, b := range bids {
		if b.limit >= p {
			elig = append(elig, b)
		}
	}
	sort.SliceStable(elig, func(i, j int) bool { return elig[i].limit > elig[j].limit })
	var out []propLeg
	left := exec
	bi := 0
	var bidLeft int64
	if len(elig) > 0 {
		bidLeft = elig[0].qty
	}
	for _, o := range orders {
		if !o.live || o.floor > p {
			continue
		}
		oLeft := o.qty
		for oLeft > 0 && left > 0 && bi < len(elig) {
			take := oLeft
			if bidLeft < take {
				take = bidLeft
			}
			if left < take {
				take = left
			}
			out = append(out, propLeg{o.id, elig[bi].id, take})
			oLeft -= take
			bidLeft -= take
			left -= take
			if bidLeft == 0 {
				bi++
				if bi < len(elig) {
					bidLeft = elig[bi].qty
				}
			}
		}
	}
	return out
}

func tokens(q shared.Quantity) int64 {
	u := q.Units()
	u.Div(u, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
	return u.Int64()
}

func TestI8_I9_FR_AUC_05_06_07_ClearAgainstBruteForceOracle(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		nOrders := rapid.IntRange(1, 6).Draw(rt, "orders")
		nBids := rapid.IntRange(0, 6).Draw(rt, "bids")
		orders := make([]propOrder, nOrders)
		queue := make([]QueuedOrder, nOrders)
		for i := range orders {
			disc := rapid.Int64Range(0, 9999).Draw(rt, fmt.Sprintf("disc%d", i))
			q := rapid.Int64Range(1, 20).Draw(rt, fmt.Sprintf("oqty%d", i))
			orders[i] = propOrder{id: fmt.Sprintf("r%d", i), qty: q, floor: ceilFloorMicros(disc), live: true}
			queue[i] = QueuedOrder{RequestID: rid(orders[i].id), Quantity: mustQty(q), MaxDiscount: mustBPS(disc)}
		}
		bids := make([]propBid, nBids)
		for i := range bids {
			bids[i] = propBid{
				id:    fmt.Sprintf("b%d", i),
				qty:   rapid.Int64Range(1, 20).Draw(rt, fmt.Sprintf("bqty%d", i)),
				limit: rapid.Int64Range(1, propMaxMicros).Draw(rt, fmt.Sprintf("limit%d", i)),
			}
		}

		a, err := New(aucID, testAsset(), cfg)
		if err != nil {
			rt.Fatal(err)
		}
		opened, err := a.Open(t0, mustPrice("0.012345"), queue)
		if err != nil {
			rt.Fatal(err)
		}
		// FR-AUC-03 / D-13: the floors in the snapshot equal the rounded-up formula.
		ao, ok := opened[0].(events.AuctionOpened)
		if !ok {
			rt.Fatalf("opened[0] is %T, want events.AuctionOpened", opened[0])
		}
		for i, so := range ao.Orders {
			want, _ := shared.NewPrice(big.NewInt(orders[i].floor))
			if so.Floor.Cmp(want) != 0 {
				rt.Fatalf("order %s floor = %s, want %s", so.RequestID, so.Floor, want)
			}
		}
		for i, b := range bids {
			lim, _ := shared.NewPrice(big.NewInt(b.limit))
			spec := BidSpec{ID: bidID(b.id), Provider: pid(fmt.Sprintf("p%d", i%3)), LimitPrice: lim, Quantity: mustQty(b.qty)}
			if _, err := a.PlaceBid(spec, ample, t0.Add(time.Duration(i+1)*time.Second)); err != nil {
				rt.Fatal(err)
			}
		}
		// Withdraw some orders (cured or cancelled during collection).
		for i := range orders {
			if rapid.IntRange(0, 4).Draw(rt, fmt.Sprintf("wd%d", i)) == 0 {
				reason := events.WithdrawReasonCured
				if rapid.Bool().Draw(rt, fmt.Sprintf("wdr%d", i)) {
					reason = events.WithdrawReasonCancelled
				}
				if _, err := a.Withdraw(rid(orders[i].id), reason, t0.Add(30*time.Second)); err != nil {
					rt.Fatal(err)
				}
				orders[i].live = false
			}
		}

		ind, err := a.Indicative(cutoff)
		if err != nil {
			rt.Fatal(err)
		}
		evs, err := a.Clear(cutoff)
		if err != nil {
			rt.Fatal(err)
		}
		c, ok := evs[0].(events.AuctionCleared)
		if !ok {
			rt.Fatalf("evs[0] is %T, want events.AuctionCleared", evs[0])
		}
		bestExec, bestImb, bestDist := oracleBest(orders, bids)
		anyLive := false
		for _, o := range orders {
			anyLive = anyLive || o.live
		}

		// Zero-fill outcomes (FR-AUC-08).
		if bestExec == 0 {
			want := events.AuctionOutcomeNoCrossing
			if !anyLive {
				want = events.AuctionOutcomeNoOrders
			} else if len(bids) == 0 {
				want = events.AuctionOutcomeNoBids
			}
			if c.Outcome != want {
				rt.Fatalf("Outcome = %s, want %s", c.Outcome, want)
			}
			if c.ClearingPrice.IsValid() || !c.ExecutedQuantity.IsZero() || len(c.Fills) != 0 {
				rt.Fatalf("a zero-fill clear must have no price, zero volume, no fills: %+v", c)
			}
			if ind.HasIndicative {
				rt.Fatal("indicative must be empty when nothing clears")
			}
			checkUnfilledAndBids(rt, orders, bids, c, nil)
			return
		}

		if c.Outcome != events.AuctionOutcomeCleared || !c.ClearingPrice.IsValid() {
			rt.Fatalf("expected a clearing, got %s price %s (oracle exec %d)", c.Outcome, c.ClearingPrice, bestExec)
		}
		p := c.ClearingPrice.Micros().Int64()
		e, i, d := triple(orders, bids, p)
		if e != bestExec || i != bestImb || d != bestDist {
			rt.Fatalf("price %d has (exec %d, imb %d, dist %d); oracle best (exec %d, imb %d, dist %d)", p, e, i, d, bestExec, bestImb, bestDist)
		}
		if tokens(c.ExecutedQuantity) != bestExec {
			rt.Fatalf("ExecutedQuantity = %s, want %d", c.ExecutedQuantity, bestExec)
		}
		if !ind.HasIndicative || ind.Price.Cmp(c.ClearingPrice) != 0 || ind.Volume.Cmp(c.ExecutedQuantity) != 0 {
			rt.Fatalf("indicative at cutoff %+v differs from the clearing %s / %s", ind, c.ClearingPrice, c.ExecutedQuantity)
		}

		// I8 and I9: one price for all legs, never below the request's floor nor above the bid's limit.
		floor := map[string]int64{}
		for _, o := range orders {
			floor[o.id] = o.floor
		}
		limit := map[string]int64{}
		for _, b := range bids {
			limit[b.id] = b.limit
		}
		seen := map[shared.FillID]bool{}
		for _, f := range c.Fills {
			if f.Price.Cmp(c.ClearingPrice) != 0 {
				rt.Fatalf("I8: leg %s at %s, clearing %s", f.FillID, f.Price, c.ClearingPrice)
			}
			if f.Price.Micros().Int64() < floor[string(f.RequestID)] {
				rt.Fatalf("I9: leg %s at %s below floor %d", f.FillID, f.Price, floor[string(f.RequestID)])
			}
			if f.Price.Micros().Int64() > limit[string(f.BidID)] {
				rt.Fatalf("leg %s above bid limit %d", f.FillID, limit[string(f.BidID)])
			}
			if !f.FillID.IsValid() || seen[f.FillID] {
				rt.Fatalf("fill ID %q empty or repeated", f.FillID)
			}
			seen[f.FillID] = true
		}

		// FR-AUC-06: the exact allocation.
		want := oracleAllocate(orders, bids, p, bestExec)
		got := make([]string, len(c.Fills))
		for k, f := range c.Fills {
			got[k] = fmt.Sprintf("%s<-%s:%d", f.RequestID, f.BidID, tokens(f.Quantity))
		}
		exp := make([]string, len(want))
		for k, w := range want {
			exp[k] = fmt.Sprintf("%s<-%s:%d", w.order, w.bid, w.qty)
		}
		if fmt.Sprint(got) != fmt.Sprint(exp) {
			rt.Fatalf("allocation = %v, want %v (price %d)", got, exp, p)
		}
		checkUnfilledAndBids(rt, orders, bids, c, want)
	})
}

// checkUnfilledAndBids verifies FR-AUC-07 (unfilled remainders in original order) and the
// per-bid outcomes (D-56) against the oracle allocation.
func checkUnfilledAndBids(rt *rapid.T, orders []propOrder, bids []propBid, c events.AuctionCleared, alloc []propLeg) {
	rt.Helper()
	filledOrder := map[string]int64{}
	filledBid := map[string]int64{}
	for _, l := range alloc {
		filledOrder[l.order] += l.qty
		filledBid[l.bid] += l.qty
	}
	var wantUnfilled []string
	for _, o := range orders {
		if !o.live {
			continue
		}
		if rem := o.qty - filledOrder[o.id]; rem > 0 {
			fl, _ := shared.NewPrice(big.NewInt(o.floor))
			wantUnfilled = append(wantUnfilled, fmt.Sprintf("%s:%d@%s", o.id, rem, trim(fl.String())))
		}
	}
	gotUnfilled := make([]string, len(c.Unfilled))
	for i, u := range c.Unfilled {
		gotUnfilled[i] = fmt.Sprintf("%s:%d@%s", u.RequestID, tokens(u.Quantity), trim(u.Floor.String()))
	}
	if fmt.Sprint(gotUnfilled) != fmt.Sprint(wantUnfilled) {
		rt.Fatalf("Unfilled = %v, want %v", gotUnfilled, wantUnfilled)
	}
	if len(c.Bids) != len(bids) {
		rt.Fatalf("Bids = %d outcomes, want %d", len(c.Bids), len(bids))
	}
	for i, b := range bids {
		o := c.Bids[i]
		if string(o.BidID) != b.id || tokens(o.Quantity) != b.qty || tokens(o.FilledQuantity) != filledBid[b.id] {
			rt.Fatalf("bid outcome %d = %s %d/%d, want %s %d/%d", i, o.BidID, tokens(o.FilledQuantity), tokens(o.Quantity), b.id, filledBid[b.id], b.qty)
		}
	}
}

func TestI8_UniformPriceAcrossLegsOfAMultiBidAuction(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "3", 500), ord(t, "r2", "3", 500), ord(t, "r3", "3", 500))
	place(t, a, "b1", "p1", "100", "2", at(1))
	place(t, a, "b2", "p2", "99", "2", at(2))
	place(t, a, "b3", "p3", "98", "2", at(3))
	place(t, a, "b4", "p4", "97", "2", at(4))
	c := clearOnly(t, a)
	if len(c.Fills) < 3 {
		t.Fatalf("expected several legs, got %v", legs(c.Fills))
	}
	for _, f := range c.Fills {
		if f.Price.Cmp(c.ClearingPrice) != 0 {
			t.Fatalf("I8: leg %s at %s, clearing %s", leg(f), f.Price, c.ClearingPrice)
		}
	}
}
