// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Test} from "forge-std/Test.sol";
import {PhaseOracle} from "../src/PhaseOracle.sol";
import {IPhaseOracle} from "../src/interfaces/IPhaseOracle.sol";

/// @dev FR-COV-07: PhaseOracle coverage storage with expiry reading zero.
contract PhaseOracleCoverageTest is Test {
    event CoverageSet(
        address indexed token, uint32 coverageBps, uint64 validUntil, uint64 publishedAt
    );

    PhaseOracle internal oracle;
    address internal operator = makeAddr("operator");
    address internal stranger = makeAddr("stranger");
    address internal tokenA = makeAddr("tokenA");
    address internal tokenB = makeAddr("tokenB");
    uint256 internal constant T0 = 1_000_000;

    function setUp() public {
        vm.warp(T0);
        oracle = new PhaseOracle(operator);
    }

    function _set(address token, uint32 cov, uint64 until) internal {
        vm.prank(operator);
        oracle.setCoverage(token, cov, until);
    }

    function test_FR_COV_07_neverPublishedReadsZero() public view {
        assertEq(oracle.coverageOf(tokenA), 0);
    }

    function test_FR_COV_07_operatorCanSetAndRead() public {
        _set(tokenA, 12_345, uint64(T0 + 100));
        assertEq(oracle.coverageOf(tokenA), 12_345);
    }

    function test_FR_COV_07_nonOperatorReverts() public {
        vm.prank(stranger);
        vm.expectRevert(IPhaseOracle.NotOperator.selector);
        oracle.setCoverage(tokenA, 1, uint64(T0 + 100));
        assertEq(oracle.coverageOf(tokenA), 0);
    }

    function test_FR_COV_07_nonOperatorRevertsEvenWithBadValidUntil() public {
        vm.prank(stranger);
        vm.expectRevert(IPhaseOracle.NotOperator.selector);
        oracle.setCoverage(tokenA, 1, 0);
    }

    function test_FR_COV_07_validUntilEqualNowReverts() public {
        vm.prank(operator);
        vm.expectRevert(
            abi.encodeWithSelector(
                IPhaseOracle.ValidUntilNotInFuture.selector, uint64(T0), uint64(T0)
            )
        );
        oracle.setCoverage(tokenA, 100, uint64(T0));
    }

    function test_FR_COV_07_validUntilInPastReverts() public {
        vm.prank(operator);
        vm.expectRevert(
            abi.encodeWithSelector(
                IPhaseOracle.ValidUntilNotInFuture.selector, uint64(T0 - 1), uint64(T0)
            )
        );
        oracle.setCoverage(tokenA, 100, uint64(T0 - 1));
    }

    function test_FR_COV_07_validUntilZeroReverts() public {
        vm.prank(operator);
        vm.expectRevert(
            abi.encodeWithSelector(
                IPhaseOracle.ValidUntilNotInFuture.selector, uint64(0), uint64(T0)
            )
        );
        oracle.setCoverage(tokenA, 100, 0);
    }

    function test_FR_COV_07_validUntilOneSecondAheadAccepted() public {
        _set(tokenA, 100, uint64(T0 + 1));
        assertEq(oracle.coverageOf(tokenA), 100);
    }

    function test_FR_COV_07_rejectedWriteLeavesPreviousValue() public {
        _set(tokenA, 500, uint64(T0 + 100));
        vm.prank(operator);
        vm.expectRevert();
        oracle.setCoverage(tokenA, 900, uint64(T0));
        assertEq(oracle.coverageOf(tokenA), 500);
    }

    function test_FR_COV_07_readsValueAtExactlyValidUntil() public {
        _set(tokenA, 777, uint64(T0 + 60));
        vm.warp(T0 + 60);
        assertEq(oracle.coverageOf(tokenA), 777);
    }

    function test_FR_COV_07_readsZeroOneSecondAfterValidUntil() public {
        _set(tokenA, 777, uint64(T0 + 60));
        vm.warp(T0 + 61);
        assertEq(oracle.coverageOf(tokenA), 0);
    }

    function test_FR_COV_07_staysZeroLongAfterExpiry() public {
        _set(tokenA, 777, uint64(T0 + 60));
        vm.warp(T0 + 365 days);
        assertEq(oracle.coverageOf(tokenA), 0);
    }

    function test_FR_COV_07_emitsCoverageSet() public {
        vm.expectEmit(true, false, false, true, address(oracle));
        emit CoverageSet(tokenA, 4321, uint64(T0 + 99), uint64(T0));
        _set(tokenA, 4321, uint64(T0 + 99));
    }

    function test_FR_COV_07_eventPublishedAtIsBlockTimestamp() public {
        vm.warp(T0 + 50);
        vm.expectEmit(true, false, false, true, address(oracle));
        emit CoverageSet(tokenB, 1, uint64(T0 + 500), uint64(T0 + 50));
        _set(tokenB, 1, uint64(T0 + 500));
    }

    function test_FR_COV_07_rejectedWriteEmitsNothing() public {
        vm.recordLogs();
        vm.prank(operator);
        vm.expectRevert();
        oracle.setCoverage(tokenA, 1, uint64(T0));
        assertEq(vm.getRecordedLogs().length, 0);
    }

    function test_FR_COV_07_overwriteReplacesValueAndExpiry() public {
        _set(tokenA, 500, uint64(T0 + 1000));
        _set(tokenA, 200, uint64(T0 + 10));
        assertEq(oracle.coverageOf(tokenA), 200);
        vm.warp(T0 + 11);
        assertEq(oracle.coverageOf(tokenA), 0);
    }

    function test_FR_COV_07_overwriteAfterExpiryRevives() public {
        _set(tokenA, 500, uint64(T0 + 10));
        vm.warp(T0 + 20);
        assertEq(oracle.coverageOf(tokenA), 0);
        _set(tokenA, 600, uint64(T0 + 100));
        assertEq(oracle.coverageOf(tokenA), 600);
    }

    function test_FR_COV_07_zeroCoverageStoredReadsZero() public {
        _set(tokenA, 0, uint64(T0 + 10));
        assertEq(oracle.coverageOf(tokenA), 0);
    }

    function test_FR_COV_07_maxUint32Roundtrips() public {
        _set(tokenA, type(uint32).max, uint64(T0 + 10));
        assertEq(oracle.coverageOf(tokenA), type(uint32).max);
    }

    function test_FR_COV_07_tokensAreIndependent() public {
        _set(tokenA, 111, uint64(T0 + 10));
        _set(tokenB, 222, uint64(T0 + 1000));
        assertEq(oracle.coverageOf(tokenA), 111);
        assertEq(oracle.coverageOf(tokenB), 222);
        vm.warp(T0 + 11);
        assertEq(oracle.coverageOf(tokenA), 0);
        assertEq(oracle.coverageOf(tokenB), 222);
    }

    function test_FR_COV_07_coverageExpiryReadsZeroWhilePhaseExpiryReadsOpen() public {
        vm.startPrank(operator);
        oracle.setPhase(tokenA, IPhaseOracle.Phase.Closed, uint64(T0 + 10));
        oracle.setCoverage(tokenA, 9000, uint64(T0 + 10));
        vm.stopPrank();
        assertEq(uint8(oracle.phaseOf(tokenA)), uint8(IPhaseOracle.Phase.Closed));
        assertEq(oracle.coverageOf(tokenA), 9000);
        vm.warp(T0 + 11);
        assertEq(uint8(oracle.phaseOf(tokenA)), uint8(IPhaseOracle.Phase.Open));
        assertEq(oracle.coverageOf(tokenA), 0);
    }

    function test_FR_COV_07_coverageDoesNotDisturbPhase() public {
        vm.prank(operator);
        oracle.setPhase(tokenA, IPhaseOracle.Phase.Reopening, uint64(T0 + 100));
        _set(tokenA, 5, uint64(T0 + 5));
        assertEq(uint8(oracle.phaseOf(tokenA)), uint8(IPhaseOracle.Phase.Reopening));
        (IPhaseOracle.PhaseRecord memory rec,) = oracle.recordOf(tokenA);
        assertEq(rec.validUntil, uint64(T0 + 100));
    }

    function test_FR_COV_07_phaseWriteDoesNotDisturbCoverage() public {
        _set(tokenA, 5, uint64(T0 + 100));
        vm.prank(operator);
        oracle.setPhase(tokenA, IPhaseOracle.Phase.Closed, uint64(T0 + 5));
        assertEq(oracle.coverageOf(tokenA), 5);
    }

    function test_FR_COV_07_newOperatorWritesOldOperatorCannot() public {
        vm.prank(operator);
        oracle.setOperator(stranger);
        vm.prank(operator);
        vm.expectRevert(IPhaseOracle.NotOperator.selector);
        oracle.setCoverage(tokenA, 1, uint64(T0 + 10));
        vm.prank(stranger);
        oracle.setCoverage(tokenA, 1, uint64(T0 + 10));
        assertEq(oracle.coverageOf(tokenA), 1);
    }

    function testFuzz_FR_COV_07_roundtripAndExpiry(uint32 cov, uint32 ahead, uint32 elapsed)
        public
    {
        ahead = uint32(bound(ahead, 1, 365 days));
        uint64 until = uint64(T0 + ahead);
        _set(tokenA, cov, until);
        vm.warp(T0 + uint256(elapsed));
        uint32 got = oracle.coverageOf(tokenA);
        if (T0 + uint256(elapsed) <= until) assertEq(got, cov);
        else assertEq(got, 0);
    }

    function testFuzz_FR_COV_07_validUntilNotFutureAlwaysReverts(uint64 until) public {
        until = uint64(bound(until, 0, T0));
        vm.prank(operator);
        vm.expectRevert(
            abi.encodeWithSelector(IPhaseOracle.ValidUntilNotInFuture.selector, until, uint64(T0))
        );
        oracle.setCoverage(tokenA, 1, until);
    }

    function testFuzz_FR_COV_07_nonOperatorAlwaysReverts(address who, uint32 cov, uint64 until)
        public
    {
        vm.assume(who != operator);
        vm.prank(who);
        vm.expectRevert(IPhaseOracle.NotOperator.selector);
        oracle.setCoverage(tokenA, cov, until);
    }
}
