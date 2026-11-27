// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Test} from "forge-std/Test.sol";
import {RefVenue} from "../../src/RefVenue.sol";
import {FacilityEscrow} from "../../src/FacilityEscrow.sol";
import {ReplayPriceOracle} from "../../src/oracles/ReplayPriceOracle.sol";
import {MockUSDC} from "../../src/mocks/MockUSDC.sol";
import {MockStockToken} from "../../src/mocks/MockStockToken.sol";
import {IFacilityEscrow} from "../../src/interfaces/IFacilityEscrow.sol";

/// @dev Random-walk handler over the venue and the escrow for the invariant suites.
contract VenueHandler is Test {
    RefVenue public venue;
    FacilityEscrow public escrow;
    ReplayPriceOracle public oracle;
    MockUSDC public usdc;
    MockStockToken public stock;
    address public operator;
    address public oracleOwner;

    address[] internal _actors;
    bytes32[3] internal _locks =
        [keccak256("commitment:1"), keccak256("bid:2"), keccak256("commitment:3")];
    address public provider;

    bool public queuedWithdrawalHappened;
    mapping(bytes32 => uint256) public fillSuccesses;
    uint256 public maxFillSuccesses;
    uint256 public fillsSettled;

    constructor(
        RefVenue v,
        FacilityEscrow e,
        ReplayPriceOracle o,
        MockUSDC u,
        MockStockToken s,
        address op,
        address oOwner,
        address[] memory actors_,
        address prov
    ) {
        venue = v;
        escrow = e;
        oracle = o;
        usdc = u;
        stock = s;
        operator = op;
        oracleOwner = oOwner;
        _actors = actors_;
        provider = prov;
    }

    function actors() external view returns (address[] memory) {
        return _actors;
    }

    function lockRefs() external view returns (bytes32[3] memory) {
        return _locks;
    }

    function _a(uint256 seed) internal view returns (address) {
        return _actors[seed % _actors.length];
    }

    function pid(address a) internal pure returns (bytes32) {
        return bytes32(uint256(uint160(a)));
    }

    // ---- venue ----

    function supply(uint256 seed, uint96 amt) external {
        address a = _a(seed);
        amt = uint96(bound(amt, 1, 1e12));
        usdc.mint(a, amt);
        vm.startPrank(a);
        usdc.approve(address(venue), amt);
        try venue.supply(amt, a) {} catch {}
        vm.stopPrank();
    }

    function withdraw(uint256 seed, uint96 amt) external {
        address a = _a(seed);
        amt = uint96(bound(amt, 1, 1e12));
        vm.prank(a);
        try venue.withdraw(amt, a) {} catch {}
    }

    function supplyCollateral(uint256 seed, uint96 amt) external {
        address a = _a(seed);
        uint256 x = bound(amt, 1, 1000e18);
        stock.mint(a, x);
        vm.startPrank(a);
        stock.approve(address(venue), x);
        try venue.supplyCollateral(x, a) {} catch {}
        vm.stopPrank();
    }

    function withdrawCollateral(uint256 seed, uint96 amt) external {
        address a = _a(seed);
        bool queued = venue.isQueued(pid(a));
        vm.prank(a);
        try venue.withdrawCollateral(bound(amt, 1, 1000e18), a) {
            if (queued) queuedWithdrawalHappened = true;
        } catch {}
    }

    function borrow(uint256 seed, uint96 amt) external {
        address a = _a(seed);
        bool queued = venue.isQueued(pid(a));
        vm.prank(a);
        try venue.borrow(bound(amt, 1, 1e11), a) {
            if (queued) queuedWithdrawalHappened = true;
        } catch {}
    }

    function repay(uint256 seed, uint96 amt, bool byShares) external {
        address a = _a(seed);
        usdc.mint(a, 1e13);
        vm.startPrank(a);
        usdc.approve(address(venue), type(uint256).max);
        if (byShares) {
            uint256 sh = venue.position(a).borrowShares;
            if (sh > 0) {
                try venue.repay(0, bound(amt, 1, sh), a) {} catch {}
            }
        } else {
            try venue.repay(bound(amt, 1, 1e11), 0, a) {} catch {}
        }
        vm.stopPrank();
    }

    function mark(uint256 seed, uint32 ttl) external {
        vm.prank(operator);
        try venue.markQueued(pid(_a(seed)), uint64(block.timestamp + bound(ttl, 1, 2000))) {}
            catch {}
    }

    function clear(uint256 seed) external {
        vm.prank(operator);
        venue.clearQueued(pid(_a(seed)));
    }

    function warp(uint32 dt) external {
        vm.warp(block.timestamp + bound(dt, 0, 1500));
    }

    function setPrice(uint256 p) external {
        vm.prank(oracleOwner);
        oracle.setPrice(bound(p, 10e24, 200e24));
    }

    // ---- escrow ----

    function providerDeposit(uint96 amt) external {
        uint256 x = bound(amt, 1, 1e12);
        usdc.mint(provider, x);
        vm.startPrank(provider);
        usdc.approve(address(escrow), x);
        escrow.deposit(x);
        vm.stopPrank();
    }

    function providerWithdraw(uint96 amt) external {
        vm.prank(provider);
        try escrow.withdraw(bound(amt, 1, 1e12)) {} catch {}
    }

    function lock(uint256 seed, uint96 amt) external {
        vm.prank(operator);
        try escrow.lock(_locks[seed % 3], provider, bound(amt, 1, 1e12)) {} catch {}
    }

    function unlock(uint256 seed) external {
        vm.prank(operator);
        try escrow.unlock(_locks[seed % 3]) {} catch {}
    }

    function settleFill(uint256 seed, uint8 idRaw, uint96 qty, uint96 usdcAmt) external {
        bytes32 id = keccak256(abi.encode("fill", idRaw % 6));
        IFacilityEscrow.Fill memory f = IFacilityEscrow.Fill({
            fillId: id,
            lockRef: _locks[seed % 3],
            venue: address(venue),
            positionId: pid(_a(seed >> 8)),
            provider: provider,
            collateralQty: bound(qty, 1, 100e18),
            usdcAmount: bound(usdcAmt, 1, 1e11),
            maxDiscountBps: 10_000
        });
        vm.prank(operator);
        try escrow.settleFill(f) {
            fillSuccesses[id]++;
            fillsSettled++;
            if (fillSuccesses[id] > maxFillSuccesses) maxFillSuccesses = fillSuccesses[id];
        } catch {}
    }
}
