package schedule

import "testing"

// TestFR_MKT_03_HaltCarriesAssetStartAndResumption pins the frozen declaration so a lane cannot silently rename or remove it
// (D-42); the lane's own tests add the behaviour tests.
func TestFR_MKT_03_HaltCarriesAssetStartAndResumption(t *testing.T) {
	h := Halt{}
	if !h.Resumption.IsZero() || !h.Start.IsZero() || h.Asset.IsValid() {
		t.Fatal("zero halt must be empty")
	}
}
