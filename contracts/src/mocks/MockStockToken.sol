// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/// @title MockStockToken
/// @notice STUB (red phase). 18-decimals ERC-20 with optional transfer-allowlist mode (default
///         off, D-30). Constructor: name, symbol; the deployer is the owner.
contract MockStockToken {
    error Unimplemented();
    error NotOwner();
    error NotAllowlisted(address account);

    event Transfer(address indexed from, address indexed to, uint256 value);
    event Approval(address indexed owner, address indexed spender, uint256 value);
    event AllowlistModeSet(bool enabled);
    event AllowlistSet(address indexed account, bool allowed);

    constructor(string memory, string memory) {}

    function owner() external pure returns (address) {
        revert Unimplemented();
    }

    function name() external pure returns (string memory) {
        revert Unimplemented();
    }

    function symbol() external pure returns (string memory) {
        revert Unimplemented();
    }

    function decimals() external pure returns (uint8) {
        revert Unimplemented();
    }

    function totalSupply() external pure returns (uint256) {
        revert Unimplemented();
    }

    function balanceOf(address) external pure returns (uint256) {
        revert Unimplemented();
    }

    function allowance(address, address) external pure returns (uint256) {
        revert Unimplemented();
    }

    function approve(address, uint256) external pure returns (bool) {
        revert Unimplemented();
    }

    function transfer(address, uint256) external pure returns (bool) {
        revert Unimplemented();
    }

    function transferFrom(address, address, uint256) external pure returns (bool) {
        revert Unimplemented();
    }

    function mint(address, uint256) external pure {
        revert Unimplemented();
    }

    function allowlistMode() external pure returns (bool) {
        revert Unimplemented();
    }

    function isAllowed(address) external pure returns (bool) {
        revert Unimplemented();
    }

    function setAllowlistMode(bool) external pure {
        revert Unimplemented();
    }

    function setAllowed(address, bool) external pure {
        revert Unimplemented();
    }
}
