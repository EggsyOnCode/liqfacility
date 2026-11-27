// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IFacilityEscrow} from "./interfaces/IFacilityEscrow.sol";
import {IFacilityVenue} from "./interfaces/IFacilityVenue.sol";
import {SafeTransfer} from "./lib/SafeTransfer.sol";

/// @title FacilityEscrow
/// @notice Holds capital providers' USDC, tracks the locked part and settles fills against
///         registered venues (FR-VEN-04, FR-VEN-06, D-22, D-23, D-28, D-48, D-55, D-57).
/// @dev SINGLE-OPERATOR TRUST ASSUMPTION (MVP, FR-VEN-06). One operator key instructs this
///      contract: it can lock and unlock any provider's funds and settle a fill that pays any
///      registered venue. What stays trustless: providers can always withdraw their free
///      balance; locked funds leave only through {settleFill}, to a venue the operator
///      registered, at or above the oracle floor (I9); a fill ID settles at most once. A
///      compromised operator can lock funds indefinitely or settle at-floor fills against a venue
///      it controls, but cannot withdraw providers' funds to itself. A multisig replaces the
///      single operator before production. The same assumption is stated in the README.
contract FacilityEscrow is IFacilityEscrow {
    using SafeTransfer for address;

    struct LockEntry {
        address provider;
        uint256 original;
        uint256 remaining;
    }

    uint256 private constant PRICE_SCALE = 1e36;
    uint256 private constant BPS = 10_000;

    address public operator;
    address public immutable usdc;
    mapping(address => bool) public isVenueAllowed;
    mapping(address => uint256) private _free;
    mapping(address => uint256) private _locked;
    mapping(bytes32 => LockEntry) private _locks;
    mapping(bytes32 => bool) public isFillSettled;

    /// @param usdc_ The USDC token held in escrow.
    /// @param operator_ The single operator key.
    constructor(address usdc_, address operator_) {
        usdc = usdc_;
        operator = operator_;
    }

    modifier onlyOperator() {
        if (msg.sender != operator) revert NotOperator();
        _;
    }

    /// @notice Replace the operator key. Only the current operator. Emits OperatorChanged.
    /// @param newOperator The new operator.
    function setOperator(address newOperator) external onlyOperator {
        emit OperatorChanged(operator, newOperator);
        operator = newOperator;
    }

    /// @inheritdoc IFacilityEscrow
    function setVenue(address venue, bool allowed) external onlyOperator {
        isVenueAllowed[venue] = allowed;
        emit VenueSet(venue, allowed);
    }

    /// @inheritdoc IFacilityEscrow
    function deposit(uint256 amount) external {
        if (amount == 0) revert ZeroAmount();
        usdc.pull(msg.sender, address(this), amount);
        _free[msg.sender] += amount;
        emit Deposited(msg.sender, amount);
    }

    /// @inheritdoc IFacilityEscrow
    function withdraw(uint256 amount) external {
        if (amount == 0) revert ZeroAmount();
        uint256 free = _free[msg.sender];
        if (amount > free) revert InsufficientFreeBalance(free, amount);
        _free[msg.sender] = free - amount;
        usdc.push(msg.sender, amount);
        emit Withdrawn(msg.sender, amount);
    }

    /// @inheritdoc IFacilityEscrow
    function lock(bytes32 lockRef, address provider, uint256 amount) external onlyOperator {
        LockEntry storage e = _locks[lockRef];
        if (e.provider != address(0)) {
            if (e.provider != provider || e.original != amount) revert LockConflict(lockRef);
            return;
        }
        uint256 free = _free[provider];
        if (amount > free) revert InsufficientFreeBalance(free, amount);
        _free[provider] = free - amount;
        _locked[provider] += amount;
        _locks[lockRef] = LockEntry(provider, amount, amount);
        emit Locked(lockRef, provider, amount);
    }

    /// @inheritdoc IFacilityEscrow
    function unlock(bytes32 lockRef) external onlyOperator returns (uint256 released) {
        LockEntry storage e = _locks[lockRef];
        if (e.provider == address(0)) revert LockNotFound(lockRef);
        released = e.remaining;
        if (released == 0) return 0;
        e.remaining = 0;
        _locked[e.provider] -= released;
        _free[e.provider] += released;
        emit Unlocked(lockRef, e.provider, released);
    }

    /// @inheritdoc IFacilityEscrow
    function lockOf(bytes32 lockRef) external view returns (address provider, uint256 amount) {
        LockEntry storage e = _locks[lockRef];
        return (e.provider, e.remaining);
    }

    /// @inheritdoc IFacilityEscrow
    function settleFill(Fill calldata fill)
        external
        onlyOperator
        returns (uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
    {
        if (isFillSettled[fill.fillId]) revert FillAlreadySettled(fill.fillId);
        if (!isVenueAllowed[fill.venue]) revert VenueNotAllowed(fill.venue);
        if (fill.maxDiscountBps > BPS) revert InvalidDiscount(fill.maxDiscountBps);
        if (fill.collateralQty == 0 || fill.usdcAmount == 0) revert ZeroAmount();
        isFillSettled[fill.fillId] = true;
        _debitLock(fill);
        _checkFloor(fill);
        (debtRepaid, excessToBorrower, badDebt) = _routeToVenue(fill);
        emit FillSettled(
            fill.fillId,
            fill.venue,
            fill.positionId,
            fill.provider,
            fill.collateralQty,
            fill.usdcAmount,
            debtRepaid,
            excessToBorrower,
            badDebt
        );
    }

    /// @inheritdoc IFacilityEscrow
    function freeBalanceOf(address provider) external view returns (uint256) {
        return _free[provider];
    }

    /// @inheritdoc IFacilityEscrow
    function lockedBalanceOf(address provider) external view returns (uint256) {
        return _locked[provider];
    }

    /// @inheritdoc IFacilityEscrow
    function totalBalanceOf(address provider) external view returns (uint256) {
        return _free[provider] + _locked[provider];
    }

    /// @dev Debit the fill's USDC from its lock entry and the provider's locked balance.
    function _debitLock(Fill calldata fill) private {
        LockEntry storage e = _locks[fill.lockRef];
        if (e.provider == address(0)) revert LockNotFound(fill.lockRef);
        if (e.provider != fill.provider) revert LockConflict(fill.lockRef);
        if (fill.usdcAmount > e.remaining) {
            revert InsufficientLockedBalance(e.remaining, fill.usdcAmount);
        }
        e.remaining -= fill.usdcAmount;
        _locked[fill.provider] -= fill.usdcAmount;
    }

    /// @dev I9 with the one raw USDC unit tolerance of D-57:
    ///      (usdc + 1) * 1e36 >= ceil(price * (10000 - bps) / 10000) * qty.
    function _checkFloor(Fill calldata fill) private view {
        uint256 price = IFacilityVenue(fill.venue).oraclePrice();
        uint256 floorPrice = _ceilDiv(price * (BPS - fill.maxDiscountBps), BPS);
        if ((fill.usdcAmount + 1) * PRICE_SCALE < floorPrice * fill.collateralQty) {
            revert BelowFloor(fill.usdcAmount * PRICE_SCALE / fill.collateralQty, floorPrice);
        }
    }

    function _routeToVenue(Fill calldata fill) private returns (uint256, uint256, uint256) {
        usdc.push(fill.venue, fill.usdcAmount);
        return IFacilityVenue(fill.venue).settleFill(
            fill.positionId, fill.collateralQty, fill.usdcAmount, fill.provider
        );
    }

    function _ceilDiv(uint256 a, uint256 b) private pure returns (uint256) {
        return a == 0 ? 0 : (a - 1) / b + 1;
    }
}
