// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Vm} from "forge-std/Vm.sol";
import {Fixture} from "./Fixture.sol";
import {IRefVenue} from "../src/interfaces/IRefVenue.sol";
import {IFacilityVenue} from "../src/interfaces/IFacilityVenue.sol";
import {IPhaseOracle} from "../src/interfaces/IPhaseOracle.sol";
import {MockStockToken} from "../src/mocks/MockStockToken.sol";

/// @dev FR-VEN-01 (market and share accounting), FR-VEN-02 (liquidate gate), FR-VEN-03 (queue
///      marks), FR-VEN-05 (re-enable), D-25 (lapse). Settlement is in RefVenueSettle.t.sol.
contract RefVenueTest is Fixture {
    event Supplied(address indexed onBehalf, uint256 assets, uint256 shares);
    event Withdrawn(
        address indexed account, address indexed receiver, uint256 assets, uint256 shares
    );
    event Borrowed(
        address indexed account, address indexed receiver, uint256 assets, uint256 shares
    );
    event Repaid(address indexed onBehalf, uint256 assets, uint256 shares);
    event CollateralSupplied(address indexed onBehalf, uint256 assets);
    event CollateralWithdrawn(address indexed account, address indexed receiver, uint256 assets);
    event Liquidated(
        address indexed borrower,
        address indexed liquidator,
        uint256 seizedCollateral,
        uint256 repaidAssets
    );
    event QueuedMarked(bytes32 indexed positionId, uint64 validUntil);
    event QueueCleared(bytes32 indexed positionId);
    event Cured(bytes32 indexed positionId);

    // ------------------------------------------------------------------ FR-VEN-01

    function test_FR_VEN_01_Configuration() public view {
        assertEq(venue.loanToken(), address(usdc));
        assertEq(venue.collateralToken(), address(stock));
        assertEq(venue.lltv(), LLTV);
        assertEq(venue.phaseOracle(), address(phases));
        assertEq(venue.operator(), operator);
        assertEq(venue.facilityEscrow(), address(escrow));
        assertEq(venue.oraclePrice(), PRICE);
    }

    function test_FR_VEN_01_OraclePriceFollowsOracle() public {
        oracle.setPrice(42e24);
        assertEq(venue.oraclePrice(), 42e24);
    }

    function test_FR_VEN_01_SupplyMintsSharesRoundedDown() public {
        usdc.mint(lender, 10_000e6);
        vm.startPrank(lender);
        usdc.approve(address(venue), 10_000e6);
        vm.expectEmit(true, false, false, true, address(venue));
        emit Supplied(lender, 10_000e6, 10_000e6 * VIRTUAL_SHARES);
        uint256 shares = venue.supply(10_000e6, lender);
        vm.stopPrank();
        assertEq(shares, 10_000e6 * VIRTUAL_SHARES);
        assertEq(venue.supplyShares(lender), shares);
        (uint256 tA, uint256 tS) = venue.totalSupply();
        assertEq(tA, 10_000e6);
        assertEq(tS, shares);
        assertEq(usdc.balanceOf(address(venue)), 10_000e6);
        assertEq(usdc.balanceOf(lender), 0);
    }

    function test_FR_VEN_01_SupplyOnBehalfCreditsOtherAccount() public {
        usdc.mint(lender, 1000e6);
        vm.startPrank(lender);
        usdc.approve(address(venue), 1000e6);
        venue.supply(1000e6, other);
        vm.stopPrank();
        assertEq(venue.supplyShares(other), 1000e6 * VIRTUAL_SHARES);
        assertEq(venue.supplyShares(lender), 0);
    }

    function test_FR_VEN_01_SupplyWithoutApprovalReverts() public {
        usdc.mint(lender, 1e6);
        vm.prank(lender);
        vm.expectRevert();
        venue.supply(1e6, lender);
    }

    function test_FR_VEN_01_WithdrawBurnsSharesRoundedUp() public {
        _supplyLiquidity(lender, 10_000e6);
        vm.expectEmit(true, true, false, true, address(venue));
        emit Withdrawn(lender, other, 4000e6, 4000e6 * VIRTUAL_SHARES);
        vm.prank(lender);
        uint256 burned = venue.withdraw(4000e6, other);
        assertEq(burned, 4000e6 * VIRTUAL_SHARES);
        assertEq(usdc.balanceOf(other), 4000e6);
        (uint256 tA, uint256 tS) = venue.totalSupply();
        assertEq(tA, 6000e6);
        assertEq(tS, 6000e6 * VIRTUAL_SHARES);
    }

    function test_FR_VEN_01_WithdrawCannotExceedOwnShares() public {
        _supplyLiquidity(lender, 1000e6);
        _supplyLiquidity(other, 1000e6);
        vm.prank(other);
        vm.expectRevert();
        venue.withdraw(1000e6 + 1, other);
        // a stranger holds no shares at all
        vm.prank(liquidator);
        vm.expectRevert();
        venue.withdraw(1, liquidator);
    }

    function test_FR_VEN_01_WithdrawBeyondLiquidityReverts() public {
        _standardBorrow(); // 10_000 supplied, 800 borrowed, 9_200 liquid
        vm.prank(lender);
        vm.expectRevert(IRefVenue.InsufficientLiquidity.selector);
        venue.withdraw(9200e6 + 1, lender);
        vm.prank(lender);
        venue.withdraw(9200e6, lender); // exactly the liquidity
    }

    function test_FR_VEN_01_BorrowMintsSharesRoundedUpAndPaysReceiver() public {
        _supplyLiquidity(lender, 10_000e6);
        _depositCollateral(borrower, 10e18);
        uint256 expectShares = toSharesUp(800e6, 0, 0);
        vm.expectEmit(true, true, false, true, address(venue));
        emit Borrowed(borrower, other, 800e6, expectShares);
        vm.prank(borrower);
        uint256 shares = venue.borrow(800e6, other);
        assertEq(shares, expectShares);
        assertEq(usdc.balanceOf(other), 800e6);
        assertEq(venue.position(borrower).borrowShares, shares);
        (uint256 tA, uint256 tS) = venue.totalBorrow();
        assertEq(tA, 800e6);
        assertEq(tS, shares);
    }

    function test_FR_VEN_01_BorrowAtLltvOkOneUnitOverFails() public {
        _supplyLiquidity(lender, 10_000e6);
        _depositCollateral(borrower, 10e18);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.HealthCheckFailed.selector);
        venue.borrow(800e6 + 1, borrower);
        _borrow(borrower, 800e6);
        assertTrue(venue.isHealthy(borrower));
    }

    function test_FR_VEN_01_BorrowBeyondLiquidityReverts() public {
        _supplyLiquidity(lender, 100e6);
        _depositCollateral(borrower, 10e18);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.InsufficientLiquidity.selector);
        venue.borrow(101e6, borrower);
    }

    function test_FR_VEN_01_BorrowWithoutCollateralFails() public {
        _supplyLiquidity(lender, 100e6);
        vm.prank(other);
        vm.expectRevert(IRefVenue.HealthCheckFailed.selector);
        venue.borrow(1, other);
    }

    function test_FR_VEN_01_RepayByAssets() public {
        _standardBorrow();
        usdc.mint(borrower, 300e6);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 300e6);
        (uint256 tA, uint256 tS) = venue.totalBorrow();
        uint256 expectShares = toSharesDown(300e6, tA, tS);
        vm.expectEmit(true, false, false, true, address(venue));
        emit Repaid(borrower, 300e6, expectShares);
        (uint256 a, uint256 s) = venue.repay(300e6, 0, borrower);
        vm.stopPrank();
        assertEq(a, 300e6);
        assertEq(s, expectShares);
        assertEq(venue.position(borrower).borrowShares, 800e6 * VIRTUAL_SHARES - expectShares);
        assertEq(usdc.balanceOf(borrower), 800e6); // borrowed 800, minted 300, repaid 300 -> 800
    }

    function test_FR_VEN_01_RepayByShares() public {
        _standardBorrow();
        (uint256 tA, uint256 tS) = venue.totalBorrow();
        uint256 sharesToRepay = 200e6 * VIRTUAL_SHARES;
        uint256 expectAssets = toAssetsUp(sharesToRepay, tA, tS);
        usdc.mint(borrower, 1000e6);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 1000e6);
        uint256 before = usdc.balanceOf(borrower);
        vm.expectEmit(true, false, false, true, address(venue));
        emit Repaid(borrower, expectAssets, sharesToRepay);
        (uint256 a, uint256 s) = venue.repay(0, sharesToRepay, borrower);
        vm.stopPrank();
        assertEq(s, sharesToRepay);
        assertEq(a, expectAssets);
        assertEq(before - usdc.balanceOf(borrower), expectAssets);
    }

    function test_FR_VEN_01_RepayAllSharesClearsDebt() public {
        _standardBorrow();
        uint256 all = venue.position(borrower).borrowShares;
        usdc.mint(borrower, 1000e6);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 1000e6);
        venue.repay(0, all, borrower);
        vm.stopPrank();
        assertEq(venue.position(borrower).borrowShares, 0);
        (uint256 tA, uint256 tS) = venue.totalBorrow();
        assertEq(tA, 0);
        assertEq(tS, 0);
    }

    function test_FR_VEN_01_RepayOnBehalfOfAnotherBorrower() public {
        _standardBorrow();
        usdc.mint(other, 100e6);
        vm.startPrank(other);
        usdc.approve(address(venue), 100e6);
        venue.repay(100e6, 0, borrower);
        vm.stopPrank();
        assertEq(usdc.balanceOf(other), 0);
        assertLt(venue.position(borrower).borrowShares, 800e6 * VIRTUAL_SHARES);
    }

    function test_FR_VEN_01_RepayRequiresExactlyOneOfAssetsOrShares() public {
        _standardBorrow();
        vm.expectRevert(IRefVenue.InconsistentInput.selector);
        venue.repay(0, 0, borrower);
        vm.expectRevert(IRefVenue.InconsistentInput.selector);
        venue.repay(1, 1, borrower);
    }

    function test_FR_VEN_01_SupplyAndWithdrawCollateral() public {
        stock.mint(borrower, 10e18);
        vm.startPrank(borrower);
        stock.approve(address(venue), 10e18);
        vm.expectEmit(true, false, false, true, address(venue));
        emit CollateralSupplied(borrower, 10e18);
        venue.supplyCollateral(10e18, borrower);
        assertEq(venue.position(borrower).collateral, 10e18);
        assertEq(stock.balanceOf(address(venue)), 10e18);

        vm.expectEmit(true, true, false, true, address(venue));
        emit CollateralWithdrawn(borrower, other, 4e18);
        venue.withdrawCollateral(4e18, other);
        vm.stopPrank();
        assertEq(venue.position(borrower).collateral, 6e18);
        assertEq(stock.balanceOf(other), 4e18);
    }

    function test_FR_VEN_01_WithdrawCollateralOnlyOwnPosition() public {
        _depositCollateral(borrower, 10e18);
        vm.prank(other);
        vm.expectRevert();
        venue.withdrawCollateral(1e18, other);
    }

    function test_FR_VEN_01_WithdrawCollateralHealthCheck() public {
        _standardBorrow(); // at LLTV exactly: no collateral can leave
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.HealthCheckFailed.selector);
        venue.withdrawCollateral(1, borrower);
    }

    function test_FR_VEN_01_IsHealthyTracksOraclePrice() public {
        _standardBorrow();
        assertTrue(venue.isHealthy(borrower));
        _makeUnhealthy();
        assertFalse(venue.isHealthy(borrower));
        oracle.setPrice(PRICE);
        assertTrue(venue.isHealthy(borrower));
    }

    function test_FR_VEN_01_NoDebtIsHealthy() public view {
        assertTrue(venue.isHealthy(other));
    }

    /// @dev After bad debt the share price is no longer the clean 1e6 ratio; rounding must then
    ///      favour the protocol on every path.
    function _supplySpare(address who, uint256 amt) internal {
        usdc.mint(who, amt);
        vm.startPrank(who);
        usdc.approve(address(venue), amt);
        venue.supply(amt, who);
        vm.stopPrank();
    }

    function test_FR_VEN_01_RoundingFavoursProtocolAfterBadDebt() public {
        _standardBorrow();
        _badDebtFill(); // 400 USDC of bad debt; supply assets drop below shares/1e6
        // spare shares: the Morpho round-up on withdraw may burn minted+1 shares
        _supplySpare(other, 10e6);
        (uint256 sA, uint256 sS) = venue.totalSupply();
        assertLt(sA * VIRTUAL_SHARES, sS); // share price < 1
        uint256 amount = 333_333_333;
        usdc.mint(other, amount);
        vm.startPrank(other);
        usdc.approve(address(venue), amount);
        uint256 minted = venue.supply(amount, other);
        assertEq(minted, toSharesDown(amount, sA, sS));
        // a supplier can never extract more than they put in
        (sA, sS) = venue.totalSupply();
        uint256 burned = venue.withdraw(amount, other);
        vm.stopPrank();
        assertGe(burned, minted);
        assertEq(burned, toSharesUp(amount, sA, sS));
    }

    function testFuzz_FR_VEN_01_SupplyThenWithdrawNeverProfits(uint96 amount, bool distort)
        public
    {
        amount = uint96(bound(amount, 1e6, 1e12));
        _standardBorrow();
        if (distort) _badDebtFill();
        _supplySpare(other, 10e6); // spare shares so round-up on withdraw cannot underflow
        usdc.mint(other, amount);
        vm.startPrank(other);
        usdc.approve(address(venue), amount);
        uint256 minted = venue.supply(amount, other);
        uint256 burned = venue.withdraw(amount, other);
        vm.stopPrank();
        assertGe(burned, minted);
        assertEq(usdc.balanceOf(other), amount);
    }

    function testFuzz_FR_VEN_01_BorrowThenRepayNeverProfits(uint96 amount, bool distort) public {
        amount = uint96(bound(amount, 1e6, 100e6));
        _standardBorrow();
        if (distort) _badDebtFill();
        _depositCollateral(other, 1000e18);
        uint256 got;
        vm.prank(other);
        uint256 shares = venue.borrow(amount, other);
        got = amount;
        usdc.mint(other, 1e12);
        vm.startPrank(other);
        usdc.approve(address(venue), type(uint256).max);
        (uint256 paid, uint256 burned) = venue.repay(0, shares, other);
        vm.stopPrank();
        assertEq(burned, shares);
        assertGe(paid, got);
    }

    /// @dev Takes all of the borrower's collateral for less than the debt: 400 USDC bad debt.
    function _badDebtFill() internal {
        oracle.setPrice(40e24);
        _providerDeposit(1000e6);
        _lock(keccak256("commitment:bd"), 400e6);
        _settle(_fill(keccak256("fill:bd"), keccak256("commitment:bd"), 10e18, 400e6, 100));
        oracle.setPrice(PRICE);
    }

    // ------------------------------------------------------------------ FR-VEN-02

    function test_FR_VEN_02_LiquidateWorksWhenOpenAndUnhealthy() public {
        _standardBorrow();
        _makeUnhealthy();
        uint256 collBefore = venue.position(borrower).collateral;
        usdc.mint(liquidator, 1000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1000e6);
        vm.recordLogs();
        uint256 repaid = venue.liquidate(borrower, 2e18, other);
        vm.stopPrank();
        assertGt(repaid, 0);
        assertLe(repaid, 2e18 * 50e24 / 1e36); // never more than the seized collateral is worth
        assertEq(stock.balanceOf(other), 2e18);
        assertEq(venue.position(borrower).collateral, collBefore - 2e18);
        assertLt(venue.position(borrower).borrowShares, 800e6 * VIRTUAL_SHARES);
        assertEq(usdc.balanceOf(liquidator), 1000e6 - repaid);
    }

    function test_FR_VEN_02_LiquidateEmitsLiquidated() public {
        _standardBorrow();
        _makeUnhealthy();
        usdc.mint(liquidator, 1000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1000e6);
        vm.expectEmit(true, true, false, false, address(venue));
        emit Liquidated(borrower, liquidator, 1e18, 0);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
    }

    function test_FR_VEN_02_LiquidateRevertsOnHealthyPosition() public {
        _standardBorrow();
        vm.prank(liquidator);
        vm.expectRevert(IRefVenue.HealthCheckFailed.selector);
        venue.liquidate(borrower, 1e18, liquidator);
    }

    function test_FR_VEN_02_LiquidateRevertsWhileClosed() public {
        _standardBorrow();
        _makeUnhealthy();
        vm.prank(operator);
        phases.setPhase(address(stock), IPhaseOracle.Phase.Closed, uint64(T0 + 1000));
        vm.prank(liquidator);
        vm.expectRevert(IRefVenue.LiquidationBlocked.selector);
        venue.liquidate(borrower, 1e18, liquidator);
    }

    function test_FR_VEN_02_LiquidateRevertsWhileReopening_D07() public {
        _standardBorrow();
        _makeUnhealthy();
        vm.prank(operator);
        phases.setPhase(address(stock), IPhaseOracle.Phase.Reopening, uint64(T0 + 1000));
        vm.prank(liquidator);
        vm.expectRevert(IRefVenue.LiquidationBlocked.selector);
        venue.liquidate(borrower, 1e18, liquidator);
    }

    function test_FR_VEN_02_ClosedPhaseOfAnotherAssetDoesNotBlock() public {
        _standardBorrow();
        _makeUnhealthy();
        vm.prank(operator);
        phases.setPhase(makeAddr("otherAsset"), IPhaseOracle.Phase.Closed, uint64(T0 + 1000));
        usdc.mint(liquidator, 1000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1000e6);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
    }

    function test_D25_LiquidateAllowedAfterClosedPhaseExpires() public {
        _standardBorrow();
        _makeUnhealthy();
        vm.prank(operator);
        phases.setPhase(address(stock), IPhaseOracle.Phase.Closed, uint64(T0 + 1000));
        vm.warp(T0 + 1000); // still valid at validUntil
        vm.prank(liquidator);
        vm.expectRevert(IRefVenue.LiquidationBlocked.selector);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.warp(T0 + 1001); // dead facility cannot freeze liquidations
        usdc.mint(liquidator, 1000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1000e6);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
    }

    function test_FR_VEN_05_LiquidateReEnabledWhenPhaseBecomesOpen() public {
        _standardBorrow();
        _makeUnhealthy();
        vm.startPrank(operator);
        phases.setPhase(address(stock), IPhaseOracle.Phase.Closed, uint64(T0 + 1000));
        vm.stopPrank();
        vm.prank(liquidator);
        vm.expectRevert(IRefVenue.LiquidationBlocked.selector);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.prank(operator);
        phases.setPhase(address(stock), IPhaseOracle.Phase.Open, uint64(T0 + 1000));
        usdc.mint(liquidator, 1000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1000e6);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
    }

    // ------------------------------------------------------------------ FR-VEN-03

    function _mark(uint64 until) internal {
        vm.prank(operator);
        venue.markQueued(pid(borrower), until);
    }

    function test_FR_VEN_03_MarkQueuedOnlyOperator() public {
        vm.expectRevert(IRefVenue.NotOperator.selector);
        venue.markQueued(pid(borrower), uint64(T0 + 100));
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.NotOperator.selector);
        venue.markQueued(pid(borrower), uint64(T0 + 100));
    }

    function test_FR_VEN_03_MarkQueuedEmitsAndRecords() public {
        assertFalse(venue.isQueued(pid(borrower)));
        assertEq(venue.queuedUntil(pid(borrower)), 0);
        vm.expectEmit(true, false, false, true, address(venue));
        emit QueuedMarked(pid(borrower), uint64(T0 + 100));
        _mark(uint64(T0 + 100));
        assertTrue(venue.isQueued(pid(borrower)));
        assertEq(venue.queuedUntil(pid(borrower)), T0 + 100);
    }

    function test_FR_VEN_03_ValidUntilMustBeStrictlyFuture() public {
        vm.startPrank(operator);
        vm.expectRevert(abi.encodeWithSelector(IRefVenue.ValidUntilNotInFuture.selector, T0));
        venue.markQueued(pid(borrower), uint64(T0));
        vm.expectRevert(abi.encodeWithSelector(IRefVenue.ValidUntilNotInFuture.selector, T0 - 1));
        venue.markQueued(pid(borrower), uint64(T0 - 1));
        vm.stopPrank();
    }

    function test_FR_VEN_03_RemarkReplacesExpiry() public {
        _mark(uint64(T0 + 100));
        _mark(uint64(T0 + 50)); // can shorten as well as extend
        assertEq(venue.queuedUntil(pid(borrower)), T0 + 50);
        _mark(uint64(T0 + 500));
        assertEq(venue.queuedUntil(pid(borrower)), T0 + 500);
    }

    function test_FR_VEN_03_QueuedBlocksBorrow() public {
        _supplyLiquidity(lender, 10_000e6);
        _depositCollateral(borrower, 10e18);
        _mark(uint64(T0 + 100));
        vm.prank(borrower);
        vm.expectRevert(abi.encodeWithSelector(IRefVenue.PositionQueued.selector, pid(borrower)));
        venue.borrow(1e6, borrower);
    }

    function test_FR_VEN_03_QueuedBlocksWithdrawCollateral() public {
        _depositCollateral(borrower, 10e18);
        _mark(uint64(T0 + 100));
        vm.prank(borrower);
        vm.expectRevert(abi.encodeWithSelector(IRefVenue.PositionQueued.selector, pid(borrower)));
        venue.withdrawCollateral(1e18, borrower);
    }

    function test_FR_VEN_03_QueuedAllowsRepayAndSupplyCollateral() public {
        _standardBorrow();
        _mark(uint64(T0 + 100));
        usdc.mint(borrower, 10e6);
        stock.mint(borrower, 1e18);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 10e6);
        stock.approve(address(venue), 1e18);
        venue.repay(10e6, 0, borrower);
        venue.supplyCollateral(1e18, borrower);
        vm.stopPrank();
        assertEq(venue.position(borrower).collateral, 11e18);
    }

    function test_FR_VEN_03_MarkOfOnePositionDoesNotBlockAnother() public {
        _depositCollateral(other, 10e18);
        _mark(uint64(T0 + 100));
        vm.prank(other);
        venue.withdrawCollateral(1e18, other);
    }

    function test_FR_VEN_03_QueuedBlocksOpenMarketLiquidationEvenWhenPhaseOpen() public {
        _standardBorrow();
        _makeUnhealthy();
        _mark(uint64(T0 + 100));
        vm.prank(liquidator);
        vm.expectRevert(IRefVenue.LiquidationBlocked.selector);
        venue.liquidate(borrower, 1e18, liquidator);
    }

    function test_FR_VEN_03_CuredEmittedWhenSupplyCollateralRestoresHealth() public {
        _standardBorrow();
        _makeUnhealthy();
        _mark(uint64(T0 + 100));
        // need 800/(0.8*50) = 20 stock in total; add 10 more
        stock.mint(borrower, 10e18);
        vm.startPrank(borrower);
        stock.approve(address(venue), 10e18);
        vm.expectEmit(true, false, false, true, address(venue));
        emit Cured(pid(borrower));
        venue.supplyCollateral(10e18, borrower);
        vm.stopPrank();
        assertTrue(venue.isHealthy(borrower));
    }

    function test_FR_VEN_03_CuredEmittedWhenRepayRestoresHealth() public {
        _standardBorrow();
        _makeUnhealthy();
        _mark(uint64(T0 + 100));
        // max borrow is 400 -> repay 400 to be exactly at LLTV
        usdc.mint(borrower, 400e6);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 400e6);
        vm.expectEmit(true, false, false, true, address(venue));
        emit Cured(pid(borrower));
        venue.repay(400e6, 0, borrower);
        vm.stopPrank();
    }

    function test_FR_VEN_03_NoCuredWhilePositionStillUnhealthy() public {
        _standardBorrow();
        _makeUnhealthy();
        _mark(uint64(T0 + 100));
        usdc.mint(borrower, 10e6);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 10e6);
        vm.recordLogs();
        venue.repay(10e6, 0, borrower);
        vm.stopPrank();
        assertEq(_countTopic(Cured.selector), 0);
    }

    function test_FR_VEN_03_NoCuredForUnqueuedPosition() public {
        _standardBorrow();
        _makeUnhealthy();
        stock.mint(borrower, 10e18);
        vm.startPrank(borrower);
        stock.approve(address(venue), 10e18);
        vm.recordLogs();
        venue.supplyCollateral(10e18, borrower);
        vm.stopPrank();
        assertEq(_countTopic(Cured.selector), 0);
    }

    function _countTopic(bytes32 sig) internal returns (uint256 n) {
        Vm.Log[] memory logs = vm.getRecordedLogs();
        for (uint256 i = 0; i < logs.length; i++) {
            if (logs[i].topics.length > 0 && logs[i].topics[0] == sig) n++;
        }
    }

    // ------------------------------------------------------------------ D-25 lapse

    function test_D25_MarkLapsesAtValidUntil() public {
        _supplyLiquidity(lender, 10_000e6);
        _depositCollateral(borrower, 10e18);
        _mark(uint64(T0 + 100));
        vm.warp(T0 + 100); // still queued at validUntil
        assertTrue(venue.isQueued(pid(borrower)));
        vm.prank(borrower);
        vm.expectRevert(abi.encodeWithSelector(IRefVenue.PositionQueued.selector, pid(borrower)));
        venue.borrow(1e6, borrower);

        vm.warp(T0 + 101); // lapsed: a dead facility cannot trap borrowers
        assertFalse(venue.isQueued(pid(borrower)));
        assertEq(venue.queuedUntil(pid(borrower)), T0 + 100);
        vm.startPrank(borrower);
        venue.borrow(1e6, borrower);
        venue.withdrawCollateral(1e18, borrower);
        vm.stopPrank();
    }

    function test_D25_LapsedMarkReEnablesLiquidation() public {
        _standardBorrow();
        _makeUnhealthy();
        _mark(uint64(T0 + 100));
        vm.warp(T0 + 101);
        usdc.mint(liquidator, 1000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1000e6);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
    }

    function testFuzz_D25_IsQueuedMatchesTimestamp(uint32 ttl, uint32 elapsed) public {
        ttl = uint32(bound(ttl, 1, 1e6));
        _mark(uint64(T0 + ttl));
        vm.warp(uint256(T0) + elapsed);
        assertEq(venue.isQueued(pid(borrower)), elapsed <= ttl);
    }

    // ------------------------------------------------------------------ FR-VEN-05

    function test_FR_VEN_05_ClearQueuedOnlyOperator() public {
        _mark(uint64(T0 + 100));
        vm.expectRevert(IRefVenue.NotOperator.selector);
        venue.clearQueued(pid(borrower));
        assertTrue(venue.isQueued(pid(borrower)));
    }

    function test_FR_VEN_05_ClearQueuedEmitsAndResets() public {
        _mark(uint64(T0 + 100));
        vm.expectEmit(true, false, false, true, address(venue));
        emit QueueCleared(pid(borrower));
        vm.prank(operator);
        venue.clearQueued(pid(borrower));
        assertFalse(venue.isQueued(pid(borrower)));
        assertEq(venue.queuedUntil(pid(borrower)), 0);
    }

    function test_FR_VEN_05_ClearQueuedOnUnmarkedIsNoOp() public {
        vm.recordLogs();
        vm.prank(operator);
        venue.clearQueued(pid(borrower));
        assertEq(_countTopic(QueueCleared.selector), 0);
    }

    function test_FR_VEN_05_ClearQueuedReEnablesBorrowWithdrawAndLiquidation() public {
        _standardBorrow();
        _depositCollateral(borrower, 5e18);
        _mark(uint64(T0 + 1000));
        vm.prank(operator);
        venue.clearQueued(pid(borrower));
        vm.prank(borrower);
        venue.withdrawCollateral(1e18, borrower);
        _makeUnhealthy();
        usdc.mint(liquidator, 1000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1000e6);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
    }

    function test_FR_VEN_05_ClearedMarkCanBeSetAgain() public {
        _mark(uint64(T0 + 100));
        vm.prank(operator);
        venue.clearQueued(pid(borrower));
        _mark(uint64(T0 + 200));
        assertTrue(venue.isQueued(pid(borrower)));
    }
}
