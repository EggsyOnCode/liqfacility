// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {MorphoForkBase, IERC20Min} from "./MorphoForkBase.sol";
import {MorphoClosedMarketAdapter} from "../../src/MorphoClosedMarketAdapter.sol";
import {IPhaseOracle} from "../../src/interfaces/IPhaseOracle.sol";

/// @dev Stage 6, lane LC5-coverage-morpho, against the committed Base fork state (D-29).
///      FR-COV-10: coverage is informational for Morpho, the adapter never reads it.
///      D-106 (FR-LIQ-16): Morpho fills are sized restore-to-target by the Go core; the sizing
///      formula is mirrored here in integers to prove that such a fill ends at LTV <= LLTV - buffer.
///      D-93: an underwater fill priced below Morpho's liquidation price reverts.
contract MorphoCoverageTest is MorphoForkBase {
    uint256 internal constant P = 75; // reference price of the positions below
    uint256 internal constant BUFFER_BP = 500; // liquidation.target_buffer_bp default
    // Quantity margin (1e-6 token, about 15 micro-USDC of debt) that absorbs the micro-USDC
    // floor of the proceeds and Morpho's share rounding, so the check below is exactly `<=`.
    uint256 internal constant ROUND_MARGIN = 1e12;

    // ---------------------------------------------------------------------------------
    // The Go sizing (liquidation.RestoreQuantity, FR-LIQ-16, D-106) restated in integers, step
    // for step. A Foundry test cannot call Go, so the restatement is pinned to Go: the test
    // test_D106_SolidityRestatementMatchesTheGoSizingVectors replays testdata/fork/restore_vectors.json,
    // which the Go test TestD106_RestoreSizingVectorsMatchTheGoSizingAndTheCommittedFile checks
    // against liquidation.RestoreQuantity. A divergence of either side fails a test.
    // ---------------------------------------------------------------------------------

    function _target(uint256 bufferBp) internal view returns (uint256) {
        return lltv - bufferBp * 1e14;
    }

    /// @dev Units: coll raw (1e18), debt micro-USDC, ref and fill micro-USDC per whole token,
    ///      bp in basis points. Returns the raw units to sell and whether it is a full sale.
    function _goSize(
        uint256 coll,
        uint256 debt,
        uint256 lltvBp,
        uint256 bufferBp,
        uint256 underwaterBp,
        uint256 ref,
        uint256 fill
    ) internal pure returns (uint256 qty, bool full) {
        uint256 scaled = debt * 10_000 * 1e18;
        uint256 value = coll * ref;
        uint256 t = lltvBp - bufferBp;
        if (scaled >= value * underwaterBp) return (coll, true);
        if (scaled <= value * t) return (0, false);
        if (10_000 * fill <= t * ref) return (coll, true);
        uint256 den = 10_000 * fill - t * ref;
        uint256 num = scaled - t * value;
        qty = (num + den - 1) / den;
        if (qty > coll) return (coll, true);
        return (qty, false);
    }

    /// @dev Raw collateral units to sell for the position of `who` at the current oracle price
    ///      and a fill discount of `dBps`, by the restatement of the Go sizing.
    function _restoreQty(address who, uint256 dBps, uint256 bufferBp) internal returns (uint256) {
        uint256 ref = oracle.price() / 1e18; // micro-USDC per whole token
        (uint256 q,) = _goSize(
            _collateralOf(who),
            _debt(who),
            lltv / 1e14,
            bufferBp,
            10_000,
            ref,
            ref * (10_000 - dBps) / 10_000
        );
        return q;
    }

    function test_D106_SolidityRestatementMatchesTheGoSizingVectors() public view {
        string memory json = vm.readFile("../testdata/fork/restore_vectors.json");
        uint256 n;
        for (; n < 1000; n++) {
            string memory k = string.concat(".cases[", vm.toString(n), "]");
            if (!vm.keyExistsJson(json, string.concat(k, ".quantity"))) break;
            (uint256 q, bool full) = _goSize(
                _num(json, k, "collateral"),
                _num(json, k, "debt"),
                vm.parseJsonUint(json, string.concat(k, ".lltvBP")),
                vm.parseJsonUint(json, string.concat(k, ".bufferBP")),
                vm.parseJsonUint(json, string.concat(k, ".underwaterBP")),
                _num(json, k, "reference"),
                _num(json, k, "fill")
            );
            assertEq(
                q, _num(json, k, "quantity"), string.concat("quantity of case ", vm.toString(n))
            );
            assertEq(full, vm.parseJsonBool(json, string.concat(k, ".full")), "full flag");
        }
        assertGe(n, 20, "all vector cases replayed");
    }

    function _num(string memory json, string memory k, string memory f)
        internal
        pure
        returns (uint256)
    {
        return vm.parseUint(vm.parseJsonString(json, string.concat(k, ".", f)));
    }

    function _restoreFill(uint256 dBps, uint256 bufferBp) internal returns (uint256 qty) {
        qty = _restoreQty(borrower, dBps, bufferBp);
        if (qty != 0 && qty + ROUND_MARGIN <= _collateralOf(borrower)) qty += ROUND_MARGIN;
    }

    function _fill(uint256 qty, uint256 paid) internal returns (uint256, uint256, uint256) {
        deal(usdc, address(adapter), paid);
        vm.prank(address(escrow));
        return adapter.settleFill(pid(borrower), qty, paid, provider);
    }

    function _ltvAfterAtMostTarget(uint256 bufferBp) internal view {
        assertLe(adapter.ltvOf(borrower), _target(bufferBp), "LTV after the fill <= LLTV - buffer");
    }

    // =================================================================================
    // D-106: restore-sized Morpho fills
    // =================================================================================

    function test_D106_PositionAboveTheTriggerIsFilledRestoreSizedAndEndsAtOrBelowTheTarget()
        public
    {
        _open(borrower, P, lltv - 0.02e18);
        _ready();
        assertGe(adapter.ltvOf(borrower), trigger, "above the trigger");
        uint256 qty = _restoreFill(500, BUFFER_BP);
        assertGt(qty, 0, "needs a sale");
        assertLt(qty, _collateralOf(borrower), "partial sale");
        (uint256 repaid,, uint256 bad) = _fill(qty, _paid(qty, 500));
        assertEq(bad, 0, "no bad debt");
        assertGt(repaid, 0);
        _ltvAfterAtMostTarget(BUFFER_BP);
        assertGt(adapter.ltvOf(borrower), _target(BUFFER_BP) - 0.001e18, "not oversold");
    }

    function test_D106_ClosedFormForTheEightyPercentMarket() public {
        if (lltv != 0.8e18) return; // closed form written for the 80 percent market
        _open(borrower, P, lltv - 0.02e18);
        _ready();
        // debt 5 850 on 100 tokens at 75 (LTV 78%), target 75%, fill 5% under: q = (5850 - 5625) / (71.25 - 56.25) = 15 tokens
        uint256 q = _restoreQty(borrower, 500, BUFFER_BP);
        uint256 expected =
            (uint256(_debt(borrower)) - 5625e6) * 1e18 / ((75e6 * 95 / 100) - 75e6 * 3 / 4);
        assertApproxEqAbs(q, expected, 1e6, "formula");
        assertApproxEqRel(q, 15e18, 1e12, "15 tokens");
    }

    function test_D106_APositionAtOrBelowTheTargetSellsNothing() public {
        _open(borrower, P, _target(BUFFER_BP) - 0.01e18);
        assertEq(_restoreQty(borrower, 500, BUFFER_BP), 0);
    }

    function test_D106_PositionAboveTheLltvIsRestoreSizedThroughMorphosLiquidation() public {
        _open(borrower, P, lltv + 0.02e18);
        _ready();
        assertGt(adapter.ltvOf(borrower), lltv, "above the LLTV");
        uint256 qty = _restoreFill(500, BUFFER_BP);
        assertLt(qty, _collateralOf(borrower), "restorable");
        (uint256 repaid,, uint256 bad) = _fill(qty, _paid(qty, 500));
        assertEq(bad, 0);
        assertGt(repaid, 0);
        _ltvAfterAtMostTarget(BUFFER_BP);
    }

    function testFuzz_D106_RestoreSizedFillsEndAtOrBelowTheTarget(
        uint256 ltvSeed,
        uint256 dSeed,
        uint256 bufSeed
    ) public {
        uint256 bufferBp = bound(bufSeed, 100, 1000);
        uint256 d = bound(dSeed, 100, 500);
        uint256 t = _target(bufferBp);
        uint256 lo = t + 0.002e18 > trigger ? t + 0.002e18 : trigger;
        uint256 ltvIn = bound(ltvSeed, lo, lltv + 0.03e18);
        vm.assume(100 * P * 1e6 * ltvIn / WAD <= 100 * 100 * 1e6 * lltv / WAD);
        _open(borrower, P, ltvIn);
        _ready();
        uint256 qty = _restoreFill(d, bufferBp);
        vm.assume(qty != 0 && qty < _collateralOf(borrower));
        uint256 paid = _paid(qty, d);
        vm.assume(paid < _debt(borrower));
        _fill(qty, paid);
        _ltvAfterAtMostTarget(bufferBp);
    }

    // =================================================================================
    // D-93: underwater fills
    // =================================================================================

    function test_D93_UnderwaterPositionSizesToItsFullCollateral() public {
        _open(borrower, 50, 1.2e18);
        assertEq(_restoreQty(borrower, 500, BUFFER_BP), COLL);
    }

    function test_D93_UnderwaterFullSaleBelowMorphosLiquidationPriceReverts() public {
        _open(borrower, 50, 1.2e18);
        _ready();
        uint256 paid = _paid(COLL, 1000); // 4 500 against a liquidation cost of about 4 700
        deal(usdc, address(adapter), paid);
        vm.prank(address(escrow));
        vm.expectPartialRevert(MorphoClosedMarketAdapter.FillBelowLiquidationPrice.selector);
        adapter.settleFill(pid(borrower), COLL, paid, provider);
        assertEq(_collateralOf(borrower), COLL, "nothing moved");
        assertEq(stock.balanceOf(provider), 0);
    }

    function test_D93_UnderwaterPartialFillBelowMorphosLiquidationPriceAlsoReverts() public {
        _open(borrower, 50, 1.2e18);
        _ready();
        uint256 paid = _paid(40e18, 1000);
        deal(usdc, address(adapter), paid);
        vm.prank(address(escrow));
        vm.expectPartialRevert(MorphoClosedMarketAdapter.FillBelowLiquidationPrice.selector);
        adapter.settleFill(pid(borrower), 40e18, paid, provider);
    }

    function test_D93_UnderwaterFullSaleAtOrAboveMorphosLiquidationPriceSettlesWithBadDebt()
        public
    {
        _open(borrower, 50, 1.2e18);
        _ready();
        uint256 qty = _restoreQty(borrower, 500, BUFFER_BP);
        assertEq(qty, COLL);
        (uint256 repaid, uint256 excess, uint256 bad) = _fill(qty, _paid(qty, 500));
        assertEq(repaid + excess, _paid(qty, 500), "every USDC unit accounted for");
        assertGt(bad, 0, "debt beyond the collateral is bad debt");
        assertEq(_collateralOf(borrower), 0);
        assertEq(stock.balanceOf(provider), COLL);
    }

    // =================================================================================
    // FR-COV-10: coverage is informational for Morpho
    // =================================================================================

    function _publishCoverage(uint32 bp, uint64 until) internal {
        vm.prank(operator);
        phases.setCoverage(address(stock), bp, until);
    }

    function _oneFill() internal returns (uint256 ltvAfter, uint256 collAfter, uint256 debtAfter) {
        _open(borrower, P, lltv - 0.02e18);
        _ready();
        uint256 qty = 10e18;
        _fill(qty, _paid(qty, 500));
        return (adapter.ltvOf(borrower), _collateralOf(borrower), _debt(borrower));
    }

    function test_FR_COV_10_FillSettlesWithNoCoverageEverPublished() public {
        assertEq(phases.coverageOf(address(stock)), 0, "unset reads 0");
        (, uint256 coll,) = _oneFill();
        assertEq(coll, COLL - 10e18);
    }

    function test_FR_COV_10_FillSettlesWhileCoverageIsZero() public {
        _publishCoverage(0, uint64(block.timestamp + 1 hours));
        assertEq(phases.coverageOf(address(stock)), 0);
        (, uint256 coll,) = _oneFill();
        assertEq(coll, COLL - 10e18);
    }

    function test_FR_COV_10_FillSettlesWhileCoverageIsFarBelowAnyMinimum() public {
        _publishCoverage(1, uint64(block.timestamp + 1 hours));
        (, uint256 coll,) = _oneFill();
        assertEq(coll, COLL - 10e18);
    }

    function test_FR_COV_10_FillSettlesAfterCoverageExpired() public {
        _open(borrower, P, lltv - 0.02e18);
        _ready(); // phase Closed valid for a day
        _publishCoverage(1_000_000, uint64(block.timestamp + 1 hours));
        vm.warp(block.timestamp + 2 hours);
        assertEq(phases.coverageOf(address(stock)), 0, "expired coverage reads 0");
        uint256 qty = 10e18;
        _fill(qty, _paid(qty, 500));
        assertEq(_collateralOf(borrower), COLL - qty);
    }

    function test_FR_COV_10_AdapterNeverCallsCoverageOf() public {
        _publishCoverage(5, uint64(block.timestamp + 1 hours));
        _open(borrower, P, lltv - 0.02e18);
        _ready();
        // a count of 0 fails the test if the adapter queries coverage even once
        vm.expectCall(address(phases), abi.encodeWithSelector(IPhaseOracle.coverageOf.selector), 0);
        uint256 qty = 10e18;
        _fill(qty, _paid(qty, 500));
    }

    function test_FR_COV_10_AdapterNeverWritesCoverage() public {
        _publishCoverage(777, uint64(block.timestamp + 1 hours));
        _open(borrower, P, lltv - 0.02e18);
        _ready();
        uint256 qty = 10e18;
        _fill(qty, _paid(qty, 500));
        assertEq(phases.coverageOf(address(stock)), 777, "fill leaves the published coverage alone");
    }

    function test_FR_COV_10_AdapterBytecodeHasNoCoverageOfSelector() public view {
        bytes4 sel = IPhaseOracle.coverageOf.selector;
        assertFalse(_contains(address(adapter).code, abi.encodePacked(sel)), "coverageOf selector");
        bytes4 set = IPhaseOracle.setCoverage.selector;
        assertFalse(_contains(address(adapter).code, abi.encodePacked(set)), "setCoverage selector");
    }

    function test_FR_COV_10_AdapterSourceDoesNotReferenceCoverageReads() public view {
        string memory src = vm.readFile("src/MorphoClosedMarketAdapter.sol");
        assertFalse(_contains(bytes(src), bytes("coverageOf")), "coverageOf in source");
        assertFalse(_contains(bytes(src), bytes("minCoverage")), "minCoverage in source");
        assertFalse(_contains(bytes(src), bytes("lltvBoost")), "lltvBoost in source");
    }

    function testFuzz_FR_COV_10_CoverageNeverChangesAFillsOutcome(uint32 bp, uint64 untilSeed)
        public
    {
        uint256 snap = vm.snapshotState();
        (uint256 l0, uint256 c0, uint256 d0) = _oneFill();
        vm.revertToState(snap);

        uint64 until = uint64(bound(untilSeed, block.timestamp + 1, block.timestamp + 30 days));
        _publishCoverage(bp, until);
        (uint256 l1, uint256 c1, uint256 d1) = _oneFill();
        assertEq(l1, l0, "ltv");
        assertEq(c1, c0, "collateral");
        assertEq(d1, d0, "debt");
    }

    function _contains(bytes memory hay, bytes memory needle) internal pure returns (bool) {
        if (needle.length == 0 || hay.length < needle.length) return false;
        for (uint256 i = 0; i + needle.length <= hay.length; i++) {
            bool ok = true;
            for (uint256 j = 0; j < needle.length; j++) {
                if (hay[i + j] != needle[j]) {
                    ok = false;
                    break;
                }
            }
            if (ok) return true;
        }
        return false;
    }
}
