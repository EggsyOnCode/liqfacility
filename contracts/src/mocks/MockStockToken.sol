// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/// @title MockStockToken
/// @notice 18-decimals ERC-20 standing in for a tokenized stock, with an optional
///         transfer-allowlist mode (default off, D-30, FR-VEN-08): when on, a transfer reverts
///         unless the recipient is allowlisted. The deployer is the owner.
contract MockStockToken {
    error NotOwner();
    error NotAllowlisted(address account);

    event Transfer(address indexed from, address indexed to, uint256 value);
    event Approval(address indexed owner, address indexed spender, uint256 value);
    event AllowlistModeSet(bool enabled);
    event AllowlistSet(address indexed account, bool allowed);

    string public name;
    string public symbol;
    uint8 public constant decimals = 18;
    uint256 public totalSupply;
    address public owner;
    bool public allowlistMode;
    mapping(address => uint256) public balanceOf;
    mapping(address => mapping(address => uint256)) public allowance;
    mapping(address => bool) public isAllowed;

    constructor(string memory name_, string memory symbol_) {
        name = name_;
        symbol = symbol_;
        owner = msg.sender;
    }

    function approve(address spender, uint256 amount) external returns (bool) {
        allowance[msg.sender][spender] = amount;
        emit Approval(msg.sender, spender, amount);
        return true;
    }

    function transfer(address to, uint256 amount) external returns (bool) {
        _move(msg.sender, to, amount);
        return true;
    }

    function transferFrom(address from, address to, uint256 amount) external returns (bool) {
        uint256 allowed = allowance[from][msg.sender];
        if (allowed != type(uint256).max) allowance[from][msg.sender] = allowed - amount;
        _move(from, to, amount);
        return true;
    }

    /// @notice Open mint for tests; not subject to the allowlist.
    function mint(address to, uint256 amount) external {
        totalSupply += amount;
        balanceOf[to] += amount;
        emit Transfer(address(0), to, amount);
    }

    function setAllowlistMode(bool enabled) external {
        if (msg.sender != owner) revert NotOwner();
        allowlistMode = enabled;
        emit AllowlistModeSet(enabled);
    }

    function setAllowed(address account, bool allowed) external {
        if (msg.sender != owner) revert NotOwner();
        isAllowed[account] = allowed;
        emit AllowlistSet(account, allowed);
    }

    function _move(address from, address to, uint256 amount) internal {
        if (allowlistMode && !isAllowed[to]) revert NotAllowlisted(to);
        balanceOf[from] -= amount;
        balanceOf[to] += amount;
        emit Transfer(from, to, amount);
    }
}
