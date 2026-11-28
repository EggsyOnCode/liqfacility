// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {StdInvariant} from "forge-std/StdInvariant.sol";
import {Test} from "forge-std/Test.sol";
import {RefVenue} from "../src/RefVenue.sol";
import {FacilityEscrow} from "../src/FacilityEscrow.sol";
import {PhaseOracle} from "../src/PhaseOracle.sol";
import {ReplayPriceOracle} from "../src/oracles/ReplayPriceOracle.sol";
import {MockUSDC} from "../src/mocks/MockUSDC.sol";
import {MockStockToken} from "../src/mocks/MockStockToken.sol";
import {InvariantAuthorHandler} from "./handlers/InvariantAuthorHandler.sol";

/// @dev Independent StdInvariant suite (FR-VEN-07, FR-VEN-03, FR-VEN-06, D-23). Self-contained
///      deployment; random command sequences with clock ticks, asserted after every step.
contract InvariantAuthorTest is StdInvariant, Test {
    uint256 internal constant PRICE = 1e26;
    address internal operator = makeAddr("ia-operator");
    address internal oracleOwner = makeAddr("ia-oracle-owner");
    address internal seeder = makeAddr("ia-seeder");

    MockUSDC internal usdc;
    MockStockToken internal stock;
    ReplayPriceOracle internal oracle;
    PhaseOracle internal phases;
    FacilityEscrow internal escrow;
    RefVenue internal venue;
    InvariantAuthorHandler internal h;

    function setUp() public {
        vm.warp(1_000_000);
        usdc = new MockUSDC();
        stock = new MockStockToken("Mock Stock", "mSTK");
        oracle = new ReplayPriceOracle(oracleOwner);
        vm.prank(oracleOwner);
        oracle.setPrice(PRICE);
        phases = new PhaseOracle(operator);
        escrow = new FacilityEscrow(address(usdc), operator);
        venue = new RefVenue(
            address(usdc),
            address(stock),
            0.8e18,
            0.8e18,
            10_000,
            address(oracle),
            address(phases),
            operator,
            address(escrow)
        );
        vm.prank(operator);
        escrow.setVenue(address(venue), true);

        address[] memory actors = new address[](3);
        actors[0] = makeAddr("ia-actor0");
        actors[1] = makeAddr("ia-actor1");
        actors[2] = makeAddr("ia-actor2");
        address[] memory provs = new address[](2);
        provs[0] = makeAddr("ia-provider0");
        provs[1] = makeAddr("ia-provider1");

        h = new InvariantAuthorHandler(
            venue, escrow, phases, oracle, usdc, stock, operator, oracleOwner, actors, provs
        );

        // Seed liquidity so the walk starts from a live market.
        usdc.mint(seeder, 100_000e6);
        vm.startPrank(seeder);
        usdc.approve(address(venue), 100_000e6);
        venue.supply(100_000e6, seeder);
        vm.stopPrank();

        targetContract(address(h));
    }

    function _allHolders() internal view returns (address[] memory all) {
        address[] memory a = h.actors();
        all = new address[](a.length + 1);
        for (uint256 i = 0; i < a.length; i++) {
            all[i] = a[i];
        }
        all[a.length] = seeder;
    }

    /// FR-VEN-07: venue USDC plus outstanding loans covers every supplier claim.
    function invariant_FR_VEN_07_solvencyAssetsCoverClaims() public view {
        (uint256 sA,) = venue.totalSupply();
        (uint256 bA,) = venue.totalBorrow();
        assertGt(sA, 0, "seeded market must have supply");
        assertGe(usdc.balanceOf(address(venue)) + bA, sA);
    }

    /// FR-VEN-07: per-account shares sum exactly to the totals.
    function invariant_FR_VEN_07_shareAccountingSumsToTotals() public view {
        (, uint256 sS) = venue.totalSupply();
        (, uint256 bS) = venue.totalBorrow();
        address[] memory all = _allHolders();
        uint256 sumS;
        uint256 sumB;
        for (uint256 i = 0; i < all.length; i++) {
            sumS += venue.supplyShares(all[i]);
            sumB += venue.position(all[i]).borrowShares;
        }
        assertGt(sS, 0);
        assertEq(sumS, sS);
        assertEq(sumB, bS);
    }

    /// FR-VEN-03: no withdrawCollateral or borrow ever succeeds while a mark is live and unexpired.
    function invariant_FR_VEN_03_noCollateralWithdrawalWhileQueued() public view {
        assertGt(usdc.balanceOf(address(venue)), 0, "market must be live");
        assertFalse(h.queuedWithdrawOrBorrowSucceeded());
    }

    /// FR-VEN-02: open-market liquidation never succeeds while the phase blocks it.
    function invariant_FR_VEN_02_noOpenLiquidationWhilePhaseBlocks() public view {
        assertGt(usdc.balanceOf(address(venue)), 0, "market must be live");
        assertFalse(h.openLiquidationWhileClosedSucceeded());
    }

    /// FR-VEN-06: escrow token balance equals the sum of provider balances; locked <= deposited;
    /// per-provider locked equals the sum of that provider's live locks.
    function invariant_FR_VEN_06_escrowConservation() public view {
        assertEq(address(escrow.usdc()), address(usdc));
        address[] memory ps = h.providers();
        bytes32[] memory refs = h.lockRefs();
        uint256 sumTotal;
        for (uint256 i = 0; i < ps.length; i++) {
            uint256 total = escrow.totalBalanceOf(ps[i]);
            uint256 locked = escrow.lockedBalanceOf(ps[i]);
            assertLe(locked, total);
            assertEq(escrow.freeBalanceOf(ps[i]) + locked, total);
            sumTotal += total;
            uint256 sumLocks;
            for (uint256 j = 0; j < refs.length; j++) {
                (address lp, uint256 amt) = escrow.lockOf(refs[j]);
                if (lp == ps[i]) sumLocks += amt;
            }
            assertEq(sumLocks, locked);
        }
        assertEq(usdc.balanceOf(address(escrow)), sumTotal);
    }

    /// D-23: a fill ID settles at most once, and the escrow agrees it is settled.
    function invariant_D23_fillIdSettlesAtMostOnce() public view {
        assertGt(usdc.balanceOf(address(venue)), 0, "market must be live");
        assertLe(h.maxFillSuccesses(), 1);
    }
}
