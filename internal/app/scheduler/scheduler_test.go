package scheduler_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func phaseEvents(r *apptest.Rig) []events.MarketPhaseChanged {
	return apptest.Of[events.MarketPhaseChanged](r)
}

func TestFR_MKT_05_FirstTickRecordsThePhaseWithoutEmittingATransition(t *testing.T) {
	r := apptest.NewRig(t)
	r.Tick()
	if n := r.Count(events.NameMarketPhaseChanged); n != 0 {
		t.Fatalf("MarketPhaseChanged events = %d on the first tick, want 0 (D-52)", n)
	}
	st := r.SchedulerState()
	if !st.Cursor.Equal(apptest.Fri1500) {
		t.Fatalf("cursor = %v, want the tick instant", st.Cursor)
	}
	a, ok := r.PhaseOf(r.Asset)
	if !ok || a.Phase != shared.MarketPhaseOpen || !a.PublishedAt.Equal(apptest.Fri1500) {
		t.Fatalf("asset state = %+v, want Open published at the tick", a)
	}
	if want := apptest.WindowStart.Add(5 * time.Minute); !a.ValidUntil.Equal(want) {
		t.Fatalf("validUntil = %v, want the next transition (the 16:00 close) plus the 5 minute margin = %v", a.ValidUntil, want)
	}
}

func TestD52_PersistedAssetStatesAreInAscendingAssetOrder(t *testing.T) {
	r := apptest.NewRig(t, apptest.WithSecondAsset())
	r.Tick()
	st := r.SchedulerState()
	if len(st.Assets) != 2 || st.Assets[0].Asset != r.Asset2 || st.Assets[1].Asset != r.Asset {
		t.Fatalf("assets = %+v, want NVDAx then TSLAx", st.Assets)
	}
	pubs := r.Venue.Publications()
	if len(pubs) != 2 || pubs[0].Asset != r.Asset2 || pubs[1].Asset != r.Asset {
		t.Fatalf("publications = %+v, want one per asset in ascending asset order (D-67c)", pubs)
	}
}

func TestFR_MKT_05_TransitionsAreEmittedOnceInOrderWithTheirTriggers(t *testing.T) {
	r := apptest.NewRig(t)
	r.Tick()
	r.TickAt(time.Date(2026, 2, 9, 2, 0, 0, 0, time.UTC)) // Monday 02:00Z, after the Sunday window
	evs := phaseEvents(r)
	if len(evs) != 3 {
		t.Fatalf("transitions = %d, want 3: close, Sunday resumption, end of the Reopening window", len(evs))
	}
	want := []struct {
		at       time.Time
		from, to shared.MarketPhase
		trigger  events.ReopeningTrigger
	}{
		{apptest.WindowStart, shared.MarketPhaseOpen, shared.MarketPhaseClosed, events.ReopeningTriggerNone},
		{apptest.SunReopen, shared.MarketPhaseClosed, shared.MarketPhaseReopening, events.ReopeningTriggerWeekendResumption},
		{apptest.SunReopenEnd, shared.MarketPhaseReopening, shared.MarketPhaseClosed, events.ReopeningTriggerNone},
	}
	ids := map[string]bool{}
	for i, w := range want {
		e := evs[i]
		if !e.OccurredAt().Equal(w.at) || e.From != w.from || e.To != w.to || e.Trigger != w.trigger || e.Asset != r.Asset {
			t.Fatalf("transition %d = %+v, want %v %s->%s %q", i, e, w.at, w.from, w.to, w.trigger)
		}
		if e.AggregateID() != r.Asset.String() || ids[e.EventID()] {
			t.Fatalf("event %d: aggregate %q id %q (must be unique)", i, e.AggregateID(), e.EventID())
		}
		ids[e.EventID()] = true
		if !e.ValidUntil.After(e.OccurredAt()) {
			t.Fatalf("validUntil %v must be after the transition %v", e.ValidUntil, e.OccurredAt())
		}
	}
	r.TickAt(time.Date(2026, 2, 9, 2, 0, 0, 0, time.UTC))
	if len(phaseEvents(r)) != 3 {
		t.Fatal("a repeated tick must not emit a transition again")
	}
}

func TestFR_MKT_05_RestartEmitsEachTransitionExactlyOnce(t *testing.T) {
	r := apptest.NewRig(t)
	r.At(apptest.WindowStart.Add(-time.Hour))
	r.Price(r.Asset, "100")
	r.Tick()
	r.Restart()
	r.TickAt(apptest.WindowStart) // the close
	if got := r.Count(events.NameMarketPhaseChanged); got != 1 {
		t.Fatalf("transitions after the first tick = %d, want 1", got)
	}
	r.Restart()
	r.Tick() // the same instant after a restart
	r.Restart()
	r.TickAt(apptest.WindowStart.Add(time.Minute))
	if got := r.Count(events.NameMarketPhaseChanged); got != 1 {
		t.Fatalf("transitions after restarts = %d, want exactly 1 (FR-MKT-05)", got)
	}
}

func TestFR_MKT_04_RegularOpenRaisesAReopeningEventAndTheWindowEndsInOpen(t *testing.T) {
	r := apptest.NewRig(t)
	r.GoClosed()
	r.TickAt(apptest.MonOpenEnd.Add(time.Minute))
	var got []events.MarketPhaseChanged
	for _, e := range phaseEvents(r) {
		if !e.OccurredAt().Before(apptest.MonOpen) {
			got = append(got, e)
		}
	}
	if len(got) != 2 {
		t.Fatalf("transitions from Monday 14:30Z = %+v, want Closed->Reopening and Reopening->Open", got)
	}
	if got[0].Trigger != events.ReopeningTriggerRegularOpen || got[0].To != shared.MarketPhaseReopening || !got[0].OccurredAt().Equal(apptest.MonOpen) {
		t.Fatalf("first = %+v", got[0])
	}
	if got[1].To != shared.MarketPhaseOpen || !got[1].OccurredAt().Equal(apptest.MonOpenEnd) {
		t.Fatalf("second = %+v", got[1])
	}
}

func TestFR_MKT_03_HaltAndResumptionBetweenTicksAreNotMissed(t *testing.T) {
	r := apptest.NewRig(t)
	r.At(time.Date(2026, 2, 9, 16, 59, 0, 0, time.UTC)) // Monday, session open since 14:30Z
	r.Price(r.Asset, "100")
	r.Tick()
	start, resume := time.Date(2026, 2, 9, 17, 0, 0, 0, time.UTC), time.Date(2026, 2, 9, 17, 30, 0, 0, time.UTC)
	r.Halts.Add(schedule.Halt{Asset: r.Asset, Start: start, Resumption: resume})
	r.TickAt(time.Date(2026, 2, 9, 18, 0, 0, 0, time.UTC)) // one tick spans the whole halt
	evs := phaseEvents(r)
	if len(evs) != 3 {
		t.Fatalf("transitions = %+v, want halt, resumption, end of the Reopening window", evs)
	}
	if evs[0].To != shared.MarketPhaseClosed || !evs[0].OccurredAt().Equal(start) {
		t.Fatalf("halt = %+v", evs[0])
	}
	if evs[1].To != shared.MarketPhaseReopening || evs[1].Trigger != events.ReopeningTriggerHaltResumption || !evs[1].OccurredAt().Equal(resume) {
		t.Fatalf("resumption = %+v", evs[1])
	}
	if evs[2].To != shared.MarketPhaseOpen || !evs[2].OccurredAt().Equal(resume.Add(15*time.Minute)) {
		t.Fatalf("end = %+v", evs[2])
	}
}

func TestD90_TickLooksBackOneAuctionDurationForHaltsThatResumedBeforeTheCursor(t *testing.T) {
	r := apptest.NewRig(t)
	start, resume := time.Date(2026, 2, 9, 17, 0, 0, 0, time.UTC), time.Date(2026, 2, 9, 17, 30, 0, 0, time.UTC)
	r.Halts.Add(schedule.Halt{Asset: r.Asset, Start: start, Resumption: resume})
	r.At(time.Date(2026, 2, 9, 17, 35, 0, 0, time.UTC)) // inside the Reopening window of the resumption
	r.Price(r.Asset, "100")
	r.Tick()
	a, _ := r.PhaseOf(r.Asset)
	if a.Phase != shared.MarketPhaseReopening {
		t.Fatalf("first tick records %s, want Reopening", a.Phase)
	}
	r.TickAt(time.Date(2026, 2, 9, 17, 50, 0, 0, time.UTC))
	evs := phaseEvents(r)
	if len(evs) != 1 || evs[0].To != shared.MarketPhaseOpen || !evs[0].OccurredAt().Equal(resume.Add(15*time.Minute)) {
		t.Fatalf("transitions = %+v, want the Reopening to Open end at 17:45Z (FR-MKT-05, D-90)", evs)
	}
	q := r.Halts.Queries()
	last := q[len(q)-1]
	if want := time.Date(2026, 2, 9, 17, 20, 0, 0, time.UTC); !last[0].Equal(want) || !last[1].Equal(time.Date(2026, 2, 9, 17, 50, 0, 0, time.UTC)) {
		t.Fatalf("HaltsBetween(%v, %v), want (cursor - 15m = 17:20Z, now) (D-90)", last[0], last[1])
	}
}

func TestFR_MKT_03_RequestsAreAcceptedDuringAHaltBecauseItIsClosed(t *testing.T) {
	r := apptest.NewRig(t)
	start := time.Date(2026, 2, 9, 17, 0, 0, 0, time.UTC)
	r.Halts.Add(schedule.Halt{Asset: r.Asset, Start: start})
	r.At(start.Add(-time.Minute))
	r.Price(r.Asset, "100")
	r.Tick()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	if _, err := r.Submit(apptest.Venue1, "pos-1", "1", 500); err == nil {
		t.Fatal("before the halt the market is Open")
	}
	r.TickAt(start.Add(time.Minute))
	if _, err := r.Submit(apptest.Venue1, "pos-1", "1", 500); err != nil {
		t.Fatalf("a halted asset is Closed and accepts requests: %v", err)
	}
}

func TestD25_PhaseIsPublishedToTheVenueWithValidUntilAtEveryTransition(t *testing.T) {
	r := apptest.NewRig(t)
	r.Tick()
	r.TickAt(apptest.WindowStart)
	pubs := r.Venue.Publications()
	if len(pubs) != 2 {
		t.Fatalf("publications = %+v, want the first-tick record and the close", pubs)
	}
	if pubs[0].Phase != shared.MarketPhaseOpen || !pubs[0].ValidUntil.Equal(apptest.WindowStart.Add(5*time.Minute)) {
		t.Fatalf("first = %+v", pubs[0])
	}
	if pubs[1].Phase != shared.MarketPhaseClosed || !pubs[1].ValidUntil.Equal(apptest.SunReopen.Add(5*time.Minute)) {
		t.Fatalf("second = %+v, want Closed until the Sunday resumption plus the margin", pubs[1])
	}
	if got := r.Venue.OraclePhase(r.Asset); got != shared.MarketPhaseClosed {
		t.Fatalf("oracle phase = %s", got)
	}
	a, _ := r.PhaseOf(r.Asset)
	if !a.ValidUntil.Equal(pubs[1].ValidUntil) || !a.PublishedAt.Equal(apptest.WindowStart) {
		t.Fatalf("persisted state %+v does not match the publication", a)
	}
}

func TestD25_OracleFailsSafeToOpenWhenTheSchedulerStopsTicking(t *testing.T) {
	r := apptest.NewRig(t)
	r.Tick()
	r.TickAt(apptest.WindowStart)
	r.At(apptest.SunReopen.Add(5*time.Minute + time.Second)) // past the validUntil, no tick
	if got := r.Venue.OraclePhase(r.Asset); got != shared.MarketPhaseOpen {
		t.Fatalf("oracle phase = %s after validUntil lapsed, want Open (D-25)", got)
	}
}

func TestD25_PhaseIsRepublishedBeforeItsValidUntilLapses(t *testing.T) {
	r := apptest.NewRig(t)
	start := time.Date(2026, 2, 9, 17, 0, 0, 0, time.UTC)
	r.Halts.Add(schedule.Halt{Asset: r.Asset, Start: start}) // open-ended halt: no transition in sight
	r.At(start.Add(time.Minute))
	r.Price(r.Asset, "100")
	r.Tick()
	first := r.Venue.Publications()
	if len(first) != 1 {
		t.Fatalf("publications = %+v", first)
	}
	horizon := first[0].ValidUntil
	r.TickAt(horizon.Add(-5*time.Minute - time.Second)) // more than the margin of validity left
	if got := len(r.Venue.Publications()); got != 1 {
		t.Fatalf("publications = %d, want no republication yet", got)
	}
	mark := r.Mark()
	r.TickAt(horizon.Add(-5 * time.Minute)) // exactly the margin left
	pubs := r.Venue.Publications()
	if len(pubs) != 2 || !pubs[1].ValidUntil.After(horizon) || pubs[1].Phase != shared.MarketPhaseClosed {
		t.Fatalf("publications = %+v, want a republication with a later validUntil", pubs)
	}
	r.WantNone(mark, events.NameMarketPhaseChanged)
}

func TestD52_TickBeforeTheCursorIsRejectedAndChangesNothing(t *testing.T) {
	r := apptest.NewRig(t)
	r.Tick()
	before := r.SchedulerState()
	err := r.F.Scheduler.Tick(r.Ctx, apptest.Fri1500.Add(-time.Minute))
	apptest.WantErr(t, err, shared.ErrInvalidValue)
	after := r.SchedulerState()
	if !after.Cursor.Equal(before.Cursor) {
		t.Fatalf("cursor moved from %v to %v", before.Cursor, after.Cursor)
	}
}

func TestFR_COM_10_FeeIsRecordedAtActivationWithThatTicksReferencePrice(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	id := r.Commit(p, "10", 300)
	r.Tick() // Friday 15:00Z: still Posted, no fee
	if r.Count(events.NameCommitmentActivated) != 0 {
		t.Fatal("a commitment is not Active before its window starts")
	}
	apptest.WantMoney(t, "fee before activation", r.Balance(p).AccruedFees, "0")
	r.At(apptest.WindowStart)
	r.Price(r.Asset, "110")
	r.Tick()
	act := apptest.Of[events.CommitmentActivated](r)
	if len(act) != 1 || act[0].CommitmentID != id || act[0].ProviderID != p {
		t.Fatalf("CommitmentActivated = %+v", act)
	}
	apptest.WantPrice(t, "reference price of the tick (D-17)", act[0].ReferencePrice, "110")
	apptest.WantMoney(t, "fee = 10 bp x 10 x 110", act[0].Fee, "1.1")
	fa := apptest.Of[events.FeeAccrued](r)
	if len(fa) != 1 || fa[0].CommitmentID != id {
		t.Fatalf("FeeAccrued = %+v", fa)
	}
	apptest.WantMoney(t, "fee accrued", fa[0].Fee, "1.1")
	apptest.WantMoney(t, "accrued fees owed", r.Balance(p).AccruedFees, "1.1")
	apptest.WantMoney(t, "escrow does not cover fees (D-17)", r.Balance(p).Locked, "1164")
	r.At(apptest.WindowStart.Add(time.Minute))
	r.Price(r.Asset, "120")
	r.Tick()
	if r.Count(events.NameCommitmentActivated) != 1 {
		t.Fatal("activation happens exactly once")
	}
}

func TestFR_COM_10_FeeRoundsUpInTheProvidersFavour(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "1", 300)
	r.At(apptest.WindowStart)
	r.Price(r.Asset, "33.333333")
	r.Tick()
	// 10 bp x 1 x 33.333333 = 0.0333333, rounded up at 6 decimals
	apptest.WantMoney(t, "fee", r.Balance(p).AccruedFees, "0.033334")
}

func TestFR_COM_08_WindowEndExpiresTheCommitmentOnceAndOnlyOnce(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	r.GoClosed()
	r.TickAt(apptest.WindowEnd.Add(-time.Second))
	if r.Count(events.NameCommitmentExpired) != 0 {
		t.Fatal("expired before the window end")
	}
	r.TickAt(apptest.WindowEnd)
	ex := apptest.Of[events.CommitmentExpired](r)
	if len(ex) != 1 {
		t.Fatalf("CommitmentExpired = %+v", ex)
	}
	apptest.WantQty(t, "expired quantity", ex[0].ExpiredQuantity, "10")
	apptest.WantQty(t, "consumed quantity", ex[0].ConsumedQuantity, "0")
	r.TickAt(apptest.WindowEnd.Add(time.Minute))
	if r.Count(events.NameCommitmentExpired) != 1 {
		t.Fatal("a commitment expires once")
	}
	cur, err := r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, apptest.WindowEnd)
	apptest.NoErr(t, err)
	if len(cur.Tiers) != 0 {
		t.Fatalf("curve after expiry = %+v", cur.Tiers)
	}
}

func TestD60_CommitmentWithASettlingSliceExpiresOnlyAfterTheSliceResolves(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.Settle.FailAllExecute()
	r.At(apptest.WindowEnd.Add(-5 * time.Second))
	r.Price(r.Asset, "100")
	r.Tick()
	req := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500) // Settling, attempt 1 at 14:29:55
	r.Tick()
	r.At(apptest.WindowEnd.Add(-3 * time.Second))
	r.Price(r.Asset, "100")
	r.Tick() // attempt 2
	r.At(apptest.WindowEnd.Add(-1 * time.Second))
	r.Price(r.Asset, "100")
	r.Tick() // attempt 3
	r.At(apptest.WindowEnd)
	r.Price(r.Asset, "100")
	r.Tick() // the window ends while the slice is Settling
	if r.Count(events.NameCommitmentExpired) != 0 {
		t.Fatal("a commitment with a Settling slice does not expire (D-60, D-L2-07)")
	}
	r.WantState(req, shared.RequestStateSettling)
	apptest.WantMoney(t, "lock untouched", r.Balance(p).Locked, "1164")
	r.At(apptest.WindowEnd.Add(time.Second))
	r.Price(r.Asset, "100")
	r.Tick() // attempt 4 fails: the slice is released
	r.At(apptest.WindowEnd.Add(2 * time.Second))
	r.Price(r.Asset, "100")
	r.Tick() // and the commitment can expire
	if r.Count(events.NameSettlementFailed) != 1 {
		t.Fatalf("SettlementFailed count = %d", r.Count(events.NameSettlementFailed))
	}
	if r.Count(events.NameCommitmentExpired) != 1 {
		t.Fatalf("CommitmentExpired count = %d, want 1 once the slice resolved", r.Count(events.NameCommitmentExpired))
	}
	apptest.WantMoney(t, "lock released after expiry", r.Balance(p).Locked, "0")
}

func TestD58_ReconciliationRunsAtTheConfiguredInterval(t *testing.T) {
	r := apptest.NewRig(t)
	r.Provider(apptest.Prov1, "1000")
	count := func() int { return len(r.Settle.Of(apptest.KindBalances)) }
	base := count()
	r.Tick()
	if count()-base != 1 {
		t.Fatalf("Settlement.Balances calls at the first tick = %d, want 1 (the job has never run)", count()-base)
	}
	st := r.SchedulerState()
	if !st.LastReconciledAt.Equal(apptest.Fri1500) {
		t.Fatalf("LastReconciledAt = %v", st.LastReconciledAt)
	}
	r.TickAt(apptest.Fri1500.Add(5*time.Minute - time.Second))
	if count()-base != 1 {
		t.Fatalf("calls = %d before the interval elapsed, want 1", count()-base)
	}
	r.TickAt(apptest.Fri1500.Add(5 * time.Minute))
	if count()-base != 2 {
		t.Fatalf("calls = %d at the interval, want 2", count()-base)
	}
	if got := r.SchedulerState().LastReconciledAt; !got.Equal(apptest.Fri1500.Add(5 * time.Minute)) {
		t.Fatalf("LastReconciledAt = %v", got)
	}
}

func TestD58_ReconciliationRunsAfterARestartOnlyWhenDue(t *testing.T) {
	r := apptest.NewRig(t)
	r.Provider(apptest.Prov1, "1000")
	r.Tick()
	n := len(r.Settle.Of(apptest.KindBalances))
	r.Restart()
	r.TickAt(apptest.Fri1500.Add(time.Minute))
	if got := len(r.Settle.Of(apptest.KindBalances)); got != n {
		t.Fatalf("Balances calls = %d after a restart one minute later, want %d: the last run is persisted", got, n)
	}
}

func TestFR_LIQ_11_QueuedRequestsAreReturnedToTheVenueAfterTheRegularOpenAuction(t *testing.T) {
	r := apptest.NewRig(t)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	req := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500) // no capacity: queued
	r.TickAt(apptest.SunReopen)
	r.TickAt(apptest.SunReopenEnd) // no bids: the order requeues, the phase is Closed
	r.WantState(req, shared.RequestStateQueued)
	r.WantNone(0, events.NameLiquidationReturnedToVenue)
	r.TickAt(apptest.MonOpen) // the regular open opens the second auction
	r.WantState(req, shared.RequestStateInAuction)
	if got := r.Count(events.NameAuctionOpened); got != 2 {
		t.Fatalf("AuctionOpened count = %d, want the Sunday and the Monday auction", got)
	}
	mark := r.Mark()
	r.TickAt(apptest.MonOpenEnd) // clears with no bids, then the phase becomes Open
	r.WantState(req, shared.RequestStateReturnedToVenue)
	// D-67(d): the interim requeue is raised first, then the return, after the clear and the transition
	r.WantSubsequence(mark, events.NameAuctionCleared, events.NameLiquidationQueued, events.NameMarketPhaseChanged, events.NameLiquidationReturnedToVenue)
	ret := apptest.Of[events.LiquidationReturnedToVenue](r)
	if len(ret) != 1 || ret[0].RequestID != req {
		t.Fatalf("LiquidationReturnedToVenue = %+v", ret)
	}
	apptest.WantQty(t, "returned quantity", ret[0].Quantity, "10")
	if r.VenuePosition(apptest.Venue1, "pos-1").Queued {
		t.Fatal("the mark is cleared once the request left the facility (D-65)")
	}
	ns := r.Notifications(req)
	if ns[len(ns)-1].To != shared.RequestStateReturnedToVenue {
		t.Fatalf("notifications = %+v", ns)
	}
	_, err := r.Submit(apptest.Venue1, "pos-1", "1", 500)
	apptest.WantErr(t, err, shared.ErrMarketOpen)
}

func TestD67_ReservationExpiringWhileOpenIsReturnedToTheVenueNotQueued(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	cmd := r.CommitCmd("k", p, r.Asset, "10", 300)
	cmd.Window = apptest.Window(t, apptest.WindowStart, time.Date(2026, 2, 9, 20, 0, 0, 0, time.UTC))
	_, err := r.F.Capacity.PostCommitment(r.Ctx, cmd)
	apptest.NoErr(t, err)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.TickAt(apptest.MonOpen) // Reopening
	r.At(apptest.MonOpen.Add(14 * time.Minute))
	r.PriceAt(r.Asset, "100", r.Now().Add(-61*time.Second)) // stale: the request stays Reserved
	req := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.WantState(req, shared.RequestStateReserved)
	r.At(apptest.MonOpenEnd)
	r.PriceAt(r.Asset, "100", r.Now().Add(-61*time.Second))
	r.Tick() // Open now
	mark := r.Mark()
	r.At(apptest.MonOpen.Add(14*time.Minute + 15*time.Minute + time.Second)) // the TTL lapses while Open
	r.PriceAt(r.Asset, "100", r.Now().Add(-61*time.Second))
	r.Tick()
	r.WantState(req, shared.RequestStateReturnedToVenue)
	r.WantNone(mark, events.NameLiquidationQueued)
	r.WantSubsequence(mark, events.NameReservationReleased, events.NameLiquidationReturnedToVenue)
}

func TestD67_AssetsAreProcessedInAscendingOrderAndSettlementRunsAfterTheTransitions(t *testing.T) {
	r := apptest.NewRig(t, apptest.WithSecondAsset())
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.PositionOn(r.Asset2, apptest.Venue1, "pos-n", "100", "5000", 8500)
	r.MustSubmit(apptest.Venue1, "pos-1", "5", 500)
	cmd := r.SubmitCmd("k-n", apptest.Venue1, "pos-n", "5", 500)
	cmd.Asset = r.Asset2
	_, err := r.F.Liquidation.Submit(r.Ctx, cmd)
	apptest.NoErr(t, err)
	r.TickAt(apptest.SunReopen)
	op := apptest.Of[events.AuctionOpened](r)
	if len(op) != 2 || op[0].Asset != r.Asset2 || op[1].Asset != r.Asset {
		t.Fatalf("AuctionOpened = %+v, want NVDAx before TSLAx (ascending asset order)", op)
	}
}

func TestD61_TickAtTheCursorInstantStillRunsDueSettlements(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	req := r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.WantState(req, shared.RequestStateSettling)
	r.Tick() // the same instant as the previous tick
	r.WantState(req, shared.RequestStateFilled)
}

func TestNFR_02_TickIsDeterministicForTheSameInputs(t *testing.T) {
	run := func() string {
		r := apptest.NewRig(t)
		r.Provider(apptest.Prov1, "100000")
		r.Commit(apptest.Prov1, "10", 300)
		r.GoClosed()
		r.TickAt(apptest.SunReopenEnd.Add(time.Hour))
		return r.Fingerprint()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("two runs differ:\n%s\n---\n%s", a, b)
	}
}
