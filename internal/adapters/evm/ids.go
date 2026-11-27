package evm

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// BorrowerAddress maps a PositionID to the RefVenue borrower address. An ID of the form 0x followed by 40 hex digits (any
// case) is that address. Any other ID maps to the last 20 bytes of keccak256 of its bytes, so scenario labels such as
// "pos-1" resolve deterministically.
func BorrowerAddress(pos shared.PositionID) common.Address { panic("unimplemented") }

// PositionBytes32 is the on-chain position ID: the borrower address left-padded to 32 bytes, bytes32(uint256(uint160(borrower))).
func PositionBytes32(pos shared.PositionID) [32]byte { panic("unimplemented") }

// LockRefID is the on-chain lock reference: keccak256 of the bytes of "<purpose>:<id>". The purpose scopes the reference
// (a commitment lock and a bid lock with one ID differ, D-24).
func LockRefID(ref ports.LockRef) [32]byte { panic("unimplemented") }

// FillIDHash is the on-chain fill ID: keccak256 of the bytes of the domain fill ID (D-23).
func FillIDHash(id shared.FillID) [32]byte { panic("unimplemented") }

// USDCUnits converts Money (6 decimals) to USDC base units (6 decimals); exact. A negative or invalid Money is
// shared.ErrInvalidValue.
func USDCUnits(m shared.Money) (*big.Int, error) { panic("unimplemented") }

// StockUnits converts a Quantity (18 decimals) to token base units (18 decimals); exact. Invalid is shared.ErrInvalidValue.
func StockUnits(q shared.Quantity) (*big.Int, error) { panic("unimplemented") }

// MoneyFromUSDC converts USDC base units (6 decimals) to Money; exact. A nil value is shared.ErrInvalidValue.
func MoneyFromUSDC(units *big.Int) (shared.Money, error) { panic("unimplemented") }

// QuantityFromStock converts token base units (18 decimals) to a Quantity; exact. A nil or negative value is shared.ErrInvalidValue.
func QuantityFromStock(units *big.Int) (shared.Quantity, error) { panic("unimplemented") }

// OraclePrice converts a Price (USDC per whole token, 6 decimals) to the Morpho oracle scale: the price of one raw token
// unit in raw USDC units times 1e36, which is price micros times 1e18 for a 6-decimal loan token and an 18-decimal collateral (D-12).
func OraclePrice(p shared.Price) (*big.Int, error) { panic("unimplemented") }

// PriceFromOracle converts a Morpho-scale oracle value back to a Price with an explicit rounding mode (D-12); the value
// is divided by 1e18 and rounded as mode says. A zero result or an invalid mode is shared.ErrInvalidValue.
func PriceFromOracle(v *big.Int, mode shared.RoundingMode) (shared.Price, error) {
	panic("unimplemented")
}
