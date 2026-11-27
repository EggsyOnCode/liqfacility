// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Test} from "forge-std/Test.sol";
import {RefVenue} from "../src/RefVenue.sol";
import {FacilityEscrow} from "../src/FacilityEscrow.sol";
import {PhaseOracle} from "../src/PhaseOracle.sol";
import {ReplayPriceOracle} from "../src/oracles/ReplayPriceOracle.sol";
import {MockUSDC} from "../src/mocks/MockUSDC.sol";
import {MockStockToken} from "../src/mocks/MockStockToken.sol";
import {IRefVenue} from "../src/interfaces/IRefVenue.sol";

/// @dev Shared two-threshold fixture. USDC 6 decimals, stock 18. PRICE = 100 USDC per stock, so
///      10 stock are worth 1000 USDC: base max borrow 600 USDC, boost max borrow 800 USDC.
abstract contract CoverageFixture is Test {
    uint256 internal constant PRICE = 1e26;
    uint256 internal constant BASE = 0.6e18;
    uint256 internal constant BOOST = 0.8e18;
    uint32 internal constant MIN_COV = 10_000;
    uint256 internal constant T0 = 1_000_000;

    address internal operator = makeAddr("operator");
    address internal lender = makeAddr("lender");
    address internal borrower = makeAddr("borrower");
    address internal liquidator = makeAddr("liquidator");
    address internal otherToken = makeAddr("otherToken");

    MockUSDC internal usdc;
    MockStockToken internal stock;
    ReplayPriceOracle internal priceOracle;
    PhaseOracle internal phases;
    FacilityEscrow internal escrow;
    RefVenue internal venue;

    function setUp() public virtual {
        vm.warp(T0);
        usdc = new MockUSDC();
        stock = new MockStockToken("Mock Stock", "mSTK");
        priceOracle = new ReplayPriceOracle(address(this));
        priceOracle.setPrice(PRICE);
        phases = new PhaseOracle(operator);
        escrow = new FacilityEscrow(address(usdc), operator);
        venue = _deploy(MIN_COV);
        vm.prank(operator);
        escrow.setVenue(address(venue), true);
        _supply(lender, 100_000e6);
    }

    function _deploy(uint32 minCov) internal returns (RefVenue v) {
        v = new RefVenue(
            address(usdc),
            address(stock),
            BASE,
            BOOST,
            minCov,
            address(priceOracle),
            address(phases),
            operator,
            address(escrow)
        );
    }

    function _supply(address who, uint256 amount) internal {
        usdc.mint(who, amount);
        vm.startPrank(who);
        usdc.approve(address(venue), amount);
        venue.supply(amount, who);
        vm.stopPrank();
    }

    function _collateral(address who, uint256 amount) internal {
        stock.mint(who, amount);
        vm.startPrank(who);
        stock.approve(address(venue), amount);
        venue.supplyCollateral(amount, who);
        vm.stopPrank();
    }

    function _coverage(uint32 cov, uint64 until) internal {
        vm.prank(operator);
        phases.setCoverage(address(stock), cov, until);
    }

    function _validCoverage() internal {
        _coverage(MIN_COV, uint64(T0 + 1 days));
    }

    function _borrow(address who, uint256 amt) internal {
        vm.prank(who);
        venue.borrow(amt, who);
    }

    function _withdrawCol(address who, uint256 amt) internal {
        vm.prank(who);
        venue.withdrawCollateral(amt, who);
    }

    function _debt(address who) internal view returns (uint256) {
        (uint256 tA, uint256 tS) = venue.totalBorrow();
        uint256 s = venue.position(who).borrowShares;
        return (s * (tA + 1) + (tS + 1e6) - 1) / (tS + 1e6);
    }

    function _maxBorrow(address who, uint256 lltv) internal view returns (uint256) {
        return uint256(venue.position(who).collateral) * priceOracle.price() / 1e36 * lltv / 1e18;
    }
}

/// @dev FR-COV-08: the RefVenue two-threshold gate.
contract RefVenueCoverageTest is CoverageFixture {
    // ---- parameters ----

    function test_FR_COV_08_thresholdsExposed() public view {
        assertEq(venue.lltvBase(), BASE);
        assertEq(venue.lltvBoost(), BOOST);
        assertEq(venue.minCoverageBps(), MIN_COV);
    }

    function test_FR_COV_08_lltvReturnsBoost() public view {
        assertEq(venue.lltv(), venue.lltvBoost());
        assertEq(venue.lltv(), BOOST);
    }

    function test_FR_COV_08_constructorRejectsBaseAboveBoost() public {
        vm.expectRevert();
        new RefVenue(
            address(usdc),
            address(stock),
            0.81e18,
            BOOST,
            MIN_COV,
            address(priceOracle),
            address(phases),
            operator,
            address(escrow)
        );
    }

    // ---- borrow gate ----

    function test_FR_COV_08_borrowAtBaseSucceedsWithoutCoverage() public {
        _collateral(borrower, 10e18);
        _borrow(borrower, 600e6);
        assertEq(_debt(borrower), 600e6);
    }

    function test_FR_COV_08_borrowAboveBaseRevertsWithoutCoverage() public {
        _collateral(borrower, 10e18);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(700e6, borrower);
    }

    function test_FR_COV_08_borrowJustAboveBaseRevertsWithoutCoverage() public {
        _collateral(borrower, 10e18);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(601e6, borrower);
    }

    function test_FR_COV_08_borrowAboveBaseSucceedsWithValidCoverage() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 700e6);
        assertEq(_debt(borrower), 700e6);
    }

    function test_FR_COV_08_borrowAtBoostSucceedsWithValidCoverage() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 800e6);
        assertEq(_debt(borrower), 800e6);
    }

    function test_FR_COV_08_borrowAboveBoostRevertsEvenWithCoverage() public {
        _collateral(borrower, 10e18);
        _coverage(1_000_000, uint64(T0 + 1 days));
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.HealthCheckFailed.selector);
        venue.borrow(801e6, borrower);
    }

    function test_FR_COV_08_borrowAboveBoostRevertsWithoutCoverage() public {
        _collateral(borrower, 10e18);
        vm.prank(borrower);
        vm.expectRevert();
        venue.borrow(900e6, borrower);
    }

    function test_FR_COV_08_coverageBelowMinimumKeepsBaseGate() public {
        _collateral(borrower, 10e18);
        _coverage(MIN_COV - 1, uint64(T0 + 1 days));
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(700e6, borrower);
    }

    function test_FR_COV_08_coverageExactlyMinimumOpensGate() public {
        _collateral(borrower, 10e18);
        _coverage(MIN_COV, uint64(T0 + 1 days));
        _borrow(borrower, 700e6);
    }

    function test_FR_COV_08_coverageAboveMinimumOpensGate() public {
        _collateral(borrower, 10e18);
        _coverage(MIN_COV * 3, uint64(T0 + 1 days));
        _borrow(borrower, 700e6);
    }

    function test_FR_COV_08_zeroMinimumCoverageAlwaysOpensGate() public {
        RefVenue v0 = _deploy(0);
        stock.mint(borrower, 10e18);
        usdc.mint(lender, 10_000e6);
        vm.startPrank(lender);
        usdc.approve(address(v0), 10_000e6);
        v0.supply(10_000e6, lender);
        vm.stopPrank();
        vm.startPrank(borrower);
        stock.approve(address(v0), 10e18);
        v0.supplyCollateral(10e18, borrower);
        v0.borrow(800e6, borrower);
        vm.stopPrank();
        assertEq(v0.minCoverageBps(), 0);
    }

    function test_FR_COV_08_coverageOfOtherTokenDoesNotOpenGate() public {
        _collateral(borrower, 10e18);
        vm.prank(operator);
        phases.setCoverage(otherToken, 1_000_000, uint64(T0 + 1 days));
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(700e6, borrower);
    }

    function test_FR_COV_08_expiryFlipsBorrowGate() public {
        _collateral(borrower, 10e18);
        _coverage(MIN_COV, uint64(T0 + 100));
        _borrow(borrower, 650e6);
        vm.warp(T0 + 101);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(10e6, borrower);
    }

    function test_FR_COV_08_gateStillOpenAtExactlyValidUntil() public {
        _collateral(borrower, 10e18);
        _coverage(MIN_COV, uint64(T0 + 100));
        vm.warp(T0 + 100);
        _borrow(borrower, 700e6);
    }

    function test_FR_COV_08_gateClosedOneSecondAfterValidUntil() public {
        _collateral(borrower, 10e18);
        _coverage(MIN_COV, uint64(T0 + 100));
        vm.warp(T0 + 101);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(700e6, borrower);
    }

    function test_FR_COV_08_republishingCoverageReopensGate() public {
        _collateral(borrower, 10e18);
        _coverage(MIN_COV, uint64(T0 + 100));
        vm.warp(T0 + 200);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(700e6, borrower);
        _coverage(MIN_COV, uint64(T0 + 1000));
        _borrow(borrower, 700e6);
    }

    function test_FR_COV_08_loweredCoverageClosesGate() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        _coverage(MIN_COV - 1, uint64(T0 + 1 days));
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(700e6, borrower);
    }

    function test_FR_COV_08_incrementalBorrowsCrossBaseOnlyWithCoverage() public {
        _collateral(borrower, 10e18);
        _borrow(borrower, 300e6);
        _borrow(borrower, 300e6);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(50e6, borrower);
        _validCoverage();
        _borrow(borrower, 50e6);
    }

    function test_FR_COV_08_failedBorrowChangesNoState() public {
        _collateral(borrower, 10e18);
        (uint256 tA, uint256 tS) = venue.totalBorrow();
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.borrow(700e6, borrower);
        (uint256 tA2, uint256 tS2) = venue.totalBorrow();
        assertEq(tA, tA2);
        assertEq(tS, tS2);
        assertEq(venue.position(borrower).borrowShares, 0);
    }

    // ---- withdrawCollateral gate ----

    function test_FR_COV_08_withdrawKeepingBaseSucceedsWithoutCoverage() public {
        _collateral(borrower, 20e18);
        _borrow(borrower, 600e6);
        _withdrawCol(borrower, 10e18); // 10 left: max base 600, exactly at base
        assertEq(venue.position(borrower).collateral, 10e18);
    }

    function test_FR_COV_08_withdrawAboveBaseRevertsWithoutCoverage() public {
        _collateral(borrower, 20e18);
        _borrow(borrower, 600e6);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.withdrawCollateral(11e18, borrower); // 9 left: base max 540 < 600
    }

    function test_FR_COV_08_withdrawAboveBaseSucceedsWithValidCoverage() public {
        _collateral(borrower, 20e18);
        _borrow(borrower, 600e6);
        _validCoverage();
        _withdrawCol(borrower, 11e18); // 9 left: boost max 720 >= 600
        assertEq(venue.position(borrower).collateral, 9e18);
    }

    function test_FR_COV_08_withdrawAboveBoostRevertsEvenWithCoverage() public {
        _collateral(borrower, 20e18);
        _borrow(borrower, 600e6);
        _coverage(1_000_000, uint64(T0 + 1 days));
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.HealthCheckFailed.selector);
        venue.withdrawCollateral(13e18, borrower); // 7 left: boost max 560 < 600
    }

    function test_FR_COV_08_expiryFlipsWithdrawGate() public {
        _collateral(borrower, 20e18);
        _borrow(borrower, 600e6);
        _coverage(MIN_COV, uint64(T0 + 100));
        vm.warp(T0 + 101);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.withdrawCollateral(11e18, borrower);
    }

    function test_FR_COV_08_withdrawBelowMinimumCoverageReverts() public {
        _collateral(borrower, 20e18);
        _borrow(borrower, 600e6);
        _coverage(MIN_COV - 1, uint64(T0 + 1 days));
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.withdrawCollateral(11e18, borrower);
    }

    function test_FR_COV_08_withdrawWithNoDebtNeedsNoCoverage() public {
        _collateral(borrower, 10e18);
        _withdrawCol(borrower, 10e18);
        assertEq(venue.position(borrower).collateral, 0);
    }

    function test_FR_COV_08_gateAppliesToWithdrawEvenWhenAlreadyAboveBase() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 700e6);
        vm.warp(T0 + 2 days);
        vm.prank(borrower);
        vm.expectRevert(IRefVenue.BorrowAboveGatedLltv.selector);
        venue.withdrawCollateral(1, borrower);
    }

    // ---- repay and supplyCollateral stay ungated ----

    function test_FR_COV_08_repayAndSupplyCollateralNeedNoCoverage() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 700e6);
        vm.warp(T0 + 2 days);
        _collateral(borrower, 1e18);
        usdc.mint(borrower, 100e6);
        vm.startPrank(borrower);
        usdc.approve(address(venue), 100e6);
        venue.repay(100e6, 0, borrower);
        vm.stopPrank();
        assertEq(_debt(borrower), 600e6);
    }

    // ---- liquidation and health always use boost ----

    function test_FR_COV_08_positionBetweenBaseAndBoostIsHealthyAfterExpiry() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 750e6);
        vm.warp(T0 + 2 days);
        assertTrue(venue.isHealthy(borrower));
    }

    function test_FR_COV_08_positionBetweenBaseAndBoostNotLiquidatable() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 750e6);
        vm.warp(T0 + 2 days);
        usdc.mint(liquidator, 1_000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1_000e6);
        vm.expectRevert(IRefVenue.HealthCheckFailed.selector);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
    }

    function test_FR_COV_08_positionAtBaseStrictlyHealthyWithoutCoverage() public {
        _collateral(borrower, 10e18);
        _borrow(borrower, 600e6);
        assertTrue(venue.isHealthy(borrower));
    }

    function test_FR_COV_08_priceDropBetweenBaseAndBoostStaysHealthy() public {
        _collateral(borrower, 10e18);
        _borrow(borrower, 600e6);
        priceOracle.setPrice(PRICE * 80 / 100); // collateral 800: boost max 640 >= 600, base max 480
        assertTrue(venue.isHealthy(borrower));
    }

    function test_FR_COV_08_liquidationThresholdIsBoostNotBase() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 700e6);
        // collateral worth 800 USDC: boost max 640 < 700 debt, so the position is unhealthy
        priceOracle.setPrice(PRICE * 80 / 100);
        assertFalse(venue.isHealthy(borrower));
        usdc.mint(liquidator, 1_000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1_000e6);
        uint256 repaid = venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
        assertGt(repaid, 0);
    }

    function test_FR_COV_08_liquidationIgnoresCoverageValue() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 700e6);
        vm.warp(T0 + 2 days); // coverage expired
        priceOracle.setPrice(PRICE * 80 / 100);
        usdc.mint(liquidator, 1_000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1_000e6);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
    }

    function test_FR_COV_08_priceDropBelowBaseButAboveBoostNotLiquidatableEvenWithoutCoverage()
        public
    {
        _collateral(borrower, 10e18);
        _borrow(borrower, 500e6);
        priceOracle.setPrice(PRICE * 70 / 100); // collateral 700: base max 420 < 500, boost max 560
        assertTrue(venue.isHealthy(borrower));
        usdc.mint(liquidator, 1_000e6);
        vm.startPrank(liquidator);
        usdc.approve(address(venue), 1_000e6);
        vm.expectRevert(IRefVenue.HealthCheckFailed.selector);
        venue.liquidate(borrower, 1e18, liquidator);
        vm.stopPrank();
    }

    function test_FR_COV_08_existingPositionNotForcedWhenCoverageDrops() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        _borrow(borrower, 780e6);
        _coverage(0, uint64(T0 + 1 days));
        assertTrue(venue.isHealthy(borrower));
        assertEq(_debt(borrower), 780e6);
    }

    function test_FR_COV_08_queuedBlockStillBeatsGate() public {
        _collateral(borrower, 10e18);
        _validCoverage();
        vm.prank(operator);
        venue.markQueued(bytes32(uint256(uint160(borrower))), uint64(T0 + 1 days));
        vm.prank(borrower);
        vm.expectRevert(
            abi.encodeWithSelector(
                IRefVenue.PositionQueued.selector, bytes32(uint256(uint160(borrower)))
            )
        );
        venue.borrow(100e6, borrower);
    }

    // ---- fuzz ----

    function testFuzz_FR_COV_08_borrowNeverExceedsBoostAndGateHolds(
        uint256 amount,
        uint32 cov,
        uint32 elapsed
    ) public {
        amount = bound(amount, 1e6, 1_200e6);
        _collateral(borrower, 10e18);
        _coverage(cov, uint64(T0 + 1 hours));
        vm.warp(T0 + uint256(elapsed % 3 hours));
        bool gateOpen = phases.coverageOf(address(stock)) >= MIN_COV;
        vm.prank(borrower);
        try venue.borrow(amount, borrower) {
            assertLe(_debt(borrower), _maxBorrow(borrower, BOOST));
            if (!gateOpen) assertLe(_debt(borrower), _maxBorrow(borrower, BASE));
        } catch {
            // a revert is always acceptable; what must hold is the positive direction below
        }
        if (gateOpen && amount <= 800e6) assertEq(_debt(borrower), amount);
        if (!gateOpen && amount > 600e6) assertEq(_debt(borrower), 0);
        if (amount > 800e6) assertEq(_debt(borrower), 0);
    }

    function testFuzz_FR_COV_08_withdrawNeverExceedsBoostAndGateHolds(
        uint256 amount,
        uint32 cov,
        uint32 elapsed
    ) public {
        amount = bound(amount, 1, 20e18);
        _collateral(borrower, 20e18);
        _borrow(borrower, 500e6);
        _coverage(cov, uint64(T0 + 1 hours));
        vm.warp(T0 + uint256(elapsed % 3 hours));
        bool gateOpen = phases.coverageOf(address(stock)) >= MIN_COV;
        vm.prank(borrower);
        try venue.withdrawCollateral(amount, borrower) {
            assertLe(_debt(borrower), _maxBorrow(borrower, BOOST));
            if (!gateOpen) assertLe(_debt(borrower), _maxBorrow(borrower, BASE));
        } catch {}
        // 500 USDC debt needs >= 8.34 stock under base: draining below that while gated reverts
        if (!gateOpen) assertGe(_maxBorrow(borrower, BASE), _debt(borrower));
    }
}

/// @dev Random-walk handler that records, after every successful borrow or withdrawal, whether
///      the resulting position broke the boost cap or (with the gate closed) the base cap.
contract CoverageGateHandler is Test {
    RefVenue public venue;
    PhaseOracle public phases;
    MockStockToken public stock;
    MockUSDC public usdc;
    ReplayPriceOracle public priceOracle;
    address public operator;
    address[] public actors;

    uint256 public successes;
    bool public boostViolated;
    bool public baseViolatedWhileGated;
    uint256 public borrowsAboveBase;

    constructor(
        RefVenue v,
        PhaseOracle p,
        MockStockToken s,
        MockUSDC u,
        ReplayPriceOracle po,
        address op,
        address[] memory a
    ) {
        venue = v;
        phases = p;
        stock = s;
        usdc = u;
        priceOracle = po;
        operator = op;
        actors = a;
    }

    function _actor(uint256 seed) internal view returns (address) {
        return actors[seed % actors.length];
    }

    function _check(address who) internal {
        successes++;
        RefVenue.Position memory pos = venue.position(who);
        (uint256 tA, uint256 tS) = venue.totalBorrow();
        uint256 debt = (uint256(pos.borrowShares) * (tA + 1) + (tS + 1e6) - 1) / (tS + 1e6);
        uint256 value = uint256(pos.collateral) * priceOracle.price() / 1e36;
        bool gateOpen = phases.coverageOf(address(stock)) >= venue.minCoverageBps();
        if (debt > value * venue.lltvBoost() / 1e18) boostViolated = true;
        if (!gateOpen && debt > value * venue.lltvBase() / 1e18) baseViolatedWhileGated = true;
        if (gateOpen && debt > value * venue.lltvBase() / 1e18) borrowsAboveBase++;
    }

    function deposit(uint256 seed, uint256 amount) external {
        address a = _actor(seed);
        amount = bound(amount, 1e17, 50e18);
        stock.mint(a, amount);
        vm.startPrank(a);
        stock.approve(address(venue), amount);
        venue.supplyCollateral(amount, a);
        vm.stopPrank();
    }

    function borrow(uint256 seed, uint256 amount) external {
        address a = _actor(seed);
        amount = bound(amount, 1e6, 3_000e6);
        vm.prank(a);
        try venue.borrow(amount, a) {
            _check(a);
        } catch {}
    }

    function withdrawCollateral(uint256 seed, uint256 amount) external {
        address a = _actor(seed);
        amount = bound(amount, 1, 50e18);
        vm.prank(a);
        try venue.withdrawCollateral(amount, a) {
            _check(a);
        } catch {}
    }

    function repay(uint256 seed, uint256 amount) external {
        address a = _actor(seed);
        amount = bound(amount, 1e6, 500e6);
        usdc.mint(a, amount);
        vm.startPrank(a);
        usdc.approve(address(venue), amount);
        try venue.repay(amount, 0, a) {} catch {}
        vm.stopPrank();
    }

    function publishCoverage(uint32 cov, uint256 ttl) external {
        ttl = bound(ttl, 1, 2 hours);
        cov = uint32(bound(cov, 0, 30_000));
        vm.prank(operator);
        phases.setCoverage(address(stock), cov, uint64(block.timestamp + ttl));
    }

    function warp(uint256 dt) external {
        vm.warp(block.timestamp + bound(dt, 1, 3 hours));
    }
}

contract RefVenueCoverageInvariantTest is CoverageFixture {
    CoverageGateHandler internal handler;

    function setUp() public override {
        super.setUp();
        address[] memory a = new address[](3);
        a[0] = makeAddr("actor0");
        a[1] = makeAddr("actor1");
        a[2] = makeAddr("actor2");
        handler = new CoverageGateHandler(venue, phases, stock, usdc, priceOracle, operator, a);
        targetContract(address(handler));
    }

    function invariant_FR_COV_08_noBorrowOrWithdrawalLeavesPositionAboveBoost() public view {
        assertFalse(handler.boostViolated());
    }

    function invariant_FR_COV_08_noBorrowOrWithdrawalAboveBaseWhileGateClosed() public view {
        assertFalse(handler.baseViolatedWhileGated());
    }
}
