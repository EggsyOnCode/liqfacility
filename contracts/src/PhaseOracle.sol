// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IPhaseOracle} from "./interfaces/IPhaseOracle.sol";

/// @title PhaseOracle
/// @notice STUB (red phase): the implementer replaces every body. Constructor: the operator.
contract PhaseOracle is IPhaseOracle {
    error Unimplemented();

    constructor(address) {}

    function operator() external pure returns (address) {
        revert Unimplemented();
    }

    /// @notice Replace the operator key. Only the current operator. Emits OperatorChanged.
    function setOperator(address) external pure {
        revert Unimplemented();
    }

    function setPhase(address, Phase, uint64) external pure {
        revert Unimplemented();
    }

    function phaseOf(address) external pure returns (Phase) {
        revert Unimplemented();
    }

    function isOpenMarketLiquidationAllowed(address) external pure returns (bool) {
        revert Unimplemented();
    }

    function recordOf(address) external pure returns (PhaseRecord memory, bool) {
        revert Unimplemented();
    }
}
