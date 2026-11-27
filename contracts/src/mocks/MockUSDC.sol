// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/// @title MockUSDC
/// @notice STUB (red phase). 6-decimals ERC-20 with open `mint`.
contract MockUSDC {
    error Unimplemented();

    event Transfer(address indexed from, address indexed to, uint256 value);
    event Approval(address indexed owner, address indexed spender, uint256 value);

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
}
