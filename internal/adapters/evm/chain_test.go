package evm_test

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func quantityOf(v *big.Int) (shared.Quantity, error) { return evmtest.QuantityOf(v), nil }
func moneyOf(v *big.Int) (shared.Money, error)       { return evmtest.MoneyOf(v), nil }

// phaseOnChain reads PhaseOracle.phaseOf of the asset's token at the head block.
func phaseOnChain(t testing.TB, r *rig, a shared.AssetID) shared.MarketPhase {
	t.Helper()
	tok, ok := r.f.Tokens[a]
	if !ok {
		t.Fatalf("no token for %s", a)
	}
	v, isU8 := r.f.Phases.Call(t, "phaseOf", tok.Addr)[0].(uint8)
	if !isU8 {
		t.Fatalf("phaseOf returned a non-uint8 value")
	}
	switch v {
	case 0:
		return shared.MarketPhaseOpen
	case 1:
		return shared.MarketPhaseClosed
	case 2:
		return shared.MarketPhaseReopening
	default:
		t.Fatalf("PhaseOracle returned phase %d", v)
		return ""
	}
}

func addr(s string) common.Address { return common.HexToAddress(s) }
