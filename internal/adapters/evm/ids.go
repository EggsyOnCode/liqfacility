package evm

import (
	"fmt"
	"math/big"
	"regexp"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// oracleDecimals is the scale of PriceFromOracle's input after dividing the Morpho oracle value by 1e18: price micros
// have PriceDecimals (6), so the oracle value has 6+18 decimals once the 1e18 factor is folded in.
const oracleDecimals = shared.PriceDecimals + 18

var (
	addressForm = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)
	oracleScale = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
)

// BorrowerAddress maps a PositionID to the RefVenue borrower address. An ID of the form 0x followed by 40 hex digits (any
// case) is that address. Any other ID maps to the last 20 bytes of keccak256 of its bytes, so scenario labels such as
// "pos-1" resolve deterministically.
func BorrowerAddress(pos shared.PositionID) common.Address {
	if addressForm.MatchString(string(pos)) {
		return common.HexToAddress(string(pos))
	}
	return common.BytesToAddress(crypto.Keccak256([]byte(pos)))
}

// PositionBytes32 is the on-chain position ID: the borrower address left-padded to 32 bytes, bytes32(uint256(uint160(borrower))).
func PositionBytes32(pos shared.PositionID) [32]byte {
	var out [32]byte
	copy(out[12:], BorrowerAddress(pos).Bytes())
	return out
}

// LockRefID is the on-chain lock reference: keccak256 of the bytes of "<purpose>:<id>". The purpose scopes the reference
// (a commitment lock and a bid lock with one ID differ, D-24).
func LockRefID(ref ports.LockRef) [32]byte {
	return [32]byte(crypto.Keccak256Hash([]byte(string(ref.Purpose) + ":" + ref.ID)))
}

// FillIDHash is the on-chain fill ID: keccak256 of the bytes of the domain fill ID (D-23).
func FillIDHash(id shared.FillID) [32]byte {
	return [32]byte(crypto.Keccak256Hash([]byte(id)))
}

// USDCUnits converts Money (6 decimals) to USDC base units (6 decimals); exact. A negative or invalid Money is
// shared.ErrInvalidValue.
func USDCUnits(m shared.Money) (*big.Int, error) {
	if !m.IsValid() || m.Sign() < 0 {
		return nil, fmt.Errorf("%w: %s is not a transferable USDC amount", shared.ErrInvalidValue, m)
	}
	return m.Micros(), nil
}

// StockUnits converts a Quantity (18 decimals) to token base units (18 decimals); exact. Invalid is shared.ErrInvalidValue.
func StockUnits(q shared.Quantity) (*big.Int, error) {
	if !q.IsValid() {
		return nil, fmt.Errorf("%w: invalid quantity", shared.ErrInvalidValue)
	}
	return q.Units(), nil
}

// MoneyFromUSDC converts USDC base units (6 decimals) to Money; exact. A nil value is shared.ErrInvalidValue.
func MoneyFromUSDC(units *big.Int) (shared.Money, error) {
	if units == nil {
		return shared.Money{}, fmt.Errorf("%w: no USDC amount", shared.ErrInvalidValue)
	}
	return shared.NewMoney(units)
}

// QuantityFromStock converts token base units (18 decimals) to a Quantity; exact. A nil or negative value is shared.ErrInvalidValue.
func QuantityFromStock(units *big.Int) (shared.Quantity, error) {
	if units == nil || units.Sign() < 0 {
		return shared.Quantity{}, fmt.Errorf("%w: invalid token amount", shared.ErrInvalidValue)
	}
	return shared.NewQuantity(units)
}

// OraclePrice converts a Price (USDC per whole token, 6 decimals) to the Morpho oracle scale: the price of one raw token
// unit in raw USDC units times 1e36, which is price micros times 1e18 for a 6-decimal loan token and an 18-decimal collateral (D-12).
func OraclePrice(p shared.Price) (*big.Int, error) {
	if !p.IsValid() {
		return nil, fmt.Errorf("%w: invalid price", shared.ErrInvalidValue)
	}
	return new(big.Int).Mul(p.Micros(), oracleScale), nil
}

// PriceFromOracle converts a Morpho-scale oracle value back to a Price with an explicit rounding mode (D-12); the value
// is divided by 1e18 and rounded as mode says. A zero result or an invalid mode is shared.ErrInvalidValue.
func PriceFromOracle(v *big.Int, mode shared.RoundingMode) (shared.Price, error) {
	if v == nil || v.Sign() < 0 || !mode.IsValid() {
		return shared.Price{}, fmt.Errorf("%w: oracle value or rounding mode", shared.ErrInvalidValue)
	}
	p, err := shared.PriceFromDecimal(v, oracleDecimals, mode)
	if err != nil {
		return shared.Price{}, fmt.Errorf("%w: oracle value %s: %v", shared.ErrInvalidValue, v, err)
	}
	return p, nil
}
