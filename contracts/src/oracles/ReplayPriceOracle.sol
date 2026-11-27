// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/// @title ReplayPriceOracle
/// @notice Deterministic owner-set price for replays and tests. Morpho convention: the price of
///         1 raw unit of collateral in raw units of the loan token, scaled by 1e36.
contract ReplayPriceOracle {
    /// @notice Thrown when a non-owner sets the price.
    error NotOwner();

    /// @notice Emitted when the price changes.
    /// @param price The new price, scaled by 1e36.
    event PriceSet(uint256 price);

    address public owner;
    uint256 private _price;

    /// @param owner_ The account allowed to set the price.
    constructor(address owner_) {
        owner = owner_;
    }

    /// @notice The current price (Morpho `IOracle.price`).
    /// @return The price scaled by 1e36.
    function price() external view returns (uint256) {
        return _price;
    }

    /// @notice Set the price. Only the owner.
    /// @param newPrice The new price scaled by 1e36.
    function setPrice(uint256 newPrice) external {
        if (msg.sender != owner) revert NotOwner();
        _price = newPrice;
        emit PriceSet(newPrice);
    }
}
