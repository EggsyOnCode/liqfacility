package facility_test

import (
	"errors"
	"fmt"
	"math/big"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Invariant property tests of lane L9 (SRS 3.5, 9.3). They drive the public
// services only (Capacity, Liquidation, Auction, Scheduler) over the real
// in-memory adapters and read state through the services, the store's
// read-only repos and the simulated ledger. Time moves only through the tick
// action, so the expected phase is a pure function of the clock (hard-coded
// timeline of the rig's February 2026 calendar).

type segment int

const (
	segPreClose segment = iota // Open before the Friday close
	segMarket                  // Closed or Reopening
	segPostOpen                // Open from the Monday regular open + auction
)

var (
	friClose = time.Date(2026, 2, 6, 21, 0, 0, 0, time.UTC)
	monEnd   = time.Date(2026, 2, 9, 20, 0, 0, 0, time.UTC)
)

// expectedPhase is the SRS 4.1 phase of the rig's calendar, independent of any implementation.
func expectedPhase(t time.Time) shared.MarketPhase {
	switch {
	case t.Before(friClose):
		return shared.MarketPhaseOpen
	case t.Before(apptest.SunReopen):
		return shared.MarketPhaseClosed
	case t.Before(apptest.SunReopenEnd):
		return shared.MarketPhaseReopening
	case t.Before(apptest.MonOpen):
		return shared.MarketPhaseClosed
	case t.Before(apptest.MonOpenEnd):
		return shared.MarketPhaseReopening
	}
	return shared.MarketPhaseOpen
}

func segmentOf(t time.Time) segment {
	switch {
	case t.Before(friClose):
		return segPreClose
	case t.Before(apptest.MonOpenEnd):
		return segMarket
	}
	return segPostOpen
}

type world struct {
	t         *testing.T
	rt        *rapid.T
	r         *apptest.Rig
	providers []shared.ProviderID
	liq       shared.ProviderID
	reqs      []shared.RequestID
	cmts      []cmtRef
	posN      int
	initial   map[string]string // position key -> initial collateral
	deposited map[shared.ProviderID]*big.Int
	prevState map[shared.RequestID]shared.RequestState
}

type cmtRef struct {
	prov shared.ProviderID
	id   shared.CommitmentID
}

func newWorld(t *testing.T, rt *rapid.T) *world {
	r := apptest.NewRig(t)
	w := &world{t: t, rt: rt, r: r, initial: map[string]string{}, deposited: map[shared.ProviderID]*big.Int{}, prevState: map[shared.RequestID]shared.RequestState{}}
	for _, id := range []string{apptest.Prov1, apptest.Prov2, apptest.Liq1} {
		p := r.Provider(id, "1000000")
		w.deposited[p] = big.NewInt(1_000_000_000_000)
		if id == apptest.Liq1 {
			w.liq = p
		} else {
			w.providers = append(w.providers, p)
		}
	}
	r.Tick() // records the Open phase at the start instant
	return w
}

// allowed domain errors of a command; anything else (ErrConflict, unimplemented, ...) fails the property.
func (w *world) okErr(what string, err error, extra ...error) {
	if err == nil {
		return
	}
	for _, e := range append([]error{shared.ErrInvalidTransition, shared.ErrNotFound, shared.ErrWindowBinding, shared.ErrInsufficientEscrow, shared.ErrStalePrice, shared.ErrInvalidValue}, extra...) {
		if errors.Is(err, e) {
			return
		}
	}
	w.rt.Fatalf("%s returned an error outside the domain set: %v", what, err)
}

func (w *world) refreshPrice(rt *rapid.T) {
	p := rapid.IntRange(70, 130).Draw(rt, "price")
	w.r.Price(w.r.Asset, fmt.Sprint(p))
}

func (w *world) submit(rt *rapid.T) {
	r := w.r
	w.posN++
	pos := fmt.Sprintf("pos-%d", w.posN)
	venue := []string{apptest.Venue1, apptest.Venue2}[rapid.IntRange(0, 1).Draw(rt, "venue")]
	qty := rapid.IntRange(1, 40).Draw(rt, "submitQty")
	r.Position(venue, pos, "100", "5000", 8500)
	w.initial[venue+"/"+pos] = "100"
	before := r.Count(events.NameLiquidationRequested)
	phase := expectedPhase(r.Now())
	id, err := r.Submit(venue, pos, fmt.Sprint(qty), 1000)
	if phase == shared.MarketPhaseOpen {
		// I6: requests are rejected with ErrMarketOpen when Open and nothing is created.
		if !errors.Is(err, shared.ErrMarketOpen) {
			rt.Fatalf("I6: Submit while Open returned %v, want ErrMarketOpen", err)
		}
		if r.Count(events.NameLiquidationRequested) != before {
			rt.Fatalf("I6: a rejected Submit raised LiquidationRequested")
		}
		return
	}
	if errors.Is(err, shared.ErrMarketOpen) {
		rt.Fatalf("I6: Submit rejected with ErrMarketOpen while phase is %s", phase)
	}
	w.okErr("Submit", err)
	if err == nil {
		w.reqs = append(w.reqs, id)
	}
}

func (w *world) cure(rt *rapid.T) {
	if len(w.reqs) == 0 {
		return
	}
	id := rapid.SampledFrom(w.reqs).Draw(rt, "cureReq")
	v := w.r.Status(id)
	err := w.r.F.Liquidation.Cure(w.r.Ctx, app.CureLiquidation{IdempotencyKey: fmt.Sprintf("cure-%s-%d", id, w.r.UoW.Calls()), VenueID: v.VenueID, RequestID: id})
	w.okErr("Cure", err)
}

func (w *world) cancel(rt *rapid.T) {
	if len(w.reqs) == 0 {
		return
	}
	id := rapid.SampledFrom(w.reqs).Draw(rt, "cancelReq")
	v := w.r.Status(id)
	err := w.r.F.Liquidation.Cancel(w.r.Ctx, app.CancelLiquidation{IdempotencyKey: fmt.Sprintf("cancel-%s-%d", id, w.r.UoW.Calls()), VenueID: v.VenueID, RequestID: id, Reason: shared.CancelReasonVenueCancelled})
	w.okErr("Cancel", err)
}

func (w *world) post(rt *rapid.T) {
	r := w.r
	prov := rapid.SampledFrom(w.providers).Draw(rt, "postProv")
	qty := rapid.IntRange(1, 60).Draw(rt, "postQty")
	disc := int64(rapid.IntRange(50, 1500).Draw(rt, "postDisc"))
	cmd := r.CommitCmd(fmt.Sprintf("post-%d-%d", r.UoW.Calls(), qty), prov, r.Asset, fmt.Sprint(qty), disc)
	start := r.Now().Add(time.Hour + time.Duration(rapid.IntRange(0, 120).Draw(rt, "postLead"))*time.Minute)
	if !start.Before(apptest.WindowEnd) {
		return
	}
	cmd.Window = apptest.Window(w.t, start, apptest.WindowEnd)
	id, err := r.F.Capacity.PostCommitment(r.Ctx, cmd)
	w.okErr("PostCommitment", err)
	if err == nil {
		w.cmts = append(w.cmts, cmtRef{prov, id})
	}
}

func (w *world) cancelCommitment(rt *rapid.T) {
	if len(w.cmts) == 0 {
		return
	}
	c := rapid.SampledFrom(w.cmts).Draw(rt, "cancelCmt")
	err := w.r.F.Capacity.CancelCommitment(w.r.Ctx, app.CancelCommitment{IdempotencyKey: fmt.Sprintf("cc-%s-%d", c.id, w.r.UoW.Calls()), ProviderID: c.prov, Asset: w.r.Asset, CommitmentID: c.id})
	w.okErr("CancelCommitment", err)
}

func (w *world) bid(rt *rapid.T) {
	price := rapid.IntRange(80, 100).Draw(rt, "bidPrice")
	qty := rapid.IntRange(1, 40).Draw(rt, "bidQty")
	_, err := w.r.F.Auction.PlaceBid(w.r.Ctx, app.PlaceBid{
		IdempotencyKey: fmt.Sprintf("bid-%d-%d", w.r.UoW.Calls(), qty), ProviderID: w.liq, Asset: w.r.Asset,
		LimitPrice: apptest.P(w.t, fmt.Sprint(price)), Quantity: apptest.Q(w.t, fmt.Sprint(qty)),
	})
	w.okErr("PlaceBid", err, shared.ErrMarketOpen)
}

var tickSteps = []time.Duration{
	30 * time.Second, time.Minute, 5 * time.Minute, 14 * time.Minute, 20 * time.Minute,
	time.Hour, 3 * time.Hour, 10 * time.Hour,
}

func (w *world) tick(rt *rapid.T) {
	r := w.r
	d := rapid.SampledFrom(tickSteps).Draw(rt, "tickStep")
	next := r.Now().Add(d)
	if next.After(monEnd) {
		return
	}
	r.At(next)
	w.refreshPrice(rt)
	if err := r.TickErr(); err != nil {
		rt.Fatalf("Tick(%s): %v", next.Format(time.RFC3339), err)
	}
}

// step runs one random action and then checks every invariant.
func (w *world) step(rt *rapid.T) {
	r := w.r
	startAt := r.Now()
	mark := r.Mark()
	snapshot := w.snapshotStates()
	// keep the price fresh at the command instant
	w.r.Price(r.Asset, w.currentPrice())
	actions := []func(*rapid.T){w.submit, w.submit, w.cure, w.cancel, w.post, w.cancelCommitment, w.bid, w.tick, w.tick}
	rapid.SampledFrom(actions).Draw(rt, "action")(rt)

	w.checkI6(rt, startAt, mark)
	w.checkI1(rt)
	w.checkI5(rt, snapshot, mark)
	w.checkI7(rt)
	w.prevState = w.snapshotStates()
}

func (w *world) currentPrice() string {
	obs, err := w.r.Prices.Latest(w.r.Ctx, w.r.Asset)
	if err != nil {
		w.rt.Fatalf("price: %v", err)
	}
	return obs.Price.String()
}

func (w *world) snapshotStates() map[shared.RequestID]shared.RequestState {
	out := map[shared.RequestID]shared.RequestState{}
	for _, id := range w.reqs {
		out[id] = w.r.Status(id).State
	}
	return out
}

func newEvents(r *apptest.Rig, from int) []events.DomainEvent {
	all := r.Store.Events()
	if from >= len(all) {
		return nil
	}
	return all[from:]
}

// I6: no reservation and no fill decision is raised during a step that stays inside one Open stretch.
func (w *world) checkI6(rt *rapid.T, startAt time.Time, mark int) {
	endAt := w.r.Now()
	if expectedPhase(startAt) != shared.MarketPhaseOpen || expectedPhase(endAt) != shared.MarketPhaseOpen || segmentOf(startAt) != segmentOf(endAt) {
		return
	}
	for _, e := range newEvents(w.r, mark) {
		switch e.Name() {
		case events.NameCapacityReserved, events.NameLiquidationSettling, events.NameLiquidationEnteredAuction:
			rt.Fatalf("I6: %s raised while the phase was Open (%s to %s)", e.Name(), startAt.Format(time.RFC3339), endAt.Format(time.RFC3339))
		}
	}
}

// I1: reserved + consumed <= committed for every commitment; escrow locked <= total.
func (w *world) checkI1(rt *rapid.T) {
	r := w.r
	err := r.Store.Do(r.Ctx, func(tx ports.Tx) error {
		b, _, err := tx.CapacityBooks().Load(r.Ctx, r.Asset)
		if errors.Is(err, shared.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, c := range b.Commitments() {
			sum, err := c.Reserved.Add(c.Consumed)
			if err != nil {
				return err
			}
			if sum.Cmp(c.Quantity) > 0 {
				return fmt.Errorf("I1: commitment %s reserved %s + consumed %s > committed %s", c.ID, c.Reserved, c.Consumed, c.Quantity)
			}
		}
		return nil
	})
	if err != nil {
		rt.Fatalf("%v", err)
	}
	for _, p := range append([]shared.ProviderID{w.liq}, w.providers...) {
		bal := r.Balance(p)
		if bal.Locked.Cmp(bal.Total) > 0 {
			rt.Fatalf("I1: provider %s locked %s > total %s", p, bal.Locked, bal.Total)
		}
	}
}

// I5: a request is never reserved ahead of an earlier queued request of the same asset
// (every request is eligible at its submission instant, so (eligibility, sequence) is submission order).
func (w *world) checkI5(rt *rapid.T, before map[shared.RequestID]shared.RequestState, mark int) {
	for _, e := range newEvents(w.r, mark) {
		ev, ok := e.(events.CapacityReserved)
		if !ok {
			continue
		}
		b := w.r.Status(ev.RequestID)
		for _, id := range w.reqs {
			if id == ev.RequestID || before[id] != shared.RequestStateQueued {
				continue
			}
			a := w.r.Status(id)
			if a.Asset != b.Asset || a.State != shared.RequestStateQueued || a.UpdatedAt.After(w.r.Now()) {
				continue
			}
			if a.Sequence.Cmp(b.Sequence) < 0 && !a.EligibleAt.After(b.EligibleAt) {
				rt.Fatalf("I5: request %s (seq %v) was reserved while earlier request %s (seq %v) stayed queued", ev.RequestID, b.Sequence, id, a.Sequence)
			}
		}
	}
}

// I7: tokens are conserved (position + providers' collateral = initial) and money never appears
// out of nothing (venues received no more than providers lost; escrow agrees with the ledger).
func (w *world) checkI7(rt *rapid.T) {
	r := w.r
	total := new(big.Int)
	for k := range w.initial {
		venue, pos := splitPair(k)
		st, ok := r.Ledger.Position(shared.VenueID(venue), shared.PositionID(pos))
		if !ok {
			rt.Fatalf("I7: position %s vanished", k)
		}
		total.Add(total, st.Collateral.Units())
	}
	held := new(big.Int)
	for _, p := range append([]shared.ProviderID{w.liq}, w.providers...) {
		held.Add(held, r.Ledger.CollateralOf(p, r.Asset).Units())
	}
	initial := new(big.Int)
	for range w.initial {
		initial.Add(initial, apptestUnits(w.t, "100"))
	}
	if new(big.Int).Add(total, held).Cmp(initial) != 0 {
		rt.Fatalf("I7: tokens not conserved: positions %s + providers %s != initial %s", total, held, initial)
	}
	left := new(big.Int)
	for _, p := range append([]shared.ProviderID{w.liq}, w.providers...) {
		bal, err := r.Settle.Balances(r.Ctx, p)
		if err != nil {
			rt.Fatalf("Balances: %v", err)
		}
		if got := r.Balance(p); got.Total.Cmp(bal.Total) != 0 || got.Locked.Cmp(bal.Locked) != 0 {
			rt.Fatalf("I7: escrow view %s/%s differs from the ledger %s/%s for %s", got.Total, got.Locked, bal.Total, bal.Locked, p)
		}
		left.Add(left, new(big.Int).Sub(w.deposited[p], bal.Total.Micros()))
	}
	received := new(big.Int)
	for _, v := range []string{apptest.Venue1, apptest.Venue2} {
		received.Add(received, r.Ledger.VenueReceived(shared.VenueID(v)).Micros())
	}
	if received.Cmp(left) > 0 {
		rt.Fatalf("I7: venues received %s but providers only paid %s", received, left)
	}
}

func apptestUnits(t *testing.T, s string) *big.Int { return apptest.Q(t, s).Units() }

func splitPair(k string) (string, string) {
	for i := range k {
		if k[i] == '/' {
			return k[:i], k[i+1:]
		}
	}
	return k, ""
}

func runInvariantMachine(t *testing.T, steps int) {
	rapid.Check(t, func(rt *rapid.T) {
		w := newWorld(t, rt)
		// two weekend commitments so reservations are possible from the first Closed instant
		w.cmts = append(w.cmts, cmtRef{w.providers[0], w.r.Commit(w.providers[0], "30", 300)})
		w.cmts = append(w.cmts, cmtRef{w.providers[1], w.r.Commit(w.providers[1], "30", 700)})
		n := rapid.IntRange(10, steps).Draw(rt, "steps")
		for i := 0; i < n; i++ {
			w.step(rt)
		}
		// drain: tick through the rest of the timeline so every request reaches a stable state
		for w.r.Now().Before(monEnd) {
			w.r.At(w.r.Now().Add(15 * time.Minute))
			w.r.Price(w.r.Asset, w.currentPrice())
			w.r.Tick()
			w.checkI1(rt)
			w.checkI7(rt)
		}
	})
}

func TestI1_NoOverReservationUnderRandomInterleavings(t *testing.T) {
	runInvariantMachine(t, 60)
}

func TestI5_FIFOFairnessUnderRandomInterleavings(t *testing.T) {
	runInvariantMachine(t, 60)
}

func TestI7_ConservationUnderRandomInterleavings(t *testing.T) {
	runInvariantMachine(t, 60)
}

// TestI6_PhaseGatingUnderRandomInterleavings uses longer sequences so both Open stretches
// and both Reopening windows are crossed.
func TestI6_PhaseGatingUnderRandomInterleavings(t *testing.T) {
	runInvariantMachine(t, 120)
}

func TestI6_SubmitWhileOpenIsRejectedAndWhileClosedAccepted(t *testing.T) {
	r := apptest.NewRig(t)
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	before := r.Count(events.NameLiquidationRequested)
	_, err := r.Submit(apptest.Venue1, "pos-1", "5", 500)
	apptest.WantErr(t, err, shared.ErrMarketOpen)
	if r.Count(events.NameLiquidationRequested) != before {
		t.Fatal("I6: a rejected request must raise no event")
	}
	r.GoClosed()
	if _, err := r.Submit(apptest.Venue1, "pos-1", "5", 500); err != nil {
		t.Fatalf("I6: Submit while Closed: %v", err)
	}
	r.TickAt(apptest.MonOpenEnd)
	r.Position(apptest.Venue1, "pos-2", "100", "5000", 8500)
	_, err = r.Submit(apptest.Venue1, "pos-2", "5", 500)
	apptest.WantErr(t, err, shared.ErrMarketOpen)
}
