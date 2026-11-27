package evm

import (
	"context"

	"github.com/ethereum/go-ethereum/common"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Route settles the fills of one venue ID. The evm Settlement routes by SettlementInstruction.VenueID (D-22); the
// RefVenue route is built in, the Morpho route is registered by M9 through RegisterRoute.
type Route interface {
	// Settle executes the fill on chain and waits for the receipt.
	Settle(ctx context.Context, ins ports.SettlementInstruction) (ports.SettlementReceipt, error)
	// Lookup answers "already settled?" by fill ID: found is true when the fill is settled on chain, with the receipt
	// rebuilt from chain data (AlreadySettled true). It is what keeps a retry idempotent after a lost receipt (D-23).
	Lookup(ctx context.Context, fillID shared.FillID) (receipt ports.SettlementReceipt, found bool, err error)
}

// Settlement is the evm ports.Settlement: escrow movements through FacilityEscrow, fills through the Route of the
// instruction's venue ID.
type Settlement struct{}

var _ ports.Settlement = (*Settlement)(nil)

// NewSettlement builds the adapter and registers a RefVenue route for every venue ID of cfg.Markets. A config with a
// nil client, operator, clock or ProviderKey, or a duplicate market, is shared.ErrInvalidValue.
func NewSettlement(cfg Config) (*Settlement, error) { panic("unimplemented") }

// RegisterRoute adds the route of a venue ID not served yet; a venue ID that already has a route (built in or
// registered) is shared.ErrConflict.
func (s *Settlement) RegisterRoute(venue shared.VenueID, r Route) error { panic("unimplemented") }

// ProviderAddress is the on-chain address of a registered provider (the address of its signing key).
func (s *Settlement) ProviderAddress(p shared.ProviderID) (common.Address, bool) {
	panic("unimplemented")
}

// RegisterProvider implements ports.Settlement.
func (s *Settlement) RegisterProvider(ctx context.Context, p shared.ProviderID, settlementAddress string) error {
	panic("unimplemented")
}

// Execute implements ports.Settlement. A venue ID without a route is shared.ErrNotFound; the route's Lookup runs before
// Settle so an already settled fill moves nothing and answers its original receipt.
func (s *Settlement) Execute(ctx context.Context, ins ports.SettlementInstruction) (ports.SettlementReceipt, error) {
	panic("unimplemented")
}

// FillSettled implements ports.Settlement: true when any route knows the fill as settled.
func (s *Settlement) FillSettled(ctx context.Context, fillID shared.FillID) (bool, error) {
	panic("unimplemented")
}

// Balances implements ports.Settlement from FacilityEscrow's balances.
func (s *Settlement) Balances(ctx context.Context, p shared.ProviderID) (ports.EscrowBalances, error) {
	panic("unimplemented")
}

// Deposit implements ports.Settlement: approve and FacilityEscrow.deposit signed with the provider's key.
func (s *Settlement) Deposit(ctx context.Context, p shared.ProviderID, amount shared.Money) (ports.SettlementReceipt, error) {
	panic("unimplemented")
}

// Withdraw implements ports.Settlement: FacilityEscrow.withdraw signed with the provider's key.
func (s *Settlement) Withdraw(ctx context.Context, p shared.ProviderID, amount shared.Money) (ports.SettlementReceipt, error) {
	panic("unimplemented")
}

// Lock implements ports.Settlement: FacilityEscrow.lock, idempotent per reference.
func (s *Settlement) Lock(ctx context.Context, ref ports.LockRef, p shared.ProviderID, amount shared.Money) (ports.SettlementReceipt, error) {
	panic("unimplemented")
}

// Unlock implements ports.Settlement: FacilityEscrow.unlock, idempotent per reference.
func (s *Settlement) Unlock(ctx context.Context, ref ports.LockRef) (ports.SettlementReceipt, error) {
	panic("unimplemented")
}
