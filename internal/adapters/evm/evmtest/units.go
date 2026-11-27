package evmtest

import (
	"math/big"
	"regexp"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// The harness derives chain identifiers and units on its own (an independent second implementation of the rules in
// package evm), so the tests that read the chain compare the adapter's output with a reference and a red adapter cannot
// break the harness.

var addressForm = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// BorrowerAddress: an ID of the form 0x+40 hex digits is that address, any other ID maps to the keccak256 tail.
func BorrowerAddress(pos shared.PositionID) common.Address {
	if addressForm.MatchString(string(pos)) {
		return common.HexToAddress(string(pos))
	}
	return common.BytesToAddress(crypto.Keccak256([]byte(pos)))
}

// PositionBytes32 is the borrower address left-padded to 32 bytes.
func PositionBytes32(pos shared.PositionID) [32]byte {
	var out [32]byte
	copy(out[12:], BorrowerAddress(pos).Bytes())
	return out
}

// LockRefID is keccak256("<purpose>:<id>").
func LockRefID(ref ports.LockRef) [32]byte {
	return [32]byte(crypto.Keccak256Hash([]byte(string(ref.Purpose) + ":" + ref.ID)))
}

// FillIDHash is keccak256 of the fill ID.
func FillIDHash(id shared.FillID) [32]byte { return [32]byte(crypto.Keccak256Hash([]byte(id))) }

// StockUnits are the 18-decimal base units of a quantity.
func StockUnits(q shared.Quantity) *big.Int { return q.Units() }

// USDCUnits are the 6-decimal base units of a money value.
func USDCUnits(m shared.Money) *big.Int { return m.Micros() }

// QuantityOf and MoneyOf convert chain units back.
func QuantityOf(v *big.Int) shared.Quantity {
	q, err := shared.NewQuantity(v)
	if err != nil {
		panic(err)
	}
	return q
}

// MoneyOf converts USDC base units to Money.
func MoneyOf(v *big.Int) shared.Money {
	m, err := shared.NewMoney(v)
	if err != nil {
		panic(err)
	}
	return m
}

// OraclePrice is price micros times 1e18 (Morpho oracle scale for a 6-decimal loan and 18-decimal collateral token).
func OraclePrice(p shared.Price) *big.Int {
	return new(big.Int).Mul(p.Micros(), big.NewInt(1e18))
}
