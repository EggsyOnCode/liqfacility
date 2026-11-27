package coverage_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Stage 0 freeze placeholder (FR-COV-04, D-107): pins the frozen shapes of SRS 4.8.1 and exercises the
// unimplemented stubs so the package is measured by the coverage gate. Lane LC1 replaces this file with the
// FR-COV-01..04 property tests; it must delete this test when it implements the bodies.

var (
	_ func(coverage.Input) (coverage.Result, error)                                      = coverage.Compute
	_ func(coverage.Position, shared.Price, shared.BasisPoints) (shared.Quantity, error) = coverage.StressQuantity
	_                                                                                    = coverage.Position{Collateral: shared.ZeroQuantity(), Debt: shared.ZeroMoney()}
	_                                                                                    = coverage.Result{CoverageBP: 0, StressPrice: shared.Price{}, StressSale: shared.ZeroQuantity(), Available: shared.ZeroQuantity()}
)

func mustPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic: the freeze stub was implemented, delete this placeholder test", name)
		}
	}()
	f()
}

func TestFR_COV_01_FreezeMaxBPAndStubsAreUnimplemented(t *testing.T) {
	if coverage.MaxBP != 1_000_000 {
		t.Errorf("MaxBP = %d, want 1000000", coverage.MaxBP)
	}
	mustPanic(t, "Compute", func() { _, _ = coverage.Compute(coverage.Input{}) })
	mustPanic(t, "StressQuantity", func() { _, _ = coverage.StressQuantity(coverage.Position{}, shared.Price{}, shared.BasisPoints{}) })
}
