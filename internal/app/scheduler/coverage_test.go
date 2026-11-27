package scheduler_test

import (
	"sort"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Stage 6 (D-107, FR-COV-01/05/06/12): the scheduler publishes each asset's coverage. The rig calendar:
// Fri 2026-02-06 21:00Z close, Sunday 20:00 NY reopening Mon 01:00Z-01:15Z, regular open Mon 14:30Z-14:45Z.
// The closed window of an asset is the maximal stretch of non-Open phases (PROVISIONAL D-113): Fri 21:00Z to Mon 14:45Z.

var (
	friClose  = apptest.WindowStart
	monReopen = apptest.MonOpenEnd // end of the weekend window: Reopening -> Open
)

func covRig(t *testing.T, opts ...apptest.Option) *apptest.Rig {
	t.Helper()
	all := append([]apptest.Option{apptest.WithCoverageVenue(), apptest.WithConfig(apptest.CoverageConfig)}, opts...)
	return apptest.NewRig(t, all...)
}

func covPubs(r *apptest.Rig) []events.CoveragePublished {
	return apptest.Of[events.CoveragePublished](r)
}

func venuePubs(r *apptest.Rig) []apptest.CoveragePublication { return r.Cov.Publications() }

func utc(day, h, m int) time.Time { return time.Date(2026, 2, day, h, m, 0, 0, time.UTC) }

func intervalKey(t time.Time) string   { return "interval:" + t.UTC().Format(time.RFC3339) }
func transitionKey(t time.Time) string { return "transition:" + t.UTC().Format(time.RFC3339) }

func covMeta(t *testing.T, id string, asset shared.AssetID, at time.Time) events.Meta {
	t.Helper()
	m, err := events.NewMeta(id, asset.String(), at)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func triggers(r *apptest.Rig, asset shared.AssetID) []string {
	st, ok := r.PhaseOf(asset)
	if !ok {
		return nil
	}
	return st.CoverageTriggers
}

func has(keys []string, k string) bool {
	for _, x := range keys {
		if x == k {
			return true
		}
	}
	return false
}

// covPos reads a venue position into the coverage domain input; lltv 0 takes the venue's threshold and cap 0 means 1000 bp.
func covPos(t *testing.T, r *apptest.Rig, venue, id string, lltv, cap int64) coverage.Position {
	t.Helper()
	v := r.VenuePosition(venue, id)
	if lltv == 0 {
		lltv = v.LiquidationThreshold.Value()
	}
	if cap == 0 {
		cap = 1000
	}
	return coverage.Position{Collateral: v.Collateral, Debt: v.Debt, LiquidationLTV: apptest.BP(t, lltv), DiscountCap: apptest.BP(t, cap)}
}

// oracle is coverage.Compute (the LC1 domain function) over the inputs the test says the app must gather.
func oracle(t *testing.T, available string, positions ...coverage.Position) coverage.Result {
	t.Helper()
	res, err := coverage.Compute(coverage.Input{
		Reference: apptest.P(t, "100"), StressDropBP: apptest.BP(t, 1500), TargetBufferBP: apptest.BP(t, 500),
		Available: apptest.Q(t, available), Positions: positions,
	})
	if err != nil {
		t.Fatalf("oracle: %v", err)
	}
	return res
}

func lastPub(t *testing.T, r *apptest.Rig) apptest.CoveragePublication {
	t.Helper()
	p := venuePubs(r)
	if len(p) == 0 {
		t.Fatal("no coverage was published")
	}
	return p[len(p)-1]
}

func lastEvent(t *testing.T, r *apptest.Rig) events.CoveragePublished {
	t.Helper()
	e := covPubs(r)
	if len(e) == 0 {
		t.Fatal("no CoveragePublished event")
	}
	return e[len(e)-1]
}

func wantBP(t *testing.T, r *apptest.Rig, want int64) {
	t.Helper()
	if got := lastPub(t, r).BP; got != want {
		t.Fatalf("published coverage = %d bp, want %d", got, want)
	}
	if got := lastEvent(t, r).CoverageBP; got != want {
		t.Fatalf("CoveragePublished.CoverageBP = %d, want %d", got, want)
	}
}

// ---- FR-COV-05: interval triggers ----

func TestFR_COV_05_FirstTickPublishesTheIntervalInstantAndRaisesCoveragePublished(t *testing.T) {
	r := covRig(t)
	r.Tick() // Friday 15:00Z, a multiple of 15 minutes, market Open
	pubs, evs := venuePubs(r), covPubs(r)
	if len(pubs) != 1 || len(evs) != 1 {
		t.Fatalf("publications %d, CoveragePublished %d; want 1 and 1", len(pubs), len(evs))
	}
	if pubs[0].Asset != r.Asset || pubs[0].BP != coverage.MaxBP {
		t.Fatalf("publication = %+v, want %s at MaxBP (no positions, no stress sale)", pubs[0], r.Asset)
	}
	want := apptest.Fri1500.Add(45 * time.Minute) // computedAt + 15m interval + 30m margin
	if !pubs[0].ValidUntil.Equal(want) {
		t.Fatalf("validUntil = %v, want %v", pubs[0].ValidUntil, want)
	}
	e := evs[0]
	if e.Asset != r.Asset || e.CoverageBP != coverage.MaxBP || e.Trigger != intervalKey(apptest.Fri1500) {
		t.Fatalf("event = %+v, want asset, MaxBP and trigger %q", e, intervalKey(apptest.Fri1500))
	}
	if !e.ValidUntil.Equal(want) || !e.OccurredAt().Equal(apptest.Fri1500) || e.AggregateID() != r.Asset.String() {
		t.Fatalf("event envelope/validUntil = %v %v %q", e.ValidUntil, e.OccurredAt(), e.AggregateID())
	}
	apptest.WantPrice(t, "stress price", e.StressPrice, "85")
	apptest.WantQty(t, "stress sale", e.StressSale, "0")
	apptest.WantQty(t, "available", e.Available, "0")
	if !e.WindowStart.Equal(friClose) {
		t.Fatalf("window start = %v, want the next closed window's start %v", e.WindowStart, friClose)
	}
	if !has(triggers(r, r.Asset), intervalKey(apptest.Fri1500)) {
		t.Fatalf("persisted trigger keys = %v, want %q", triggers(r, r.Asset), intervalKey(apptest.Fri1500))
	}
}

func TestFR_COV_05_IntervalPublishesOncePerMultipleAndOnlyTheLatestInstantWhenTicksSkipSome(t *testing.T) {
	r := covRig(t)
	r.Tick()
	r.Tick() // the same instant again
	r.TickAt(utc(6, 15, 10))
	if n := len(venuePubs(r)); n != 1 {
		t.Fatalf("publications within the first interval = %d, want 1", n)
	}
	r.TickAt(utc(6, 15, 15))
	if n := len(venuePubs(r)); n != 2 || lastEvent(t, r).Trigger != intervalKey(utc(6, 15, 15)) {
		t.Fatalf("at 15:15 publications = %d, trigger %q", n, lastEvent(t, r).Trigger)
	}
	r.TickAt(utc(6, 15, 29))
	if n := len(venuePubs(r)); n != 2 {
		t.Fatalf("publications at 15:29 = %d, want 2", n)
	}
	r.TickAt(utc(6, 15, 46)) // 15:30 and 15:45 both passed; only the latest instant publishes
	if n := len(venuePubs(r)); n != 3 || lastEvent(t, r).Trigger != intervalKey(utc(6, 15, 45)) {
		t.Fatalf("after a skipped instant publications = %d, trigger %q, want 3 and %q", n, lastEvent(t, r).Trigger, intervalKey(utc(6, 15, 45)))
	}
}

func TestFR_COV_05_IntervalInstantsAreMultiplesSinceTheUnixEpochNotSinceTheFirstTick(t *testing.T) {
	r := covRig(t)
	r.TickAt(utc(6, 15, 7))
	if e := lastEvent(t, r); e.Trigger != intervalKey(utc(6, 15, 0)) {
		t.Fatalf("first tick at 15:07 carries %q, want the 15:00 instant", e.Trigger)
	}
	if v := lastPub(t, r).ValidUntil; !v.Equal(utc(6, 15, 7).Add(45 * time.Minute)) {
		t.Fatalf("validUntil = %v, want computedAt (the tick instant 15:07) + 45m", v)
	}
	r.TickAt(utc(6, 15, 14))
	if n := len(venuePubs(r)); n != 1 {
		t.Fatalf("a tick 7 minutes after the first one must not publish; publications = %d", n)
	}
	r.TickAt(utc(6, 15, 15))
	if n := len(venuePubs(r)); n != 2 {
		t.Fatalf("15:15 is the next multiple; publications = %d, want 2", n)
	}
}

func TestFR_COV_05_IntervalPublishesInEveryPhase(t *testing.T) {
	r := covRig(t)
	r.Tick()
	r.Price(r.Asset2, "100")
	steps := []struct {
		at    time.Time
		phase shared.MarketPhase
	}{
		{apptest.Fri1500, shared.MarketPhaseOpen},
		{apptest.Sat1200, shared.MarketPhaseClosed},
		{apptest.SunReopen, shared.MarketPhaseReopening},
		{utc(9, 15, 0), shared.MarketPhaseOpen},
	}
	for i, s := range steps {
		if i > 0 {
			r.TickAt(s.at)
		}
		st, _ := r.PhaseOf(r.Asset)
		if st.Phase != s.phase {
			t.Fatalf("step %d: phase %s, want %s", i, st.Phase, s.phase)
		}
		if n := len(venuePubs(r)); n != i+1 {
			t.Fatalf("step %d (%s at %v): publications = %d, want %d", i, s.phase, s.at, n, i+1)
		}
	}
}

// ---- FR-COV-05: transition into Closed ----

// haltRig is open on Monday 17:00Z (12:00 NY) with the first interval published; a halt 17:07Z-17:37Z is then announced.
func haltRig(t *testing.T) *apptest.Rig {
	t.Helper()
	r := covRig(t)
	r.At(utc(9, 17, 0))
	r.Price(r.Asset, "100")
	r.Tick()
	r.Halts.Add(schedule.Halt{Asset: r.Asset, Start: utc(9, 17, 7), Resumption: utc(9, 17, 37)})
	return r
}

func TestFR_COV_05_TransitionIntoClosedPublishesWithTheTransitionKey(t *testing.T) {
	r := haltRig(t)
	base := len(venuePubs(r))
	r.TickAt(utc(9, 17, 8)) // the 17:00 interval is already published; only the halt's transition is due
	if n := len(venuePubs(r)) - base; n != 1 {
		t.Fatalf("publications for the halt transition = %d, want 1", n)
	}
	e := lastEvent(t, r)
	if e.Trigger != transitionKey(utc(9, 17, 7)) {
		t.Fatalf("trigger = %q, want %q", e.Trigger, transitionKey(utc(9, 17, 7)))
	}
	if !e.WindowStart.Equal(utc(9, 17, 7)) {
		t.Fatalf("window start = %v, want the halt's start 17:07 (the current closed window)", e.WindowStart)
	}
	// FR-COV-06: min(computedAt + 15m + 30m = 17:53, end of the target window = Reopening -> Open at 17:52).
	if want := utc(9, 17, 52); !e.ValidUntil.Equal(want) || !lastPub(t, r).ValidUntil.Equal(want) {
		t.Fatalf("validUntil event %v / venue %v, want the window end %v", e.ValidUntil, lastPub(t, r).ValidUntil, want)
	}
	if !has(triggers(r, r.Asset), transitionKey(utc(9, 17, 7))) {
		t.Fatalf("trigger keys %v lack the transition key", triggers(r, r.Asset))
	}
}

func TestFR_COV_05_OtherTransitionsDoNotPublishButTheNextIntervalDoes(t *testing.T) {
	r := haltRig(t)
	r.TickAt(utc(9, 17, 8))
	r.TickAt(utc(9, 17, 30)) // interval instant inside the closed window
	n := len(venuePubs(r))
	r.TickAt(utc(9, 17, 38)) // Closed -> Reopening at 17:37: not a transition into Closed
	if got := len(venuePubs(r)); got != n {
		t.Fatalf("a transition into Reopening published (%d -> %d)", n, got)
	}
	r.TickAt(utc(9, 17, 53)) // Reopening -> Open at 17:52, interval 17:45 due
	if got := len(venuePubs(r)); got != n+1 {
		t.Fatalf("publications = %d, want %d: only the interval instant is due", got, n+1)
	}
	if e := lastEvent(t, r); e.Trigger != intervalKey(utc(9, 17, 45)) {
		t.Fatalf("trigger = %q, want %q", e.Trigger, intervalKey(utc(9, 17, 45)))
	}
}

func TestFR_COV_05_ReopeningToClosedCountsAndCoincidingTriggersPublishOnceRecordingEveryKey(t *testing.T) {
	r := covRig(t)
	r.GoClosed() // Saturday noon
	r.TickAt(apptest.SunReopen.Add(7 * time.Minute))
	base := len(venuePubs(r))
	// Reopening -> Closed at 01:15, which is also an interval instant: one publication, the transition key wins.
	r.TickAt(apptest.SunReopenEnd.Add(time.Minute))
	if got := len(venuePubs(r)) - base; got != 1 {
		t.Fatalf("publications for coinciding triggers = %d, want 1", got)
	}
	if e := lastEvent(t, r); e.Trigger != transitionKey(apptest.SunReopenEnd) {
		t.Fatalf("trigger = %q, want %q", e.Trigger, transitionKey(apptest.SunReopenEnd))
	}
	keys := triggers(r, r.Asset)
	for _, k := range []string{transitionKey(apptest.SunReopenEnd), intervalKey(apptest.SunReopenEnd)} {
		if !has(keys, k) {
			t.Fatalf("trigger keys %v lack %q: every due key is recorded", keys, k)
		}
	}
	r.TickAt(apptest.SunReopenEnd.Add(2 * time.Minute))
	if got := len(venuePubs(r)) - base; got != 1 {
		t.Fatalf("the recorded keys must not publish again; publications = %d", got)
	}
}

// ---- FR-COV-05: commitment events ----

func exposed(t *testing.T, r *apptest.Rig) shared.ProviderID {
	t.Helper()
	p := r.Provider(apptest.Prov1, "1000000")
	r.Position(apptest.Venue1, "pos-uw", "100", "9000", 8000) // underwater at the stress price 85: sells all 100 tokens
	return p
}

func TestFR_COV_05_CommitmentPostedPublishesWithTheEventIDAndReflectsTheNewCapacity(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Tick()
	wantBP(t, r, 0) // 0 available against a stress sale of 100 tokens
	base := len(venuePubs(r))
	r.Commit(p, "50", 300)
	posted := apptest.Of[events.CommitmentPosted](r)
	if len(posted) != 1 {
		t.Fatalf("CommitmentPosted = %d", len(posted))
	}
	if got := len(venuePubs(r)) - base; got != 1 {
		t.Fatalf("publications after posting = %d, want 1", got)
	}
	wantBP(t, r, 5000) // 50 / 100 x 10000
	e := lastEvent(t, r)
	if e.Trigger != "event:"+posted[0].EventID() {
		t.Fatalf("trigger = %q, want event:%s", e.Trigger, posted[0].EventID())
	}
	apptest.WantQty(t, "available", e.Available, "50")
	apptest.WantQty(t, "stress sale", e.StressSale, "100")
	if !e.WindowStart.Equal(friClose) {
		t.Fatalf("window start = %v, want %v", e.WindowStart, friClose)
	}
}

func TestFR_COV_05_CommitmentExhaustedPublishesWithTheEventID(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Commit(p, "10", 300)
	r.GoClosed()
	r.MustSubmit(apptest.Venue1, "pos-uw", "10", 500) // takes the whole commitment
	r.SettleAll(3)                                    // the receipt consumes the last unit: CommitmentExhausted
	ex := apptest.Of[events.CommitmentExhausted](r)
	if len(ex) != 1 {
		t.Fatalf("CommitmentExhausted = %d, want 1", len(ex))
	}
	found := 0
	for _, e := range covPubs(r) {
		if e.Trigger == "event:"+ex[0].EventID() {
			found++
			apptest.WantQty(t, "available after exhaustion", e.Available, "0")
		}
	}
	if found != 1 {
		t.Fatalf("publications carrying event:%s = %d, want 1", ex[0].EventID(), found)
	}
}

func TestFR_COV_05_CommitmentExpiredPublishesWithTheEventID(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Commit(p, "10", 300)
	r.GoClosed()
	r.TickAt(apptest.WindowEnd.Add(time.Minute)) // the window ended at 14:30: the unfilled commitment expires
	ex := apptest.Of[events.CommitmentExpired](r)
	if len(ex) != 1 {
		t.Fatalf("CommitmentExpired = %d, want 1", len(ex))
	}
	found := 0
	for _, e := range covPubs(r) {
		if e.Trigger == "event:"+ex[0].EventID() {
			found++
		}
	}
	if found != 1 {
		t.Fatalf("publications carrying event:%s = %d, want 1", ex[0].EventID(), found)
	}
}

func TestFR_COV_05_EachTriggerEventPublishesExactlyOnceEvenWhenDeliveredAgain(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Tick()
	r.Commit(p, "50", 300)
	posted := apptest.Of[events.CommitmentPosted](r)[0]
	n := len(venuePubs(r))
	for i := 0; i < 3; i++ {
		_ = r.F.Handle(r.Ctx, posted) // other contexts may refuse a replay; only the coverage publication is under test
	}
	if got := len(venuePubs(r)); got != n {
		t.Fatalf("redelivery of the same event published again (%d -> %d)", n, got)
	}
	r.Restart()
	_ = r.F.Handle(r.Ctx, posted)
	if got := len(venuePubs(r)); got != n {
		t.Fatalf("redelivery after a restart published again (%d -> %d)", n, got)
	}
}

func TestFR_COV_05_OnlyPostedExhaustedAndExpiredTrigger(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Tick()
	base := len(venuePubs(r))
	for _, ev := range []events.DomainEvent{
		events.CommitmentActivated{Meta: covMeta(t, "ev-act", r.Asset, r.Now()), Asset: r.Asset, CommitmentID: "c", ProviderID: p, ReferencePrice: apptest.P(t, "100"), Fee: apptest.M(t, "1")},
		events.CommitmentCancelled{Meta: covMeta(t, "ev-can", r.Asset, r.Now()), Asset: r.Asset, CommitmentID: "c", ProviderID: p},
	} {
		_ = r.F.Handle(r.Ctx, ev) // unknown commitment: other contexts may refuse
	}
	if got := len(venuePubs(r)) - base; got != 0 {
		t.Fatalf("Activated/Cancelled published %d times, want 0 (FR-COV-05 lists posted, exhausted, expired)", got)
	}
}

func TestFR_COV_05_ATriggerEventPublishesForItsOwnAssetOnly(t *testing.T) {
	r := covRig(t, apptest.WithSecondAsset())
	r.Price(r.Asset2, "100")
	p := r.Provider(apptest.Prov1, "1000000")
	r.Tick()
	base := len(venuePubs(r))
	ev := events.CommitmentExhausted{Meta: covMeta(t, "ev-ex-2", r.Asset2, r.Now()), Asset: r.Asset2, CommitmentID: "c", ProviderID: p, ConsumedQuantity: apptest.Q(t, "1")}
	_ = r.F.Handle(r.Ctx, ev) // unknown commitment: other contexts may refuse
	pubs := venuePubs(r)[base:]
	if len(pubs) != 1 || pubs[0].Asset != r.Asset2 {
		t.Fatalf("publications = %+v, want one for %s", pubs, r.Asset2)
	}
	unserved, err := shared.NewAssetID("ZZZx", "base", "0xzzz")
	if err != nil {
		t.Fatal(err)
	}
	ev2 := events.CommitmentExhausted{Meta: covMeta(t, "ev-ex-3", unserved, r.Now()), Asset: unserved, CommitmentID: "c", ProviderID: p, ConsumedQuantity: apptest.Q(t, "1")}
	_ = r.F.Handle(r.Ctx, ev2)
	if got := len(venuePubs(r)) - base; got != 1 {
		t.Fatalf("an asset outside the universe published coverage (%d)", got)
	}
}

func TestFR_COV_05_TriggersAreOffWhenCoverageIsNotConfigured(t *testing.T) {
	r := apptest.NewRig(t, apptest.WithCoverageVenue()) // publish interval 0: coverage off
	p := r.Provider(apptest.Prov1, "1000000")
	r.Commit(p, "10", 300)
	r.GoClosed()
	r.TickAt(utc(7, 13, 0))
	if n := len(venuePubs(r)); n != 0 {
		t.Fatalf("publications = %d with coverage.publish_interval unset, want 0", n)
	}
	if n := r.Count(events.NameCoveragePublished); n != 0 {
		t.Fatalf("CoveragePublished = %d, want 0", n)
	}
}

// ---- FR-COV-05: exactly once across restarts, persisted keys ----

func TestFR_COV_05_RestartDoesNotRepublishAKeyThatIsAlreadyPersisted(t *testing.T) {
	r := covRig(t)
	r.Tick()
	r.Restart()
	r.Tick()
	r.Restart()
	r.TickAt(utc(6, 15, 5))
	if n := len(venuePubs(r)); n != 1 {
		t.Fatalf("publications across restarts = %d, want exactly 1 (FR-COV-05)", n)
	}
	r.Restart()
	r.TickAt(utc(6, 15, 15))
	if n := len(venuePubs(r)); n != 2 {
		t.Fatalf("the next interval after a restart must publish; publications = %d", n)
	}
}

func TestFR_COV_05_PersistedKeysAreAscendingWithoutDuplicatesAndSurvivePhasePublications(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Tick()
	r.Commit(p, "50", 300)
	r.TickAt(utc(6, 15, 15))
	keys := triggers(r, r.Asset)
	if len(keys) < 3 || !sort.StringsAreSorted(keys) {
		t.Fatalf("keys = %v, want at least 3 in ascending order", keys)
	}
	for i := 1; i < len(keys); i++ {
		if keys[i] == keys[i-1] {
			t.Fatalf("duplicate key %q in %v", keys[i], keys)
		}
	}
	// The Friday close publishes the new phase: the asset's state is rewritten, the coverage keys must survive.
	r.TickAt(friClose)
	after := triggers(r, r.Asset)
	for _, k := range keys {
		if !has(after, k) {
			t.Fatalf("key %q was lost by the phase publication; keys now %v", k, after)
		}
	}
	if !has(after, transitionKey(friClose)) || !sort.StringsAreSorted(after) {
		t.Fatalf("keys after the close = %v, want the transition key and ascending order", after)
	}
	n := len(venuePubs(r))
	r.Restart()
	r.Tick() // the same instant again
	if got := len(venuePubs(r)); got != n {
		t.Fatalf("a restart at the same instant republished (%d -> %d)", n, got)
	}
}

func TestFR_COV_05_TheKeysOfOneAssetDoNotAffectAnother(t *testing.T) {
	r := covRig(t, apptest.WithSecondAsset())
	r.Price(r.Asset2, "100")
	r.Tick()
	pubs := venuePubs(r)
	if len(pubs) != 2 || pubs[0].Asset != r.Asset2 || pubs[1].Asset != r.Asset {
		t.Fatalf("publications = %+v, want NVDAx then TSLAx (ascending asset order)", pubs)
	}
	if !has(triggers(r, r.Asset2), intervalKey(apptest.Fri1500)) || !has(triggers(r, r.Asset), intervalKey(apptest.Fri1500)) {
		t.Fatal("each asset persists its own interval key")
	}
}

// ---- FR-COV-01 (app side): gathering the inputs ----

func TestFR_COV_01_OpenSessionTargetsTheNextClosedWindowAndCountsUnreservedCommitments(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Commit(p, "50", 300)
	r.Tick()
	wantBP(t, r, 5000)
	e := lastEvent(t, r)
	apptest.WantQty(t, "available", e.Available, "50")
	apptest.WantQty(t, "stress sale", e.StressSale, "100")
	apptest.WantPrice(t, "stress price", e.StressPrice, "85")
	if !e.WindowStart.Equal(friClose) {
		t.Fatalf("window start = %v, want the next closed window %v", e.WindowStart, friClose)
	}
}

func TestFR_COV_01_ClosedPhaseTargetsTheCurrentWindowAndPublishesAtItsStart(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Commit(p, "50", 300)
	r.GoClosed()
	wantBP(t, r, 5000)
	e := lastEvent(t, r)
	if !e.WindowStart.Equal(friClose) {
		t.Fatalf("window start = %v, want the current closed window's start %v", e.WindowStart, friClose)
	}
	if want := apptest.Sat1200.Add(45 * time.Minute); !e.ValidUntil.Equal(want) {
		t.Fatalf("validUntil = %v, want %v", e.ValidUntil, want)
	}
}

func TestFR_COV_01_ReservedAndConsumedCapacityIsNotAvailable(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Commit(p, "50", 300)
	r.GoClosed()
	r.MustSubmit(apptest.Venue1, "pos-uw", "20", 500) // reserves 20 of the 50 and fills them
	r.SettleAll(3)
	r.TickAt(utc(7, 12, 15))
	e := lastEvent(t, r)
	if e.Trigger != intervalKey(utc(7, 12, 15)) {
		t.Fatalf("trigger = %q", e.Trigger)
	}
	apptest.WantQty(t, "available (committed - reserved - consumed)", e.Available, "30")
	// The position left after the 20-token fill is what the venue reports now.
	want := oracle(t, "30", covPos(t, r, apptest.Venue1, "pos-uw", 0, 0))
	if e.CoverageBP != want.CoverageBP || e.StressSale.Cmp(want.StressSale) != 0 {
		t.Fatalf("coverage %d / stress sale %s, want %d / %s", e.CoverageBP, e.StressSale, want.CoverageBP, want.StressSale)
	}
}

func TestFR_COV_01_OnlyCommitmentsWhoseWindowContainsTheEvaluationInstantCount(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Commit(p, "50", 300)                    // window Fri 21:00 - Mon 14:30
	r.CommitFrom(p, "30", 300, utc(7, 13, 0)) // window Sat 13:00 - Mon 14:30
	r.Tick()                                  // open: evaluated at the next window's start, Fri 21:00
	apptest.WantQty(t, "open session available", lastEvent(t, r).Available, "50")
	r.GoClosed() // Saturday 12:00: the second window has not started
	apptest.WantQty(t, "Saturday 12:00 available", lastEvent(t, r).Available, "50")
	r.TickAt(utc(7, 14, 0)) // the second window has started
	apptest.WantQty(t, "Saturday 14:00 available", lastEvent(t, r).Available, "80")
	wantBP(t, r, 8000)
}

func TestFR_COV_01_PositionsOfEveryVenueAreSummedAndHealthyOnesCountZero(t *testing.T) {
	r := covRig(t)
	p := r.Provider(apptest.Prov1, "1000000")
	r.Position(apptest.Venue1, "pos-a", "100", "9000", 8000)  // underwater at 85: 100 tokens
	r.Position(apptest.Venue2, "pos-b", "60", "6000", 8000)   // 5100 < 6000: underwater, 60 tokens
	r.Position(apptest.Venue1, "pos-ok", "100", "5000", 8000) // 58.8% at the stress price: not liquidatable
	r.Commit(p, "80", 300)
	r.Tick()
	e := lastEvent(t, r)
	apptest.WantQty(t, "stress sale", e.StressSale, "160")
	wantBP(t, r, 5000) // 80 / 160
}

func TestFR_COV_01_APositionAtTheLiquidationThresholdAtTheStressPriceContributesNothing(t *testing.T) {
	r := covRig(t)
	r.Provider(apptest.Prov1, "1000000")
	r.Position(apptest.Venue1, "pos-edge", "100", "6800", 8000) // 6800 / 8500 = 80% exactly: not above
	r.Tick()
	wantBP(t, r, coverage.MaxBP)
	apptest.WantQty(t, "stress sale", lastEvent(t, r).StressSale, "0")

	r2 := covRig(t)
	r2.Provider(apptest.Prov1, "1000000")
	r2.Position(apptest.Venue1, "pos-edge", "100", "6801", 8000)
	r2.Tick()
	want := oracle(t, "0", covPos(t, r2, apptest.Venue1, "pos-edge", 0, 0))
	if want.StressSale.IsZero() {
		t.Fatal("oracle: a position above the threshold must contribute")
	}
	wantBP(t, r2, 0)
	if lastEvent(t, r2).StressSale.Cmp(want.StressSale) != 0 {
		t.Fatalf("stress sale %s, want %s", lastEvent(t, r2).StressSale, want.StressSale)
	}
}
