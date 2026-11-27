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
)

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
