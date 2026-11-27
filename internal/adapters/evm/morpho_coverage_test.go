package evm_test

import (
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Stage 6, lane LC5-coverage-morpho: FR-COV-10 (coverage is informational for Morpho), D-106 (restore-to-target sizing for
// Morpho fills, sized by the Go core, no contract change) and D-93 (an underwater Morpho fill below Morpho's liquidation
// price is refused). The Solidity side is contracts/test/fork/MorphoCoverage.t.sol.

const targetBufferBP = 500 // liquidation.target_buffer_bp default (FR-LIQ-16)

func readRepoFile(t *testing.T, rel ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{evmtest.RepoRoot()}, rel...)...))
	noErr(t, err)
	return string(b)
}

// morphoReadmeSection returns the lower-cased text of README.md's `## Morpho` section.
func morphoReadmeSection(t *testing.T) string {
	t.Helper()
	var section []string
	in := false
	for _, l := range strings.Split(readRepoFile(t, "README.md"), "\n") {
		if strings.HasPrefix(l, "## ") {
			in = strings.HasPrefix(l, "## Morpho")
			continue
		}
		if in {
			section = append(section, l)
		}
	}
	if len(section) == 0 {
		t.Fatal("README.md has no `## Morpho` section")
	}
	return strings.ToLower(strings.Join(section, "\n"))
}

// ---- FR-COV-10: README ----

func TestFR_COV_10_ReadmeMorphoSectionStatesTheLltvIsFixedPerMarketAndCannotBeGated(t *testing.T) {
	text := morphoReadmeSection(t)
	for _, want := range []string{"fixed per market", "cannot be gated"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the README's Morpho section does not say %q", want)
		}
	}
}

func TestFR_COV_10_ReadmeMorphoSectionStatesCoverageIsPublishedButInformational(t *testing.T) {
	text := morphoReadmeSection(t)
	for _, want := range []string{"coverage", "published", "informational"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the README's Morpho section does not mention %q", want)
		}
	}
	if !strings.Contains(text, "does not read") && !strings.Contains(text, "never reads") && !strings.Contains(text, "not read") {
		t.Fatal("the README's Morpho section must say the adapter does not read coverage")
	}
}

func TestFR_COV_10_ReadmeMorphoSectionStatesTheGateExistsOnlyOnRefVenue(t *testing.T) {
	text := morphoReadmeSection(t)
	for _, want := range []string{"lltvbase", "lltvboost", "refvenue", "only"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the README's Morpho section does not mention %q", want)
		}
	}
}

func TestFR_COV_10_ReadmeMorphoSectionStillStatesTheEarlierLimits(t *testing.T) {
	text := morphoReadmeSection(t)
	for _, want := range []string{"above the lltv", "standard liquidation", "cannot block withdrawals", "liquidatedelsewhere", "d-l14-03"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the README's Morpho section lost %q", want)
		}
	}
}

func TestD106_ReadmeMorphoSectionStatesRestoreToTargetSizingAndTheBufferKey(t *testing.T) {
	text := morphoReadmeSection(t)
	for _, want := range []string{"liquidation.target_buffer_bp", "restore"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the README's Morpho section does not mention %q", want)
		}
	}
}

// ---- FR-COV-10: the adapter contract never reads coverage ----

func TestFR_COV_10_TheAdapterContractAndItsInterfaceDoNotReferenceCoverage(t *testing.T) {
	for _, f := range []string{
		filepath.Join("contracts", "src", "MorphoClosedMarketAdapter.sol"),
		filepath.Join("contracts", "src", "interfaces", "IMorphoClosedMarketAdapter.sol"),
	} {
		src := readRepoFile(t, f)
		for _, banned := range []string{"coverageOf", "setCoverage", "minCoverage", "lltvBoost", "lltvBase"} {
			if strings.Contains(src, banned) {
				t.Fatalf("%s references %q: coverage must be informational for Morpho", f, banned)
			}
		}
	}
}

// ---- D-106: a Morpho fill sized by the Go core restores the position to the target ----

// restoreFill sizes a fill of posA with the Go core (FR-LIQ-16) at a 5% discount to the reference price 100 and returns
// the quantity and the proceeds, the latter rounded up to the micro.
func restoreFill(t *testing.T, r *forkRig, reference string) (shared.Quantity, shared.Money, liquidation.Restore) {
	t.Helper()
	coll, debt, ok := r.f.PositionState(t, posA)
	if !ok {
		t.Fatal("position not found")
	}
	fill := price(t, "95")
	res, err := liquidation.RestoreQuantity(liquidation.RestoreSizing{
		Collateral: coll, LLTVBP: r.f.M.LltvBP(), TargetBufferBP: targetBufferBP, UnderwaterLTVBP: 10000,
	}, debt, price(t, reference), fill)
	noErr(t, err)
	num := new(big.Int).Mul(res.Quantity.Units(), fill.Micros())
	den := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shared.QuantityDecimals)), nil)
	m, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if rem.Sign() > 0 {
		m.Add(m, big.NewInt(1))
	}
	proceeds, err := shared.NewMoney(m)
	noErr(t, err)
	return res.Quantity, proceeds, res
}

// ltvAtMost reports whether debt/(coll*ref) <= bp/10000, in exact integer arithmetic, with `slackMicros` of debt of slack
// for Morpho's share rounding.
func ltvAtMost(coll shared.Quantity, debt shared.Money, ref shared.Price, bp int64, slackMicros int64) bool {
	e18 := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shared.QuantityDecimals)), nil)
	lhs := new(big.Int).Sub(debt.Micros(), big.NewInt(slackMicros))
	lhs.Mul(lhs, e18)
	lhs.Mul(lhs, big.NewInt(10000))
	rhs := new(big.Int).Mul(coll.Units(), ref.Micros())
	rhs.Mul(rhs, big.NewInt(bp))
	return lhs.Cmp(rhs) <= 0
}

func TestD106_AMorphoPositionAboveTheTriggerIsFilledRestoreSizedAndEndsAtOrBelowTheTarget(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t) // 200 tokens at LLTV - 2% at a reference price of 100: above the trigger (LLTV - 6%)
	target := r.f.M.LltvBP() - targetBufferBP

	q, proceeds, res := restoreFill(t, r, "100")
	if res.Full || q.Units().Sign() <= 0 {
		t.Fatalf("a position 2%% under the LLTV must be sized to a partial sale, got %+v", res)
	}
	if q.Units().Cmp(qty(t, "200").Units()) >= 0 {
		t.Fatalf("restore sizing sold the whole position: %s", q)
	}
	rc, err := r.settle.Execute(ctx, r.instr(t, "f-restore-1", q.String(), "95", proceeds.String()))
	noErr(t, err)
	wantMoney(t, "bad debt", rc.BadDebt, "0")

	coll, debt, _ := r.f.PositionState(t, posA)
	if !ltvAtMost(coll, debt, price(t, "100"), target, 2) {
		t.Fatalf("after the fill collateral=%s debt=%s: LTV above LLTV - target_buffer_bp (%d bp)", coll, debt, target)
	}
	// minimal: one more token of the sale would overshoot the target by a visible margin
	if ltvAtMost(coll, debt, price(t, "100"), target-50, 2) {
		t.Fatalf("restore sizing sold far more than needed: LTV is already 50 bp under the target")
	}
}

func TestD106_RestoreSizedFillAtTheExactTargetQuantityIsExactForTheForkPosition(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	// LLTV 80%: debt 15 600 on 200 tokens at 100 (LTV 78%); target 75%: q = (15600 - 0.75*20000) / (95 - 75) = 30.
	if r.f.M.LltvBP() != 8000 {
		t.Skipf("closed-form check written for the 80%% market, got %d bp", r.f.M.LltvBP())
	}
	q, proceeds, _ := restoreFill(t, r, "100")
	wantBig(t, "quantity", q.Units(), qty(t, "30").Units().String())
	wantMoney(t, "proceeds", proceeds, "2850")
}

func TestD106_APositionAtOrBelowTheTargetNeedsNoFill(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	r.f.SetOraclePrice(t, price(t, "110")) // LTV falls to about 70.9%, below the 75% target
	_, _, res := restoreFill(t, r, "110")
	if res.Full || res.Quantity.Units().Sign() != 0 {
		t.Fatalf("a position under the target must size to zero, got %+v", res)
	}
}

func TestD106_ARestoreSizedFillAboveTheLltvGoesThroughMorphosLiquidationAndStillReachesTheTarget(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	// 200 tokens, debt 15 600; the oracle drops to 95: value 19 000, LTV 82.1% > LLTV. Sizing at reference 95 and fill price 90.25.
	r.f.SetOraclePrice(t, price(t, "95"))
	coll0, debt0, _ := r.f.PositionState(t, posA)
	fill := price(t, "90.25")
	res, err := liquidationSize(coll0, debt0, r.f.M.LltvBP(), price(t, "95"), fill)
	noErr(t, err)
	if res.Full {
		t.Fatalf("a 82%% LTV position must be partially restorable, got %+v", res)
	}
	num := new(big.Int).Mul(res.Quantity.Units(), fill.Micros())
	den := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shared.QuantityDecimals)), nil)
	m, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if rem.Sign() > 0 {
		m.Add(m, big.NewInt(1))
	}
	proceeds, err := shared.NewMoney(m)
	noErr(t, err)
	// the new price differs from the rig's reference 100: pass it in the instruction
	_, err = r.settle.Deposit(ctx, provA, money(t, "10000"))
	noErr(t, err)
	_, err = r.settle.Lock(ctx, commitRef("c-above"), provA, proceeds)
	noErr(t, err)
	ins := r.instr(t, "f-restore-above", res.Quantity.String(), "90.25", proceeds.String())
	ins.Lock = commitRef("c-above")
	ins.ReferencePrice = price(t, "95")
	_, err = r.settle.Execute(ctx, ins)
	noErr(t, err)
	coll, debt, _ := r.f.PositionState(t, posA)
	if !ltvAtMost(coll, debt, price(t, "95"), r.f.M.LltvBP()-targetBufferBP, 2) {
		t.Fatalf("after the fill collateral=%s debt=%s: LTV above the target", coll, debt)
	}
}

func liquidationSize(coll shared.Quantity, debt shared.Money, lltvBP int64, ref, fill shared.Price) (liquidation.Restore, error) {
	return liquidation.RestoreQuantity(liquidation.RestoreSizing{
		Collateral: coll, LLTVBP: lltvBP, TargetBufferBP: targetBufferBP, UnderwaterLTVBP: 10000,
	}, debt, ref, fill)
}

// ---- D-93: underwater Morpho fills ----

func TestD93_AnUnderwaterMorphoPositionSizesToItsFullCollateral(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	r.f.SetOraclePrice(t, price(t, "50")) // value 10 000 against 15 600 of debt
	coll, debt, _ := r.f.PositionState(t, posA)
	res, err := liquidationSize(coll, debt, r.f.M.LltvBP(), price(t, "50"), price(t, "47.5"))
	noErr(t, err)
	if !res.Full || res.Quantity.String() != coll.String() {
		t.Fatalf("an underwater position must size to its full collateral, got %+v", res)
	}
}

func TestD93_AnUnderwaterRestoreSizedFillBelowMorphosLiquidationPriceIsRefusedAndMovesNothing(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	r.f.SetOraclePrice(t, price(t, "50"))
	collBefore, debtBefore, _ := r.f.PositionState(t, posA)
	// full sale at 10% under the oracle of 50: 9 000, below the 10 000 / LIF (about 9 400) Morpho liquidation cost
	ins := r.instr(t, "f-uw-low", collBefore.String(), "45", "9000")
	ins.ReferencePrice = price(t, "50")
	ins.MaxDiscount = bps(t, 1000)
	if _, err := r.settle.Execute(ctx, ins); err == nil {
		t.Fatal("an underwater fill priced below Morpho's liquidation price settled (D-93)")
	}
	collAfter, debtAfter, _ := r.f.PositionState(t, posA)
	if collAfter.String() != collBefore.String() || debtAfter.String() != debtBefore.String() {
		t.Fatalf("a refused fill moved the position: %s/%s -> %s/%s", collBefore, debtBefore, collAfter, debtAfter)
	}
}

func TestD93_AnUnderwaterRestoreSizedFillAtOrAboveMorphosLiquidationPriceSettlesAndReportsBadDebt(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	_, err := r.settle.Deposit(ctx, provA, money(t, "10000"))
	noErr(t, err)
	_, err = r.settle.Lock(ctx, commitRef("c-uw"), provA, money(t, "9500"))
	noErr(t, err)
	r.f.SetOraclePrice(t, price(t, "50"))
	coll, _, _ := r.f.PositionState(t, posA)
	ins := r.instr(t, "f-uw-ok", coll.String(), "47.5", "9500")
	ins.Lock = commitRef("c-uw")
	ins.ReferencePrice = price(t, "50")
	ins.MaxDiscount = bps(t, 1000)
	rc, err := r.settle.Execute(ctx, ins)
	noErr(t, err)
	if rc.BadDebt.Micros().Sign() <= 0 {
		t.Fatalf("an underwater full sale must report bad debt, got %s", rc.BadDebt)
	}
	if left, _, _ := r.f.PositionState(t, posA); left.Units().Sign() != 0 {
		t.Fatalf("collateral left = %s, want 0", left)
	}
}

// ---- FR-COV-10: Morpho fills regardless of coverage ----

func TestFR_COV_10_AMorphoFillSettlesWithNoCoveragePublished(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	_, err := r.settle.Execute(ctx, r.instr(t, "f-cov-none", "10", "97", "970"))
	noErr(t, err)
}

func TestFR_COV_10_AMorphoFillSettlesWhileCoveragePublishedIsZero(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	noErr(t, r.gw.PublishCoverage(ctx, r.asset, 0, r.clk.Now().Add(time.Hour)))
	rc, err := r.settle.Execute(ctx, r.instr(t, "f-cov-zero", "10", "97", "970"))
	noErr(t, err)
	wantMoney(t, "amount", rc.Amount, "970")
}

func TestFR_COV_10_AMorphoFillSettlesWhileCoverageIsBelowAnyMinimum(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	noErr(t, r.gw.PublishCoverage(ctx, r.asset, 1, r.clk.Now().Add(time.Hour)))
	_, err := r.settle.Execute(ctx, r.instr(t, "f-cov-low", "10", "97", "970"))
	noErr(t, err)
}

func TestFR_COV_10_AMorphoFillSettlesAfterCoverageExpired(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t) // phase Closed is valid for 24 h
	noErr(t, r.gw.PublishCoverage(ctx, r.asset, 1_000_000, r.clk.Now().Add(time.Hour)))
	r.clk.Advance(2 * time.Hour) // coverage now reads 0, the phase is still Closed
	_, err := r.settle.Execute(ctx, r.instr(t, "f-cov-expired", "10", "97", "970"))
	noErr(t, err)
}

func TestFR_COV_10_PublishingCoverageForAMorphoAssetDoesNotChangeAFillsOutcome(t *testing.T) {
	defer unimpl(t)
	a := newForkRig(t)
	a.ready(t)
	ra, err := a.settle.Execute(ctx, a.instr(t, "f-same", "10", "97", "970"))
	noErr(t, err)

	b := newForkRig(t)
	b.ready(t)
	noErr(t, b.gw.PublishCoverage(ctx, b.asset, 0, b.clk.Now().Add(time.Hour)))
	rb, err := b.settle.Execute(ctx, b.instr(t, "f-same", "10", "97", "970"))
	noErr(t, err)
	if ra.Amount.String() != rb.Amount.String() || ra.BadDebt.String() != rb.BadDebt.String() {
		t.Fatalf("coverage changed a Morpho fill: %+v vs %+v", ra, rb)
	}
	ca, da, _ := a.f.PositionState(t, posA)
	cb, db, _ := b.f.PositionState(t, posA)
	if ca.String() != cb.String() || da.String() != db.String() {
		t.Fatalf("coverage changed the position after the fill: %s/%s vs %s/%s", ca, da, cb, db)
	}
}
