// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {CoverageFixture} from "./RefVenueCoverage.t.sol";
import {IRefVenue} from "../src/interfaces/IRefVenue.sol";

/// @dev FR-COV-09: the gate limits new risk only. A position opened above lltvBase while coverage was
///      valid is neither liquidatable nor blocked from repaying when the coverage expires or drops below the
///      minimum, stays liquidatable only above lltvBoost, and cannot borrow further above lltvBase.
///      Fixture: PRICE = 100 USDC per stock, 10 stock held, so base max borrow 600 USDC, boost max 800 USDC.
contract RefVenueExistingPositionsTest is CoverageFixture {
    uint64 internal constant EXPIRED = uint64(T0 + 2 days);

    /// @dev Opens a position of `debt` USDC (above base) under valid coverage, then lets the coverage expire.
    function _openAboveBaseThenExpire(uint256 debt) internal {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, debt);
        assertGt(_debt(borrower), _maxBorrow(borrower, BASE));
        vm.warp(EXPIRED);
        assertEq(phases.coverageOf(address(stock)), 0);
    }

    function _liquidate(uint256 seized) internal returns (uint256) {
        usdc.mint(liquidator, 1000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1000e6);
        uint256 repaid = venue.liquidate(borrower, seized, liquidator);
        vm.stopPrank();
        return repaid;
    }

    function _expectNotLiquidatable() internal {
        usdc.mint(liquidator, 1000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1000e6);
        vm.expectRevert(IRefVenue.HealthCheckFailed.selector);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
    }

    // ---- neither liquidated nor forced to de-risk ----

    function test_FR_COV_09_aboveBasePositionIsNotLiquidatableWhenCoverageExpires() public {
        _openAboveBaseThenExpire(780e6);
        assertTrue(venue.isHealthy(borrower));
        _expectNotLiquidatable();
        assertEq(_debt(borrower), 780e6);
        assertEq(venue.position(borrower).collateral, 10e18);
    }

    function test_FR_COV_09_aboveBasePositionIsNotLiquidatableWhenCoverageDropsBelowTheMinimum()
        public
    {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 780e6);
        _coverage(MIN_COV - 1, uint64(T0 + 1 days));
        assertTrue(venue.isHealthy(borrower));
        _expectNotLiquidatable();
        _coverage(0, uint64(T0 + 1 days));
        assertTrue(venue.isHealthy(borrower));
        _expectNotLiquidatable();
        assertEq(_debt(borrower), 780e6);
    }

    function test_FR_COV_09_aboveBasePositionStaysHealthyAtTheBoostLimitAfterExpiry() public {
        _openAboveBaseThenExpire(800e6);
        assertTrue(venue.isHealthy(borrower));
        _expectNotLiquidatable();
    }

    // ---- not blocked from repay (or from adding collateral) ----

    function test_FR_COV_09_aboveBasePositionCanRepayInPartAndInFullAfterExpiry() public {
        _openAboveBaseThenExpire(780e6);
        usdc.mint(borrower, 800e6);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 800e6);
        venue.repay(100e6, 0, borrower);
        vm.stopPrank();
        assertEq(_debt(borrower), 680e6);
        vm.startPrank(borrower);
        venue.repay(680e6, 0, borrower);
        vm.stopPrank();
        assertEq(_debt(borrower), 0);
    }

    function test_FR_COV_09_aboveBasePositionCanRepayWhileTheCoverageReadsZeroAndAddCollateral()
        public
    {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 780e6);
        _coverage(0, uint64(T0 + 1 days));
        usdc.mint(borrower, 10e6);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 10e6);
        venue.repay(10e6, 0, borrower);
        vm.stopPrank();
        assertEq(_debt(borrower), 770e6);
        _collateral(borrower, 1e18);
        assertEq(venue.position(borrower).collateral, 11e18);
    }

    // ---- liquidatable only above lltvBoost ----

    function test_FR_COV_09_liquidatableOnlyAboveBoost() public {
        _openAboveBaseThenExpire(780e6);
        // price 97.5: collateral 975, boost max 780 = debt: still healthy (strict, like FR-COV-08)
        priceOracle.setPrice(PRICE * 975 / 1000);
        assertTrue(venue.isHealthy(borrower));
        _expectNotLiquidatable();
        // price 97.4: collateral 974, boost max 779.2 < 780: liquidatable although the coverage reads zero
        priceOracle.setPrice(PRICE * 974 / 1000);
        assertFalse(venue.isHealthy(borrower));
        assertGt(_liquidate(1e18), 0);
    }

    function test_FR_COV_09_priceDropBelowBaseButNotBoostDoesNotLiquidateAnExistingPosition()
        public
    {
        _openAboveBaseThenExpire(700e6);
        // collateral 900: base max 540 < 700 debt, boost max 720 >= 700
        priceOracle.setPrice(PRICE * 90 / 100);
        assertTrue(venue.isHealthy(borrower));
        _expectNotLiquidatable();
    }

    // ---- cannot borrow further above lltvBase ----

    function test_FR_COV_09_cannotBorrowFurtherAboveBaseAfterExpiry() public {
        _openAboveBaseThenExpire(700e6);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(1, borrower);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(50e6, borrower);
        assertEq(_debt(borrower), 700e6);
    }

    function test_FR_COV_09_cannotWithdrawCollateralAboveBaseAfterExpiry() public {
        _openAboveBaseThenExpire(700e6);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.withdrawCollateral(1, borrower);
    }

    function test_FR_COV_09_afterRepayingBelowBaseTheBorrowerMayBorrowBackUpToBaseOnly() public {
        _openAboveBaseThenExpire(700e6);
        usdc.mint(borrower, 200e6);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 200e6);
        venue.repay(110e6, 0, borrower); // 590
        vm.stopPrank();
        _borrow(borrower, 10e6); // exactly the base limit: 600
        assertEq(_debt(borrower), 600e6);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(1e6, borrower);
    }

    // ---- fuzz ----

    function testFuzz_FR_COV_09_aboveBasePositionSurvivesAnyCoverageDrop(
        uint256 debt,
        uint32 cov,
        uint32 elapsed
    ) public {
        debt = bound(debt, 600e6 + 1e6, 800e6);
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, debt);
        uint256 opened = _debt(borrower);
        // any later coverage state below the minimum: a lower value, an expired one, or none at all
        cov = uint32(bound(cov, 0, MIN_COV - 1));
        _coverage(cov, uint64(T0 + 1 hours));
        vm.warp(T0 + 1 + uint256(elapsed % 3 days));
        assertLt(phases.coverageOf(address(stock)), MIN_COV);
        // neither liquidatable ...
        assertTrue(venue.isHealthy(borrower));
        _expectNotLiquidatable();
        // ... nor blocked from repaying ...
        usdc.mint(borrower, 1e6);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 1e6);
        venue.repay(1e6, 0, borrower);
        vm.stopPrank();
        assertLt(_debt(borrower), opened);
        // ... and unable to borrow more while above base
        if (_debt(borrower) >= _maxBorrow(borrower, BASE)) {
            vm.prank(borrower);
            vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
            venue.borrow(1, borrower);
        }
    }
}
