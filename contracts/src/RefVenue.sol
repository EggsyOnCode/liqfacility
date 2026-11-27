// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IRefVenue} from "./interfaces/IRefVenue.sol";

/// @title RefVenue
/// @notice STUB (red phase). Constructor: loanToken, collateralToken, lltv, oracle (an
///         `IOracle`-style contract exposing `price()`), phaseOracle, operator, facilityEscrow.
///         Share accounting uses Morpho Blue's virtual offsets: VIRTUAL_SHARES = 1e6,
///         VIRTUAL_ASSETS = 1. No interest accrues in the MVP.
contract RefVenue is IRefVenue {
    error Unimplemented();

    constructor(address, address, uint256, address, address, address, address) {}

    function facilityEscrow() external pure returns (address) {
        revert Unimplemented();
    }

    function oraclePrice() external pure returns (uint256) {
        revert Unimplemented();
    }

    function settleFill(bytes32, uint256, uint256, address)
        external
        pure
        returns (uint256, uint256, uint256)
    {
        revert Unimplemented();
    }

    function loanToken() external pure returns (address) {
        revert Unimplemented();
    }

    function collateralToken() external pure returns (address) {
        revert Unimplemented();
    }

    function lltv() external pure returns (uint256) {
        revert Unimplemented();
    }

    function phaseOracle() external pure returns (address) {
        revert Unimplemented();
    }

    function operator() external pure returns (address) {
        revert Unimplemented();
    }

    /// @notice Supply shares of an account (extra view on the concrete contract).
    function supplyShares(address) external pure returns (uint256) {
        revert Unimplemented();
    }

    function supply(uint256, address) external pure returns (uint256) {
        revert Unimplemented();
    }

    function withdraw(uint256, address) external pure returns (uint256) {
        revert Unimplemented();
    }

    function borrow(uint256, address) external pure returns (uint256) {
        revert Unimplemented();
    }

    function repay(uint256, uint256, address) external pure returns (uint256, uint256) {
        revert Unimplemented();
    }

    function supplyCollateral(uint256, address) external pure {
        revert Unimplemented();
    }

    function withdrawCollateral(uint256, address) external pure {
        revert Unimplemented();
    }

    function liquidate(address, uint256, address) external pure returns (uint256) {
        revert Unimplemented();
    }

    function markQueued(bytes32, uint64) external pure {
        revert Unimplemented();
    }

    function clearQueued(bytes32) external pure {
        revert Unimplemented();
    }

    function isQueued(bytes32) external pure returns (bool) {
        revert Unimplemented();
    }

    function queuedUntil(bytes32) external pure returns (uint64) {
        revert Unimplemented();
    }

    function position(address) external pure returns (Position memory) {
        revert Unimplemented();
    }

    function isHealthy(address) external pure returns (bool) {
        revert Unimplemented();
    }

    function totalSupply() external pure returns (uint256, uint256) {
        revert Unimplemented();
    }

    function totalBorrow() external pure returns (uint256, uint256) {
        revert Unimplemented();
    }
}
