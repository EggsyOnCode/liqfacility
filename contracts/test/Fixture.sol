// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Test} from "forge-std/Test.sol";
import {RefVenue} from "../src/RefVenue.sol";
import {FacilityEscrow} from "../src/FacilityEscrow.sol";
import {PhaseOracle} from "../src/PhaseOracle.sol";
import {ReplayPriceOracle} from "../src/oracles/ReplayPriceOracle.sol";
import {MockUSDC} from "../src/mocks/MockUSDC.sol";
import {MockStockToken} from "../src/mocks/MockStockToken.sol";
import {IFacilityEscrow} from "../src/interfaces/IFacilityEscrow.sol";
import {IFacilityVenue} from "../src/interfaces/IFacilityVenue.sol";
import {IPhaseOracle} from "../src/interfaces/IPhaseOracle.sol";
import {IRefVenue} from "../src/interfaces/IRefVenue.sol";

/// @dev Shared deployment and arithmetic helpers for the L6 contract tests.
///      Units: USDC 6 decimals, stock 18 decimals. PRICE is Morpho-style: 100 USDC per whole
///      stock = 100e6 raw / 1e18 raw x 1e36 = 1e26.
abstract contract Fixture is Test {
    uint256 internal constant PRICE = 1e26;
    uint256 internal constant LLTV = 0.8e18;
    uint256 internal constant VIRTUAL_SHARES = 1e6;
    uint256 internal constant VIRTUAL_ASSETS = 1;
    uint256 internal constant T0 = 1_000_000;

    address internal operator = makeAddr("operator");
    address internal lender = makeAddr("lender");
    address internal borrower = makeAddr("borrower");
    address internal provider = makeAddr("provider");
    address internal liquidator = makeAddr("liquidator");
    address internal other = makeAddr("other");

    MockUSDC internal usdc;
    MockStockToken internal stock;
    ReplayPriceOracle internal oracle;
    PhaseOracle internal phases;
    FacilityEscrow internal escrow;
    RefVenue internal venue;

    function setUp() public virtual {
        vm.warp(T0);
        usdc = new MockUSDC();
        stock = new MockStockToken("Mock Stock", "mSTK");
        oracle = new ReplayPriceOracle(address(this));
        oracle.setPrice(PRICE);
        phases = new PhaseOracle(operator);
        escrow = new FacilityEscrow(address(usdc), operator);
        venue = new RefVenue(
            address(usdc),
            address(stock),
            LLTV,
            LLTV,
            10_000,
            address(oracle),
            address(phases),
            operator,
            address(escrow)
        );
        vm.prank(operator);
        escrow.setVenue(address(venue), true);
    }

    // ---- ids and math (Morpho Blue SharesMathLib) ----

    function pid(address who) internal pure returns (bytes32) {
        return bytes32(uint256(uint160(who)));
    }

    function toSharesDown(uint256 a, uint256 tA, uint256 tS) internal pure returns (uint256) {
        return a * (tS + VIRTUAL_SHARES) / (tA + VIRTUAL_ASSETS);
    }

    function toSharesUp(uint256 a, uint256 tA, uint256 tS) internal pure returns (uint256) {
        return _ceil(a * (tS + VIRTUAL_SHARES), tA + VIRTUAL_ASSETS);
    }

    function toAssetsDown(uint256 s, uint256 tA, uint256 tS) internal pure returns (uint256) {
        return s * (tA + VIRTUAL_ASSETS) / (tS + VIRTUAL_SHARES);
    }

    function toAssetsUp(uint256 s, uint256 tA, uint256 tS) internal pure returns (uint256) {
        return _ceil(s * (tA + VIRTUAL_ASSETS), tS + VIRTUAL_SHARES);
    }

    function _ceil(uint256 a, uint256 b) internal pure returns (uint256) {
        return (a + b - 1) / b;
    }

    // ---- venue helpers ----

    function _supplyLiquidity(address who, uint256 amount) internal returns (uint256 shares) {
        usdc.mint(who, amount);
        vm.startPrank(who);
        usdc.approve(address(venue), amount);
        shares = venue.supply(amount, who);
        vm.stopPrank();
    }

    function _depositCollateral(address who, uint256 amount) internal {
        stock.mint(who, amount);
        vm.startPrank(who);
        stock.approve(address(venue), amount);
        venue.supplyCollateral(amount, who);
        vm.stopPrank();
    }

    function _borrow(address who, uint256 amount) internal returns (uint256 shares) {
        vm.prank(who);
        shares = venue.borrow(amount, who);
    }

    /// @dev lender supplies 10_000 USDC; borrower posts 10 stock (1000 USDC) and borrows 800 USDC
    ///      (exactly at the 80% LLTV).
    function _standardBorrow() internal {
        _supplyLiquidity(lender, 10_000e6);
        _depositCollateral(borrower, 10e18);
        _borrow(borrower, 800e6);
    }

    function _makeUnhealthy() internal {
        oracle.setPrice(50e24); // 10 stock now worth 500 USDC; max borrow 400 < debt 800
    }

    function _debt(address who) internal view returns (uint256) {
        (uint256 tA, uint256 tS) = venue.totalBorrow();
        return toAssetsUp(venue.position(who).borrowShares, tA, tS);
    }

    // ---- escrow helpers ----

    function _providerDeposit(uint256 amount) internal {
        usdc.mint(provider, amount);
        vm.startPrank(provider);
        usdc.approve(address(escrow), amount);
        escrow.deposit(amount);
        vm.stopPrank();
    }

    function _lock(bytes32 ref, uint256 amount) internal {
        vm.prank(operator);
        escrow.lock(ref, provider, amount);
    }

    function _fill(bytes32 fillId, bytes32 ref, uint256 qty, uint256 usdcAmount, uint16 bps)
        internal
        view
        returns (IFacilityEscrow.Fill memory f)
    {
        f = IFacilityEscrow.Fill({
            fillId: fillId,
            lockRef: ref,
            venue: address(venue),
            positionId: pid(borrower),
            provider: provider,
            collateralQty: qty,
            usdcAmount: usdcAmount,
            maxDiscountBps: bps
        });
    }

    function _settle(IFacilityEscrow.Fill memory f)
        internal
        returns (uint256 d, uint256 e, uint256 b)
    {
        vm.prank(operator);
        (d, e, b) = escrow.settleFill(f);
    }
}
