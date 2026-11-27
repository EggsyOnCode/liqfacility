// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {StdInvariant} from "forge-std/StdInvariant.sol";
import {Fixture} from "./Fixture.sol";
import {VenueHandler} from "./handlers/VenueHandler.sol";

/// @dev FR-VEN-07: solvency, share accounting, no withdrawal while queued, escrow conservation,
///      fill-ID idempotency and queue-mark lapse (D-23, D-25).
contract InvariantsTest is StdInvariant, Fixture {
    VenueHandler internal h;
    address[] internal acts;

    function setUp() public override {
        super.setUp();
        acts.push(makeAddr("actor0"));
        acts.push(makeAddr("actor1"));
        acts.push(makeAddr("actor2"));
        h = new VenueHandler(
            venue, escrow, oracle, usdc, stock, operator, address(this), acts, provider
        );
        // seed: some liquidity and collateral so the walk reaches interesting states
        _supplyLiquidity(lender, 100_000e6);
        targetContract(address(h));
    }

    function invariant_FR_VEN_07_SolvencyAssetsCoverClaims() public view {
        (uint256 sA,) = venue.totalSupply();
        (uint256 bA,) = venue.totalBorrow();
        assertGe(usdc.balanceOf(address(venue)) + bA, sA);
    }

    function invariant_FR_VEN_07_ShareAccountingSumsToTotals() public view {
        (, uint256 sS) = venue.totalSupply();
        (, uint256 bS) = venue.totalBorrow();
        uint256 sumSupply = venue.supplyShares(lender);
        uint256 sumBorrow = venue.position(lender).borrowShares;
        address[] memory a = h.actors();
        for (uint256 i = 0; i < a.length; i++) {
            sumSupply += venue.supplyShares(a[i]);
            sumBorrow += venue.position(a[i]).borrowShares;
        }
        assertEq(sumSupply, sS);
        assertEq(sumBorrow, bS);
    }

    function invariant_FR_VEN_07_NoWithdrawalOrBorrowWhileQueued() public view {
        assertFalse(h.queuedWithdrawalHappened());
    }

    function invariant_FR_VEN_07_EscrowConservation() public view {
        uint256 total = escrow.totalBalanceOf(provider);
        assertEq(usdc.balanceOf(address(escrow)), total);
        assertEq(escrow.freeBalanceOf(provider) + escrow.lockedBalanceOf(provider), total);
        bytes32[3] memory refs = h.lockRefs();
        uint256 sumLocks;
        for (uint256 i = 0; i < 3; i++) {
            (, uint256 amt) = escrow.lockOf(refs[i]);
            sumLocks += amt;
        }
        assertEq(sumLocks, escrow.lockedBalanceOf(provider));
    }

    function invariant_D23_FillIdSettlesAtMostOnce() public view {
        assertLe(h.maxFillSuccesses(), 1);
    }

    function invariant_D25_QueueMarkLapsesAtValidUntil() public view {
        address[] memory a = h.actors();
        for (uint256 i = 0; i < a.length; i++) {
            bytes32 id = bytes32(uint256(uint160(a[i])));
            uint64 until = venue.queuedUntil(id);
            assertEq(venue.isQueued(id), until != 0 && block.timestamp <= until);
        }
    }
}
