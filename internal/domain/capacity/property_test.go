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

// Property tests for I1, I2 and I4 (SRS section 11, M2 exit). They drive a
// random but valid sequence of behaviour methods against a book and check the
// invariants against the book's read views after every step.

func pq(n int64) shared.Quantity {
	q, err := shared.ParseQuantity(fmt.Sprint(n))
	if err != nil {
		panic(err)
	}
	return q
}

func pspec(i int, qtyUnits int64, disc int64, start, end time.Time) CommitmentSpec {
	w, err := shared.NewCapacityWindow(start, end, 1000*time.Hour)
	if err != nil {
		panic(err)
	}
	d, err := shared.NewBasisPoints(disc)
	if err != nil {
		panic(err)
	}
	f, _ := shared.NewBasisPoints(25)
	m, err := shared.ParseMoney("100")
	if err != nil {
		panic(err)
	}
	return CommitmentSpec{
		ID: cid(fmt.Sprintf("c%02d", i)), Provider: pid(fmt.Sprintf("p%02d", i)),
		Window: w, Quantity: pq(qtyUnits), Discount: d, Fee: f, Locked: m,
	}
}

func units(q shared.Quantity) *big.Int { return q.Units() }

func allowedErr(err error) bool {
	return errors.Is(err, shared.ErrNotFound) || errors.Is(err, shared.ErrInvalidTransition) ||
		errors.Is(err, shared.ErrInvalidValue)
}

// checkI1 asserts reserved + consumed <= committed for every live commitment
// and that the views agree with the slices.
func checkI1(t *rapid.T, b *Book, reqs []shared.RequestID, now time.Time) {
	held := map[shared.CommitmentID]*big.Int{}
	done := map[shared.CommitmentID]*big.Int{}
	for _, r := range reqs {
		for _, s := range b.ReservationsFor(r) {
			m := held
			switch s.State {
			case ReservationStateHeld, ReservationStateSettling:
			case ReservationStateConsumed:
				m = done
			default:
				continue
			}
			if m[s.Commitment] == nil {
				m[s.Commitment] = new(big.Int)
			}
			m[s.Commitment].Add(m[s.Commitment], units(s.Quantity))
		}
	}
	for _, v := range b.Commitments() {
		res, con := units(v.Reserved), units(v.Consumed)
		sum := new(big.Int).Add(res, con)
		if sum.Cmp(units(v.Quantity)) > 0 {
			t.Fatalf("I1 violated on %s: reserved %s + consumed %s > committed %s", v.ID, v.Reserved, v.Consumed, v.Quantity)
		}
		if h := held[v.ID]; (h == nil && res.Sign() != 0) || (h != nil && h.Cmp(res) != 0) {
			t.Fatalf("view Reserved %s disagrees with held slices %v on %s", v.Reserved, h, v.ID)
		}
		if c := done[v.ID]; (c == nil && con.Sign() != 0) || (c != nil && c.Cmp(con) != 0) {
			t.Fatalf("view Consumed %s disagrees with consumed slices %v on %s", v.Consumed, c, v.ID)
		}
		if v.State == CommitmentStateActive && now.Before(v.Window.End()) {
			want := new(big.Int).Sub(units(v.Quantity), sum)
			if units(v.Available).Cmp(want) != 0 {
				t.Fatalf("Available %s != quantity - reserved - consumed on %s", v.Available, v.ID)
			}
		}
	}
}

// expectedAllocation is the greedy price-priority model of Reserve (I4).
func expectedAllocation(b *Book, q int64, now time.Time) (slices []string, reserved int64) {
	type cand struct {
		idx   int
		id    shared.CommitmentID
		disc  int64
		avail int64
	}
	var cs []cand
	for i, v := range b.Commitments() {
		if v.State != CommitmentStateActive || !now.Before(v.Window.End()) {
			continue
		}
		a := units(v.Available)
		if a.Sign() <= 0 {
			continue
		}
		cs = append(cs, cand{i, v.ID, v.Discount.Value(), new(big.Int).Div(a, units(pq(1))).Int64()})
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].disc != cs[j].disc {
			return cs[i].disc < cs[j].disc
		}
		return cs[i].idx < cs[j].idx
	})
	left := q
	for _, c := range cs {
		if left == 0 {
			break
		}
		take := c.avail
		if take > left {
			take = left
		}
		slices = append(slices, fmt.Sprintf("%s=%d", c.id, take))
		left -= take
		reserved += take
	}
	return slices, reserved
}

func TestI4_PricePriorityMatchesGreedyModel(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		b, err := NewBook(testAsset(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		n := rapid.IntRange(1, 8).Draw(t, "commitments")
		for i := 0; i < n; i++ {
			s := pspec(i, rapid.Int64Range(1, 40).Draw(t, "qty"), rapid.Int64Range(1, 5).Draw(t, "disc")*100, winStart, winEnd)
			if _, err := b.Post(s, t0.Add(time.Duration(i)*time.Second)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := b.Activate(winStart, mustPrice("10")); err != nil {
			t.Fatal(err)
		}
		now := winStart
		var reqs []shared.RequestID
		var resIDs []shared.ReservationID
		steps := rapid.IntRange(1, 30).Draw(t, "steps")
		for s := 0; s < steps; s++ {
			now = now.Add(time.Duration(rapid.IntRange(0, 5).Draw(t, "dt")) * time.Minute)
			switch rapid.IntRange(0, 4).Draw(t, "op") {
			case 0, 1: // reserve
				q := rapid.Int64Range(1, 60).Draw(t, "rq")
				req := rid(fmt.Sprintf("r%03d", len(reqs)))
				reqs = append(reqs, req)
				wantSlices, wantReserved := expectedAllocation(b, q, now)
				evs, err := b.Reserve(req, pq(q), now)
				if err != nil {
					t.Fatalf("Reserve: %v", err)
				}
				var got []string
				var gotReserved int64
				prevDisc := int64(-1)
				for _, r := range of[events.CapacityReserved](evs) {
					for _, sl := range r.Slices {
						n := new(big.Int).Div(units(sl.Quantity), units(pq(1))).Int64()
						got = append(got, fmt.Sprintf("%s=%d", sl.CommitmentID, n))
						gotReserved += n
						if sl.Discount.Value() < prevDisc {
							t.Fatalf("I4: slices not ascending by discount: %+v", r.Slices)
						}
						prevDisc = sl.Discount.Value()
						resIDs = append(resIDs, sl.ReservationID)
					}
				}
				if fmt.Sprint(got) != fmt.Sprint(wantSlices) || gotReserved != wantReserved {
					t.Fatalf("I4: allocation %v (%d) != model %v (%d)", got, gotReserved, wantSlices, wantReserved)
				}
				ex := of[events.CapacityExhausted](evs)
				if (wantReserved < q) != (len(ex) == 1) {
					t.Fatalf("exhausted event mismatch: reserved %d of %d, events %v", wantReserved, q, names(evs))
				}
			case 2: // release a random slice
				if len(resIDs) > 0 {
					id := rapid.SampledFrom(resIDs).Draw(t, "rel")
					if _, err := b.Release(id, events.ReleaseReasonCured, now); err != nil && !allowedErr(err) {
						t.Fatalf("Release: %v", err)
					}
				}
			case 3: // pin + consume a random slice
				if len(resIDs) > 0 {
					id := rapid.SampledFrom(resIDs).Draw(t, "fill")
					if v, ok := b.Reservation(id); ok {
						if _, err := b.Pin(id, v.Quantity, now); err == nil {
							if _, err := b.Consume(id, v.Quantity, now); err != nil {
								t.Fatalf("Consume after Pin: %v", err)
							}
						} else if !allowedErr(err) {
							t.Fatalf("Pin: %v", err)
						}
					}
				}
			case 4:
				if _, err := b.Tick(now); err != nil {
					t.Fatal(err)
				}
			}
		}
	})
}

func TestI1_NoOverReservationUnderRandomOperations(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		b, err := NewBook(testAsset(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		n := rapid.IntRange(1, 6).Draw(t, "commitments")
		for i := 0; i < n; i++ {
			s := pspec(i, rapid.Int64Range(1, 30).Draw(t, "qty"), rapid.Int64Range(1, 50).Draw(t, "disc")*100, winStart, winEnd)
			if _, err := b.Post(s, t0); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := b.Activate(winStart, mustPrice("10")); err != nil {
			t.Fatal(err)
		}
		now := winStart
		var reqs []shared.RequestID
		var resIDs []shared.ReservationID
		steps := rapid.IntRange(1, 60).Draw(t, "steps")
		for s := 0; s < steps; s++ {
			now = now.Add(time.Duration(rapid.IntRange(0, 400).Draw(t, "dtmin")) * time.Minute)
			if now.After(winEnd.Add(3 * time.Hour)) {
				now = winEnd.Add(3 * time.Hour)
			}
			switch rapid.IntRange(0, 6).Draw(t, "op") {
			case 0, 1:
				req := rid(fmt.Sprintf("r%03d", len(reqs)))
				reqs = append(reqs, req)
				evs, err := b.Reserve(req, pq(rapid.Int64Range(1, 50).Draw(t, "rq")), now)
				if err != nil {
					t.Fatalf("Reserve: %v", err)
				}
				for _, r := range of[events.CapacityReserved](evs) {
					for _, sl := range r.Slices {
						resIDs = append(resIDs, sl.ReservationID)
					}
				}
			case 2:
				if len(resIDs) > 0 {
					id := rapid.SampledFrom(resIDs).Draw(t, "rel")
					reason := rapid.SampledFrom([]events.ReleaseReason{events.ReleaseReasonCured, events.ReleaseReasonCancelled, events.ReleaseReasonFillRefused, events.ReleaseReasonSettlementFailed}).Draw(t, "reason")
					if _, err := b.Release(id, reason, now); err != nil && !allowedErr(err) {
						t.Fatalf("Release: %v", err)
					}
				}
			case 3, 4:
				if len(resIDs) > 0 {
					id := rapid.SampledFrom(resIDs).Draw(t, "pin")
					if v, ok := b.Reservation(id); ok {
						fq := rapid.Int64Range(1, 50).Draw(t, "fq")
						full := new(big.Int).Div(units(v.Quantity), units(pq(1))).Int64()
						if fq > full {
							fq = full
						}
						if _, err := b.Pin(id, pq(fq), now); err != nil && !allowedErr(err) {
							t.Fatalf("Pin: %v", err)
						}
						if rapid.Bool().Draw(t, "consume") {
							if v2, ok := b.Reservation(id); ok && v2.State == ReservationStateSettling {
								if _, err := b.Consume(id, v2.Quantity, now); err != nil {
									t.Fatalf("Consume: %v", err)
								}
							}
						}
					}
				}
			case 5, 6:
				if _, err := b.Tick(now); err != nil {
					t.Fatalf("Tick: %v", err)
				}
			}
			checkI1(t, b, reqs, now)
		}
	})
}

func TestI2_WindowBindingHoldsAfterWindowStart(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		b, err := NewBook(testAsset(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		n := rapid.IntRange(1, 5).Draw(t, "commitments")
		for i := 0; i < n; i++ {
			off := time.Duration(rapid.IntRange(0, 600).Draw(t, "off")) * time.Minute
			s := pspec(i, rapid.Int64Range(1, 30).Draw(t, "qty"), 100, winStart.Add(off), winEnd.Add(off))
			if _, err := b.Post(s, t0); err != nil {
				t.Fatal(err)
			}
		}
		now := winStart.Add(time.Duration(rapid.IntRange(0, 600).Draw(t, "now")) * time.Minute)
		if rapid.Bool().Draw(t, "activate") {
			if _, err := b.Activate(now, mustPrice("10")); err != nil {
				t.Fatal(err)
			}
		}
		for _, v := range b.Commitments() {
			started := !now.Before(v.Window.Start())
			evs, err := b.Cancel(v.ID, now)
			if started {
				evs2, err2 := b.Reduce(v.ID, pq(1), now)
				if !errors.Is(err, shared.ErrWindowBinding) || !errors.Is(err2, shared.ErrWindowBinding) || len(evs)+len(evs2) != 0 {
					t.Fatalf("I2: commitment %s started at %v, now %v: cancel err %v, reduce err %v", v.ID, v.Window.Start(), now, err, err2)
				}
				after, ok := b.Commitment(v.ID)
				if !ok || !after.Quantity.Equal(v.Quantity) || after.State != v.State {
					t.Fatalf("I2: rejected cancel/reduce changed %s", v.ID)
				}
			} else if err != nil {
				t.Fatalf("pre-start cancel of %s rejected: %v", v.ID, err)
			}
		}
	})
}
