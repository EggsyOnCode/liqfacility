package simvenue_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/simvenue"
	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func covWant(t *testing.T, what string, got, want int64) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %d, want %d", what, got, want)
	}
}

func mustPublish(t *testing.T, v ports.VenueGateway, a shared.AssetID, bp int64, until time.Time) {
	t.Helper()
	if err := v.PublishCoverage(ctx, a, bp, until); err != nil {
		t.Fatalf("PublishCoverage(%s, %d, %v): %v", a, bp, until, err)
	}
}

func TestFR_COV_07_SimvenueStoresTheValueAndReadsItBeforeValidUntil(t *testing.T) {
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a := asset(t, "TSLAx")
	covWant(t, "coverage before any publication", v.CoverageOf(a), 0)
	mustPublish(t, v, a, 12345, t0.Add(30*time.Minute))
	covWant(t, "coverage right after publishing", v.CoverageOf(a), 12345)
	clk.Set(t0.Add(30*time.Minute - time.Nanosecond))
	covWant(t, "coverage one tick before validUntil", v.CoverageOf(a), 12345)
}

func TestFR_COV_07_SimvenueValidUntilIsExclusiveAndExpiredCoverageReadsZero(t *testing.T) {
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a := asset(t, "TSLAx")
	until := t0.Add(30 * time.Minute)
	mustPublish(t, v, a, 9000, until)
	clk.Set(until)
	covWant(t, "coverage at validUntil (exclusive)", v.CoverageOf(a), 0)
	clk.Set(until.Add(time.Nanosecond))
	covWant(t, "coverage after validUntil", v.CoverageOf(a), 0)
	clk.Set(until.Add(240 * time.Hour))
	covWant(t, "coverage long after validUntil", v.CoverageOf(a), 0)
}

func TestFR_COV_07_SimvenueExpiryIsOppositeToPhaseExpiry(t *testing.T) {
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a := asset(t, "TSLAx")
	until := t0.Add(time.Hour)
	if err := v.PublishPhase(ctx, a, shared.MarketPhaseClosed, until); err != nil {
		t.Fatal(err)
	}
	mustPublish(t, v, a, 20000, until)
	clk.Set(until)
	if v.OraclePhase(a) != shared.MarketPhaseOpen {
		t.Fatalf("phase after expiry = %s, want open", v.OraclePhase(a))
	}
	covWant(t, "coverage after expiry", v.CoverageOf(a), 0)
}

func TestFR_COV_07_SimvenueCoverageIsPerAsset(t *testing.T) {
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a, b := asset(t, "TSLAx"), asset(t, "NVDAx")
	mustPublish(t, v, a, 11000, t0.Add(time.Hour))
	mustPublish(t, v, b, 500, t0.Add(10*time.Minute))
	covWant(t, "TSLAx", v.CoverageOf(a), 11000)
	covWant(t, "NVDAx", v.CoverageOf(b), 500)
	clk.Set(t0.Add(10 * time.Minute))
	covWant(t, "NVDAx expired", v.CoverageOf(b), 0)
	covWant(t, "TSLAx unaffected by NVDAx expiry", v.CoverageOf(a), 11000)
	covWant(t, "unpublished asset", v.CoverageOf(asset(t, "AAPLx")), 0)
}

func TestFR_COV_07_SimvenueANewPublicationReplacesTheOldOneBothWays(t *testing.T) {
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a := asset(t, "TSLAx")
	mustPublish(t, v, a, 20000, t0.Add(time.Hour))
	mustPublish(t, v, a, 3000, t0.Add(2*time.Hour)) // lower value, later expiry
	covWant(t, "after the lower value", v.CoverageOf(a), 3000)
	clk.Set(t0.Add(90 * time.Minute))
	covWant(t, "the later expiry of the second publication governs", v.CoverageOf(a), 3000)
	mustPublish(t, v, a, 40000, t0.Add(100*time.Minute)) // higher value, earlier expiry than the previous one
	covWant(t, "after the higher value", v.CoverageOf(a), 40000)
	clk.Set(t0.Add(100 * time.Minute))
	covWant(t, "the earlier expiry of the last publication governs", v.CoverageOf(a), 0)
}

func TestFR_COV_07_SimvenueAZeroValueIsValidAndBothBoundsAreAccepted(t *testing.T) {
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a := asset(t, "TSLAx")
	mustPublish(t, v, a, coverage.MaxBP, t0.Add(time.Hour))
	covWant(t, "at the ceiling", v.CoverageOf(a), coverage.MaxBP)
	mustPublish(t, v, a, 0, t0.Add(time.Hour))
	covWant(t, "an explicit zero overrides the earlier value", v.CoverageOf(a), 0)
}

func TestFR_COV_05_GatewaySimvenueRejectsOutOfRangeValuesAndKeepsTheOldOne(t *testing.T) {
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a := asset(t, "TSLAx")
	mustPublish(t, v, a, 7000, t0.Add(time.Hour))
	for _, bp := range []int64{-1, coverage.MaxBP + 1, -coverage.MaxBP, 1 << 40} {
		err := v.PublishCoverage(ctx, a, bp, t0.Add(2*time.Hour))
		if !isInvalid(err) {
			t.Fatalf("PublishCoverage(%d) = %v, want ErrInvalidValue", bp, err)
		}
	}
	covWant(t, "value after the rejected publications", v.CoverageOf(a), 7000)
	if n := len(v.CoveragePublications()); n != 1 {
		t.Fatalf("%d publications recorded, want only the accepted one", n)
	}
}

func TestFR_COV_05_GatewaySimvenueRejectsAnInvalidAssetAndAValidUntilNotAfterNow(t *testing.T) {
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a := asset(t, "TSLAx")
	cases := map[string]struct {
		asset shared.AssetID
		until time.Time
	}{
		"zero asset":        {shared.AssetID{}, t0.Add(time.Hour)},
		"zero validUntil":   {a, time.Time{}},
		"validUntil is now": {a, t0},
		"validUntil past":   {a, t0.Add(-time.Second)},
	}
	for name, c := range cases {
		if err := v.PublishCoverage(ctx, c.asset, 100, c.until); !isInvalid(err) {
			t.Fatalf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
	covWant(t, "nothing stored", v.CoverageOf(a), 0)
	if n := len(v.CoveragePublications()); n != 0 {
		t.Fatalf("%d publications recorded for rejected calls", n)
	}
}

func TestFR_COV_05_GatewaySimvenueRecordsPublicationsInOrderWithThePublishInstant(t *testing.T) {
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a, b := asset(t, "TSLAx"), asset(t, "NVDAx")
	steps := []struct {
		asset shared.AssetID
		bp    int64
		until time.Time
		at    time.Time
	}{
		{a, 10000, t0.Add(time.Hour), t0},
		{b, 0, t0.Add(2 * time.Hour), t0.Add(time.Minute)},
		{a, coverage.MaxBP, t0.Add(3 * time.Hour), t0.Add(2 * time.Minute)},
	}
	for _, s := range steps {
		clk.Set(s.at)
		mustPublish(t, v, s.asset, s.bp, s.until)
	}
	got := v.CoveragePublications()
	if len(got) != len(steps) {
		t.Fatalf("%d publications, want %d", len(got), len(steps))
	}
	for i, s := range steps {
		g := got[i]
		if g.Asset != s.asset || g.CoverageBP != s.bp || !g.ValidUntil.Equal(s.until) || !g.At.Equal(s.at) {
			t.Fatalf("publication %d = %+v, want %+v", i, g, s)
		}
	}
	got[0].CoverageBP = 1 // the caller edits its copy
	if v.CoveragePublications()[0].CoverageBP != 10000 {
		t.Fatal("CoveragePublications returned the venue's own slice")
	}
}

func TestFR_COV_05_GatewaySimvenueIsDeterministic(t *testing.T) {
	run := func() []simvenue.CoveragePublication {
		clk := fakeclock.New(t0)
		v := simvenue.New(clk)
		a := asset(t, "TSLAx")
		for i := int64(0); i < 5; i++ {
			clk.Set(t0.Add(time.Duration(i) * time.Minute))
			mustPublish(t, v, a, 1000*i, t0.Add(time.Hour))
		}
		return v.CoveragePublications()
	}
	x, y := run(), run()
	if len(x) != len(y) {
		t.Fatalf("lengths differ: %d vs %d", len(x), len(y))
	}
	for i := range x {
		if x[i] != y[i] {
			t.Fatalf("run differs at %d: %+v vs %+v", i, x[i], y[i])
		}
	}
}

func TestFR_COV_05_GatewaySimvenueCoverageDoesNotTouchThePhase(t *testing.T) {
	clk := fakeclock.New(t0)
	v := simvenue.New(clk)
	a := asset(t, "TSLAx")
	mustPublish(t, v, a, 5000, t0.Add(time.Hour))
	if v.OraclePhase(a) != shared.MarketPhaseOpen {
		t.Fatalf("phase = %s, want open", v.OraclePhase(a))
	}
	if n := len(v.Publications()); n != 0 {
		t.Fatalf("a coverage publication appeared in the phase log (%d entries)", n)
	}
}

func isInvalid(err error) bool { return err != nil && errors.Is(err, shared.ErrInvalidValue) }

func TestFR_COV_05_SimVenueRecordsCoveragePublications(t *testing.T) {
	v := simvenue.New(fakeclock.New(t0))
	nv := asset(t, "NVDAx")
	until := t0.Add(time.Hour) // FR-COV-07: validUntil must be in the future (red-fix, stage 6 integration)
	if err := v.PublishCoverage(context.Background(), nv, 12345, until); err != nil {
		t.Fatalf("PublishCoverage: %v", err)
	}
	got := v.CoveragePublications()
	if len(got) != 1 || got[0].CoverageBP != 12345 || !got[0].ValidUntil.Equal(until) || got[0].Asset != nv {
		t.Fatalf("publications = %+v", got)
	}
	for _, bad := range []int64{-1, coverage.MaxBP + 1} {
		if err := v.PublishCoverage(context.Background(), nv, bad, until); !errors.Is(err, shared.ErrInvalidValue) {
			t.Fatalf("bp %d: err = %v, want ErrInvalidValue", bad, err)
		}
	}
	if err := v.PublishCoverage(context.Background(), nv, 1, time.Time{}); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("zero validUntil: err = %v", err)
	}
}
