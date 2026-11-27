package scheduler_test

import (
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_COV_01_ThePositionSumRoundsUpAndTheRatioDownSoCoverageIsNeverOverstated(t *testing.T) {
	r := covRig(t)
	p := r.Provider(apptest.Prov1, "1000000")
	r.Position(apptest.Venue1, "pos-1", "100", "7000", 8000)
	r.Position(apptest.Venue2, "pos-2", "37", "3100", 8000)
	r.Commit(p, "33.333333333333333333", 300)
	r.Tick()
	want := oracle(t, "33.333333333333333333", covPos(t, r, apptest.Venue1, "pos-1", 0, 0), covPos(t, r, apptest.Venue2, "pos-2", 0, 0))
	if want.CoverageBP <= 0 || want.CoverageBP >= coverage.MaxBP {
		t.Fatalf("oracle coverage %d is not a finite positive value; fix the fixture", want.CoverageBP)
	}
	e := lastEvent(t, r)
	if e.CoverageBP != want.CoverageBP || e.StressSale.Cmp(want.StressSale) != 0 || e.Available.Cmp(want.Available) != 0 {
		t.Fatalf("event %+v, want coverage %d, sale %s, available %s", e, want.CoverageBP, want.StressSale, want.Available)
	}
	if lastPub(t, r).BP != want.CoverageBP {
		t.Fatalf("published %d, want %d", lastPub(t, r).BP, want.CoverageBP)
	}
}

func TestFR_COV_01_ConfiguredMarketThresholdOverridesTheVenueReportedOne(t *testing.T) {
	// 7000 / 8500 = 82.35% at the stress price: below the venue-reported 8500 bp, above the configured 8000 bp.
	r := covRig(t)
	r.Provider(apptest.Prov1, "1000000")
	r.Position(apptest.Venue1, "pos", "100", "7000", 8500)
	r.Tick()
	wantBP(t, r, coverage.MaxBP) // not liquidatable by the venue's own threshold

	r2 := covRig(t, apptest.WithConfig(func(c *facility.Config) {
		c.LiquidationLTVBPByMarket = map[string]int{apptest.Venue1: 8000}
	}))
	r2.Provider(apptest.Prov1, "1000000")
	r2.Position(apptest.Venue1, "pos", "100", "7000", 8500)
	r2.Tick()
	want := oracle(t, "0", covPos(t, r2, apptest.Venue1, "pos", 8000, 0))
	if want.StressSale.IsZero() {
		t.Fatal("oracle: the position must be liquidatable at 8000 bp")
	}
	wantBP(t, r2, 0)
	if lastEvent(t, r2).StressSale.Cmp(want.StressSale) != 0 {
		t.Fatalf("stress sale %s, want %s", lastEvent(t, r2).StressSale, want.StressSale)
	}
}

func TestFR_COV_01_TheDiscountCapComesFromTheMarketsConfiguration(t *testing.T) {
	pos := func(c *facility.Config) {
		apptest.CoverageConfig(c)
		c.DiscountCapBPByMarket = map[string]int{apptest.Venue1: 2000, apptest.Venue2: 1000}
	}
	r := covRig(t, apptest.WithConfig(pos))
	p := r.Provider(apptest.Prov1, "1000000")
	r.Position(apptest.Venue1, "pos", "100", "7000", 8000)
	r.Commit(p, "20", 300)
	r.Tick()
	at2000 := oracle(t, "20", covPos(t, r, apptest.Venue1, "pos", 0, 2000))
	at1000 := oracle(t, "20", covPos(t, r, apptest.Venue1, "pos", 0, 1000))
	if at2000.StressSale.Cmp(at1000.StressSale) == 0 {
		t.Fatal("fixture: the cap must change the stress sale")
	}
	e := lastEvent(t, r)
	if e.StressSale.Cmp(at2000.StressSale) != 0 || e.CoverageBP != at2000.CoverageBP {
		t.Fatalf("stress sale %s coverage %d, want the 2000 bp cap result %s / %d", e.StressSale, e.CoverageBP, at2000.StressSale, at2000.CoverageBP)
	}
}

func TestFR_COV_01_PositionsOfAnotherAssetAreNotCounted(t *testing.T) {
	r := covRig(t, apptest.WithSecondAsset())
	r.Price(r.Asset2, "100")
	r.Provider(apptest.Prov1, "1000000")
	r.PositionOn(r.Asset2, apptest.Venue1, "pos-nvda", "100", "9000", 8000)
	r.Tick()
	pubs := venuePubs(r)
	if len(pubs) != 2 || pubs[0].Asset != r.Asset2 || pubs[1].Asset != r.Asset {
		t.Fatalf("publications = %+v", pubs)
	}
	if pubs[0].BP != 0 {
		t.Errorf("NVDAx has an underwater position and no capacity: coverage = %d, want 0", pubs[0].BP)
	}
	if pubs[1].BP != coverage.MaxBP {
		t.Errorf("TSLAx has no position: coverage = %d, want MaxBP", pubs[1].BP)
	}
}

func TestFR_COV_01_TheStressPriceUsesTheLatestReferencePrice(t *testing.T) {
	r := covRig(t)
	r.Price(r.Asset, "200")
	r.Tick()
	apptest.WantPrice(t, "stress price", lastEvent(t, r).StressPrice, "170") // 200 x (10000 - 1500) / 10000
}

func TestFR_COV_01_CoverageAtAMultiAssetWeekendIsDeterministic(t *testing.T) {
	run := func() string {
		r := covRig(t, apptest.WithSecondAsset())
		r.Price(r.Asset2, "100")
		p := r.Provider(apptest.Prov1, "1000000")
		r.Position(apptest.Venue1, "p1", "100", "9000", 8000)
		r.PositionOn(r.Asset2, apptest.Venue2, "p2", "50", "4800", 8000)
		r.Commit(p, "40", 300)
		r.Tick()
		r.GoClosed()
		r.TickAt(utc(7, 12, 15))
		return r.Fingerprint()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("two identical runs differ:\n%s\n---\n%s", a, b)
	}
}

// ---- FR-COV-06: validity and the no-publication cases ----

func TestFR_COV_06_ValidUntilIsComputedAtPlusIntervalPlusMarginWhenBeforeTheWindowEnd(t *testing.T) {
	r := covRig(t)
	r.Tick()
	r.TickAt(utc(6, 15, 20)) // 15:15 instant evaluated at 15:20
	want := utc(6, 15, 20).Add(15*time.Minute + 30*time.Minute)
	if got := lastPub(t, r).ValidUntil; !got.Equal(want) {
		t.Fatalf("validUntil = %v, want computedAt 15:20 + 45m = %v", got, want)
	}
	if got := lastEvent(t, r).ValidUntil; !got.Equal(want) {
		t.Fatalf("event validUntil = %v, want %v", got, want)
	}
}

func TestFR_COV_06_ValidUntilNeverOutlivesTheTargetWindow(t *testing.T) {
	r := covRig(t)
	r.At(utc(9, 14, 20)) // Monday, Closed until the regular open; the window ends with the Reopening at 14:45
	r.Price(r.Asset, "100")
	r.Tick()
	e := lastEvent(t, r)
	if !e.WindowStart.Equal(friClose) {
		t.Fatalf("window start = %v, want %v", e.WindowStart, friClose)
	}
	if !e.ValidUntil.Equal(monReopen) || !lastPub(t, r).ValidUntil.Equal(monReopen) {
		t.Fatalf("validUntil event %v venue %v, want the window end %v (14:20 + 45m = 15:05 is later)", e.ValidUntil, lastPub(t, r).ValidUntil, monReopen)
	}
}

func TestFR_COV_06_AStalePriceSkipsThePublicationAndCountsItButTheTickSucceeds(t *testing.T) {
	r := covRig(t)
	r.StalePrice() // observed 61s ago against the 60s limit
	if err := r.TickErr(); err != nil {
		t.Fatalf("Tick = %v, a skipped publication is not an error", err)
	}
	if n := len(venuePubs(r)); n != 0 {
		t.Fatalf("publications = %d on a stale price, want 0", n)
	}
	if n := r.Count(events.NameCoveragePublished); n != 0 {
		t.Fatalf("CoveragePublished = %d, want 0", n)
	}
	skips := r.Obs.Skips()
	if len(skips) != 1 || skips[0].Asset != r.Asset || skips[0].Reason != "stale_price" {
		t.Fatalf("skips = %+v, want one stale_price for %s", skips, r.Asset)
	}
	if len(triggers(r, r.Asset)) != 0 {
		t.Fatalf("a skipped trigger must not be recorded: %v", triggers(r, r.Asset))
	}
}

func TestFR_COV_06_APriceExactlyAtTheStalenessLimitIsFresh(t *testing.T) {
	r := covRig(t)
	r.PriceAt(r.Asset, "100", r.Now().Add(-60*time.Second)) // D-16: stale only when older than the limit
	r.Tick()
	if n := len(venuePubs(r)); n != 1 {
		t.Fatalf("publications = %d, want 1 for a price exactly 60s old", n)
	}
	if len(r.Obs.Skips()) != 0 {
		t.Fatalf("skips = %+v", r.Obs.Skips())
	}
}

func TestFR_COV_06_AFailedPositionReadSkipsTheWholePublicationAndRetriesTheSameTriggerLater(t *testing.T) {
	r := covRig(t)
	r.Position(apptest.Venue1, "pos", "100", "9000", 8000)
	r.Cov.FailPositions(errors.New("rpc down"))
	if err := r.TickErr(); err != nil {
		t.Fatalf("Tick = %v, a skipped publication is not an error", err)
	}
	if n := len(venuePubs(r)); n != 0 {
		t.Fatalf("publications = %d after a failed position read, want 0 (no partial value)", n)
	}
	skips := r.Obs.Skips()
	if len(skips) != 1 || skips[0].Reason != "position_read" || skips[0].Asset != r.Asset {
		t.Fatalf("skips = %+v, want one position_read", skips)
	}
	r.Cov.FailPositions(nil)
	r.TickAt(utc(6, 15, 5)) // same interval, now healthy: the unpublished trigger is retried
	if n := len(venuePubs(r)); n != 1 {
		t.Fatalf("publications after recovery = %d, want 1", n)
	}
	if e := lastEvent(t, r); e.Trigger != intervalKey(apptest.Fri1500) {
		t.Fatalf("trigger = %q, want the retried %q", e.Trigger, intervalKey(apptest.Fri1500))
	}
}

func TestFR_COV_06_AFailureOnOneVenueSkipsEvenWhenAnotherVenueAnswers(t *testing.T) {
	r := covRig(t)
	r.Position(apptest.Venue2, "pos", "100", "9000", 8000)
	r.Cov.FailPositions(shared.ErrNotFound)
	r.Tick()
	if len(venuePubs(r)) != 0 || len(r.Obs.Skips()) != 1 {
		t.Fatalf("publications %d skips %+v", len(venuePubs(r)), r.Obs.Skips())
	}
}

func TestFR_COV_06_AStaleEventTriggerIsSkippedAndCountedToo(t *testing.T) {
	r := covRig(t)
	p := r.Provider(apptest.Prov1, "1000000")
	r.Tick()
	n := len(venuePubs(r))
	r.StalePrice()
	ev := events.CommitmentExpired{Meta: covMeta(t, "ev-stale", r.Asset, r.Now()), Asset: r.Asset, CommitmentID: "c", ProviderID: p, ConsumedQuantity: apptest.Q(t, "0"), ExpiredQuantity: apptest.Q(t, "1")}
	_ = r.F.Handle(r.Ctx, ev) // unknown commitment: other contexts may refuse
	if len(venuePubs(r)) != n {
		t.Fatal("published on a stale price")
	}
	if sk := r.Obs.Skips(); len(sk) != 1 || sk[0].Reason != "stale_price" {
		t.Fatalf("skips = %+v", sk)
	}
}

func TestFR_COV_06_AFailedPublicationFailsTheTickRecordsNoKeyAndIsRetriedNextTick(t *testing.T) {
	r := covRig(t)
	boom := errors.New("oracle write failed")
	r.Cov.FailPublish(boom)
	err := r.TickErr()
	if !errors.Is(err, boom) {
		t.Fatalf("Tick = %v, want the venue error", err)
	}
	if r.Count(events.NameCoveragePublished) != 0 || len(triggers(r, r.Asset)) != 0 {
		t.Fatalf("a failed publication left an event or a key: %v", triggers(r, r.Asset))
	}
	r.Cov.FailPublish(nil)
	r.Tick()
	if n := len(venuePubs(r)); n != 1 || r.Count(events.NameCoveragePublished) != 1 {
		t.Fatalf("publications %d events %d after the retry, want 1 and 1", n, r.Count(events.NameCoveragePublished))
	}
}

func TestFR_COV_06_TheCoverageStepSeesThePhaseTheTickJustApplied(t *testing.T) {
	// The coverage step reads the phase the tick just applied: after the Friday close it targets the current window.
	r := covRig(t)
	r.Tick()
	r.TickAt(friClose.Add(2 * time.Minute))
	e := lastEvent(t, r)
	if !e.WindowStart.Equal(friClose) {
		t.Fatalf("window start = %v, want the window that began at the close %v", e.WindowStart, friClose)
	}
	if e.Trigger != transitionKey(friClose) {
		t.Fatalf("trigger = %q, want %q", e.Trigger, transitionKey(friClose))
	}
}

// ---- FR-COV-12: observability from the application layer ----

func TestFR_COV_12_ThePublishedValueIsReportedToTheObserver(t *testing.T) {
	r := covRig(t)
	p := exposed(t, r)
	r.Commit(p, "50", 300)
	r.Tick()
	pub := r.Obs.Published()
	if len(pub) == 0 || pub[len(pub)-1].Asset != r.Asset || pub[len(pub)-1].BP != 5000 {
		t.Fatalf("observer saw %+v, want the last value 5000 for %s", pub, r.Asset)
	}
	if len(pub) != len(venuePubs(r)) {
		t.Fatalf("observer saw %d values, venue received %d: one report per publication", len(pub), len(venuePubs(r)))
	}
}

func TestFR_COV_12_ASkippedPublicationDoesNotTouchTheGauge(t *testing.T) {
	r := covRig(t)
	r.Tick()
	r.Cov.FailPositions(errors.New("down"))
	r.TickAt(utc(6, 15, 15))
	if n := len(r.Obs.Published()); n != 1 {
		t.Fatalf("observer values = %d, want 1 (the skip must not report a value)", n)
	}
	if sk := r.Obs.Skips(); len(sk) != 1 {
		t.Fatalf("skips = %+v", sk)
	}
}

func TestFR_COV_12_NoObserverIsFine(t *testing.T) {
	r := apptest.NewRig(t, apptest.WithConfig(apptest.CoverageConfig), apptest.WithCoverageVenue())
	r.Obs = nil
	r.Restart() // rebuilt without the observer
	r.StalePrice()
	r.Tick()
	r.Price(r.Asset, "100")
	r.TickAt(utc(6, 15, 15))
	if len(venuePubs(r)) != 1 {
		t.Fatalf("publications = %d, want 1", len(venuePubs(r)))
	}
}
