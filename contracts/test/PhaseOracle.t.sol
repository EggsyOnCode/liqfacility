// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Test} from "forge-std/Test.sol";
import {PhaseOracle} from "../src/PhaseOracle.sol";
import {IPhaseOracle} from "../src/interfaces/IPhaseOracle.sol";

contract PhaseOracleTest is Test {
    event PhasePublished(
        address indexed asset, IPhaseOracle.Phase phase, uint64 validUntil, uint64 publishedAt
    );
    event OperatorChanged(address indexed previousOperator, address indexed newOperator);

    PhaseOracle internal po;
    address internal op = makeAddr("op");
    address internal asset = makeAddr("asset");
    address internal asset2 = makeAddr("asset2");
    uint64 internal constant T0 = 1_000_000;

    function setUp() public {
        vm.warp(T0);
        po = new PhaseOracle(op);
    }

    function test_FR_VEN_02_OperatorGetter() public view {
        assertEq(po.operator(), op);
    }

    function test_FR_VEN_02_NeverPublishedReadsOpen() public view {
        assertEq(uint8(po.phaseOf(asset)), uint8(IPhaseOracle.Phase.Open));
        assertTrue(po.isOpenMarketLiquidationAllowed(asset));
        (IPhaseOracle.PhaseRecord memory r, bool expired) = po.recordOf(asset);
        assertEq(r.validUntil, 0);
        assertEq(r.publishedAt, 0);
        assertFalse(expired);
    }

    function test_FR_VEN_02_OnlyOperatorWrites() public {
        vm.expectRevert(IPhaseOracle.NotOperator.selector);
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 + 100);
        vm.prank(address(this));
        vm.expectRevert(IPhaseOracle.NotOperator.selector);
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 + 100);
    }

    function test_FR_VEN_02_ClosedReadsClosedAndBlocksLiquidation() public {
        vm.expectEmit(true, false, false, true, address(po));
        emit PhasePublished(asset, IPhaseOracle.Phase.Closed, T0 + 100, T0);
        vm.prank(op);
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 + 100);
        assertEq(uint8(po.phaseOf(asset)), uint8(IPhaseOracle.Phase.Closed));
        assertFalse(po.isOpenMarketLiquidationAllowed(asset));
        (IPhaseOracle.PhaseRecord memory r, bool expired) = po.recordOf(asset);
        assertEq(uint8(r.phase), uint8(IPhaseOracle.Phase.Closed));
        assertEq(r.validUntil, T0 + 100);
        assertEq(r.publishedAt, T0);
        assertFalse(expired);
    }

    function test_FR_VEN_02_ReopeningBlocksLiquidation_D07() public {
        vm.prank(op);
        po.setPhase(asset, IPhaseOracle.Phase.Reopening, T0 + 100);
        assertEq(uint8(po.phaseOf(asset)), uint8(IPhaseOracle.Phase.Reopening));
        assertFalse(po.isOpenMarketLiquidationAllowed(asset));
    }

    function test_FR_VEN_02_OpenAllowsLiquidation() public {
        vm.startPrank(op);
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 + 100);
        po.setPhase(asset, IPhaseOracle.Phase.Open, T0 + 100);
        vm.stopPrank();
        assertTrue(po.isOpenMarketLiquidationAllowed(asset));
    }

    function test_FR_VEN_02_AssetsAreIndependent() public {
        vm.prank(op);
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 + 100);
        assertEq(uint8(po.phaseOf(asset2)), uint8(IPhaseOracle.Phase.Open));
    }

    function test_FR_VEN_02_NewPublicationOverwrites() public {
        vm.startPrank(op);
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 + 100);
        vm.warp(T0 + 10);
        po.setPhase(asset, IPhaseOracle.Phase.Reopening, T0 + 500);
        vm.stopPrank();
        (IPhaseOracle.PhaseRecord memory r,) = po.recordOf(asset);
        assertEq(uint8(r.phase), uint8(IPhaseOracle.Phase.Reopening));
        assertEq(r.validUntil, T0 + 500);
        assertEq(r.publishedAt, T0 + 10);
    }

    function test_D25_ValidUntilMustBeStrictlyFuture() public {
        vm.startPrank(op);
        vm.expectRevert(abi.encodeWithSelector(IPhaseOracle.ValidUntilNotInFuture.selector, T0, T0));
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0);
        vm.expectRevert(
            abi.encodeWithSelector(IPhaseOracle.ValidUntilNotInFuture.selector, T0 - 1, T0)
        );
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 - 1);
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 + 1); // ok
        vm.stopPrank();
    }

    function test_D25_ExpiryReadsOpen() public {
        vm.prank(op);
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 + 100);
        vm.warp(T0 + 100); // valid while timestamp <= validUntil
        assertEq(uint8(po.phaseOf(asset)), uint8(IPhaseOracle.Phase.Closed));
        (, bool expired) = po.recordOf(asset);
        assertFalse(expired);
        vm.warp(T0 + 101);
        assertEq(uint8(po.phaseOf(asset)), uint8(IPhaseOracle.Phase.Open));
        assertTrue(po.isOpenMarketLiquidationAllowed(asset));
        (IPhaseOracle.PhaseRecord memory r, bool expired2) = po.recordOf(asset);
        assertTrue(expired2);
        // raw record is returned without applying expiry
        assertEq(uint8(r.phase), uint8(IPhaseOracle.Phase.Closed));
    }

    function test_D25_ExpiredReopeningReadsOpen() public {
        vm.prank(op);
        po.setPhase(asset, IPhaseOracle.Phase.Reopening, T0 + 5);
        vm.warp(T0 + 6);
        assertTrue(po.isOpenMarketLiquidationAllowed(asset));
    }

    function testFuzz_D25_EffectivePhase(uint8 phaseRaw, uint32 ttl, uint32 elapsed) public {
        phaseRaw = uint8(bound(phaseRaw, 0, 2));
        ttl = uint32(bound(ttl, 1, 1e6));
        IPhaseOracle.Phase p = IPhaseOracle.Phase(phaseRaw);
        vm.prank(op);
        po.setPhase(asset, p, T0 + ttl);
        vm.warp(uint256(T0) + elapsed);
        IPhaseOracle.Phase expected = elapsed <= ttl ? p : IPhaseOracle.Phase.Open;
        assertEq(uint8(po.phaseOf(asset)), uint8(expected));
        assertEq(po.isOpenMarketLiquidationAllowed(asset), expected == IPhaseOracle.Phase.Open);
    }

    function test_FR_VEN_02_SetOperator() public {
        address next = makeAddr("next");
        vm.expectRevert(IPhaseOracle.NotOperator.selector);
        po.setOperator(next);

        vm.expectEmit(true, true, false, true, address(po));
        emit OperatorChanged(op, next);
        vm.prank(op);
        po.setOperator(next);
        assertEq(po.operator(), next);

        vm.prank(op); // old operator lost the power
        vm.expectRevert(IPhaseOracle.NotOperator.selector);
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 + 10);
        vm.prank(next);
        po.setPhase(asset, IPhaseOracle.Phase.Closed, T0 + 10);
    }

    function test_FR_VEN_02_TrustAssumptionDocumentedInNatSpec() public view {
        // The interface already carries the NatSpec; the concrete contract must keep the
        // single-operator wording discoverable too (checked by reading the source).
        string memory src = vm.readFile("src/PhaseOracle.sol");
        assertTrue(_contains(src, "single operator"), "PhaseOracle must document single operator");
    }

    function _contains(string memory h, string memory n) internal pure returns (bool) {
        bytes memory a = bytes(h);
        bytes memory b = bytes(n);
        if (b.length > a.length) return false;
        for (uint256 i = 0; i + b.length <= a.length; i++) {
            bool ok = true;
            for (uint256 j = 0; j < b.length; j++) {
                if (a[i + j] != b[j]) {
                    ok = false;
                    break;
                }
            }
            if (ok) return true;
        }
        return false;
    }
}
