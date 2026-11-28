package evm_test

import (
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// D-106 cross-check vectors. contracts/test/fork/MorphoCoverage.t.sol needs a Solidity restatement of the Go sizing
// (a Foundry test cannot call Go), so the Go sizing is pinned to a committed vector file that the Solidity test replays
// against its restatement: a divergence of either side from liquidation.RestoreQuantity fails a test.
// Regenerate (test author only) with LIQ_WRITE_RESTORE_VECTORS=1.

type restoreVector struct {
	Collateral string `json:"collateral"`
	Debt       string `json:"debt"`
	LLTVBP     int64  `json:"lltvBP"`
	BufferBP   int64  `json:"bufferBP"`
	Underwater int64  `json:"underwaterBP"`
	Reference  string `json:"reference"`
	Fill       string `json:"fill"`
	Quantity   string `json:"quantity"`
	Full       bool   `json:"full"`
}

type restoreVectorFile struct {
	Cases []restoreVector `json:"cases"`
}

func bigOf(t *testing.T, s string) *big.Int {
	t.Helper()
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		t.Fatalf("bad integer %q", s)
	}
	return v
}

func computeRestoreVector(t *testing.T, v restoreVector) restoreVector {
	t.Helper()
	coll, err := shared.NewQuantity(bigOf(t, v.Collateral))
	noErr(t, err)
	debt, err := shared.NewMoney(bigOf(t, v.Debt))
	noErr(t, err)
	ref, err := shared.NewPrice(bigOf(t, v.Reference))
	noErr(t, err)
	fill, err := shared.NewPrice(bigOf(t, v.Fill))
	noErr(t, err)
	res, err := liquidation.RestoreQuantity(liquidation.RestoreSizing{
		Collateral: coll, LLTVBP: v.LLTVBP, TargetBufferBP: v.BufferBP, UnderwaterLTVBP: v.Underwater,
	}, debt, ref, fill)
	noErr(t, err)
	v.Quantity = res.Quantity.Units().String()
	v.Full = res.Full
	return v
}

func restoreVectorInputs() []restoreVector {
	var out []restoreVector
	add := func(coll, debt string, lltv, buf int64, ref, disc int64) {
		fill := ref * (10000 - disc) / 10000
		out = append(out, restoreVector{
			Collateral: coll, Debt: debt, LLTVBP: lltv, BufferBP: buf, Underwater: 10000,
			Reference: big.NewInt(ref).String(), Fill: big.NewInt(fill).String(),
		})
	}
	e18 := "000000000000000000"
	// the fork positions: 100 and 200 tokens, LTV 78% and others, at 75 and 100 USDC
	add("200"+e18, "15600000000", 8000, 500, 100_000_000, 500)             // 30 tokens (closed form)
	add("100"+e18, "5850000000", 8000, 500, 75_000_000, 500)               // 15 tokens (closed form)
	add("100"+e18, "5400000000", 8000, 500, 75_000_000, 500)               // 72% LTV: at or below the target, zero
	add("100"+e18, "5625000000", 8000, 500, 75_000_000, 500)               // exactly the target: zero
	add("100"+e18, "5625000001", 8000, 500, 75_000_000, 500)               // one micro above the target
	add("100"+e18, "6150000000", 8000, 500, 75_000_000, 500)               // 82%: above the LLTV
	add("100"+e18, "7500000000", 8000, 500, 75_000_000, 500)               // 100%: underwater, full
	add("100"+e18, "9000000000", 8000, 500, 75_000_000, 500)               // above 100%: underwater, full
	add("100"+e18, "7499999999", 8000, 500, 75_000_000, 500)               // just under 100%: restorable or full by the rules
	add("100"+e18, "6000000000", 8000, 500, 75_000_000, 2500)              // fill 25% under: still above T*r
	add("100"+e18, "6000000000", 8000, 500, 75_000_000, 2600)              // fill below T*r: impossible, full
	add("100"+e18, "6000000000", 8000, 100, 75_000_000, 100)               // 1% buffer
	add("100"+e18, "6000000000", 8000, 1000, 75_000_000, 100)              // 10% buffer
	add("100"+e18, "6000000000", 8000, 0, 75_000_000, 500)                 // zero buffer
	add("100"+e18, "6000000000", 8000, 7999, 75_000_000, 500)              // buffer LLTV-1: target 1 bp
	add("100"+e18, "6000000000", 9150, 500, 75_000_000, 500)               // another market LLTV
	add("1"+e18, "74000000", 8000, 500, 100_000_000, 500)                  // 1 token
	add("1", "1", 8000, 500, 100_000_000, 500)                             // one raw unit
	add("123456789012345678901", "9876543210", 8600, 300, 81_234_567, 350) // odd numbers, rounding up
	add("100"+e18, "5850000000", 8000, 500, 75_000_000, 0)                 // zero discount
	return out
}

func vectorPath() string {
	return filepath.Join(evmtest.RepoRoot(), "testdata", "fork", "restore_vectors.json")
}

func TestD106_RestoreSizingVectorsMatchTheGoSizingAndTheCommittedFile(t *testing.T) {
	var want restoreVectorFile
	for _, in := range restoreVectorInputs() {
		want.Cases = append(want.Cases, computeRestoreVector(t, in))
	}
	if os.Getenv("LIQ_WRITE_RESTORE_VECTORS") == "1" {
		b, err := json.MarshalIndent(want, "", "  ")
		noErr(t, err)
		noErr(t, os.WriteFile(vectorPath(), append(b, '\n'), 0o644))
	}
	raw, err := os.ReadFile(vectorPath())
	noErr(t, err)
	var got restoreVectorFile
	noErr(t, json.Unmarshal(raw, &got))
	if len(got.Cases) != len(want.Cases) {
		t.Fatalf("committed vectors have %d cases, the Go sizing produces %d", len(got.Cases), len(want.Cases))
	}
	for i := range want.Cases {
		if got.Cases[i] != want.Cases[i] {
			t.Fatalf("case %d: committed %+v, Go sizing %+v", i, got.Cases[i], want.Cases[i])
		}
	}
	// the set exercises every rule of the sizing
	var zero, full, partial int
	for _, c := range want.Cases {
		switch {
		case c.Full:
			full++
		case c.Quantity == "0":
			zero++
		default:
			partial++
		}
	}
	if zero == 0 || full == 0 || partial == 0 {
		t.Fatalf("vectors must cover zero, partial and full results, got %d/%d/%d", zero, partial, full)
	}
}
