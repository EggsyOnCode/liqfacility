// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Vm} from "forge-std/Vm.sol";
import {Fixture} from "./Fixture.sol";
import {IFacilityEscrow} from "../src/interfaces/IFacilityEscrow.sol";
import {IFacilityVenue} from "../src/interfaces/IFacilityVenue.sol";
import {IRefVenue} from "../src/interfaces/IRefVenue.sol";
import {IPhaseOracle} from "../src/interfaces/IPhaseOracle.sol";

contract FacilityEscrowTest is Fixture {
    event Deposited(address indexed provider, uint256 amount);
    event Withdrawn(address indexed provider, uint256 amount);
    event Locked(bytes32 indexed lockRef, address indexed provider, uint256 amount);
    event Unlocked(bytes32 indexed lockRef, address indexed provider, uint256 amount);
    event FillSettled(
        bytes32 indexed fillId,
        address indexed venue,
        bytes32 positionId,
        address indexed provider,
        uint256 collateralQty,
        uint256 usdcPaid,
        uint256 debtRepaid,
        uint256 excessToBorrower,
        uint256 badDebt
    );
    event VenueSet(address indexed venue, bool allowed);
    event OperatorChanged(address indexed previousOperator, address indexed newOperator);

    bytes32 internal constant LOCK_A = keccak256("commitment:A");
    bytes32 internal constant LOCK_B = keccak256("bid:B");
    bytes32 internal constant FILL_1 = keccak256("fill:1");
    bytes32 internal constant FILL_2 = keccak256("fill:2");

    // ------------------------------------------------------------------ config

    function test_FR_VEN_06_Config() public view {
        assertEq(escrow.operator(), operator);
        assertEq(escrow.usdc(), address(usdc));
        assertTrue(escrow.isVenueAllowed(address(venue)));
        assertFalse(escrow.isVenueAllowed(other));
    }

    function test_FR_VEN_06_SetVenueOnlyOperatorAndEmits() public {
        vm.expectRevert(IFacilityEscrow.NotOperator.selector);
        escrow.setVenue(other, true);
        vm.expectEmit(true, false, false, true, address(escrow));
        emit VenueSet(other, true);
        vm.prank(operator);
        escrow.setVenue(other, true);
        assertTrue(escrow.isVenueAllowed(other));
        vm.expectEmit(true, false, false, true, address(escrow));
        emit VenueSet(other, false);
        vm.prank(operator);
        escrow.setVenue(other, false);
        assertFalse(escrow.isVenueAllowed(other));
    }

    function test_FR_VEN_06_SetOperatorRotates() public {
        vm.expectRevert(IFacilityEscrow.NotOperator.selector);
        escrow.setOperator(other);
        vm.expectEmit(true, true, false, true, address(escrow));
        emit OperatorChanged(operator, other);
        vm.prank(operator);
        escrow.setOperator(other);
        assertEq(escrow.operator(), other);
        vm.prank(operator);
        vm.expectRevert(IFacilityEscrow.NotOperator.selector);
        escrow.setVenue(other, true);
    }

    function test_FR_VEN_06_SingleOperatorTrustAssumptionDocumentedInNatSpecAndReadme()
        public
        view
    {
        string memory src = vm.readFile("src/FacilityEscrow.sol");
        assertTrue(_contains(src, "single operator"), "NatSpec must state single operator trust");
        assertTrue(_contains(src, "@dev") || _contains(src, "@notice"), "NatSpec expected");
        string memory readme = vm.readFile("../README.md");
        assertTrue(_contains(readme, "single operator"), "README must state single operator trust");
        assertTrue(_contains(readme, "FacilityEscrow"), "README must mention FacilityEscrow");
    }

    // ------------------------------------------------------------------ deposit / withdraw

    function test_FR_VEN_06_DepositCreditsFreeBalanceAndEmits() public {
        usdc.mint(provider, 500e6);
        vm.startPrank(provider);
        usdc.approve(address(escrow), 500e6);
        vm.expectEmit(true, false, false, true, address(escrow));
        emit Deposited(provider, 500e6);
        escrow.deposit(500e6);
        vm.stopPrank();
        assertEq(escrow.freeBalanceOf(provider), 500e6);
        assertEq(escrow.lockedBalanceOf(provider), 0);
        assertEq(escrow.totalBalanceOf(provider), 500e6);
        assertEq(usdc.balanceOf(address(escrow)), 500e6);
    }

    function test_FR_VEN_06_DepositZeroReverts() public {
        vm.prank(provider);
        vm.expectRevert(IFacilityEscrow.ZeroAmount.selector);
        escrow.deposit(0);
    }

    function test_FR_VEN_06_DepositWithoutApprovalReverts() public {
        usdc.mint(provider, 1e6);
        vm.prank(provider);
        vm.expectRevert();
        escrow.deposit(1e6);
    }

    function test_FR_VEN_06_OperatorCannotDepositForProvider_D50() public {
        usdc.mint(operator, 100e6);
        vm.startPrank(operator);
        usdc.approve(address(escrow), 100e6);
        escrow.deposit(100e6); // credits msg.sender, i.e. the operator, not any provider
        vm.stopPrank();
        assertEq(escrow.freeBalanceOf(operator), 100e6);
        assertEq(escrow.freeBalanceOf(provider), 0);
    }

    function test_FR_VEN_06_WithdrawFreeBalance() public {
        _providerDeposit(500e6);
        vm.expectEmit(true, false, false, true, address(escrow));
        emit Withdrawn(provider, 200e6);
        vm.prank(provider);
        escrow.withdraw(200e6);
        assertEq(escrow.freeBalanceOf(provider), 300e6);
        assertEq(usdc.balanceOf(provider), 200e6);
        assertEq(usdc.balanceOf(address(escrow)), 300e6);
    }

    function test_FR_VEN_06_WithdrawOnlyFreeNotLocked() public {
        _providerDeposit(500e6);
        _lock(LOCK_A, 400e6);
        vm.prank(provider);
        vm.expectRevert(
            abi.encodeWithSelector(
                IFacilityEscrow.InsufficientFreeBalance.selector, 100e6, 100e6 + 1
            )
        );
        escrow.withdraw(100e6 + 1);
        vm.prank(provider);
        escrow.withdraw(100e6); // exactly the free part
        assertEq(escrow.lockedBalanceOf(provider), 400e6);
    }

    function test_FR_VEN_06_WithdrawZeroReverts() public {
        _providerDeposit(1e6);
        vm.prank(provider);
        vm.expectRevert(IFacilityEscrow.ZeroAmount.selector);
        escrow.withdraw(0);
    }

    function test_FR_VEN_06_OperatorCannotWithdrawProviderFunds_D50() public {
        _providerDeposit(500e6);
        vm.prank(operator);
        vm.expectRevert(
            abi.encodeWithSelector(IFacilityEscrow.InsufficientFreeBalance.selector, 0, 1)
        );
        escrow.withdraw(1);
    }

    // ------------------------------------------------------------------ lock / unlock

    function test_FR_VEN_06_LockMovesFreeToLockedAndEmits() public {
        _providerDeposit(500e6);
        vm.expectEmit(true, true, false, true, address(escrow));
        emit Locked(LOCK_A, provider, 300e6);
        _lock(LOCK_A, 300e6);
        assertEq(escrow.freeBalanceOf(provider), 200e6);
        assertEq(escrow.lockedBalanceOf(provider), 300e6);
        assertEq(escrow.totalBalanceOf(provider), 500e6);
        (address p, uint256 amt) = escrow.lockOf(LOCK_A);
        assertEq(p, provider);
        assertEq(amt, 300e6);
    }

    function test_FR_VEN_06_LockOnlyOperator() public {
        _providerDeposit(500e6);
        vm.expectRevert(IFacilityEscrow.NotOperator.selector);
        escrow.lock(LOCK_A, provider, 1e6);
        vm.prank(provider);
        vm.expectRevert(IFacilityEscrow.NotOperator.selector);
        escrow.lock(LOCK_A, provider, 1e6);
    }

    function test_FR_VEN_06_LockBeyondFreeBalanceReverts() public {
        _providerDeposit(500e6);
        vm.prank(operator);
        vm.expectRevert(
            abi.encodeWithSelector(
                IFacilityEscrow.InsufficientFreeBalance.selector, 500e6, 500e6 + 1
            )
        );
        escrow.lock(LOCK_A, provider, 500e6 + 1);
    }

    function test_D55_LockIsIdempotentForSameRefProviderAmount() public {
        _providerDeposit(500e6);
        _lock(LOCK_A, 300e6);
        vm.recordLogs();
        _lock(LOCK_A, 300e6); // retry after a lost receipt
        assertEq(vm.getRecordedLogs().length, 0);
        assertEq(escrow.lockedBalanceOf(provider), 300e6);
        assertEq(escrow.freeBalanceOf(provider), 200e6);
    }

    function test_D55_LockConflictOnDifferentAmountOrProvider() public {
        _providerDeposit(500e6);
        _lock(LOCK_A, 300e6);
        vm.prank(operator);
        vm.expectRevert(abi.encodeWithSelector(IFacilityEscrow.LockConflict.selector, LOCK_A));
        escrow.lock(LOCK_A, provider, 301e6);
        vm.prank(operator);
        vm.expectRevert(abi.encodeWithSelector(IFacilityEscrow.LockConflict.selector, LOCK_A));
        escrow.lock(LOCK_A, other, 300e6);
    }

    function test_FR_VEN_06_UnlockReleasesRemainderAndEmits() public {
        _providerDeposit(500e6);
        _lock(LOCK_A, 300e6);
        vm.expectEmit(true, true, false, true, address(escrow));
        emit Unlocked(LOCK_A, provider, 300e6);
        vm.prank(operator);
        uint256 released = escrow.unlock(LOCK_A);
        assertEq(released, 300e6);
        assertEq(escrow.freeBalanceOf(provider), 500e6);
        assertEq(escrow.lockedBalanceOf(provider), 0);
    }

    function test_D55_UnlockIsIdempotentAndSilentTheSecondTime() public {
        _providerDeposit(500e6);
        _lock(LOCK_A, 300e6);
        vm.prank(operator);
        escrow.unlock(LOCK_A);
        vm.recordLogs();
        vm.prank(operator);
        uint256 again = escrow.unlock(LOCK_A);
        assertEq(again, 0);
        assertEq(vm.getRecordedLogs().length, 0);
        assertEq(escrow.freeBalanceOf(provider), 500e6);
    }

    function test_FR_VEN_06_UnlockUnknownRefReverts() public {
        vm.prank(operator);
        vm.expectRevert(abi.encodeWithSelector(IFacilityEscrow.LockNotFound.selector, LOCK_B));
        escrow.unlock(LOCK_B);
    }

    function test_FR_VEN_06_UnlockOnlyOperator() public {
        _providerDeposit(500e6);
        _lock(LOCK_A, 300e6);
        vm.expectRevert(IFacilityEscrow.NotOperator.selector);
        escrow.unlock(LOCK_A);
        vm.prank(provider);
        vm.expectRevert(IFacilityEscrow.NotOperator.selector);
        escrow.unlock(LOCK_A);
    }

    function test_FR_VEN_06_LockOfUnknownRefIsZero() public view {
        (address p, uint256 amt) = escrow.lockOf(LOCK_B);
        assertEq(p, address(0));
        assertEq(amt, 0);
    }

    function test_FR_VEN_06_TwoLocksAreIndependent() public {
        _providerDeposit(500e6);
        _lock(LOCK_A, 100e6);
        _lock(LOCK_B, 200e6);
        vm.prank(operator);
        escrow.unlock(LOCK_A);
        (, uint256 b) = escrow.lockOf(LOCK_B);
        assertEq(b, 200e6);
        assertEq(escrow.lockedBalanceOf(provider), 200e6);
    }

    // ------------------------------------------------------------------ settleFill

    function _ready(uint256 lockAmount) internal {
        _standardBorrow();
        _providerDeposit(1000e6);
        _lock(LOCK_A, lockAmount);
    }

    function test_FR_VEN_04_SettleFillHappyPath() public {
        _ready(400e6);
        IFacilityEscrow.Fill memory f = _fill(FILL_1, LOCK_A, 5e18, 400e6, 2500);
        vm.expectEmit(true, true, true, true, address(escrow));
        emit FillSettled(FILL_1, address(venue), pid(borrower), provider, 5e18, 400e6, 400e6, 0, 0);
        (uint256 d, uint256 e, uint256 b) = _settle(f);
        assertEq(d, 400e6);
        assertEq(e, 0);
        assertEq(b, 0);
        assertTrue(escrow.isFillSettled(FILL_1));
        // provider escrow debited, venue credited, collateral to the provider (I7)
        assertEq(escrow.lockedBalanceOf(provider), 0);
        assertEq(escrow.totalBalanceOf(provider), 600e6);
        (, uint256 rem) = escrow.lockOf(LOCK_A);
        assertEq(rem, 0);
        assertEq(stock.balanceOf(provider), 5e18);
        assertEq(_debt(borrower), 400e6);
        assertEq(usdc.balanceOf(address(escrow)), 600e6);
    }

    function test_FR_VEN_04_SettleFillOnlyOperator() public {
        _ready(400e6);
        IFacilityEscrow.Fill memory f = _fill(FILL_1, LOCK_A, 5e18, 400e6, 500);
        vm.expectRevert(IFacilityEscrow.NotOperator.selector);
        escrow.settleFill(f);
        vm.prank(provider);
        vm.expectRevert(IFacilityEscrow.NotOperator.selector);
        escrow.settleFill(f);
        assertFalse(escrow.isFillSettled(FILL_1));
    }

    function test_D23_DuplicateFillIdRejectedWithoutMovingAnything() public {
        _ready(800e6);
        _settle(_fill(FILL_1, LOCK_A, 4e18, 400e6, 500));
        uint256 debt = _debt(borrower);
        uint256 locked = escrow.lockedBalanceOf(provider);
        uint256 bal = usdc.balanceOf(address(escrow));
        vm.prank(operator);
        vm.expectRevert(abi.encodeWithSelector(IFacilityEscrow.FillAlreadySettled.selector, FILL_1));
        escrow.settleFill(_fill(FILL_1, LOCK_A, 4e18, 400e6, 500));
        assertEq(_debt(borrower), debt);
        assertEq(escrow.lockedBalanceOf(provider), locked);
        assertEq(usdc.balanceOf(address(escrow)), bal);
        // a different fill ID against the same lock still works
        _settle(_fill(FILL_2, LOCK_A, 4e18, 400e6, 500));
        assertTrue(escrow.isFillSettled(FILL_2));
    }

    function test_D23_FailedFillDoesNotConsumeFillId() public {
        _ready(400e6);
        // fill 1 asks for more than the lock holds -> reverts atomically
        vm.prank(operator);
        vm.expectRevert(
            abi.encodeWithSelector(IFacilityEscrow.InsufficientLockedBalance.selector, 400e6, 401e6)
        );
        escrow.settleFill(_fill(FILL_1, LOCK_A, 5e18, 401e6, 2500));
        assertFalse(escrow.isFillSettled(FILL_1));
        _settle(_fill(FILL_1, LOCK_A, 5e18, 400e6, 2500));
        assertTrue(escrow.isFillSettled(FILL_1));
    }

    function test_D55_FillDrawsDownLockSoUnlockReleasesExactRemainder() public {
        _ready(800e6);
        _settle(_fill(FILL_1, LOCK_A, 3e18, 300e6, 500));
        (, uint256 rem) = escrow.lockOf(LOCK_A);
        assertEq(rem, 500e6);
        assertEq(escrow.lockedBalanceOf(provider), 500e6);
        vm.prank(operator);
        uint256 released = escrow.unlock(LOCK_A);
        assertEq(released, 500e6);
        assertEq(escrow.freeBalanceOf(provider), 700e6); // 1000 - 300 paid out
    }

    function test_D55_FillAfterUnlockRevertsLockNotFoundOrEmpty() public {
        _ready(400e6);
        vm.prank(operator);
        escrow.unlock(LOCK_A);
        vm.prank(operator);
        vm.expectRevert();
        escrow.settleFill(_fill(FILL_1, LOCK_A, 5e18, 400e6, 500));
        // never locked at all
        vm.prank(operator);
        vm.expectRevert(abi.encodeWithSelector(IFacilityEscrow.LockNotFound.selector, LOCK_B));
        escrow.settleFill(_fill(FILL_1, LOCK_B, 5e18, 400e6, 500));
    }

    function test_D55_FillMustNameTheLocksProvider() public {
        _ready(400e6);
        IFacilityEscrow.Fill memory f = _fill(FILL_1, LOCK_A, 5e18, 400e6, 500);
        f.provider = other;
        vm.prank(operator);
        vm.expectRevert();
        escrow.settleFill(f);
        assertEq(escrow.lockedBalanceOf(provider), 400e6);
    }

    function test_D48_UnregisteredVenueRejected() public {
        _ready(400e6);
        vm.prank(operator);
        escrow.setVenue(address(venue), false);
        vm.prank(operator);
        vm.expectRevert(
            abi.encodeWithSelector(IFacilityEscrow.VenueNotAllowed.selector, address(venue))
        );
        escrow.settleFill(_fill(FILL_1, LOCK_A, 5e18, 400e6, 500));
    }

    function test_D28_InvalidDiscountRejected() public {
        _ready(400e6);
        vm.prank(operator);
        vm.expectRevert(abi.encodeWithSelector(IFacilityEscrow.InvalidDiscount.selector, 10_001));
        escrow.settleFill(_fill(FILL_1, LOCK_A, 5e18, 400e6, 10_001));
    }

    function test_D28_FloorCheckBelowFloorReverts() public {
        _ready(400e6);
        // price 100/stock, maxDiscount 5% -> floor 95/stock; 1 stock for 94 USDC is below it
        _lock(LOCK_B, 94e6);
        vm.prank(operator);
        vm.expectRevert(abi.encodeWithSelector(IFacilityEscrow.BelowFloor.selector, 94e24, 95e24));
        escrow.settleFill(_fill(FILL_1, LOCK_B, 1e18, 94e6, 500));
        assertFalse(escrow.isFillSettled(FILL_1));
    }

    function test_D28_FloorCheckAtFloorPasses() public {
        _ready(400e6);
        _lock(LOCK_B, 95e6);
        _settle(_fill(FILL_1, LOCK_B, 1e18, 95e6, 500));
        assertTrue(escrow.isFillSettled(FILL_1));
    }

    function test_D57_OneRawUnitToleranceBelowFloor() public {
        _ready(400e6);
        _lock(LOCK_B, 200e6);
        _settle(_fill(FILL_1, LOCK_B, 1e18, 95e6 - 1, 500)); // within one raw unit: accepted
        vm.prank(operator);
        vm.expectRevert();
        escrow.settleFill(_fill(FILL_2, LOCK_B, 1e18, 95e6 - 2, 500)); // two units: rejected
    }

    function test_D28_FloorFollowsVenueOraclePrice() public {
        _ready(400e6);
        oracle.setPrice(50e24); // floor at 5% is now 47.5/stock; 80 USDC for 1 stock is fine
        _lock(LOCK_B, 80e6);
        _settle(_fill(FILL_1, LOCK_B, 1e18, 80e6, 500));
        oracle.setPrice(200e24); // floor 190/stock; 80 is far below
        vm.prank(operator);
        vm.expectRevert();
        escrow.settleFill(_fill(FILL_2, LOCK_B, 1e18, 80e6, 500));
    }

    function test_D28_ZeroDiscountRequiresOraclePrice() public {
        _ready(400e6);
        _lock(LOCK_B, 100e6);
        _settle(_fill(FILL_1, LOCK_B, 1e18, 100e6, 0));
        assertTrue(escrow.isFillSettled(FILL_1));
    }

    function test_D28_FloorCheckRoundsFloorUp() public {
        _ready(400e6);
        // price 1e26 * (10000-1)/10000 = 99.99e24 exactly; use a price giving a fraction:
        oracle.setPrice(1e26 + 1);
        // floor = ceil((1e26+1) * 9999 / 10000) = 99_990_000_000_000_000_000_000_000 (+1 round up)
        uint256 floor1e36 = _ceil((1e26 + 1) * 9999, 10_000);
        assertEq(floor1e36, 99_990_000_000_000_000_000_000_000 + 1);
        _lock(LOCK_B, 200e6);
        // 1 stock for exactly floor/1e30 (rounded down to raw) passes only through the tolerance
        _settle(_fill(FILL_1, LOCK_B, 1e18, 99_990_000, 1)); // implied 99.99e24 < floor by 1
        assertTrue(escrow.isFillSettled(FILL_1));
    }

    function test_D28_ExcessPathRefundsBorrowerAndLockStillDebitsFullUsdc() public {
        _ready(900e6);
        uint256 borrowerUsdc = usdc.balanceOf(borrower);
        vm.expectEmit(true, true, true, true, address(escrow));
        emit FillSettled(
            FILL_1, address(venue), pid(borrower), provider, 8e18, 900e6, 800e6, 100e6, 0
        );
        (uint256 d, uint256 e,) = _settle(_fill(FILL_1, LOCK_A, 8e18, 900e6, 500));
        assertEq(d, 800e6);
        assertEq(e, 100e6);
        assertEq(usdc.balanceOf(borrower) - borrowerUsdc, 100e6);
        assertEq(escrow.totalBalanceOf(provider), 100e6);
    }

    function test_D53_BadDebtReportedThroughEscrowEvent() public {
        _ready(400e6);
        oracle.setPrice(40e24);
        vm.expectEmit(true, true, true, true, address(escrow));
        emit FillSettled(
            FILL_1, address(venue), pid(borrower), provider, 10e18, 400e6, 400e6, 0, 400e6
        );
        (,, uint256 b) = _settle(_fill(FILL_1, LOCK_A, 10e18, 400e6, 100));
        assertEq(b, 400e6);
    }

    function test_D48_SettlesWhileMarketClosedAndPositionQueued() public {
        _ready(400e6);
        vm.startPrank(operator);
        phases.setPhase(address(stock), IPhaseOracle.Phase.Closed, uint64(T0 + 1000));
        venue.markQueued(pid(borrower), uint64(T0 + 1000));
        vm.stopPrank();
        _settle(_fill(FILL_1, LOCK_A, 5e18, 400e6, 2500));
        assertTrue(escrow.isFillSettled(FILL_1));
    }

    function test_FR_VEN_08_FillToIneligibleProviderRevertsAtomically() public {
        _ready(400e6);
        stock.setAllowlistMode(true);
        stock.setAllowed(address(venue), true);
        vm.prank(operator);
        vm.expectRevert();
        escrow.settleFill(_fill(FILL_1, LOCK_A, 5e18, 400e6, 500));
        assertFalse(escrow.isFillSettled(FILL_1));
        assertEq(escrow.lockedBalanceOf(provider), 400e6);
        assertEq(_debt(borrower), 800e6);
    }

    function testFuzz_D57_FloorBoundary(uint64 qtyRaw, uint16 bpsRaw, uint64 usdcRaw, uint64 px)
        public
    {
        uint256 qty = bound(qtyRaw, 1e12, 1e21);
        uint16 bps = uint16(bound(bpsRaw, 0, 10_000));
        uint256 price = bound(px, 1e20, 1e27);
        oracle.setPrice(price);
        // aim around the boundary
        uint256 floor1e36 = _ceil(price * (10_000 - bps), 10_000);
        uint256 centre = floor1e36 * qty / 1e36;
        uint256 usdcAmount = bound(usdcRaw, centre > 3 ? centre - 3 : 1, centre + 3);
        if (usdcAmount == 0) usdcAmount = 1;

        _depositCollateral(borrower, 1000e18);
        _providerDeposit(usdcAmount);
        _lock(LOCK_B, usdcAmount);
        bool shouldPass = (usdcAmount + 1) * 1e36 >= floor1e36 * qty;

        vm.prank(operator);
        try escrow.settleFill(_fill(FILL_1, LOCK_B, qty, usdcAmount, bps)) {
            assertTrue(shouldPass, "accepted a below-floor fill");
        } catch (bytes memory err) {
            assertFalse(shouldPass, "rejected a fill within tolerance");
            assertEq(bytes4(err), IFacilityEscrow.BelowFloor.selector);
        }
    }

    function testFuzz_D23_FillIdSettlesAtMostOnce(bytes32 id, uint8 attempts) public {
        attempts = uint8(bound(attempts, 2, 6));
        _ready(800e6);
        uint256 ok;
        for (uint256 i = 0; i < attempts; i++) {
            vm.prank(operator);
            try escrow.settleFill(_fill(id, LOCK_A, 1e18, 100e6, 500)) {
                ok++;
            } catch {}
        }
        assertEq(ok, 1);
        (, uint256 rem) = escrow.lockOf(LOCK_A);
        assertEq(rem, 700e6);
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
