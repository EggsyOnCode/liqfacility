package capacity

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Independent invariant property tests for I1, I2 and I4 (SRS 3.5, 9.3).
// They are written against the public API only: random command sequences,
// including clock ticks, with the invariant asserted after every step.
// Helpers are prefixed inv to stay disjoint from the other test files.

var invCfg = Config{ReservationTTL: 15 * time.Minute, MaxWindow: 72 * time.Hour, LeadTime: time.Hour}

var invT0 = time.Date(2026, 5, 4, 9, 0, 0, 0, time.UTC)

type invWorld struct {
	b      *Book
	now    time.Time
	nextC  int
	nextR  int
	resIDs []shared.ReservationID
	reqIDs []shared.RequestID
}

func invNewWorld(t *rapid.T) *invWorld {
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc")
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewBook(a, invCfg)
	if err != nil {
		t.Fatal(err)
	}
	return &invWorld{b: b, now: invT0}
}

func invQty(t *rapid.T, n int64) shared.Quantity {
	q, err := shared.ParseQuantity(fmt.Sprint(n))
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func invBP(t *rapid.T, v int64) shared.BasisPoints {
	x, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func (w *invWorld) absorb(evs []events.Event) {
	for _, e := range evs {
		if r, ok := e.(events.CapacityReserved); ok {
			for _, s := range r.Slices {
				w.resIDs = append(w.resIDs, s.ReservationID)
			}
		}
	}
}

// Actions. Calls may legitimately fail (random IDs, wrong states); the
// invariants are what is asserted, so errors are accepted here.

func (w *invWorld) post(t *rapid.T) {
	w.nextC++
	lead := time.Duration(rapid.IntRange(0, 8*60).Draw(t, "leadMin")) * time.Minute
	dur := time.Duration(rapid.IntRange(1, 24*60).Draw(t, "durMin")) * time.Minute
	start := w.now.Add(invCfg.LeadTime + lead)
	win, err := shared.NewCapacityWindow(start, start.Add(dur), 1000*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	m, err := shared.ParseMoney("100")
	if err != nil {
		t.Fatal(err)
	}
	spec := CommitmentSpec{
		ID:       shared.CommitmentID(fmt.Sprintf("c%03d", w.nextC)),
		Provider: shared.ProviderID(fmt.Sprintf("p%03d", w.nextC)),
		Window:   win,
		Quantity: invQty(t, rapid.Int64Range(1, 50).Draw(t, "qty")),
		Discount: invBP(t, rapid.Int64Range(1, 4).Draw(t, "disc")*100), // few values force ties
		Fee:      invBP(t, 25),
		Locked:   m,
	}
	evs, _ := w.b.Post(spec, w.now)
	w.absorb(evs)
}

func (w *invWorld) advance(t *rapid.T) {
	w.now = w.now.Add(time.Duration(rapid.IntRange(0, 6*60).Draw(t, "stepMin")) * time.Minute)
}

func (w *invWorld) activate(t *rapid.T) {
	ref, err := shared.ParsePrice("10")
	if err != nil {
		t.Fatal(err)
	}
	evs, _ := w.b.Activate(w.now, ref)
	w.absorb(evs)
}

func (w *invWorld) reserve(t *rapid.T) {
	w.nextR++
	req := shared.RequestID(fmt.Sprintf("r%03d", w.nextR))
	w.reqIDs = append(w.reqIDs, req)
	evs, _ := w.b.Reserve(req, invQty(t, rapid.Int64Range(1, 60).Draw(t, "rqty")), w.now)
	w.absorb(evs)
}

func (w *invWorld) pickRes(t *rapid.T) (shared.ReservationID, bool) {
	if len(w.resIDs) == 0 {
		return "", false
	}
	return w.resIDs[rapid.IntRange(0, len(w.resIDs)-1).Draw(t, "res")], true
}

func (w *invWorld) release(t *rapid.T) {
	id, ok := w.pickRes(t)
	if !ok {
		return
	}
	reasons := []events.ReleaseReason{
		events.ReleaseReasonCured, events.ReleaseReasonCancelled,
		events.ReleaseReasonFillRefused, events.ReleaseReasonSettlementFailed,
	}
	r := reasons[rapid.IntRange(0, len(reasons)-1).Draw(t, "reason")]
	evs, _ := w.b.Release(id, r, w.now)
	w.absorb(evs)
}

func (w *invWorld) pin(t *rapid.T) {
	id, ok := w.pickRes(t)
	if !ok {
		return
	}
	n := rapid.Int64Range(1, 60).Draw(t, "pinQty")
	if v, found := w.b.Reservation(id); found && rapid.Bool().Draw(t, "full") {
		_, _ = w.b.Pin(id, v.Quantity, w.now)
		return
	}
	_, _ = w.b.Pin(id, invQty(t, n), w.now)
}

func (w *invWorld) consume(t *rapid.T) {
	id, ok := w.pickRes(t)
	if !ok {
		return
	}
	if v, found := w.b.Reservation(id); found {
		evs, _ := w.b.Consume(id, v.Quantity, w.now)
		w.absorb(evs)
		return
	}
	_, _ = w.b.Consume(id, invQty(t, 1), w.now)
}

func (w *invWorld) tick(*rapid.T) {
	evs, _ := w.b.Tick(w.now)
	w.absorb(evs)
}

func (w *invWorld) pickCommitment(t *rapid.T) shared.CommitmentID {
	live := w.b.Commitments()
	if len(live) == 0 || rapid.Bool().Draw(t, "unknownC") {
		return "c-unknown"
	}
	return live[rapid.IntRange(0, len(live)-1).Draw(t, "cmt")].ID
}

func (w *invWorld) cancel(t *rapid.T) {
	evs, _ := w.b.Cancel(w.pickCommitment(t), w.now)
	w.absorb(evs)
}

func (w *invWorld) reduce(t *rapid.T) {
	evs, _ := w.b.Reduce(w.pickCommitment(t), invQty(t, rapid.Int64Range(1, 50).Draw(t, "newQty")), w.now)
	w.absorb(evs)
}

func invActions(w *invWorld, names ...string) map[string]func(*rapid.T) {
	all := map[string]func(*rapid.T){
		"post": w.post, "advance": w.advance, "activate": w.activate, "reserve": w.reserve,
		"release": w.release, "pin": w.pin, "consume": w.consume, "tick": w.tick,
		"cancel": w.cancel, "reduce": w.reduce,
	}
	out := map[string]func(*rapid.T){}
	for _, n := range names {
		out[n] = all[n]
	}
	return out
}

// invCheckI1 asserts, for every live commitment, reserved + consumed <= committed,
// that the commitment views agree with the slice views, and that Available never
// exceeds the headroom.
func invCheckI1(t *rapid.T, w *invWorld) {
	b := w.b
	held := map[shared.CommitmentID]*big.Int{}
	done := map[shared.CommitmentID]*big.Int{}
	for _, c := range b.Commitments() {
		held[c.ID], done[c.ID] = new(big.Int), new(big.Int)
	}
	seen := map[shared.ReservationID]bool{}
	for _, req := range w.reqIDs {
		for _, r := range b.ReservationsFor(req) {
			if seen[r.ID] {
				t.Fatalf("slice %s listed twice", r.ID)
			}
			seen[r.ID] = true
			if _, live := held[r.Commitment]; !live {
				t.Fatalf("slice %s belongs to pruned commitment %s", r.ID, r.Commitment)
			}
			switch r.State {
			case ReservationStateHeld, ReservationStateSettling:
				held[r.Commitment].Add(held[r.Commitment], r.Quantity.Units())
			case ReservationStateConsumed:
				done[r.Commitment].Add(done[r.Commitment], r.Quantity.Units())
			}
		}
	}
	live := 0
	for _, c := range b.Commitments() {
		live++
		q, rsv, con, av := c.Quantity.Units(), c.Reserved.Units(), c.Consumed.Units(), c.Available.Units()
		total := new(big.Int).Add(rsv, con)
		if total.Cmp(q) > 0 {
			t.Fatalf("I1: %s reserved %s + consumed %s > committed %s", c.ID, c.Reserved, c.Consumed, c.Quantity)
		}
		if av.Sign() < 0 || new(big.Int).Add(total, av).Cmp(q) > 0 {
			t.Fatalf("I1: %s available %s exceeds headroom (q=%s r=%s c=%s)", c.ID, c.Available, c.Quantity, c.Reserved, c.Consumed)
		}
		if rsv.Cmp(held[c.ID]) != 0 || con.Cmp(done[c.ID]) != 0 {
			t.Fatalf("I1: %s view reserved/consumed %s/%s disagree with slices %s/%s", c.ID, rsv, con, held[c.ID], done[c.ID])
		}
	}
	if live != b.LiveCount() {
		t.Fatalf("LiveCount %d != len(Commitments) %d", b.LiveCount(), live)
	}
	// The curve can never offer more than what the live commitments have available.
	var avail, curve big.Int
	for _, c := range b.Commitments() {
		if c.State == CommitmentStateActive && w.now.Before(c.Window.End()) {
			avail.Add(&avail, c.Available.Units())
		}
	}
	for _, tier := range b.Curve(w.now) {
		curve.Add(&curve, tier.Quantity.Units())
		if tier.Cumulative.Units().Cmp(&curve) != 0 {
			t.Fatalf("curve cumulative %s != running sum %s", tier.Cumulative, &curve)
		}
	}
	if curve.Cmp(&avail) != 0 {
		t.Fatalf("I1: curve total %s != available %s", &curve, &avail)
	}
}

func TestI1_NoOverReservationAfterEveryStep(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		w := invNewWorld(t)
		acts := invActions(w, "post", "advance", "activate", "reserve", "reserve", "release", "pin", "consume", "tick", "cancel", "reduce")
		acts[""] = func(t *rapid.T) { invCheckI1(t, w) }
		t.Repeat(acts)
	})
}

func TestI1_ReserveNeverExceedsRequestedOrAvailable(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		w := invNewWorld(t)
		for i, n := 0, rapid.IntRange(1, 8).Draw(t, "n"); i < n; i++ {
			w.post(t)
		}
		w.now = w.now.Add(time.Duration(rapid.IntRange(0, 12*60).Draw(t, "wait")) * time.Minute)
		w.activate(t)
		acts := invActions(w, "reserve", "release", "pin", "consume", "advance", "tick", "activate")
		acts[""] = func(t *rapid.T) {
			invCheckI1(t, w)
			for _, req := range w.reqIDs {
				tot := new(big.Int)
				for _, r := range w.b.ReservationsFor(req) {
					if r.State == ReservationStateHeld || r.State == ReservationStateSettling || r.State == ReservationStateConsumed {
						tot.Add(tot, r.Quantity.Units())
					}
				}
				if tot.Cmp(invQty(t, 60).Units()) > 0 {
					t.Fatalf("I1: request %s holds %s, more than any request asked", req, tot)
				}
			}
		}
		t.Repeat(acts)
	})
}

// I2. A commitment cannot be cancelled or reduced once its window has started.
// Probes run on clones so the main sequence is unaffected, and also directly on
// the book through the random cancel/reduce actions.
func invCheckI2(t *rapid.T, w *invWorld) {
	for _, c := range w.b.Commitments() {
		if w.now.Before(c.Window.Start()) {
			continue
		}
		cl := w.b.Clone()
		if _, err := cl.Cancel(c.ID, w.now); !invErrIs(err, shared.ErrWindowBinding) {
			t.Fatalf("I2: Cancel of started %s at %v (start %v) err = %v, want ErrWindowBinding", c.ID, w.now, c.Window.Start(), err)
		}
		if _, err := cl.Reduce(c.ID, invQty(t, 1), w.now); !invErrIs(err, shared.ErrWindowBinding) {
			t.Fatalf("I2: Reduce of started %s err = %v, want ErrWindowBinding", c.ID, err)
		}
		after, ok := cl.Commitment(c.ID)
		if !ok || !after.Quantity.Equal(c.Quantity) || after.State != c.State {
			t.Fatalf("I2: failed cancel/reduce changed %s: %+v -> %+v", c.ID, c, after)
		}
		// The probes must not have touched the real book either.
		real, ok := w.b.Commitment(c.ID)
		if !ok || !real.Quantity.Equal(c.Quantity) {
			t.Fatalf("I2: probe on clone leaked into the book for %s", c.ID)
		}
	}
}

func TestI2_WindowBindingAfterEveryStep(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		w := invNewWorld(t)
		acts := invActions(w, "post", "post", "advance", "advance", "activate", "reserve", "release", "tick", "cancel", "reduce")
		acts[""] = func(t *rapid.T) { invCheckI2(t, w) }
		t.Repeat(acts)
	})
}

func TestI2_DirectCancelReduceAtOrAfterStartIsRejected(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		w := invNewWorld(t)
		for i, n := 0, rapid.IntRange(1, 6).Draw(t, "n"); i < n; i++ {
			w.post(t)
		}
		acts := map[string]func(*rapid.T){
			"advance":  w.advance,
			"activate": w.activate,
			"tick":     w.tick,
			"attempt": func(t *rapid.T) {
				live := w.b.Commitments()
				if len(live) == 0 {
					return
				}
				c := live[rapid.IntRange(0, len(live)-1).Draw(t, "cmt")]
				started := !w.now.Before(c.Window.Start())
				var err error
				if rapid.Bool().Draw(t, "cancelNotReduce") {
					_, err = w.b.Cancel(c.ID, w.now)
				} else {
					_, err = w.b.Reduce(c.ID, invQty(t, 1), w.now)
				}
				if started && !invErrIs(err, shared.ErrWindowBinding) {
					t.Fatalf("I2: started commitment %s accepted a change at %v (start %v): %v", c.ID, w.now, c.Window.Start(), err)
				}
				if started {
					after, ok := w.b.Commitment(c.ID)
					if !ok || !after.Quantity.Equal(c.Quantity) {
						t.Fatalf("I2: started commitment %s changed or vanished", c.ID)
					}
				}
			},
		}
		t.Repeat(acts)
	})
}

// I4. Price priority: each Reserve draws from the lowest discount first, ties
// to the earliest posted, splitting across commitments. The eligible set is
// read before the call from the views: Active, window not ended, Available > 0,
// in posting order.
func invExpected(b *Book, want *big.Int, now time.Time) (ids []shared.CommitmentID, qtys []*big.Int) {
	type row struct {
		c   CommitmentView
		pos int
	}
	var rows []row
	for i, c := range b.Commitments() {
		if c.State == CommitmentStateActive && now.Before(c.Window.End()) && c.Available.Units().Sign() > 0 {
			rows = append(rows, row{c, i})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if d := rows[i].c.Discount.Cmp(rows[j].c.Discount); d != 0 {
			return d < 0
		}
		return rows[i].pos < rows[j].pos
	})
	left := new(big.Int).Set(want)
	for _, r := range rows {
		if left.Sign() == 0 {
			break
		}
		take := new(big.Int).Set(r.c.Available.Units())
		if take.Cmp(left) > 0 {
			take.Set(left)
		}
		ids = append(ids, r.c.ID)
		qtys = append(qtys, take)
		left.Sub(left, take)
	}
	return ids, qtys
}

func TestI4_ReserveDrawsLowestDiscountThenEarliestPosted(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		w := invNewWorld(t)
		reserveChecked := func(t *rapid.T) {
			w.nextR++
			req := shared.RequestID(fmt.Sprintf("r%03d", w.nextR))
			w.reqIDs = append(w.reqIDs, req)
			n := rapid.Int64Range(1, 80).Draw(t, "rqty")
			want := invQty(t, n).Units()
			wantIDs, wantQtys := invExpected(w.b, want, w.now)
			evs, err := w.b.Reserve(req, invQty(t, n), w.now)
			if err != nil {
				t.Fatalf("Reserve of valid request failed: %v", err)
			}
			w.absorb(evs)
			var slices []events.ReservationSlice
			for _, e := range evs {
				if r, ok := e.(events.CapacityReserved); ok {
					slices = append(slices, r.Slices...)
				}
			}
			if len(slices) != len(wantIDs) {
				t.Fatalf("I4: %d slices %v, want %d from %v", len(slices), invSliceIDs(slices), len(wantIDs), wantIDs)
			}
			for i, s := range slices {
				if s.CommitmentID != wantIDs[i] || s.Quantity.Units().Cmp(wantQtys[i]) != 0 {
					t.Fatalf("I4: slice %d = %s:%s, want %s:%s (lowest discount, earliest posted first)",
						i, s.CommitmentID, s.Quantity, wantIDs[i], wantQtys[i])
				}
			}
			// A cheaper (or equal-discount earlier) commitment is never left with
			// capacity while a later/pricier one was drawn from.
			drawn := map[shared.CommitmentID]bool{}
			for _, s := range slices {
				drawn[s.CommitmentID] = true
			}
			views := w.b.Commitments()
			for i, a := range views {
				if a.State != CommitmentStateActive || !w.now.Before(a.Window.End()) || a.Available.Units().Sign() == 0 {
					continue
				}
				for j, d := range views {
					if !drawn[d.ID] {
						continue
					}
					c := a.Discount.Cmp(d.Discount)
					if c < 0 || (c == 0 && i < j) {
						t.Fatalf("I4: %s (disc %d, pos %d) still has %s available but %s (disc %d, pos %d) was drawn",
							a.ID, a.Discount.Value(), i, a.Available, d.ID, d.Discount.Value(), j)
					}
				}
			}
		}
		acts := invActions(w, "post", "post", "advance", "activate", "release", "pin", "consume", "tick")
		acts["reserve"] = reserveChecked
		acts["reserve2"] = reserveChecked
		t.Repeat(acts)
	})
}

func invSliceIDs(s []events.ReservationSlice) []shared.CommitmentID {
	out := make([]shared.CommitmentID, len(s))
	for i, x := range s {
		out[i] = x.CommitmentID
	}
	return out
}

func invErrIs(err, target error) bool { return errors.Is(err, target) }
