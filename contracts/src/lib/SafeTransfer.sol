// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/// @title SafeTransfer
/// @notice Minimal ERC-20 transfer helpers that revert on failure and tolerate tokens that
///         return no value. Written here because the project allows only forge-std.
library SafeTransfer {
    /// @notice Thrown when a token call fails or returns false.
    error TransferFailed();

    /// @notice `token.transfer(to, amount)`, reverting on failure.
    /// @param token The ERC-20 token.
    /// @param to The recipient.
    /// @param amount Raw units to send.
    function push(address token, address to, uint256 amount) internal {
        _call(token, abi.encodeWithSelector(0xa9059cbb, to, amount));
    }

    /// @notice `token.transferFrom(from, to, amount)`, reverting on failure.
    /// @param token The ERC-20 token.
    /// @param from The payer; must have approved the caller.
    /// @param to The recipient.
    /// @param amount Raw units to move.
    function pull(address token, address from, address to, uint256 amount) internal {
        _call(token, abi.encodeWithSelector(0x23b872dd, from, to, amount));
    }

    function _call(address token, bytes memory data) private {
        (bool ok, bytes memory ret) = token.call(data);
        if (!ok) {
            // Bubble the token's own revert (for example an allowlist rejection).
            if (ret.length == 0) revert TransferFailed();
            assembly {
                revert(add(ret, 32), mload(ret))
            }
        }
        if (ret.length != 0 && !abi.decode(ret, (bool))) revert TransferFailed();
    }
}
