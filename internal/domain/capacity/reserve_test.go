package capacity

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_COM_06_ReservesLowestDiscountFirst(t *testing.T) {
	b := activeBook(t, [3]string{"hi", "100", "400"}, [3]string{"lo", "100", "100"}, [3]string{"mid", "100", "250"})
	now := winStart.Add(time.Minute)
	evs := reserve(t, b, "r1", "60", now)
	wantNames(t, evs, events.NameCapacityReserved)
	r := as[events.CapacityReserved](t, evs, 0)
	checkMeta(t, r, now)
	if r.Asset != mustAsset(t) || r.RequestID != rid("r1") {
		t.Fatalf("identity = %+v", r)
	}
	if len(r.Slices) != 1 || r.Slices[0].CommitmentID != cid("lo") {
		t.Fatalf("slices = %+v, want only lo", r.Slices)
	}
	s := r.Slices[0]
	wantQty(t, s.Quantity, "60")
	if s.ProviderID != pid("prov-lo") || s.Discount.Value() != 100 || !s.ReservationID.IsValid() {
		t.Fatalf("slice fields = %+v", s)
	}
	wantQty(t, r.Quantity, "60")
	if r.AverageDiscount.Value() != 100 {
		t.Fatalf("AverageDiscount = %d", r.AverageDiscount.Value())
	}
	if !r.ExpiresAt.Equal(now.Add(cfg.ReservationTTL)) {
		t.Fatalf("ExpiresAt = %v, want now+TTL", r.ExpiresAt)
	}
	wantQty(t, mustView(t, b, "lo").Reserved, "60")
	wantQty(t, mustView(t, b, "lo").Available, "40")
	wantQty(t, mustView(t, b, "mid").Reserved, "0")
}

func TestI4_PricePriorityTiesGoToEarliestPostedNotLowestID(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "zzz", "p1", "100", 200), t0) // posted first, largest ID
	post(t, b, spec(t, "aaa", "p2", "100", 200), t0.Add(time.Second))
	activate(t, b, winStart)
	s := firstSlice(t, reserve(t, b, "r1", "10", winStart))
	if s.CommitmentID != cid("zzz") {
		t.Fatalf("tie went to %s, want earliest posted zzz", s.CommitmentID)
	}
}

func TestFR_COM_06_SplitsAcrossCommitmentsWithWeightedAverage(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"}, [3]string{"b", "100", "300"})
	evs := reserve(t, b, "r1", "150", winStart)
	wantNames(t, evs, events.NameCapacityReserved)
	r := as[events.CapacityReserved](t, evs, 0)
	if len(r.Slices) != 2 || r.Slices[0].CommitmentID != cid("a") || r.Slices[1].CommitmentID != cid("b") {
		t.Fatalf("slices = %+v", r.Slices)
	}
	wantQty(t, r.Slices[0].Quantity, "100")
	wantQty(t, r.Slices[1].Quantity, "50")
	wantQty(t, r.Quantity, "150")
	// (100x200 + 50x300)/150 = 233.33 -> 233
	if r.AverageDiscount.Value() != 233 {
		t.Fatalf("AverageDiscount = %d, want 233", r.AverageDiscount.Value())
	}
	if r.Slices[0].ReservationID == r.Slices[1].ReservationID {
		t.Fatal("slices share a reservation ID")
	}
	got := b.ReservationsFor(rid("r1"))
	if len(got) != 2 || got[0].ID != r.Slices[0].ReservationID || got[1].ID != r.Slices[1].ReservationID {
		t.Fatalf("ReservationsFor = %+v", got)
	}
	for _, v := range got {
		if v.State != ReservationStateHeld || v.Request != rid("r1") || !v.CreatedAt.Equal(winStart) || !v.ExpiresAt.Equal(winStart.Add(cfg.ReservationTTL)) {
			t.Fatalf("reservation view = %+v", v)
		}
	}
}

func TestD13_WeightedAverageDiscountRoundsDownProvisional(t *testing.T) {
	// PROVISIONAL D-L2-01: "in the facility's favour" means the lower discount.
	b := activeBook(t, [3]string{"a", "1", "1"}, [3]string{"b", "2", "2"})
	// (1x1 + 2x2)/3 = 1.67 -> 1
	r := of[events.CapacityReserved](reserve(t, b, "r1", "3", winStart))[0]
	if r.AverageDiscount.Value() != 1 {
		t.Fatalf("AverageDiscount = %d, want 1 (round down)", r.AverageDiscount.Value())
	}
	// An exact average is not changed.
	b2 := activeBook(t, [3]string{"a", "1", "100"}, [3]string{"b", "1", "300"})
	r2 := of[events.CapacityReserved](reserve(t, b2, "r1", "2", winStart))[0]
	if r2.AverageDiscount.Value() != 200 {
		t.Fatalf("AverageDiscount = %d, want 200", r2.AverageDiscount.Value())
	}
}

func TestFR_COM_06_PartialReservationRaisesReservedThenExhausted(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	evs := reserve(t, b, "r1", "130", winStart)
	wantNames(t, evs, events.NameCapacityReserved, events.NameCapacityExhausted)
	r := as[events.CapacityReserved](t, evs, 0)
	wantQty(t, r.Quantity, "100")
	x := as[events.CapacityExhausted](t, evs, 1)
	checkMeta(t, x, winStart)
	if x.RequestID != rid("r1") || x.Asset != mustAsset(t) {
		t.Fatalf("exhausted identity = %+v", x)
	}
	wantQty(t, x.Requested, "130")
	wantQty(t, x.Reserved, "100")
	wantQty(t, mustView(t, b, "a").Available, "0")
}

func TestFR_COM_06_NothingAvailableRaisesOnlyExhaustedWithZeroReserved(t *testing.T) {
	b := newBook(t) // empty
	evs := reserve(t, b, "r1", "5", winStart)
	wantNames(t, evs, events.NameCapacityExhausted)
	x := as[events.CapacityExhausted](t, evs, 0)
	wantQty(t, x.Requested, "5")
	if !x.Reserved.IsZero() || !x.Reserved.IsValid() {
		t.Fatalf("Reserved = %s, want valid zero (D-62)", x.Reserved)
	}
	if len(b.ReservationsFor(rid("r1"))) != 0 {
		t.Fatal("exhausted reserve left reservations")
	}
}

func TestFR_COM_06_OnlyActiveCommitmentsAreReservable(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "posted", "p", "100", 100), t0) // never activated
	evs := reserve(t, b, "r1", "5", winStart.Add(-time.Minute))
	wantNames(t, evs, events.NameCapacityExhausted)
	activate(t, b, winStart)
	wantNames(t, reserve(t, b, "r2", "5", winStart), events.NameCapacityReserved)
}

func TestFR_COM_06_TwoRequestsNeverReserveTheSameCapacity(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	reserve(t, b, "r1", "70", winStart)
	evs := reserve(t, b, "r2", "70", winStart)
	wantNames(t, evs, events.NameCapacityReserved, events.NameCapacityExhausted)
	wantQty(t, of[events.CapacityReserved](evs)[0].Quantity, "30")
	v := mustView(t, b, "a")
	wantQty(t, v.Reserved, "100")
	wantQty(t, v.Available, "0")
}

func TestFR_COM_06_ReserveInputValidation(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	for name, c := range map[string]struct {
		req shared.RequestID
		q   shared.Quantity
	}{
		"zero qty":  {rid("r"), shared.ZeroQuantity()},
		"invalid":   {rid("r"), shared.Quantity{}},
		"empty req": {"", qty(t, "1")},
	} {
		t.Run(name, func(t *testing.T) {
			evs, err := b.Reserve(c.req, c.q, winStart)
			wantErr(t, err, shared.ErrInvalidValue)
			if len(evs) != 0 {
				t.Fatal("events raised on invalid input")
			}
		})
	}
	wantQty(t, mustView(t, b, "a").Reserved, "0")
}

func TestFR_COM_06_ReserveIgnoresCommitmentsPastWindowEnd(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "100"})
	wantNames(t, reserve(t, b, "r1", "1", winEnd.Add(-time.Nanosecond)), events.NameCapacityReserved)
	wantNames(t, reserve(t, b, "r2", "1", winEnd), events.NameCapacityExhausted)
}

func TestFR_COM_06_ReservationIDsUniqueAcrossReserves(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "100"})
	seen := map[shared.ReservationID]bool{}
	for _, r := range []string{"r1", "r2", "r3"} {
		id := firstSlice(t, reserve(t, b, r, "1", winStart)).ReservationID
		if seen[id] {
			t.Fatalf("reservation ID %s reused", id)
		}
		seen[id] = true
	}
}

func TestFR_COM_06_ReserveIsDeterministic(t *testing.T) {
	run := func() []string {
		b := activeBook(t, [3]string{"a", "100", "200"}, [3]string{"b", "100", "200"}, [3]string{"c", "50", "100"})
		return sigs(reserve(t, b, "r1", "230", winStart))
	}
	x, y := run(), run()
	if len(x) == 0 {
		t.Fatal("no events")
	}
	for i := range x {
		if x[i] != y[i] {
			t.Fatalf("nondeterministic: %s vs %s", x[i], y[i])
		}
	}
}

func TestFR_COM_09_CapacityCurveCumulativePerTier(t *testing.T) {
	b := activeBook(t,
		[3]string{"a", "100", "300"}, [3]string{"b", "50", "100"},
		[3]string{"c", "25", "300"}, [3]string{"d", "10", "500"})
	curve := b.Curve(winStart)
	want := []struct {
		d       int64
		q, cumu string
	}{{100, "50", "50"}, {300, "125", "175"}, {500, "10", "185"}}
	if len(curve) != len(want) {
		t.Fatalf("tiers = %d, want %d: %+v", len(curve), len(want), curve)
	}
	for i, w := range want {
		if curve[i].Discount.Value() != w.d {
			t.Fatalf("tier %d discount = %d, want %d", i, curve[i].Discount.Value(), w.d)
		}
		wantQty(t, curve[i].Quantity, w.q)
		wantQty(t, curve[i].Cumulative, w.cumu)
	}
}

func TestFR_COM_09_CurveReflectsReservationsReleasesAndExclusions(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "posted", "p", "100", 50), t0) // later window, Posted
	post(t, b, specWin(t, "active", "p", "100", 200, winStart, winEnd), t0)
	post(t, b, specWin(t, "future", "p", "100", 100, winEnd, winEnd.Add(time.Hour)), t0)
	if len(b.Curve(winStart.Add(-time.Hour))) != 0 {
		t.Fatal("curve before any activation must be empty")
	}
	// Only "posted" and "active" share winStart; activate both, then cancel nothing.
	activate(t, b, winStart)
	if c := b.Curve(winStart); len(c) != 2 || c[0].Discount.Value() != 50 {
		t.Fatalf("curve = %+v", c)
	}
	evs := reserve(t, b, "r1", "100", winStart) // takes the 50bp commitment entirely
	c := b.Curve(winStart)
	if len(c) != 1 || c[0].Discount.Value() != 200 {
		t.Fatalf("curve after reserve = %+v", c)
	}
	// Release restores it.
	id := firstSlice(t, evs).ReservationID
	rel, err := b.Release(id, events.ReleaseReasonCured, winStart)
	must(t, rel, err)
	if c := b.Curve(winStart); len(c) != 2 || c[0].Discount.Value() != 50 {
		t.Fatalf("curve after release = %+v", c)
	}
	// At/after window end nothing is available.
	if c := b.Curve(winEnd); len(c) != 0 {
		t.Fatalf("curve at window end = %+v", c)
	}
}

func TestFR_COM_09_CurveDoesNotMutateAndEmptyBook(t *testing.T) {
	b := newBook(t)
	if c := b.Curve(winStart); len(c) != 0 {
		t.Fatalf("empty book curve = %+v", c)
	}
	b = activeBook(t, [3]string{"a", "100", "200"})
	before := mustView(t, b, "a")
	b.Curve(winStart)
	b.Curve(winEnd.Add(time.Hour))
	after := mustView(t, b, "a")
	if after.State != before.State || !after.Available.Equal(before.Available) {
		t.Fatal("Curve mutated the book")
	}
}
