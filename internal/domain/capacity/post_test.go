package capacity

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestD15_NewBookIsPerAssetAndValidatesInput(t *testing.T) {
	b := newBook(t)
	if !b.Asset().Equal(mustAsset(t)) {
		t.Fatalf("Asset = %v", b.Asset())
	}
	if b.LiveCount() != 0 || len(b.Commitments()) != 0 {
		t.Fatal("new book must be empty")
	}
	if _, err := NewBook(shared.AssetID{}, cfg); err == nil {
		t.Fatal("invalid asset accepted")
	} else {
		wantErr(t, err, shared.ErrInvalidValue)
	}
	for _, bad := range []Config{
		{ReservationTTL: 0, MaxWindow: time.Hour, LeadTime: time.Hour},
		{ReservationTTL: time.Minute, MaxWindow: 0, LeadTime: time.Hour},
		{ReservationTTL: time.Minute, MaxWindow: time.Hour, LeadTime: -time.Second},
	} {
		_, err := NewBook(mustAsset(t), bad)
		wantErr(t, err, shared.ErrInvalidValue)
	}
	if _, err := NewBook(mustAsset(t), Config{ReservationTTL: time.Minute, MaxWindow: time.Hour}); err != nil {
		t.Fatalf("zero lead time must be allowed: %v", err)
	}
}

func TestFR_COM_02_PostRaisesCommitmentPostedAndStoresPosted(t *testing.T) {
	b := newBook(t)
	s := spec(t, "c1", "alice", "100", 200)
	evs := post(t, b, s, t0)
	wantNames(t, evs, events.NameCommitmentPosted)
	p := as[events.CommitmentPosted](t, evs, 0)
	checkMeta(t, p, t0)
	if p.Asset != mustAsset(t) || p.CommitmentID != s.ID || p.ProviderID != s.Provider {
		t.Fatalf("identity fields wrong: %+v", p)
	}
	if !p.Window.Equal(s.Window) || !p.Quantity.Equal(s.Quantity) || !p.Discount.Equal(s.Discount) || !p.Fee.Equal(s.Fee) || !p.Locked.Equal(s.Locked) {
		t.Fatalf("payload fields wrong: %+v", p)
	}
	v, ok := b.Commitment(s.ID)
	if !ok {
		t.Fatal("posted commitment not in live set")
	}
	if v.State != CommitmentStatePosted || !v.PostedAt.Equal(t0) {
		t.Fatalf("state/postedAt = %v/%v", v.State, v.PostedAt)
	}
	wantQty(t, v.Reserved, "0")
	wantQty(t, v.Consumed, "0")
	wantQty(t, v.Available, "0") // Posted is not yet usable capacity
	if b.LiveCount() != 1 {
		t.Fatalf("LiveCount = %d", b.LiveCount())
	}
}

func TestFR_COM_02_PostValidationRejectsWithErrInvalidValue(t *testing.T) {
	type mut func(*CommitmentSpec)
	cases := map[string]mut{
		"zero quantity":           func(s *CommitmentSpec) { s.Quantity = shared.ZeroQuantity() },
		"invalid zero-value qty":  func(s *CommitmentSpec) { s.Quantity = shared.Quantity{} },
		"discount zero":           func(s *CommitmentSpec) { s.Discount = bp(t, 0) },
		"discount 5001":           func(s *CommitmentSpec) { s.Discount = bp(t, 5001) },
		"discount 10000":          func(s *CommitmentSpec) { s.Discount = bp(t, 10000) },
		"empty id":                func(s *CommitmentSpec) { s.ID = "" },
		"empty provider":          func(s *CommitmentSpec) { s.Provider = "" },
		"zero-value window":       func(s *CommitmentSpec) { s.Window = shared.CapacityWindow{} },
		"window longer than max":  func(s *CommitmentSpec) { s.Window = window(t, winStart, winStart.Add(73*time.Hour)) },
		"window already started":  func(s *CommitmentSpec) { s.Window = window(t, t0.Add(-time.Minute), winEnd) },
		"window starts now":       func(s *CommitmentSpec) { s.Window = window(t, t0, winEnd) },
		"lead time 59m":           func(s *CommitmentSpec) { s.Window = window(t, t0.Add(59*time.Minute), winEnd) },
		"zero-value locked money": func(s *CommitmentSpec) { s.Locked = shared.Money{} },
	}
	for name, m := range cases {
		t.Run(name, func(t *testing.T) {
			b := newBook(t)
			s := spec(t, "c1", "alice", "100", 200)
			m(&s)
			evs, err := b.Post(s, t0)
			wantErr(t, err, shared.ErrInvalidValue)
			if len(evs) != 0 {
				t.Fatalf("failed Post raised events: %v", names(evs))
			}
			if b.LiveCount() != 0 {
				t.Fatal("failed Post changed the book")
			}
		})
	}
}

func TestFR_COM_02_PostBoundariesAccepted(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "d1", "p", "1", 1), t0)                                                // min discount
	post(t, b, spec(t, "d5000", "p", "1", 5000), t0)                                          // max discount
	post(t, b, specWin(t, "lead", "p", "1", 100, t0.Add(time.Hour), t0.Add(2*time.Hour)), t0) // exactly the lead time
	post(t, b, specWin(t, "max", "p", "1", 100, winStart, winStart.Add(72*time.Hour)), t0)    // exactly max window
	s := spec(t, "fee0", "p", "1", 100)
	s.Fee = bp(t, 0)
	post(t, b, s, t0) // zero fee is a legal flat fee
	if b.LiveCount() != 5 {
		t.Fatalf("LiveCount = %d, want 5", b.LiveCount())
	}
}

func TestFR_COM_02_PostDuplicateIDIsConflict(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "c1", "alice", "100", 200), t0)
	evs, err := b.Post(spec(t, "c1", "bob", "5", 300), t0)
	wantErr(t, err, shared.ErrConflict)
	if len(evs) != 0 || b.LiveCount() != 1 {
		t.Fatal("duplicate Post must change nothing")
	}
}

func TestFR_COM_03_PostRequiresPositiveLockedEscrow(t *testing.T) {
	b := newBook(t)
	s := spec(t, "c1", "alice", "100", 200)
	s.Locked = shared.ZeroMoney()
	evs, err := b.Post(s, t0)
	wantErr(t, err, shared.ErrInsufficientEscrow)
	if len(evs) != 0 || b.LiveCount() != 0 {
		t.Fatal("unfunded commitment must not be accepted")
	}
	neg := money(t, "-1")
	s.Locked = neg
	_, err = b.Post(s, t0)
	wantErr(t, err, shared.ErrInsufficientEscrow)
}

func TestD16_PostEchoesCallerProvidedStressLock(t *testing.T) {
	b := newBook(t)
	s := spec(t, "c1", "alice", "100", 200)
	s.Locked = money(t, "1176.000000") // 100 x (10 x 1.2) x 0.98, computed by the use case
	evs := post(t, b, s, t0)
	if got := as[events.CommitmentPosted](t, evs, 0).Locked; !got.Equal(s.Locked) {
		t.Fatalf("Locked = %s, want %s", got, s.Locked)
	}
	v, _ := b.Commitment(s.ID)
	if !v.Locked.Equal(s.Locked) {
		t.Fatalf("view Locked = %s", v.Locked)
	}
}

func TestFR_COM_05_AddCapacityDuringWindowJoinsUnderPricePriority(t *testing.T) {
	b := activeBook(t, [3]string{"a", "100", "300"})
	// During A's window the provider adds a new commitment starting later.
	later := winStart.Add(10 * time.Hour)
	post(t, b, specWin(t, "b", "prov-b", "100", 100, later, winEnd), winStart.Add(time.Hour))
	if _, err := b.Activate(winStart.Add(time.Hour), price(t, "10")); err != nil {
		t.Fatal(err)
	}
	if v, _ := b.Commitment(cid("b")); v.State != CommitmentStatePosted {
		t.Fatalf("b state before its window = %v", v.State)
	}
	activate(t, b, later)
	// Both are now active; the cheaper (lower discount) b is drawn first.
	evs := reserve(t, b, "r1", "150", later)
	r := of[events.CapacityReserved](evs)[0]
	if len(r.Slices) != 2 || r.Slices[0].CommitmentID != cid("b") || r.Slices[1].CommitmentID != cid("a") {
		t.Fatalf("slices = %+v, want b then a", r.Slices)
	}
	wantQty(t, r.Slices[0].Quantity, "100")
	wantQty(t, r.Slices[1].Quantity, "50")
}

func TestFR_COM_04_CancelBeforeWindowStartRaisesCancelledAndPrunes(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "c1", "alice", "100", 200), t0)
	now := t0.Add(30 * time.Minute)
	evs, err := b.Cancel(cid("c1"), now)
	evs = must(t, evs, err)
	wantNames(t, evs, events.NameCommitmentCancelled)
	c := as[events.CommitmentCancelled](t, evs, 0)
	checkMeta(t, c, now)
	if c.CommitmentID != cid("c1") || c.ProviderID != pid("alice") || c.Asset != mustAsset(t) {
		t.Fatalf("cancelled event = %+v", c)
	}
	if _, ok := b.Commitment(cid("c1")); ok || b.LiveCount() != 0 {
		t.Fatal("cancelled commitment must leave the live set")
	}
	// A cancelled commitment contributes no capacity even if its window starts.
	activate(t, b, winStart)
	if len(b.Curve(winStart)) != 0 {
		t.Fatal("cancelled commitment shows in curve")
	}
}

func TestFR_COM_04_CancelAfterWindowStartIsWindowBinding(t *testing.T) {
	b := activeBook(t, [3]string{"c1", "100", "200"})
	for _, now := range []time.Time{winStart, winStart.Add(time.Hour)} {
		evs, err := b.Cancel(cid("c1"), now)
		wantErr(t, err, shared.ErrWindowBinding)
		if len(evs) != 0 {
			t.Fatal("rejected cancel raised events")
		}
	}
	if v, ok := b.Commitment(cid("c1")); !ok || v.State != CommitmentStateActive {
		t.Fatal("rejected cancel changed the commitment")
	}
}

func TestI2_CancelAtWindowStartBeforeActivateIsWindowBinding(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "c1", "alice", "100", 200), t0)
	_, err := b.Cancel(cid("c1"), winStart) // Posted, window started, Activate not yet run
	wantErr(t, err, shared.ErrWindowBinding)
	// One nanosecond before start is still cancellable.
	if _, err := b.Cancel(cid("c1"), winStart.Add(-time.Nanosecond)); err != nil {
		t.Fatalf("cancel just before start: %v", err)
	}
}

func TestFR_COM_04_ReduceAfterWindowStartIsWindowBinding(t *testing.T) {
	b := activeBook(t, [3]string{"c1", "100", "200"})
	_, err := b.Reduce(cid("c1"), qty(t, "50"), winStart.Add(time.Minute))
	wantErr(t, err, shared.ErrWindowBinding)
	wantQty(t, mustView(t, b, "c1").Quantity, "100")

	b2 := newBook(t)
	post(t, b2, spec(t, "p1", "alice", "100", 200), t0)
	_, err = b2.Reduce(cid("p1"), qty(t, "50"), winStart) // Posted but window started
	wantErr(t, err, shared.ErrWindowBinding)
}

func TestFR_COM_04_CancelAndReduceUnknownIDAreNotFound(t *testing.T) {
	b := newBook(t)
	_, err := b.Cancel(cid("nope"), t0)
	wantErr(t, err, shared.ErrNotFound)
	_, err = b.Reduce(cid("nope"), qty(t, "1"), t0)
	wantErr(t, err, shared.ErrNotFound)
	post(t, b, spec(t, "c1", "alice", "100", 200), t0)
	cev, cerr := b.Cancel(cid("c1"), t0)
	must(t, cev, cerr)
	_, err = b.Cancel(cid("c1"), t0) // already pruned
	wantErr(t, err, shared.ErrNotFound)
}

func mustView(t testing.TB, b *Book, id string) CommitmentView {
	t.Helper()
	v, ok := b.Commitment(cid(id))
	if !ok {
		t.Fatalf("commitment %s not live", id)
	}
	return v
}

func TestFR_COM_04_StateMachinePostedToActiveOnly(t *testing.T) {
	// Posted -> Active at window start; no exit from Active except expiry (SRS 5.2).
	b := newBook(t)
	post(t, b, spec(t, "c1", "alice", "100", 200), t0)
	activate(t, b, winStart)
	if mustView(t, b, "c1").State != CommitmentStateActive {
		t.Fatal("not active")
	}
	if _, err := b.Cancel(cid("c1"), winStart); err == nil {
		t.Fatal("Active commitment was cancellable")
	}
	if mustView(t, b, "c1").State != CommitmentStateActive {
		t.Fatal("state changed by a rejected cancel")
	}
}

func TestD17_ActivateAtWindowStartRaisesActivatedWithFee(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "c1", "alice", "100", 200), t0) // fee 50 bp
	evs, err := b.Activate(winStart.Add(-time.Nanosecond), price(t, "10"))
	if got := must(t, evs, err); len(got) != 0 {
		t.Fatalf("activated before window start: %v", names(got))
	}
	evs, err = b.Activate(winStart, price(t, "10"))
	evs = must(t, evs, err)
	wantNames(t, evs, events.NameCommitmentActivated)
	a := as[events.CommitmentActivated](t, evs, 0)
	checkMeta(t, a, winStart)
	if a.CommitmentID != cid("c1") || a.ProviderID != pid("alice") || a.Asset != mustAsset(t) {
		t.Fatalf("activated identity = %+v", a)
	}
	if !a.ReferencePrice.Equal(price(t, "10")) {
		t.Fatalf("ReferencePrice = %s", a.ReferencePrice)
	}
	// 50 bp x 100 x 10 = 5.000000
	if !a.Fee.Equal(money(t, "5")) {
		t.Fatalf("Fee = %s, want 5.000000", a.Fee)
	}
	if mustView(t, b, "c1").State != CommitmentStateActive {
		t.Fatal("state not Active")
	}
	wantQty(t, mustView(t, b, "c1").Available, "100")
}

func TestD17_FeeRoundsUp(t *testing.T) {
	b := newBook(t)
	s := spec(t, "c1", "alice", "0.000000000000000001", 200) // one raw quantity unit
	s.Fee = bp(t, 1)
	post(t, b, s, t0)
	// 1e-18 x 3.000000 x 1bp is far below one micro-USDC: rounds up to 0.000001.
	evs, err := b.Activate(winStart, price(t, "3"))
	evs = must(t, evs, err)
	if got := as[events.CommitmentActivated](t, evs, 0).Fee; !got.Equal(money(t, "0.000001")) {
		t.Fatalf("Fee = %s, want 0.000001", got)
	}
}

func TestD17_ActivateUsesThatTicksReferencePrice(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "c1", "alice", "100", 200), t0)
	evs, err := b.Activate(winStart, price(t, "20"))
	evs = must(t, evs, err)
	if got := as[events.CommitmentActivated](t, evs, 0).Fee; !got.Equal(money(t, "10")) {
		t.Fatalf("Fee = %s, want 10.000000 (50bp x 100 x 20)", got)
	}
}

func TestD17_ActivateIsIdempotentAndOrdersByPosting(t *testing.T) {
	b := newBook(t)
	for _, id := range []string{"z", "a", "m"} { // posting order, not ID order
		post(t, b, spec(t, id, "p", "10", 100), t0)
	}
	evs := activate(t, b, winStart)
	var ids []string
	for _, a := range of[events.CommitmentActivated](evs) {
		ids = append(ids, a.CommitmentID.String())
	}
	if len(ids) != 3 || ids[0] != "z" || ids[1] != "a" || ids[2] != "m" {
		t.Fatalf("activation order = %v", ids)
	}
	if again := activate(t, b, winStart.Add(time.Minute)); len(again) != 0 {
		t.Fatalf("second Activate raised %v", names(again))
	}
}

func TestD17_ActivateInvalidReferencePrice(t *testing.T) {
	b := newBook(t)
	post(t, b, spec(t, "c1", "alice", "100", 200), t0)
	evs, err := b.Activate(winStart, shared.Price{})
	wantErr(t, err, shared.ErrInvalidValue)
	if len(evs) != 0 || mustView(t, b, "c1").State != CommitmentStatePosted {
		t.Fatal("failed Activate changed state")
	}
}

func TestD15_WindowIsACommitmentAttributeNotAKey(t *testing.T) {
	b := newBook(t)
	w2s := winStart.Add(72 * time.Hour)
	post(t, b, spec(t, "w1", "p", "10", 100), t0)
	post(t, b, specWin(t, "w2", "p", "10", 100, w2s, w2s.Add(48*time.Hour)), t0)
	if b.LiveCount() != 2 {
		t.Fatalf("one book must hold commitments of different windows, LiveCount=%d", b.LiveCount())
	}
	if !mustView(t, b, "w1").Window.Equal(window(t, winStart, winEnd)) || mustView(t, b, "w2").Window.Start() != w2s {
		t.Fatal("window attribute lost")
	}
	// Only the window that has started is usable.
	activate(t, b, winStart)
	evs := reserve(t, b, "r1", "15", winStart)
	r := of[events.CapacityReserved](evs)[0]
	wantQty(t, r.Quantity, "10")
	wantNames(t, evs, events.NameCapacityReserved, events.NameCapacityExhausted)
}

func TestD15_CloneIsIndependent(t *testing.T) {
	b := activeBook(t, [3]string{"c1", "100", "200"})
	c := b.Clone()
	reserve(t, c, "r1", "40", winStart)
	wantQty(t, mustView(t, b, "c1").Reserved, "0")
	wantQty(t, mustView(t, c, "c1").Reserved, "40")
	post(t, b, spec(t, "c2", "p", "5", 100), t0)
	if c.LiveCount() != 1 || b.LiveCount() != 2 {
		t.Fatal("clone shares commitments with original")
	}
	// A clone continues identically to the original from the same state.
	e1 := sigs(reserve(t, b.Clone(), "r2", "10", winStart))
	e2 := sigs(reserve(t, b.Clone(), "r2", "10", winStart))
	if len(e1) == 0 || e1[0] != e2[0] {
		t.Fatalf("clones diverged: %v vs %v", e1, e2)
	}
}

func TestNFR_06_EventIDsUniqueAndDeterministic(t *testing.T) {
	run := func() []events.Event {
		b := newBook(t)
		var all []events.Event
		all = append(all, post(t, b, spec(t, "c1", "alice", "100", 200), t0)...)
		all = append(all, post(t, b, spec(t, "c2", "bob", "100", 100), t0)...)
		all = append(all, activate(t, b, winStart)...)
		all = append(all, reserve(t, b, "r1", "150", winStart)...)
		evs, err := b.Tick(winStart.Add(20 * time.Minute))
		all = append(all, must(t, evs, err)...)
		all = append(all, reserve(t, b, "r2", "500", winStart.Add(21*time.Minute))...)
		return all
	}
	a, b := run(), run()
	seen := map[string]bool{}
	for _, e := range a {
		if seen[e.EventID()] {
			t.Fatalf("duplicate EventID %q", e.EventID())
		}
		seen[e.EventID()] = true
	}
	sa, sb := sigs(a), sigs(b)
	if len(sa) != len(sb) || len(sa) < 8 {
		t.Fatalf("stream lengths %d vs %d", len(sa), len(sb))
	}
	for i := range sa {
		if sa[i] != sb[i] {
			t.Fatalf("event %d differs between identical runs:\n%s\n%s", i, sa[i], sb[i])
		}
	}
}
