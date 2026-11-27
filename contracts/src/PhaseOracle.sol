// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IPhaseOracle} from "./interfaces/IPhaseOracle.sol";

/// @title PhaseOracle
/// @notice Market phase per tokenized-stock asset, written only by the operator and read by
///         lending venues (FR-VEN-02, D-07, D-25).
/// @dev TRUST ASSUMPTION (MVP): a single operator key is the only writer of phases. A compromised
///      operator could publish `Closed` and block open-market liquidation, but only until the
///      published `validUntil`: after expiry every read returns `Open` (D-25).
contract PhaseOracle is IPhaseOracle {
    address public operator;
    mapping(address => PhaseRecord) private _records;

    /// @param operator_ The single operator key.
    constructor(address operator_) {
        operator = operator_;
    }

    modifier onlyOperator() {
        if (msg.sender != operator) revert NotOperator();
        _;
    }

    /// @notice Replace the operator key. Only the current operator. Emits OperatorChanged.
    /// @param newOperator The new operator.
    function setOperator(address newOperator) external onlyOperator {
        emit OperatorChanged(operator, newOperator);
        operator = newOperator;
    }

    /// @inheritdoc IPhaseOracle
    function setPhase(address asset, Phase phase, uint64 validUntil) external onlyOperator {
        uint64 nowTs = uint64(block.timestamp);
        if (validUntil <= nowTs) revert ValidUntilNotInFuture(validUntil, nowTs);
        _records[asset] = PhaseRecord(phase, validUntil, nowTs);
        emit PhasePublished(asset, phase, validUntil, nowTs);
    }

    /// @inheritdoc IPhaseOracle
    function phaseOf(address asset) public view returns (Phase) {
        PhaseRecord memory r = _records[asset];
        if (block.timestamp > r.validUntil) return Phase.Open;
        return r.phase;
    }

    /// @inheritdoc IPhaseOracle
    function isOpenMarketLiquidationAllowed(address asset) external view returns (bool) {
        return phaseOf(asset) == Phase.Open;
    }

    /// @inheritdoc IPhaseOracle
    function recordOf(address asset)
        external
        view
        returns (PhaseRecord memory record, bool expired)
    {
        record = _records[asset];
        expired = record.validUntil != 0 && block.timestamp > record.validUntil;
    }

    struct CoverageRecord {
        uint32 coverageBps;
        uint64 validUntil;
    }

    mapping(address => CoverageRecord) private _coverage;

    /// @inheritdoc IPhaseOracle
    function setCoverage(address token, uint32 coverageBps, uint64 validUntil)
        external
        onlyOperator
    {
        uint64 nowTs = uint64(block.timestamp);
        if (validUntil <= nowTs) revert ValidUntilNotInFuture(validUntil, nowTs);
        _coverage[token] = CoverageRecord(coverageBps, validUntil);
        emit CoverageSet(token, coverageBps, validUntil, nowTs);
    }

    /// @inheritdoc IPhaseOracle
    function coverageOf(address token) external view returns (uint32) {
        CoverageRecord memory r = _coverage[token];
        if (block.timestamp > r.validUntil) return 0;
        return r.coverageBps;
    }
}
