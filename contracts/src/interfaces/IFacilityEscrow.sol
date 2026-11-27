// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/// @title IFacilityEscrow
/// @notice Holds capital providers' USDC, tracks the locked part, and settles fills against
///         lending venues (FR-VEN-04, FR-VEN-06, D-22, D-23, D-24, D-28).
/// @dev ON-CHAIN BALANCE TRUTH. This contract is the source of truth for escrowed balances; the
///      Go service's `ProviderAccount` is only a lock ledger that mirrors it (D-24). The
///      reconciliation job reports breaks and never auto-fixes them (FR-ESC-04).
///
///      SINGLE-OPERATOR TRUST ASSUMPTION (MVP, FR-VEN-06). One operator key instructs this
///      contract. The operator can lock and unlock any provider's funds and can settle a fill that
///      pays any registered venue, and nothing but the on-chain checks below limits it. The
///      checks that remain trustless are: providers can always withdraw their free balance;
///      locked funds can only leave through {settleFill}, to a venue the operator registered,
///      and only at or above the oracle floor (I9); and a fill ID settles at most once. A
///      compromised operator can therefore lock funds indefinitely or settle fills at the floor
///      against a venue it controls, but it cannot withdraw providers' funds to itself. This
///      assumption is documented here and in the README; a multisig or governance-controlled
///      operator replaces it before production.
interface IFacilityEscrow {
    /// @notice Parameters of one fill (D-22, D-23, D-28).
    /// @param fillId The unique fill ID, derived off-chain as keccak256 of the Go `FillID` text.
    ///        A fill ID that was already settled is rejected, which makes settlement idempotent
    ///        even when receipts are lost.
    /// @param venue The venue contract that settles the fill (an `IFacilityVenue`): the reference
    ///        venue, or the `MorphoClosedMarketAdapter`. It must be registered with {setVenue}.
    /// @param lockRef The lock this fill draws on: the commitment lock for a commitment fill, the
    ///        bid lock for an auction fill (D-55). {settleFill} debits `usdcAmount` from that lock
    ///        entry, so a lock's remainder is exactly what {unlock} later releases.
    /// @param positionId The venue's opaque position identifier.
    /// @param provider The provider whose escrow pays and who receives the collateral. It must be
    ///        the provider that owns `lockRef`.
    /// @param collateralQty Collateral raw units transferred out of the position.
    /// @param usdcAmount USDC raw units paid out of the lock entry to the venue.
    /// @param maxDiscountBps The request's maximum acceptable discount in basis points (0 to
    ///        10 000). Together with the venue oracle it sets the price floor (I9).
    struct Fill {
        bytes32 fillId;
        bytes32 lockRef;
        address venue;
        bytes32 positionId;
        address provider;
        uint256 collateralQty;
        uint256 usdcAmount;
        uint16 maxDiscountBps;
    }

    /// @notice Emitted when a provider deposits USDC.
    /// @param provider The depositing provider.
    /// @param amount USDC raw units deposited.
    event Deposited(address indexed provider, uint256 amount);

    /// @notice Emitted when a provider withdraws free USDC.
    /// @param provider The withdrawing provider.
    /// @param amount USDC raw units withdrawn.
    event Withdrawn(address indexed provider, uint256 amount);

    /// @notice Emitted when the operator locks a provider's free USDC under a lock reference.
    /// @param lockRef The lock reference: keccak256 of the Go lock purpose and ID (D-55).
    /// @param provider The provider whose funds are locked.
    /// @param amount USDC raw units locked.
    event Locked(bytes32 indexed lockRef, address indexed provider, uint256 amount);

    /// @notice Emitted when the operator releases the remainder of a lock.
    /// @param lockRef The lock reference.
    /// @param provider The provider whose funds are unlocked.
    /// @param amount USDC raw units released: the lock's remainder after fills drew on it.
    event Unlocked(bytes32 indexed lockRef, address indexed provider, uint256 amount);

    /// @notice Emitted once per settled fill.
    /// @param fillId The fill ID that is now settled and can never settle again.
    /// @param venue The venue that settled the fill.
    /// @param positionId The venue position.
    /// @param provider The provider who paid and received the collateral.
    /// @param collateralQty Collateral raw units transferred.
    /// @param usdcPaid USDC raw units debited from the provider's locked balance.
    /// @param debtRepaid USDC raw units that reduced the position's debt.
    /// @param excessToBorrower USDC raw units refunded to the borrower (safety net, D-28).
    /// @param badDebt Debt raw units the venue wrote off on this fill (D-53, FR-LIQ-14).
    event FillSettled(
        bytes32 indexed fillId,
        address indexed venue,
        bytes32 positionId,
        address indexed provider,
        uint256 collateralQty,
        uint256 usdcPaid,
        uint256 debtRepaid,
        uint256 excessToBorrower,
        uint256 badDebt
    );

    /// @notice Emitted when a venue is registered or deregistered as a fill target.
    /// @param venue The venue contract.
    /// @param allowed True if the venue may now receive fills.
    event VenueSet(address indexed venue, bool allowed);

    /// @notice Emitted when the operator key is replaced.
    /// @param previousOperator The operator before the change.
    /// @param newOperator The operator after the change.
    event OperatorChanged(address indexed previousOperator, address indexed newOperator);

    /// @notice Thrown when a caller other than the operator calls an operator function.
    error NotOperator();

    /// @notice Thrown when an amount is zero where a positive amount is required.
    error ZeroAmount();

    /// @notice Thrown when a withdrawal or lock exceeds the provider's free balance.
    /// @param free The provider's free balance.
    /// @param requested The requested amount.
    error InsufficientFreeBalance(uint256 free, uint256 requested);

    /// @notice Thrown when a fill exceeds the remainder of the lock entry it draws on.
    /// @param locked The lock entry's remainder.
    /// @param requested The requested amount.
    error InsufficientLockedBalance(uint256 locked, uint256 requested);

    /// @notice Thrown when {lock} is called with a lock reference that already exists under a
    ///         different provider or amount. The same reference, provider and amount is a no-op
    ///         retry (D-55).
    /// @param lockRef The lock reference.
    error LockConflict(bytes32 lockRef);

    /// @notice Thrown when {unlock} or {settleFill} names a lock reference that was never locked.
    /// @param lockRef The unknown lock reference.
    error LockNotFound(bytes32 lockRef);

    /// @notice Thrown when {settleFill} is called with a fill ID that was already settled (D-23).
    /// @param fillId The duplicate fill ID.
    error FillAlreadySettled(bytes32 fillId);

    /// @notice Thrown when a fill's implied price is below the oracle floor (I9, D-28).
    /// @param impliedPrice `usdcAmount x 1e36 / collateralQty`, evaluated with the one raw USDC
    ///        unit tolerance of {settleFill} (D-57).
    /// @param floorPrice `oraclePrice x (10 000 - maxDiscountBps) / 10 000`, rounded up.
    error BelowFloor(uint256 impliedPrice, uint256 floorPrice);

    /// @notice Thrown when a fill targets a venue the operator has not registered.
    /// @param venue The unregistered venue.
    error VenueNotAllowed(address venue);

    /// @notice Thrown when a fill's `maxDiscountBps` exceeds 10 000.
    /// @param maxDiscountBps The rejected value.
    error InvalidDiscount(uint16 maxDiscountBps);

    /// @notice The single operator key that instructs the escrow (MVP trust assumption).
    /// @return The operator address.
    function operator() external view returns (address);

    /// @notice The USDC token held in escrow.
    /// @return The USDC token address.
    function usdc() external view returns (address);

    /// @notice Whether a venue is registered as a fill target.
    /// @param venue The venue contract.
    /// @return True if {settleFill} may call it.
    function isVenueAllowed(address venue) external view returns (bool);

    /// @notice Register or deregister a venue as a fill target.
    /// @dev Only the operator. Emits {VenueSet}.
    /// @param venue The venue contract.
    /// @param allowed Whether the venue may receive fills.
    function setVenue(address venue, bool allowed) external;

    /// @notice Deposit USDC into the caller's escrow. Requires prior USDC approval.
    /// @dev Acts on `msg.sender`, the provider: the operator cannot deposit for a provider (D-50).
    ///      Emits {Deposited}. Reverts with {ZeroAmount} on zero.
    /// @param amount USDC raw units to deposit.
    function deposit(uint256 amount) external;

    /// @notice Withdraw free (unlocked) USDC to the caller. Locked funds can never be withdrawn.
    /// @dev Acts on `msg.sender`, the provider: the operator cannot withdraw for a provider
    ///      (D-50). The Go evm adapter therefore signs `Settlement.Deposit` and
    ///      `Settlement.Withdraw` with the provider's own key from adapter configuration (MVP
    ///      sandbox custody); a provider that signs directly is picked up by the reconciliation
    ///      job. Emits {Withdrawn}. Reverts with {InsufficientFreeBalance} when `amount` exceeds the
    ///      free balance and with {ZeroAmount} on zero.
    /// @param amount USDC raw units to withdraw.
    function withdraw(uint256 amount) external;

    /// @notice Lock part of a provider's free balance under a lock reference (commitment
    ///         acceptance or auction bid).
    /// @dev Only the operator. Idempotent per `lockRef` (D-55): a second call with the same
    ///      reference, provider and amount changes nothing and does not revert, so a retry after a
    ///      lost receipt never double-locks; the same reference with a different provider or amount
    ///      reverts with {LockConflict}. Emits {Locked} only when it locks. Reverts with
    ///      {InsufficientFreeBalance}.
    /// @param lockRef keccak256 of the Go lock purpose and ID (`commitment:<id>` or `bid:<id>`).
    /// @param provider The provider whose funds are locked.
    /// @param amount USDC raw units to lock.
    function lock(bytes32 lockRef, address provider, uint256 amount) external;

    /// @notice Release the whole remainder of a lock back to the provider's free balance
    ///         (cancellation, expiry, exhaustion, losing bid, compensation).
    /// @dev Only the operator. Idempotent (D-55): releasing an already released lock returns 0
    ///      and emits nothing. Reverts with {LockNotFound} for a reference never locked. There is
    ///      no partial unlock: fills draw down the entry through {settleFill}, and the remainder is
    ///      what this releases. Emits {Unlocked} with the released amount. The operator (the Go
    ///      facility) calls it only when no fill against the reference is still in flight (D-59,
    ///      D-60): a commitment's lock after its window ended and none of its reservation slices
    ///      is held, a bid's lock after every one of the bid's legs settled, failed, was refused
    ///      or was dropped. The contract does not track in-flight fills, so a premature unlock
    ///      would make a later {settleFill} on that reference revert with {LockNotFound}.
    /// @param lockRef The lock reference.
    /// @return released USDC raw units released (0 when already released).
    function unlock(bytes32 lockRef) external returns (uint256 released);

    /// @notice The provider and remaining amount of a lock.
    /// @param lockRef The lock reference.
    /// @return provider The lock's provider (zero address when never locked).
    /// @return amount USDC raw units still locked under the reference.
    function lockOf(bytes32 lockRef) external view returns (address provider, uint256 amount);

    /// @notice Settle one fill atomically and idempotently (FR-VEN-04, FR-ESC-05).
    /// @dev Only the operator. In one transaction it: (1) reverts with {FillAlreadySettled} if
    ///      `fill.fillId` was settled before, then marks it settled; (2) requires the venue to be
    ///      registered; (3) runs the floor check, requiring
    ///      `usdcAmount x 1e36 / collateralQty >= oraclePrice x (10 000 - maxDiscountBps) /
    ///      10 000` (floor rounded up) against the venue's `IFacilityVenue.oraclePrice`, else
    ///      {BelowFloor} (I9, D-28). The comparison tolerates ONE raw USDC unit (D-57): it is
    ///      evaluated as `(usdcAmount + 1) x 1e36 >= floor1e36 x collateralQty`, because the Go
    ///      side rounds `Proceeds` down to 6 decimals (D-13) and a fill priced exactly at the
    ///      floor would otherwise lose a unit to rounding and revert; (4) debits `usdcAmount`
    ///      from the lock entry `lockRef`, else {LockNotFound} or {InsufficientLockedBalance}; (5) transfers the USDC to the venue and calls
    ///      `IFacilityVenue.settleFill` so that the venue repays the debt and sends the
    ///      collateral to the provider (I7). Emits {FillSettled}.
    ///
    ///      Retrying after a lost receipt is safe: the Go adapter first calls {isFillSettled},
    ///      and a second call with the same fill ID reverts with {FillAlreadySettled} without
    ///      moving anything (D-23).
    /// @param fill The fill parameters.
    /// @return debtRepaid USDC raw units that reduced the position's debt.
    /// @return excessToBorrower USDC raw units refunded to the borrower (safety net, D-28).
    /// @return badDebt Debt raw units the venue wrote off on this fill (D-53).
    function settleFill(Fill calldata fill)
        external
        returns (uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt);

    /// @notice Whether a fill ID has already been settled.
    /// @param fillId The fill ID.
    /// @return True if {settleFill} completed for it.
    function isFillSettled(bytes32 fillId) external view returns (bool);

    /// @notice A provider's free (withdrawable) balance.
    /// @param provider The provider.
    /// @return USDC raw units that are not locked.
    function freeBalanceOf(address provider) external view returns (uint256);

    /// @notice A provider's locked balance.
    /// @param provider The provider.
    /// @return USDC raw units locked by commitments and bids.
    function lockedBalanceOf(address provider) external view returns (uint256);

    /// @notice A provider's total balance: free plus locked.
    /// @param provider The provider.
    /// @return USDC raw units escrowed.
    function totalBalanceOf(address provider) external view returns (uint256);
}
