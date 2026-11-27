// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/// @title ReplayPriceOracle
/// @notice STUB (red phase). Deterministic owner-set price, Morpho 1e36 convention.
///         Constructor: the owner. `price()` is the Morpho IOracle entry point.
contract ReplayPriceOracle {
    error Unimplemented();
    error NotOwner();

    event PriceSet(uint256 price);

    constructor(address) {}

    function owner() external pure returns (address) {
        revert Unimplemented();
    }

    function price() external pure returns (uint256) {
        revert Unimplemented();
    }

    function setPrice(uint256) external pure {
        revert Unimplemented();
    }
}
