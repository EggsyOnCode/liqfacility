package capacity

import (
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// hold reserves q for req on a single-commitment book and returns the slice ID.
func hold(t testing.TB, b *Book, req, q string, now time.Time) shared.ReservationID {
	t.Helper()
	return firstSlice(t, reserve(t, b, req, q, now)).ReservationID
}

func release(t testing.TB, b *Book, id shared.ReservationID, reason events.ReleaseReason, now time.Time) []events.Event {
	t.Helper()
	evs, err := b.Release(id, reason, now)
	return must(t, evs, err)
}

func pin(t testing.TB, b *Book, id shared.ReservationID, q string, now time.Time) []events.Event {
	t.Helper()
	evs, err := b.Pin(id, qty(t, q), now)
	return must(t, evs, err)
}

func consume(t testing.TB, b *Book, id shared.ReservationID, q string, now time.Time) []events.Event {
	t.Helper()
	evs, err := b.Consume(id, qty(t, q), now)
	return must(t, evs, err)
}

func tick(t testing.TB, b *Book, now time.Time) []events.Event {
	t.Helper()
	evs, err := b.Tick(now)
	return must(t, evs, err)
}

func resState(t testing.TB, b *Book, id shared.ReservationID) ReservationState {
	t.Helper()
	v, ok := b.Reservation(id)
	if !ok {
		t.Fatalf("reservation %s not found", id)
	}
	return v.State
}

// ---- FR-COM-07: TTL and release ----

func TestFR_COM_07_TTLReleasesHeldSliceAtExpiry(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "40", winStart)
	if evs := tick(t, b, winStart.Add(cfg.ReservationTTL-time.Nanosecond)); len(evs) != 0 {
		t.Fatalf("released before TTL: %v", names(evs))
	}
	at := winStart.Add(cfg.ReservationTTL)
	evs := tick(t, b, at)
	wantNames(t, evs, events.NameReservationReleased)
	r := as[events.ReservationReleased](t, evs, 0)
	checkMeta(t, r, at)
	if r.ReservationID != id || r.CommitmentID != cid("a") || r.RequestID != rid("r1") || r.Asset != mustAsset(t) {
		t.Fatalf("released identity = %+v", r)
	}
	wantQty(t, r.Quantity, "40")
	if r.Reason != events.ReleaseReasonTTLExpired {
		t.Fatalf("Reason = %s", r.Reason)
	}
	if resState(t, b, id) != ReservationStateReleased {
		t.Fatal("slice not Released")
	}
	// Capacity returns to the still-binding commitment.
	wantQty(t, mustView(t, b, "a").Available, "100")
	wantQty(t, mustView(t, b, "a").Reserved, "0")
	if again := tick(t, b, at); len(again) != 0 {
		t.Fatalf("Tick not idempotent: %v", names(again))
	}
}

func TestFR_COM_07_TTLTickOrderIsExpiryThenCreation(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	i1 := hold(t, b, "r1", "10", winStart.Add(2*time.Minute))
	i2 := hold(t, b, "r2", "10", winStart.Add(time.Minute))
	i3 := hold(t, b, "r3", "10", winStart.Add(time.Minute))
	evs := tick(t, b, winStart.Add(time.Hour))
	got := of[events.ReservationReleased](evs)
	want := []shared.ReservationID{i2, i3, i1}
	if len(got) != 3 {
		t.Fatalf("released %d", len(got))
	}
	for i := range want {
		if got[i].ReservationID != want[i] {
			t.Fatalf("release %d = %s, want %s", i, got[i].ReservationID, want[i])
		}
	}
}

func TestD23_SettlingSliceIgnoresTTL(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "40", winStart)
	pin(t, b, id, "40", winStart)
	if evs := tick(t, b, winStart.Add(10*cfg.ReservationTTL)); len(evs) != 0 {
		t.Fatalf("Settling slice touched by Tick: %v", names(evs))
	}
	if resState(t, b, id) != ReservationStateSettling {
		t.Fatal("state changed")
	}
	wantQty(t, mustView(t, b, "a").Reserved, "40")
}

func TestFR_COM_07_ReleaseReasonsOnHeldSlice(t *testing.T) {
	for _, reason := range []events.ReleaseReason{
		events.ReleaseReasonCured, events.ReleaseReasonCancelled, events.ReleaseReasonFillRefused,
	} {
		t.Run(string(reason), func(t *testing.T) {
			b := activeBook(t, [3]string{"a", "100", "200"})
			id := hold(t, b, "r1", "40", winStart)
			now := winStart.Add(time.Minute)
			evs := release(t, b, id, reason, now)
			wantNames(t, evs, events.NameReservationReleased)
			r := as[events.ReservationReleased](t, evs, 0)
			checkMeta(t, r, now)
			if r.Reason != reason || r.ReservationID != id || r.RequestID != rid("r1") {
				t.Fatalf("released = %+v", r)
			}
			wantQty(t, r.Quantity, "40")
			wantQty(t, mustView(t, b, "a").Available, "100")
			if resState(t, b, id) != ReservationStateReleased {
				t.Fatal("not Released")
			}
		})
	}
}

func TestD59_ReleaseReasonsAreStateChecked(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	held := hold(t, b, "r1", "10", winStart)
	// SettlementFailed is only for Settling slices.
	_, err := b.Release(held, events.ReleaseReasonSettlementFailed, winStart)
	wantErr(t, err, shared.ErrInvalidTransition)
	// TTL and debt-cap reasons are Capacity's own, not caller releases.
	for _, r := range []events.ReleaseReason{events.ReleaseReasonTTLExpired, events.ReleaseReasonDebtCapped, events.ReleaseReasonWindowEnded} {
		_, err = b.Release(held, r, winStart)
		wantErr(t, err, shared.ErrInvalidTransition)
	}
	_, err = b.Release(held, events.ReleaseReason("bogus"), winStart)
	wantErr(t, err, shared.ErrInvalidValue)
	_, err = b.Release(held, "", winStart)
	wantErr(t, err, shared.ErrInvalidValue)
	if resState(t, b, held) != ReservationStateHeld {
		t.Fatal("rejected release changed the slice")
	}
	// A Settling slice accepts only SettlementFailed.
	set := hold(t, b, "r2", "10", winStart)
	pin(t, b, set, "10", winStart)
	for _, r := range []events.ReleaseReason{events.ReleaseReasonCured, events.ReleaseReasonCancelled, events.ReleaseReasonFillRefused, events.ReleaseReasonTTLExpired} {
		_, err = b.Release(set, r, winStart)
		wantErr(t, err, shared.ErrInvalidTransition)
	}
	evs := release(t, b, set, events.ReleaseReasonSettlementFailed, winStart.Add(time.Minute))
	wantNames(t, evs, events.NameReservationReleased)
	if as[events.ReservationReleased](t, evs, 0).Reason != events.ReleaseReasonSettlementFailed {
		t.Fatal("reason lost")
	}
	wantQty(t, mustView(t, b, "a").Reserved, "10") // only the Held slice remains
}

func TestFR_COM_07_ReleaseErrors(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	_, err := b.Release(resid("nope"), events.ReleaseReasonCured, winStart)
	wantErr(t, err, shared.ErrNotFound)
	id := hold(t, b, "r1", "10", winStart)
	release(t, b, id, events.ReleaseReasonCured, winStart)
	evs, err := b.Release(id, events.ReleaseReasonCured, winStart) // double release
	wantErr(t, err, shared.ErrInvalidTransition)
	if len(evs) != 0 {
		t.Fatal("events on failed release")
	}
	// Consumed slices cannot be released.
	id2 := hold(t, b, "r2", "10", winStart)
	pin(t, b, id2, "10", winStart)
	consume(t, b, id2, "10", winStart)
	_, err = b.Release(id2, events.ReleaseReasonCured, winStart)
	wantErr(t, err, shared.ErrInvalidTransition)
	wantQty(t, mustView(t, b, "a").Consumed, "10")
}

func TestFR_COM_07_ReleasedCapacityIsReservableAgainInPriorityOrder(t *testing.T) {
	b := activeBook(t, [3]string{"lo", "10", "100"}, [3]string{"hi", "10", "300"})
	id := hold(t, b, "r1", "10", winStart)
	if s := firstSlice(t, reserve(t, b, "r2", "5", winStart)); s.CommitmentID != cid("hi") {
		t.Fatal("lo is full; must draw hi")
	}
	release(t, b, id, events.ReleaseReasonCured, winStart)
	if s := firstSlice(t, reserve(t, b, "r3", "5", winStart)); s.CommitmentID != cid("lo") {
		t.Fatal("released lo capacity must be drawn first again")
	}
}

// ---- D-63: Pin ----

func TestD63_PinMovesHeldToSettlingWithoutEventsOrCapacityChange(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "40", winStart)
	evs := pin(t, b, id, "40", winStart)
	if len(evs) != 0 {
		t.Fatalf("full pin raised %v", names(evs))
	}
	v, _ := b.Reservation(id)
	if v.State != ReservationStateSettling {
		t.Fatalf("state = %s", v.State)
	}
	wantQty(t, v.Quantity, "40")
	wantQty(t, mustView(t, b, "a").Reserved, "40")
	wantQty(t, mustView(t, b, "a").Available, "60")
}

func TestD63_PinErrors(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "40", winStart)
	_, err := b.Pin(resid("nope"), qty(t, "1"), winStart)
	wantErr(t, err, shared.ErrNotFound)
	for name, q := range map[string]shared.Quantity{"zero": shared.ZeroQuantity(), "invalid": {}, "above slice": qty(t, "41")} {
		_, err = b.Pin(id, q, winStart)
		if !isInvalidValue(err) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
	if resState(t, b, id) != ReservationStateHeld {
		t.Fatal("rejected pin changed state")
	}
	pin(t, b, id, "40", winStart)
	_, err = b.Pin(id, qty(t, "40"), winStart) // already Settling
	wantErr(t, err, shared.ErrInvalidTransition)
	release(t, b, id, events.ReleaseReasonSettlementFailed, winStart)
	_, err = b.Pin(id, qty(t, "40"), winStart) // Released
	wantErr(t, err, shared.ErrInvalidTransition)
}

func isInvalidValue(err error) bool {
	return err != nil && (errors.Is(err, shared.ErrInvalidValue))
}

func TestD59_PinWithDebtCapReleasesTheUnusedPart(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "40", winStart)
	now := winStart.Add(time.Minute)
	evs := pin(t, b, id, "25", now)
	wantNames(t, evs, events.NameReservationReleased)
	r := as[events.ReservationReleased](t, evs, 0)
	checkMeta(t, r, now)
	if r.ReservationID != id || r.CommitmentID != cid("a") || r.RequestID != rid("r1") || r.Reason != events.ReleaseReasonDebtCapped {
		t.Fatalf("release = %+v", r)
	}
	wantQty(t, r.Quantity, "15")
	v, _ := b.Reservation(id)
	if v.State != ReservationStateSettling {
		t.Fatal("pinned part must be Settling")
	}
	wantQty(t, v.Quantity, "25")
	cv := mustView(t, b, "a")
	wantQty(t, cv.Reserved, "25")
	wantQty(t, cv.Available, "75") // the 15 returned to the commitment
	// The pinned part is consumable only at its pinned quantity.
	_, err := b.Consume(id, qty(t, "40"), now)
	wantErr(t, err, shared.ErrInvalidValue)
	consume(t, b, id, "25", now)
}

func TestD63_PinBeatsTTLTickAtTheSameInstant(t *testing.T) {
	// The decision pins in the same transaction; once pinned the TTL tick at the
	// expiry instant cannot release the slice (I1).
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "40", winStart)
	expiry := winStart.Add(cfg.ReservationTTL)
	pin(t, b, id, "40", expiry)
	if evs := tick(t, b, expiry); len(evs) != 0 {
		t.Fatalf("tick released a pinned slice: %v", names(evs))
	}
	consume(t, b, id, "40", expiry)
}

func TestD63_TTLTickBeforePinMakesPinFail(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "40", winStart)
	tick(t, b, winStart.Add(cfg.ReservationTTL))
	_, err := b.Pin(id, qty(t, "40"), winStart.Add(cfg.ReservationTTL))
	wantErr(t, err, shared.ErrInvalidTransition) // the loser retries from the new state
}

// ---- Consume, D-54 ----

func TestFR_COM_06_ConsumeSettlingSliceRaisesConsumed(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "40", winStart)
	pin(t, b, id, "40", winStart)
	now := winStart.Add(time.Minute)
	evs := consume(t, b, id, "40", now)
	wantNames(t, evs, events.NameReservationConsumed)
	c := as[events.ReservationConsumed](t, evs, 0)
	checkMeta(t, c, now)
	if c.ReservationID != id || c.CommitmentID != cid("a") || c.RequestID != rid("r1") || c.Asset != mustAsset(t) {
		t.Fatalf("consumed = %+v", c)
	}
	wantQty(t, c.Quantity, "40")
	if resState(t, b, id) != ReservationStateConsumed {
		t.Fatal("not Consumed")
	}
	cv := mustView(t, b, "a")
	wantQty(t, cv.Consumed, "40")
	wantQty(t, cv.Reserved, "0")
	wantQty(t, cv.Available, "60")
}

func TestFR_COM_06_ConsumeStateAndQuantityErrors(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	_, err := b.Consume(resid("nope"), qty(t, "1"), winStart)
	wantErr(t, err, shared.ErrNotFound)
	id := hold(t, b, "r1", "40", winStart)
	evs, err := b.Consume(id, qty(t, "40"), winStart) // Held, not pinned
	wantErr(t, err, shared.ErrInvalidTransition)
	if len(evs) != 0 {
		t.Fatal("events on failed consume")
	}
	pin(t, b, id, "40", winStart)
	for _, q := range []shared.Quantity{qty(t, "39"), qty(t, "41"), shared.ZeroQuantity(), {}} {
		_, err = b.Consume(id, q, winStart)
		wantErr(t, err, shared.ErrInvalidValue)
	}
	consume(t, b, id, "40", winStart)
	_, err = b.Consume(id, qty(t, "40"), winStart) // twice
	wantErr(t, err, shared.ErrInvalidTransition)
	wantQty(t, mustView(t, b, "a").Consumed, "40")
}

func TestD54_FullyConsumedCommitmentRaisesExhaustedAndIsPruned(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"}, [3]string{"b", "100", "300"})
	id := hold(t, b, "r1", "100", winStart)
	pin(t, b, id, "100", winStart)
	now := winStart.Add(time.Minute)
	evs := consume(t, b, id, "100", now)
	wantNames(t, evs, events.NameReservationConsumed, events.NameCommitmentExhausted)
	x := as[events.CommitmentExhausted](t, evs, 1)
	checkMeta(t, x, now)
	if x.CommitmentID != cid("a") || x.ProviderID != pid("prov-a") || x.Asset != mustAsset(t) {
		t.Fatalf("exhausted = %+v", x)
	}
	wantQty(t, x.ConsumedQuantity, "100")
	if _, ok := b.Commitment(cid("a")); ok {
		t.Fatal("exhausted commitment still live")
	}
	if b.LiveCount() != 1 {
		t.Fatalf("LiveCount = %d", b.LiveCount())
	}
	if _, ok := b.Reservation(id); ok {
		t.Fatal("slice of a pruned commitment must vanish")
	}
	// The pruned commitment no longer shows in curve or reserve.
	if c := b.Curve(now); len(c) != 1 || c[0].Discount.Value() != 300 {
		t.Fatalf("curve = %+v", c)
	}
	// Tick later raises nothing for it: Exhausted, not Expired.
	if evs := tick(t, b, winEnd.Add(time.Hour)); len(of[events.CommitmentExpired](evs)) != 1 || of[events.CommitmentExpired](evs)[0].CommitmentID != cid("b") {
		t.Fatalf("only b may expire: %v", names(evs))
	}
}

func TestD54_NotExhaustedWhileCapacityAvailableOrHeld(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id1 := hold(t, b, "r1", "60", winStart)
	id2 := hold(t, b, "r2", "40", winStart)
	pin(t, b, id1, "60", winStart)
	evs := consume(t, b, id1, "60", winStart) // 40 still Held
	wantNames(t, evs, events.NameReservationConsumed)
	pin(t, b, id2, "40", winStart)
	evs = consume(t, b, id2, "40", winStart)
	wantNames(t, evs, events.NameReservationConsumed, events.NameCommitmentExhausted)
	wantQty(t, as[events.CommitmentExhausted](t, evs, 1).ConsumedQuantity, "100")
	// Available > 0 case.
	b2 := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b2, "r1", "99", winStart)
	pin(t, b2, id, "99", winStart)
	wantNames(t, consume(t, b2, id, "99", winStart), events.NameReservationConsumed)
	if _, ok := b2.Commitment(cid("a")); !ok {
		t.Fatal("commitment with 1 unit left was pruned")
	}
}

func TestD54_ExhaustionAfterSeveralConsumptions(t *testing.T) {
	// 75 consumed earlier, then the last 25: the second consume exhausts it.
	b := activeBook(t, [3]string{"a", "100", "200"})
	i1 := hold(t, b, "r1", "75", winStart)
	pin(t, b, i1, "75", winStart)
	consume(t, b, i1, "75", winStart)
	i2 := hold(t, b, "r2", "25", winStart)
	pin(t, b, i2, "25", winStart)
	evs := consume(t, b, i2, "25", winStart)
	wantNames(t, evs, events.NameReservationConsumed, events.NameCommitmentExhausted)
}

// ---- FR-COM-08, D-60: window end ----

func TestFR_COM_08_WindowEndExpiresUnreservedCapacity(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	i := hold(t, b, "r1", "30", winStart)
	pin(t, b, i, "30", winStart)
	consume(t, b, i, "30", winStart)
	if evs := tick(t, b, winEnd.Add(-time.Nanosecond)); len(evs) != 0 {
		t.Fatalf("expired early: %v", names(evs))
	}
	evs := tick(t, b, winEnd)
	wantNames(t, evs, events.NameCommitmentExpired)
	e := as[events.CommitmentExpired](t, evs, 0)
	checkMeta(t, e, winEnd)
	if e.CommitmentID != cid("a") || e.ProviderID != pid("prov-a") || e.Asset != mustAsset(t) {
		t.Fatalf("expired = %+v", e)
	}
	wantQty(t, e.ConsumedQuantity, "30")
	wantQty(t, e.ExpiredQuantity, "70")
	if _, ok := b.Commitment(cid("a")); ok || b.LiveCount() != 0 {
		t.Fatal("expired commitment must be pruned")
	}
	if evs := tick(t, b, winEnd.Add(time.Hour)); len(evs) != 0 {
		t.Fatalf("expired twice: %v", names(evs))
	}
}

func TestFR_COM_08_UnusedCommitmentExpiresWithFullQuantityLapsed(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	e := of[events.CommitmentExpired](tick(t, b, winEnd))[0]
	wantQty(t, e.ConsumedQuantity, "0")
	wantQty(t, e.ExpiredQuantity, "100")
}

func TestFR_COM_08_NeverActivatedCommitmentExpiresToo(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "c1", "alice", "100", 200), t0)
	evs := tick(t, b, winEnd)
	wantNames(t, evs, events.NameCommitmentExpired)
	wantQty(t, as[events.CommitmentExpired](t, evs, 0).ExpiredQuantity, "100")
	if b.LiveCount() != 0 {
		t.Fatal("not pruned")
	}
}

func TestFR_COM_08_ExpiriesComeInPostingOrder(t *testing.T) {
	b := newBook(t)
	for _, id := range []string{"z", "a", "m"} {
		post(t, b, spec(t, id, "p", "10", 100), t0)
	}
	evs := tick(t, b, winEnd)
	var ids []string
	for _, e := range of[events.CommitmentExpired](evs) {
		ids = append(ids, e.CommitmentID.String())
	}
	if len(ids) != 3 || ids[0] != "z" || ids[1] != "a" || ids[2] != "m" {
		t.Fatalf("order = %v", ids)
	}
}

func TestD60_HeldSliceDefersExpiryAndBlocksNewReservations(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "30", winEnd.Add(-5*time.Minute)) // TTL lapses 10 min after window end
	if evs := tick(t, b, winEnd); len(evs) != 0 {
		t.Fatalf("expired with a Held slice: %v", names(evs))
	}
	if _, ok := b.Commitment(cid("a")); !ok {
		t.Fatal("commitment pruned while a slice is Held")
	}
	// No new reservation at window end.
	wantNames(t, reserve(t, b, "r2", "1", winEnd), events.NameCapacityExhausted)
	if c := b.Curve(winEnd); len(c) != 0 {
		t.Fatalf("curve after window end = %+v", c)
	}
	// TTL lapses: release with WindowEnded, then expiry in the same Tick.
	at := winEnd.Add(10 * time.Minute)
	evs := tick(t, b, at)
	wantNames(t, evs, events.NameReservationReleased, events.NameCommitmentExpired)
	r := as[events.ReservationReleased](t, evs, 0)
	if r.ReservationID != id || r.Reason != events.ReleaseReasonWindowEnded {
		t.Fatalf("release = %+v", r)
	}
	e := as[events.CommitmentExpired](t, evs, 1)
	wantQty(t, e.ConsumedQuantity, "0")
	wantQty(t, e.ExpiredQuantity, "100") // never reserved part plus the lapsed slice
	if b.LiveCount() != 0 {
		t.Fatal("not pruned")
	}
}

func TestD60_ExplicitReleaseAfterWindowEndLapsesWithCommitment(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "30", winEnd.Add(-time.Minute))
	tick(t, b, winEnd)
	now := winEnd.Add(time.Minute)
	evs := release(t, b, id, events.ReleaseReasonCured, now)
	wantNames(t, evs, events.NameReservationReleased, events.NameCommitmentExpired)
	r := as[events.ReservationReleased](t, evs, 0)
	checkMeta(t, r, now)
	if r.Reason != events.ReleaseReasonWindowEnded {
		t.Fatalf("Reason = %s, want window_ended", r.Reason)
	}
	wantQty(t, as[events.CommitmentExpired](t, evs, 1).ExpiredQuantity, "100")
}

func TestD60_ReleaseBeforeWindowEndReturnsCapacityNoExpiry(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "30", winEnd.Add(-time.Hour))
	evs := release(t, b, id, events.ReleaseReasonCured, winEnd.Add(-time.Nanosecond))
	wantNames(t, evs, events.NameReservationReleased)
	if as[events.ReservationReleased](t, evs, 0).Reason != events.ReleaseReasonCured {
		t.Fatal("reason must be unchanged before window end")
	}
	wantQty(t, mustView(t, b, "a").Available, "100")
}

func TestD60_SettlingSliceDefersExpiryUntilReceipt(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "30", winEnd.Add(-time.Minute))
	pin(t, b, id, "30", winEnd.Add(-time.Minute))
	if evs := tick(t, b, winEnd.Add(24*time.Hour)); len(evs) != 0 {
		t.Fatalf("expired with a Settling slice: %v", names(evs))
	}
	now := winEnd.Add(25 * time.Hour)
	evs := consume(t, b, id, "30", now)
	wantNames(t, evs, events.NameReservationConsumed, events.NameCommitmentExpired)
	e := as[events.CommitmentExpired](t, evs, 1)
	checkMeta(t, e, now)
	wantQty(t, e.ConsumedQuantity, "30")
	wantQty(t, e.ExpiredQuantity, "70")
	if b.LiveCount() != 0 {
		t.Fatal("not pruned")
	}
}

func TestD60_SettlingFailureAfterWindowEndExpiresCommitment(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "30", winEnd.Add(-time.Minute))
	pin(t, b, id, "30", winEnd.Add(-time.Minute))
	tick(t, b, winEnd)
	evs := release(t, b, id, events.ReleaseReasonSettlementFailed, winEnd.Add(time.Hour))
	wantNames(t, evs, events.NameReservationReleased, events.NameCommitmentExpired)
	if as[events.ReservationReleased](t, evs, 0).Reason != events.ReleaseReasonWindowEnded {
		t.Fatal("a slice released after window end must carry window_ended")
	}
	wantQty(t, as[events.CommitmentExpired](t, evs, 1).ExpiredQuantity, "100")
}

func TestD60_TwoSlicesExpireOnlyAfterTheLastResolves(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	i1 := hold(t, b, "r1", "30", winEnd.Add(-time.Minute))
	i2 := hold(t, b, "r2", "20", winEnd.Add(-time.Minute))
	pin(t, b, i1, "30", winEnd.Add(-time.Minute))
	tick(t, b, winEnd.Add(time.Hour)) // releases i2 (WindowEnded); i1 still Settling
	if _, ok := b.Commitment(cid("a")); !ok {
		t.Fatal("pruned while a slice is still Settling")
	}
	if resState(t, b, i2) != ReservationStateReleased {
		t.Fatal("held slice not lapsed")
	}
	evs := consume(t, b, i1, "30", winEnd.Add(2*time.Hour))
	wantNames(t, evs, events.NameReservationConsumed, events.NameCommitmentExpired)
	e := as[events.CommitmentExpired](t, evs, 1)
	wantQty(t, e.ConsumedQuantity, "30")
	wantQty(t, e.ExpiredQuantity, "70")
}

func TestD60_ConsumeLastAfterWindowEndOfFullyConsumedIsExhausted(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	id := hold(t, b, "r1", "100", winEnd.Add(-time.Minute))
	pin(t, b, id, "100", winEnd.Add(-time.Minute))
	evs := consume(t, b, id, "100", winEnd.Add(time.Hour))
	wantNames(t, evs, events.NameReservationConsumed, events.NameCommitmentExhausted)
}

func TestD60_ExpiredQuantityIdentityConsumedPlusExpiredEqualsCommitted(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "200"})
	i := hold(t, b, "r1", "37", winStart)
	pin(t, b, i, "37", winStart)
	consume(t, b, i, "37", winStart)
	hold(t, b, "r2", "11", winStart) // lapses via TTL before window end
	tick(t, b, winStart.Add(time.Hour))
	e := of[events.CommitmentExpired](tick(t, b, winEnd))[0]
	sum, err := e.ConsumedQuantity.Add(e.ExpiredQuantity)
	if err != nil || !sum.Equal(qty(t, "100")) {
		t.Fatalf("consumed+expired = %s (%v), want 100", sum, err)
	}
}

// ---- D-15: pruning keeps the live set small ----

func TestD15_PruningOfExpiredConsumedAndCancelled(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "cancel", "p", "10", 100), t0)
	post(t, b, spec(t, "exhaust", "p", "10", 200), t0)
	post(t, b, spec(t, "expire", "p", "10", 300), t0)
	if b.LiveCount() != 3 {
		t.Fatal("setup")
	}
	cev, cerr := b.Cancel(cid("cancel"), t0)
	must(t, cev, cerr)
	activate(t, b, winStart)
	id := hold(t, b, "r1", "10", winStart)
	pin(t, b, id, "10", winStart)
	consume(t, b, id, "10", winStart)
	if b.LiveCount() != 1 {
		t.Fatalf("LiveCount = %d, want 1 (only expire)", b.LiveCount())
	}
	tick(t, b, winEnd)
	if b.LiveCount() != 0 || len(b.Commitments()) != 0 {
		t.Fatal("live set must be empty")
	}
}

func TestD15_CommitmentsListedInPostingOrder(t *testing.T) {
	b := newBook(t)
	for i, id := range []string{"z", "a", "m"} {
		post(t, b, spec(t, id, "p", "10", 100), t0.Add(time.Duration(i)*time.Second))
	}
	got := b.Commitments()
	if len(got) != 3 || got[0].ID != cid("z") || got[1].ID != cid("a") || got[2].ID != cid("m") {
		t.Fatalf("order = %+v", got)
	}
}
