package watcher_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
)

// The watcher tests rely on these chain facts; checked here without the watcher so a red watcher cannot hide a harness defect.
func TestD26_Harness_TheChainEmitsTheEventsTheWatcherTestsRelyOn(t *testing.T) {
	topics := func(r *rig, name string) int {
		rv := r.f.Market(t, vRef, r.a).RefVenue
		id := rv.ABI.Events[name].ID
		n := 0
		for _, l := range rv.Logs(t, 0, r.head(t)) {
			if len(l.Topics) > 0 && l.Topics[0] == id {
				n++
			}
		}
		return n
	}
	t.Run("marked repay emits Cured", func(t *testing.T) {
		r := newRig(t)
		r.open(t, vRef, posA)
		r.mark(t, vRef, posA)
		r.cure(t, vRef, posA)
		if topics(r, "Cured") != 1 {
			t.Fatal("no Cured event after a repay of a marked position")
		}
	})
	t.Run("unmarked repay emits no Cured", func(t *testing.T) {
		r := newRig(t)
		r.open(t, vRef, posA)
		r.cure(t, vRef, posA)
		if topics(r, "Cured") != 0 || topics(r, "Repaid") != 1 {
			t.Fatalf("Cured %d Repaid %d", topics(r, "Cured"), topics(r, "Repaid"))
		}
		rv := r.f.Market(t, vRef, r.a).RefVenue
		if !rv.Bool(t, "isHealthy", evmtest.BorrowerAddress(posA)) {
			t.Fatal("a repay of 1000 does not make the position healthy")
		}
	})
	t.Run("liquidation emits Liquidated", func(t *testing.T) {
		r := newRig(t)
		r.open(t, vRef, posA)
		r.f.Liquidate(t, vRef, r.a, posA, qty(t, "1"))
		if topics(r, "Liquidated") != 1 {
			t.Fatal("no Liquidated event")
		}
	})
	t.Run("snapshot and revert drop a block", func(t *testing.T) {
		r := newRig(t)
		var snap string
		if err := r.chain.RPC.CallContext(ctx, &snap, "evm_snapshot"); err != nil {
			t.Fatal(err)
		}
		h := r.head(t)
		r.chain.Mine(t, 3)
		var ok bool
		if err := r.chain.RPC.CallContext(ctx, &ok, "evm_revert", snap); err != nil || !ok {
			t.Fatalf("revert: %v %v", ok, err)
		}
		if r.head(t) != h {
			t.Fatalf("head = %d, want %d after revert", r.head(t), h)
		}
	})
}
