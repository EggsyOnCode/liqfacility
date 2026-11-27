package archtest_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/archtest"
)

// TestArch_PorttestMayImportPortsAndDomain: internal/ports/porttest holds the shared contract suites of the ports (D-L8-08).
// It must import the ports and the domain aggregates it exercises, which D-18 forbids for the ports package itself; nothing
// else may be imported, so the suites stay free of adapters, app code and third-party modules.
func TestArch_PorttestMayImportPortsAndDomain(t *testing.T) {
	const from = "internal/ports/porttest"
	cases := []struct {
		name string
		imp  string
		bad  bool
	}{
		{"stdlib", "testing", false},
		{"ports", m + "/internal/ports", false},
		{"domain aggregate", m + "/internal/domain/capacity", false},
		{"domain shared", m + "/internal/domain/shared", false},
		{"domain events", m + "/internal/domain/events", false},
		{"adapters", m + "/internal/adapters/memstore", true},
		{"app", m + "/internal/app/capacity", true},
		{"third party", "pgregory.net/rapid", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := archtest.Check(archtest.Graph{m + "/" + from: {tc.imp}})
			if tc.bad && len(v) != 1 {
				t.Fatalf("expected one violation, got %v", v)
			}
			if !tc.bad && len(v) != 0 {
				t.Fatalf("expected no violation, got %v", v)
			}
		})
	}
}

// TestArch_PortsSubpackagesOtherThanPorttestKeepD18: the exemption is for porttest only; the rest of internal/ports keeps D-18 (domain only).
func TestArch_PortsSubpackagesOtherThanPorttestKeepD18(t *testing.T) {
	for _, from := range []string{"internal/ports", "internal/ports/other"} {
		if v := archtest.Check(archtest.Graph{m + "/" + from: {m + "/internal/adapters/clock"}}); len(v) != 1 {
			t.Errorf("%s importing an adapter: %v, want one violation", from, v)
		}
	}
	if v := archtest.Check(archtest.Graph{m + "/internal/ports/other": {m + "/internal/ports"}}); len(v) != 1 {
		t.Errorf("a ports subpackage other than porttest importing ports: %v, want one violation", v)
	}
}
