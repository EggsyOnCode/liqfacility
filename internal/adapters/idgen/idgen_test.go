package idgen_test

import (
	"context"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/idgen"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
	"github.com/EggsyOnCode/liqfacility/internal/ports/porttest"
)

func TestNFR_02_Contract_IDGenerator(t *testing.T) {
	porttest.RunIDGeneratorSuite(t, func(*testing.T) ports.IDGenerator { return idgen.New("evt") })
}

func TestNFR_02_Contract_SequenceSource(t *testing.T) {
	porttest.RunSequenceSourceSuite(t, func(*testing.T) ports.SequenceSource { return idgen.NewSequenceSource() })
}

// TestNFR_02_IDGeneratorFormatIsPrefixDashEightDigitCounter pins the byte format, which golden reports depend on (D-L8-07).
func TestNFR_02_IDGeneratorFormatIsPrefixDashEightDigitCounter(t *testing.T) {
	defer porttest.Guard(t)
	g := idgen.New("evt")
	for _, want := range []string{"evt-00000001", "evt-00000002", "evt-00000003"} {
		if got := g.New(); got != want {
			t.Fatalf("New = %q, want %q", got, want)
		}
	}
}

// TestNFR_02_IDGeneratorCounterKeepsCountingPastTheDigitWidth: the width is a minimum, not a wrap.
func TestNFR_02_IDGeneratorCounterKeepsCountingPastTheDigitWidth(t *testing.T) {
	defer porttest.Guard(t)
	g := idgen.New("x")
	var last string
	for i := 0; i < 100000; i++ {
		last = g.New()
	}
	if last != "x-00100000" {
		t.Fatalf("100000th ID = %q, want x-00100000", last)
	}
}

// TestNFR_02_IDGeneratorsWithDifferentPrefixesNeverCollide: each generator counts on its own.
func TestNFR_02_IDGeneratorsWithDifferentPrefixesNeverCollide(t *testing.T) {
	defer porttest.Guard(t)
	a, b := idgen.New("req"), idgen.New("fill")
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		for _, id := range []string{a.New(), b.New()} {
			if seen[id] {
				t.Fatalf("collision on %q", id)
			}
			seen[id] = true
		}
	}
	if !seen["req-00000001"] || !seen["fill-00000001"] {
		t.Fatal("each prefix starts its own count at 1")
	}
}

// TestNFR_02_SequenceSourceKeepsCountingAcrossContexts: the count does not depend on the context passed.
func TestNFR_02_SequenceSourceKeepsCountingAcrossContexts(t *testing.T) {
	defer porttest.Guard(t)
	s := idgen.NewSequenceSource()
	type key struct{}
	for want := uint64(1); want <= 3; want++ {
		v, err := s.Next(context.WithValue(context.Background(), key{}, want))
		if err != nil || v.Value() != want {
			t.Fatalf("Next = %v, %v, want %d", v, err, want)
		}
	}
}
