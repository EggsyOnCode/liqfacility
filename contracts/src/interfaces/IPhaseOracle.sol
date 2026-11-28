// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/// @title IPhaseOracle
/// @notice The market phase of each tokenized-stock asset, published on-chain by the facility
///         and read by lending venues (FR-VEN-02, D-07, D-25).
/// @dev TRUST ASSUMPTION (MVP): a single operator key is the only writer of phases. A compromised
///      or malicious operator could publish `Closed` and block open-market liquidation until the
///      published phase expires. The `validUntil` expiry bounds that harm: after expiry every
///      read returns `Open`, so a dead, stuck or malicious facility cannot freeze liquidations
///      for longer than the validity window it published.
///
///      The phase enum mirrors the Go `shared.MarketPhase` one for one. Numeric values are part
///      of the ABI and MUST NOT be reordered: Open = 0, Closed = 1, Reopening = 2.
interface IPhaseOracle {
    /// @notice The reference market's state for an asset.
    /// @dev `Open` is the regular session. `Closed` is every other time, including overnight after
    ///      the Sunday reopening window and before 09:30, halts, and the time after an early
    ///      close. `Reopening` runs from a reopening event until event time plus the auction
    ///      duration. Open-market liquidation is allowed only while the effective phase is `Open`.
    enum Phase {
        Open,
        Closed,
        Reopening
    }

    /// @notice A published phase together with its expiry.
    /// @param phase The phase the operator published.
    /// @param validUntil Unix timestamp (seconds) after which the record is expired and the
    ///        effective phase reads as `Open`. The record is valid while `block.timestamp <=
    ///        validUntil`.
    /// @param publishedAt Unix timestamp (seconds) at which the phase was published.
    struct PhaseRecord {
        Phase phase;
        uint64 validUntil;
        uint64 publishedAt;
    }

    /// @notice Emitted whenever the operator publishes a phase for an asset.
    /// @param asset The tokenized-stock token address the phase applies to.
    /// @param phase The published phase.
    /// @param validUntil Unix timestamp after which the phase reads as `Open`.
    /// @param publishedAt Unix timestamp of the publication.
    event PhasePublished(address indexed asset, Phase phase, uint64 validUntil, uint64 publishedAt);

    /// @notice Emitted whenever the operator publishes coverage for a token (FR-COV-07).
    /// @param token The tokenized-stock token address.
    /// @param coverageBps Coverage in basis points (capped at 1_000_000).
    /// @param validUntil Unix timestamp after which coverage reads 0.
    /// @param publishedAt Unix timestamp of the publication.
    event CoverageSet(
        address indexed token, uint32 coverageBps, uint64 validUntil, uint64 publishedAt
    );

    /// @notice Emitted when the operator key is replaced.
    /// @param previousOperator The operator before the change.
    /// @param newOperator The operator after the change.
    event OperatorChanged(address indexed previousOperator, address indexed newOperator);

    /// @notice Thrown when a caller other than the operator tries to publish a phase.
    error NotOperator();

    /// @notice Thrown when a published `validUntil` is not strictly in the future.
    /// @param validUntil The rejected expiry.
    /// @param nowTimestamp The block timestamp at the call.
    error ValidUntilNotInFuture(uint64 validUntil, uint64 nowTimestamp);

    /// @notice The single operator key allowed to publish phases (MVP trust assumption).
    /// @return The operator address.
    function operator() external view returns (address);

    /// @notice Publish an asset's phase together with its expiry.
    /// @dev Only the operator. Reverts with {ValidUntilNotInFuture} when `validUntil` is not
    ///      greater than `block.timestamp`. Overwrites any earlier record.
    /// @param asset The tokenized-stock token address.
    /// @param phase The phase to publish.
    /// @param validUntil Unix timestamp after which the phase reads as `Open`.
    function setPhase(address asset, Phase phase, uint64 validUntil) external;

    /// @notice The effective phase of an asset right now.
    /// @dev Returns `Open` when nothing was ever published or when the published record expired
    ///      (`block.timestamp > validUntil`). This is the only phase venues may act on.
    /// @param asset The tokenized-stock token address.
    /// @return The effective phase.
    function phaseOf(address asset) external view returns (Phase);

    /// @notice Whether open-market liquidation of the asset is allowed right now.
    /// @dev True exactly when {phaseOf} is `Open`. Lending venues call this from `liquidate`
    ///      (FR-VEN-02, FR-VEN-05).
    /// @param asset The tokenized-stock token address.
    /// @return True if the effective phase is `Open`.
    function isOpenMarketLiquidationAllowed(address asset) external view returns (bool);

    /// @notice The raw published record of an asset, without applying expiry.
    /// @param asset The tokenized-stock token address.
    /// @return record The last published record; all zero when never published.
    /// @return expired True if a record exists and `block.timestamp > validUntil`.
    function recordOf(address asset)
        external
        view
        returns (PhaseRecord memory record, bool expired);

    /// @notice Publish a token's coverage together with its expiry (FR-COV-07).
    /// @dev Only the operator. Rejects a `validUntil` not in the future. Emits {CoverageSet}.
    /// @param token The tokenized-stock token address.
    /// @param coverageBps Coverage in basis points.
    /// @param validUntil Unix timestamp after which coverage reads 0.
    function setCoverage(address token, uint32 coverageBps, uint64 validUntil) external;

    /// @notice The effective coverage of a token right now (FR-COV-07).
    /// @dev Returns the stored value while `block.timestamp <= validUntil` and 0 after expiry or when
    ///      never published (fail safe, the opposite direction from phase expiry).
    /// @param token The tokenized-stock token address.
    /// @return The effective coverage in basis points.
    function coverageOf(address token) external view returns (uint32);
}
