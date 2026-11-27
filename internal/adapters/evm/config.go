package evm

import (
	"context"
	"crypto/ecdsa"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// AssetToken binds a facility asset to its ERC-20 on the chain (18 decimals). The PhaseOracle is keyed by this token
// address, not by the AssetID's own address label.
type AssetToken struct {
	Asset shared.AssetID
	Token common.Address
}

// Market binds a (venue ID, asset) pair to the RefVenue contract that holds its positions. A venue ID may own several
// markets, one per asset; RefVenue has a single collateral token (D-22).
type Market struct {
	Venue    shared.VenueID
	Asset    shared.AssetID
	RefVenue common.Address
}

// Config wires the evm adapters to one chain and one deployment of the facility contracts.
type Config struct {
	// Client and ChainID address the chain (Anvil in the tests, Base in production).
	Client  *ethclient.Client
	ChainID *big.Int
	// Operator signs every operator-only call: FacilityEscrow.lock/unlock/settleFill, PhaseOracle.setPhase and
	// RefVenue.markQueued/clearQueued.
	Operator *ecdsa.PrivateKey
	// Clock supplies SettledAt of receipts and the instant a queue mark is compared with (no time.Now outside adapters/clock).
	Clock ports.Clock
	// USDC (6 decimals), Escrow (FacilityEscrow) and PhaseOracle are the deployed contract addresses.
	USDC, Escrow, PhaseOracle common.Address
	// Assets maps every served asset to its token; Markets lists the RefVenue markets.
	Assets  []AssetToken
	Markets []Market
	// ProviderKey returns the key that signs a provider's deposit and withdraw: FacilityEscrow acts on msg.sender, so
	// the adapter signs them with the provider's key from configuration (MVP sandbox custody, D-50). The argument is
	// the settlement address given to RegisterProvider. The on-chain provider address is the returned key's address.
	ProviderKey func(settlementAddress string) (*ecdsa.PrivateKey, error)
	// BeforeSend, when set, runs before every transaction is sent; the Anvil harness uses it to move block time to the clock.
	BeforeSend func(ctx context.Context) error
	// FromBlock is the first block event lookups scan (the deployment block of the facility contracts); zero scans from genesis.
	FromBlock uint64
	// ReceiptTimeout bounds the wait for a receipt; zero means 30 seconds. Every write waits for its receipt.
	ReceiptTimeout time.Duration
}
