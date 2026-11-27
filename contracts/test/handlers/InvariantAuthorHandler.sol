// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Test} from "forge-std/Test.sol";
import {RefVenue} from "../../src/RefVenue.sol";
import {FacilityEscrow} from "../../src/FacilityEscrow.sol";
import {PhaseOracle} from "../../src/PhaseOracle.sol";
import {ReplayPriceOracle} from "../../src/oracles/ReplayPriceOracle.sol";
import {MockUSDC} from "../../src/mocks/MockUSDC.sol";
import {MockStockToken} from "../../src/mocks/MockStockToken.sol";
import {IFacilityEscrow} from "../../src/interfaces/IFacilityEscrow.sol";
import {IPhaseOracle} from "../../src/interfaces/IPhaseOracle.sol";

/// @dev Independent invariant-author handler. Drives random command sequences over RefVenue,
///      FacilityEscrow, PhaseOracle and the price oracle. Every call is wrapped in try/catch so
///      reverts are legal outcomes; ghost variables record any observed rule violation.
contract InvariantAuthorHandler is Test {
    RefVenue public venue;
    FacilityEscrow public escrow;
    PhaseOracle public phases;
    ReplayPriceOracle public oracle;
    MockUSDC public usdc;
    MockStockToken public stock;
    address public operator;
    address public oracleOwner;

    address[] internal _actors;
    address[] internal _providers;
    bytes32[] internal _lockRefs;
    bytes32[] internal _fillIds;

    // ghosts
    bool public queuedWithdrawOrBorrowSucceeded;
    bool public openLiquidationWhileClosedSucceeded;
    mapping(bytes32 => uint256) public fillSuccesses;
    uint256 public maxFillSuccesses;
    uint256 public calls;

    constructor(
        RefVenue v,
        FacilityEscrow e,
        PhaseOracle p,
        ReplayPriceOracle o,
        MockUSDC u,
        MockStockToken s,
        address op,
        address oracleOwner_,
        address[] memory actors_,
        address[] memory providers_
    ) {
        venue = v;
        escrow = e;
        phases = p;
        oracle = o;
        usdc = u;
        stock = s;
        operator = op;
        oracleOwner = oracleOwner_;
        _actors = actors_;
        _providers = providers_;
        for (uint256 i = 0; i < 4; i++) {
            _lockRefs.push(keccak256(abi.encode("lock", i)));
            _fillIds.push(keccak256(abi.encode("fill", i)));
        }
    }

    function actors() external view returns (address[] memory) {
        return _actors;
    }

    function providers() external view returns (address[] memory) {
        return _providers;
    }

    function lockRefs() external view returns (bytes32[] memory) {
        return _lockRefs;
    }

    function pid(address who) public pure returns (bytes32) {
        return bytes32(uint256(uint160(who)));
    }

    function _a(uint256 i) internal view returns (address) {
        return _actors[i % _actors.length];
    }

    function _p(uint256 i) internal view returns (address) {
        return _providers[i % _providers.length];
    }

    // ---- venue commands ----

    function supply(uint256 who, uint256 amt) external {
        calls++;
        address a = _a(who);
        amt = bound(amt, 1, 50_000e6);
        usdc.mint(a, amt);
        vm.startPrank(a);
        usdc.approve(address(venue), amt);
        try venue.supply(amt, a) {} catch {}
        vm.stopPrank();
    }

    function withdraw(uint256 who, uint256 amt) external {
        calls++;
        address a = _a(who);
        amt = bound(amt, 1, 50_000e6);
        vm.prank(a);
        try venue.withdraw(amt, a) {} catch {}
    }

    function supplyCollateral(uint256 who, uint256 amt) external {
        calls++;
        address a = _a(who);
        amt = bound(amt, 1, 100e18);
        stock.mint(a, amt);
        vm.startPrank(a);
        stock.approve(address(venue), amt);
        try venue.supplyCollateral(amt, a) {} catch {}
        vm.stopPrank();
    }

    function borrow(uint256 who, uint256 amt) external {
        calls++;
        address a = _a(who);
        amt = bound(amt, 1, 20_000e6);
        bool q = venue.isQueued(pid(a));
        vm.prank(a);
        try venue.borrow(amt, a) {
            if (q) queuedWithdrawOrBorrowSucceeded = true;
        } catch {}
    }

    function repayAssets(uint256 who, uint256 amt) external {
        calls++;
        address a = _a(who);
        amt = bound(amt, 1, 20_000e6);
        usdc.mint(a, amt);
        vm.startPrank(a);
        usdc.approve(address(venue), amt);
        try venue.repay(amt, 0, a) {} catch {}
        vm.stopPrank();
    }

    function repayShares(uint256 who, uint256 shares) external {
        calls++;
        address a = _a(who);
        shares = bound(shares, 1, uint256(venue.position(a).borrowShares) + 1);
        usdc.mint(a, 30_000e6);
        vm.startPrank(a);
        usdc.approve(address(venue), type(uint256).max);
        try venue.repay(0, shares, a) {} catch {}
        vm.stopPrank();
    }

    function withdrawCollateral(uint256 who, uint256 amt) external {
        calls++;
        address a = _a(who);
        amt = bound(amt, 1, 100e18);
        bool q = venue.isQueued(pid(a));
        vm.prank(a);
        try venue.withdrawCollateral(amt, a) {
            if (q) queuedWithdrawOrBorrowSucceeded = true;
        } catch {}
    }

    function liquidate(uint256 who, uint256 amt) external {
        calls++;
        address a = _a(who);
        amt = bound(amt, 1, 100e18);
        address liq = makeAddr("liq");
        usdc.mint(liq, 100_000e6);
        bool blocked = !phases.isOpenMarketLiquidationAllowed(address(stock));
        vm.startPrank(liq);
        usdc.approve(address(venue), type(uint256).max);
        try venue.liquidate(a, amt, liq) {
            if (blocked) openLiquidationWhileClosedSucceeded = true;
        } catch {}
        vm.stopPrank();
    }

    function markQueued(uint256 who, uint256 ttl) external {
        calls++;
        ttl = bound(ttl, 1, 2 days);
        vm.prank(operator);
        try venue.markQueued(pid(_a(who)), uint64(block.timestamp + ttl)) {} catch {}
    }

    function clearQueued(uint256 who) external {
        calls++;
        vm.prank(operator);
        try venue.clearQueued(pid(_a(who))) {} catch {}
    }

    function tick(uint256 secs) external {
        calls++;
        vm.warp(block.timestamp + bound(secs, 0, 3 days));
    }

    function setPrice(uint256 p) external {
        calls++;
        vm.prank(oracleOwner);
        oracle.setPrice(bound(p, 10e24, 200e24));
    }

    function setPhase(uint256 ph, uint256 ttl) external {
        calls++;
        ph = bound(ph, 0, 2);
        ttl = bound(ttl, 1, 2 days);
        vm.prank(operator);
        try phases.setPhase(address(stock), IPhaseOracle.Phase(ph), uint64(block.timestamp + ttl)) {}
            catch {}
    }

    // ---- escrow commands ----

    function deposit(uint256 who, uint256 amt) external {
        calls++;
        address p = _p(who);
        amt = bound(amt, 1, 50_000e6);
        usdc.mint(p, amt);
        vm.startPrank(p);
        usdc.approve(address(escrow), amt);
        try escrow.deposit(amt) {} catch {}
        vm.stopPrank();
    }

    function escrowWithdraw(uint256 who, uint256 amt) external {
        calls++;
        address p = _p(who);
        amt = bound(amt, 1, 50_000e6);
        vm.prank(p);
        try escrow.withdraw(amt) {} catch {}
    }

    function lock(uint256 ref, uint256 who, uint256 amt) external {
        calls++;
        amt = bound(amt, 1, 50_000e6);
        vm.prank(operator);
        try escrow.lock(_lockRefs[ref % _lockRefs.length], _p(who), amt) {} catch {}
    }

    function unlock(uint256 ref) external {
        calls++;
        vm.prank(operator);
        try escrow.unlock(_lockRefs[ref % _lockRefs.length]) {} catch {}
    }

    function settleFill(
        uint256 fillIdx,
        uint256 ref,
        uint256 borrowerIdx,
        uint256 qty,
        uint256 usdcAmt,
        uint256 bps
    ) external {
        calls++;
        bytes32 fid = _fillIds[fillIdx % _fillIds.length];
        address b = _a(borrowerIdx);
        (address lp,) = escrow.lockOf(_lockRefs[ref % _lockRefs.length]);
        IFacilityEscrow.Fill memory f = IFacilityEscrow.Fill({
            fillId: fid,
            lockRef: _lockRefs[ref % _lockRefs.length],
            venue: address(venue),
            positionId: pid(b),
            provider: lp == address(0) ? _p(0) : lp,
            collateralQty: bound(qty, 1, 100e18),
            usdcAmount: bound(usdcAmt, 1, 50_000e6),
            maxDiscountBps: uint16(bound(bps, 0, 10_000))
        });
        vm.prank(operator);
        try escrow.settleFill(f) {
            uint256 n = ++fillSuccesses[fid];
            if (n > maxFillSuccesses) maxFillSuccesses = n;
        } catch {}
    }
}
