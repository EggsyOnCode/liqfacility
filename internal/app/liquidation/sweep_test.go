package liquidation_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/apptest"
)

// TestNFR_04_UseCasesSurviveAFailureOfAnyPortCall runs a full weekend once clean
// and then once per application source line that calls a driven port, with that
// call failed: every use case must fail or recover cleanly.
func TestNFR_04_UseCasesSurviveAFailureOfAnyPortCall(t *testing.T) {
	apptest.SweepFaults(t, apptest.Weekend)
}
