// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IFacilityEscrow} from "./interfaces/IFacilityEscrow.sol";

/// @title FacilityEscrow
/// @notice STUB (red phase). Constructor: usdc, operator.
contract FacilityEscrow is IFacilityEscrow {
    error Unimplemented();

    constructor(address, address) {}

    /// @notice Replace the operator key. Only the current operator. Emits OperatorChanged.
    function setOperator(address) external pure {
        revert Unimplemented();
    }

    function operator() external pure returns (address) {
        revert Unimplemented();
    }

    function usdc() external pure returns (address) {
        revert Unimplemented();
    }

    function isVenueAllowed(address) external pure returns (bool) {
        revert Unimplemented();
    }

    function setVenue(address, bool) external pure {
        revert Unimplemented();
    }

    function deposit(uint256) external pure {
        revert Unimplemented();
    }

    function withdraw(uint256) external pure {
        revert Unimplemented();
    }

    function lock(bytes32, address, uint256) external pure {
        revert Unimplemented();
    }

    function unlock(bytes32) external pure returns (uint256) {
        revert Unimplemented();
    }

    function lockOf(bytes32) external pure returns (address, uint256) {
        revert Unimplemented();
    }

    function settleFill(Fill calldata) external pure returns (uint256, uint256, uint256) {
        revert Unimplemented();
    }

    function isFillSettled(bytes32) external pure returns (bool) {
        revert Unimplemented();
    }

    function freeBalanceOf(address) external pure returns (uint256) {
        revert Unimplemented();
    }

    function lockedBalanceOf(address) external pure returns (uint256) {
        revert Unimplemented();
    }

    function totalBalanceOf(address) external pure returns (uint256) {
        revert Unimplemented();
    }
}
