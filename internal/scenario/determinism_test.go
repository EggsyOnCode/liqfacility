package scenario_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// NFR-02: given the same commands, clock ticks and adapter data the system
// produces identical state and events. Every scenario is run twice, each time on
// a freshly booted system, and the canonical reports must be byte-identical.
func TestNFR_02_ScenarioReportsAreByteIdentical(t *testing.T) {
	for _, name := range scenarioFiles {
		t.Run(name, func(t *testing.T) {
			first, err := runScenario(t, name).JSON()
			if err != nil {
				t.Fatal(err)
			}
			second, err := runScenario(t, name).JSON()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(first, second) {
				t.Fatalf("two runs of %s produced different reports (%d and %d bytes); first difference at byte %d",
					name, len(first), len(second), firstDifference(first, second))
			}
			if len(first) < 1000 {
				t.Errorf("report of %s is only %d bytes; it must carry the events, fills and balances", name, len(first))
			}
		})
	}
}

// Running the same loaded scenario twice in one process (shared Scenario value)
// must not leak state between the runs, and loading twice must give equal scenarios.
func TestNFR_02_RunDoesNotMutateTheScenario(t *testing.T) {
	sc := loadScenario(t, "03_severe_shock")
	before, err := json.Marshal(sc)
	if err != nil {
		t.Fatal(err)
	}
	var reports [2][]byte
	for i := range reports {
		rep, err := scenario.Run(t.Context(), sc, scenario.Options{Root: repoRoot()})
		if err != nil {
			t.Fatal(err)
		}
		if reports[i], err = rep.JSON(); err != nil {
			t.Fatal(err)
		}
	}
	after, err := json.Marshal(sc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("Run changed the Scenario value")
	}
	if !bytes.Equal(reports[0], reports[1]) {
		t.Error("two runs of one Scenario value produced different reports")
	}
	again := loadScenario(t, "03_severe_shock")
	b2, _ := json.Marshal(again)
	if !bytes.Equal(before, b2) {
		t.Error("loading the same file twice gave different scenarios")
	}
}

// The canonical encoding: valid JSON that decodes into a Report which encodes to the same bytes,
// two-space indent, one trailing newline, no HTML escaping, and a stable order of every slice.
func TestNFR_02_ReportJSONIsCanonical(t *testing.T) {
	rep := runScenario(t, "04_thin_auction")
	b, err := rep.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(b) {
		t.Fatal("not valid JSON")
	}
	if !bytes.HasSuffix(b, []byte("}\n")) || bytes.HasSuffix(b, []byte("\n\n")) {
		t.Error("want exactly one trailing newline")
	}
	if !bytes.HasPrefix(b, []byte("{\n  \"")) {
		t.Errorf("want a two-space indent, got prefix %q", b[:min(len(b), 12)])
	}
	if bytes.Contains(b, []byte(`<`)) || bytes.Contains(b, []byte(`&`)) {
		t.Error("HTML escaping must be off")
	}
	var back scenario.Report
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("decode: %v", err)
	}
	b2, err := back.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, b2) {
		t.Errorf("decode then encode changed the bytes (first difference at %d)", firstDifference(b, b2))
	}
	// Requests are ascending by ref bytewise; queue samples are grouped by asset in ascending order.
	for i := 1; i < len(rep.Requests); i++ {
		if rep.Requests[i-1].Ref >= rep.Requests[i].Ref {
			t.Errorf("requests not strictly ascending by ref: %q then %q", rep.Requests[i-1].Ref, rep.Requests[i].Ref)
		}
	}
	for i := 1; i < len(rep.QueueSizes); i++ {
		p, c := rep.QueueSizes[i-1], rep.QueueSizes[i]
		if p.Asset > c.Asset || (p.Asset == c.Asset && p.At.After(c.At)) {
			t.Errorf("queue samples out of order: %+v then %+v", p, c)
		}
		if p.Asset == c.Asset && p.Size == c.Size {
			t.Errorf("queue sample %+v repeats the previous size", c)
		}
	}
}

// The golden files: the report of each scenario equals testdata/scenarios/<name>.golden.json.
// The files are generated once from a passing run with LIQ_UPDATE_GOLDEN=1, reviewed by the
// user and then frozen (srs 9.4); without the variable a missing or different file fails.
func TestScenario_Golden_Reports(t *testing.T) {
	for _, name := range scenarioFiles {
		t.Run(name, func(t *testing.T) {
			got, err := runScenario(t, name).JSON()
			if err != nil {
				t.Fatal(err)
			}
			path := scenario.GoldenPath(scenarioPath(name))
			if os.Getenv("LIQ_UPDATE_GOLDEN") == "1" {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("golden file missing: %v (generate once with LIQ_UPDATE_GOLDEN=1 after the scenario assertions pass)", err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("report differs from %s (first difference at byte %d); goldens are frozen after review", path, firstDifference(got, want))
			}
		})
	}
}

func TestScenario_GoldenPath(t *testing.T) {
	got := scenario.GoldenPath("/x/testdata/scenarios/03_severe_shock.yaml")
	if got != "/x/testdata/scenarios/03_severe_shock.golden.json" {
		t.Errorf("GoldenPath = %q", got)
	}
}

func firstDifference(a, b []byte) int {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}
