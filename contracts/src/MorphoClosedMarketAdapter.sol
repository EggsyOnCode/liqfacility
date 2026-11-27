// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IMorphoClosedMarketAdapter} from "./interfaces/IMorphoClosedMarketAdapter.sol";

/// @title MorphoClosedMarketAdapter
/// @notice STUB written by the L14-morpho test author so the tests compile. Every function reverts
///         with {Unimplemented}; the implementer replaces the bodies and keeps the constructor.
/// @dev Constructor (fixed by the tests):
///      `(morpho, phaseOracle, facilityEscrow, marketParams, triggerLtv, maxDiscountBps)`.
///      It reverts when `maxDiscountBps > 10_000 - lltv / 1e14` (D-27), when `triggerLtv >= lltv`
///      or when `triggerLtv == 0`, and when any address is zero.
///      Check order in `settleFill` (pinned by the tests, PROVISIONAL D-L14-02):
///      NotFacilityEscrow, MarketOpen, BorrowerNotAuthorized, InsufficientCollateral, BelowTrigger,
///      DiscountAboveCap, WouldWorsenHealth.
contract MorphoClosedMarketAdapter is IMorphoClosedMarketAdapter {
    error Unimplemented();

    // solhint-disable-next-line no-unused-vars
    constructor(address, address, address, MarketParams memory, uint256, uint16) {}

    function morpho() external pure returns (address) {
        revert Unimplemented();
    }

    function phaseOracle() external pure returns (address) {
        revert Unimplemented();
    }

    function marketParams() external pure returns (MarketParams memory) {
        revert Unimplemented();
    }

    function marketId() external pure returns (bytes32) {
        revert Unimplemented();
    }

    function triggerLtv() external pure returns (uint256) {
        revert Unimplemented();
    }

    function maxDiscountBps() external pure returns (uint16) {
        revert Unimplemented();
    }

    function isBorrowerAuthorized(address) external pure returns (bool) {
        revert Unimplemented();
    }

    function ltvOf(address) external pure returns (uint256) {
        revert Unimplemented();
    }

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
}
