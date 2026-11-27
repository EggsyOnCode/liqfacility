package ports

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// LockRef identifies one escrow lock: a commitment's lock or a bid's lock (D-55).
// Settlement.Lock and Settlement.Unlock are idempotent per LockRef, and a fill
// draws down the lock it names, so a lock can never be double-locked by a retry
// or released while a fill still needs it. On-chain the reference is
// keccak256(Purpose + ":" + ID), a bytes32.
type LockRef struct {
	// Purpose says whether the lock backs a commitment or a bid.
	Purpose events.LockPurpose
	// ID is the commitment ID or the bid ID.
	ID string
}

// SettlementInstruction is the one instruction a fill produces (FR-ESC-03,
// D-22, D-23): the collateral tokens go from the position to the provider, and
// the stablecoins go from the provider's escrow to the venue. A request filled
// by several providers produces one instruction per fill leg.
type SettlementInstruction struct {
	// FillID is the unique fill ID. Execute is idempotent per FillID: it is also
	// the on-chain fill ID that FacilityEscrow.settleFill rejects a second time.
	FillID shared.FillID
	// VenueID routes the instruction: RefVenue fills go to
	// FacilityEscrow.settleFill, Morpho fills to MorphoClosedMarketAdapter (D-22).
	// The evm adapter resolves it to the venue contract address through
	// config.EVM.Venues (D-64).
	VenueID shared.VenueID
	// PositionID is the borrower position the collateral leaves. For an evm venue
	// its text form is the borrower address, "0x" plus 40 hex digits (D-64).
	PositionID shared.PositionID
	// Asset is the collateral token.
	Asset shared.AssetID
	// ProviderID is the provider whose escrow pays and who receives the collateral.
	// The evm adapter resolves it to the provider's address through
	// config.EVM.Providers, as registered by Settlement.RegisterProvider (D-64).
	ProviderID shared.ProviderID
	// Lock is the lock the fill draws on: the commitment's lock for a commitment
	// fill, the bid's lock for an auction fill (D-55). Proceeds are debited from
	// that lock entry.
	Lock LockRef
	// Quantity is the collateral quantity transferred to the provider.
	Quantity shared.Quantity
	// Price is the execution price per token (discounted price or clearing price).
	Price shared.Price
	// Proceeds is the stablecoin amount paid to the venue: Quantity x Price
	// rounded down (D-13). It is sized so that it does not exceed the remaining
	// debt (D-28).
	Proceeds shared.Money
	// ReferencePrice is the fill's reference price, the one the health check used
	// (the price read at the decision instant, D-69). It is informational on
	// chain: the contract reads its own oracle and never trusts this field, and an
	// implementation must not enforce it. The on-chain floor check requires
	// Price >= oracle x (1 - MaxDiscount) (I9, D-28). Rounding rule
	// (D-57): the facility rounds the floor Price up and Proceeds down at 6
	// decimals (D-13), so a fill priced exactly at the floor can come out one raw
	// USDC unit below the on-chain floor. The on-chain check therefore tolerates
	// ONE raw USDC unit (see IFacilityEscrow.settleFill); the Go side does not
	// adjust Proceeds, and simledger applies the same one-unit tolerance so both
	// settlement layers accept and reject the same fills.
	ReferencePrice shared.Price
	// MaxDiscount is the request's maximum discount, the floor-check parameter.
	MaxDiscount shared.BasisPoints
}

// SettlementReceipt is the settlement layer's proof that an operation took effect.
type SettlementReceipt struct {
	// Reference identifies the settlement: a transaction hash on-chain, a ledger
	// entry ID in simledger.
	Reference string
	// FillID is the fill the receipt settles; empty for every other operation.
	FillID shared.FillID
	// SettledAt is the UTC instant the operation was final (after the required
	// confirmations on-chain).
	SettledAt time.Time
	// AlreadySettled is true when the operation found its fill ID or lock
	// reference already done and did nothing new, which is how a retry after a
	// lost receipt stays idempotent (D-23, D-55).
	AlreadySettled bool
	// Amount is the amount the operation moved: locked by Lock, released by
	// Unlock (the lock's remainder; ZeroMoney() when already released), moved by
	// Deposit and Withdraw, and the stablecoins paid to the venue by Execute.
	// Always a valid Money (D-62); ZeroMoney() when nothing moved.
	Amount shared.Money
	// BadDebt is the debt the venue wrote off on this fill (FR-LIQ-14, D-53); set
	// by Execute only; ZeroMoney() for a position that was not underwater and for
	// every other operation (D-62). On a repeated
	// Execute (AlreadySettled) it is the value of the original settlement.
	BadDebt shared.Money
}

// EscrowBalances are a provider's balances on the settlement layer. On-chain
// FacilityEscrow is the balance truth; the Go ProviderAccount only mirrors the
// locked part (D-24).
type EscrowBalances struct {
	// Total is the escrowed stablecoin balance.
	Total shared.Money
	// Locked is the part locked by live commitments and bids.
	Locked shared.Money
	// Free is Total minus Locked, the only part that may be withdrawn.
	Free shared.Money
}

// Settlement owns all money and token movement, including Deposit, Withdraw,
// Lock and Unlock (D-22, D-50). Every method returns only after the operation is
// final, so a receipt means the effect happened. A method makes one attempt;
// retry policy and timing belong to the use cases and the Scheduler (D-61).
type Settlement interface {
	// RegisterProvider tells the settlement layer which on-chain address belongs
	// to a provider (D-64). It is called by CapacityService.RegisterProvider with
	// RegisterProvider.SettlementAddress, and is idempotent: repeating it with the
	// same provider and address succeeds; the same provider with a different
	// address returns an error wrapping shared.ErrConflict. The evm adapter checks
	// the address against its configured provider table (config.EVM.Providers),
	// which also names the signing key it uses for Deposit and Withdraw
	// (MVP sandbox custody), and returns an error wrapping shared.ErrNotFound for
	// a provider absent from the table and shared.ErrInvalidValue for a malformed
	// or mismatching address. simledger records the address and opens the ledger
	// account.
	RegisterProvider(ctx context.Context, p shared.ProviderID, settlementAddress string) error
	// Execute settles one fill. It first checks whether the fill ID is already
	// settled and, if so, returns that receipt with AlreadySettled set without
	// moving anything (FR-ESC-05, D-23). It enforces conservation (I7) and
	// returns an error wrapping shared.ErrInsufficientEscrow when the lock named
	// by the instruction does not cover Proceeds. Any other error, including a
	// floor-check rejection, is one failed attempt. Execute makes ONE attempt and
	// never sleeps or retries: the use case retries on later scheduler ticks, up to
	// Settlement.MaxRetries times, spaced by Settlement.RetryBackoff (FR-LIQ-13,
	// D-61). The use case calls it outside any UnitOfWork.Do, never holding a
	// transaction across settlement I/O.
	Execute(ctx context.Context, ins SettlementInstruction) (SettlementReceipt, error)
	// FillSettled reports whether the fill ID has already been settled. The
	// retry path calls it before re-executing.
	FillSettled(ctx context.Context, fillID shared.FillID) (bool, error)
	// Balances returns the provider's balances on the settlement layer.
	Balances(ctx context.Context, p shared.ProviderID) (EscrowBalances, error)
	// Deposit moves amount of stablecoins from the provider into its escrow
	// (FR-ESC-01, D-50). On-chain, FacilityEscrow.deposit acts on msg.sender, so the
	// evm adapter signs it with the provider's own key from adapter configuration
	// (MVP sandbox custody); simledger credits its ledger. It is not idempotent on
	// the settlement layer: after an unknown outcome the use case compares Balances
	// before retrying, and a repeated command key is answered from the
	// IdempotencyStore (NFR-05).
	Deposit(ctx context.Context, p shared.ProviderID, amount shared.Money) (SettlementReceipt, error)
	// Withdraw moves amount of the provider's FREE funds out of escrow to the
	// provider (FR-ESC-01, D-50). The same signing and retry rules as Deposit
	// apply. It returns an error wrapping shared.ErrInsufficientEscrow when the
	// free balance is short.
	Withdraw(ctx context.Context, p shared.ProviderID, amount shared.Money) (SettlementReceipt, error)
	// Lock moves amount of the provider's free funds into the locked state under
	// ref (D-55). It is idempotent per ref: repeating it with the same provider and
	// amount returns the original receipt with AlreadySettled set and locks
	// nothing more, so a retry after a lost receipt never double-locks; the same
	// ref with a different provider or amount returns an error wrapping
	// shared.ErrConflict. It returns an error wrapping shared.ErrInsufficientEscrow
	// when free funds are short (I3, FR-COM-03).
	Lock(ctx context.Context, ref LockRef, p shared.ProviderID, amount shared.Money) (SettlementReceipt, error)
	// Unlock releases the whole remainder of the lock ref back to free funds
	// (D-55): what is left after fills drew on it. There is no partial unlock, so
	// callers release a lock only once no fill against it is still in flight:
	// Escrow releases a commitment's lock only on CommitmentCancelled,
	// CommitmentExpired or CommitmentExhausted (Capacity raises these only when no
	// reservation slice is Held, D-60), and a bid's lock only when every one of the
	// bid's legs is final (events.BidOutcome, D-59).
	// It is idempotent: releasing an already released lock returns a receipt with
	// AlreadySettled set and Amount zero. An unknown ref returns an error wrapping
	// shared.ErrNotFound.
	Unlock(ctx context.Context, ref LockRef) (SettlementReceipt, error)
}
