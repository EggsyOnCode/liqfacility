package evmtest

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
)

// Artifact is a forge build artifact: the ABI and the creation bytecode of a contract.
type Artifact struct {
	ABI      abi.ABI
	Bytecode []byte
}

// LoadArtifact reads contracts/out/<name>.sol/<name>.json written by BuildContracts.
func LoadArtifact(t testing.TB, name string) Artifact {
	t.Helper()
	p := filepath.Join(RepoRoot(), "contracts", "out", name+".sol", name+".json")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("artifact %s: %v (run forge build in contracts/)", name, err)
	}
	var j struct {
		ABI      json.RawMessage `json:"abi"`
		Bytecode struct {
			Object string `json:"object"`
		} `json:"bytecode"`
	}
	if err := json.Unmarshal(raw, &j); err != nil {
		t.Fatalf("artifact %s: %v", name, err)
	}
	parsed, err := abi.JSON(bytesReader(j.ABI))
	if err != nil {
		t.Fatalf("artifact %s abi: %v", name, err)
	}
	code, err := hexutil.Decode(j.Bytecode.Object)
	if err != nil {
		t.Fatalf("artifact %s bytecode: %v", name, err)
	}
	return Artifact{ABI: parsed, Bytecode: code}
}

// Contract is a deployed contract with typed helpers for calls and transactions.
type Contract struct {
	Addr  common.Address
	ABI   abi.ABI
	chain *Chain
}

// Load binds the named artifact's ABI to an address.
func (c *Chain) Load(t testing.TB, name string, addr common.Address) *Contract {
	t.Helper()
	return &Contract{Addr: addr, ABI: LoadArtifact(t, name).ABI, chain: c}
}

// Deploy deploys the named artifact from the operator with the constructor arguments and waits for the receipt.
func (c *Chain) Deploy(t testing.TB, name string, args ...any) *Contract {
	t.Helper()
	art := LoadArtifact(t, name)
	opts := c.opts(t, c.Operator)
	addr, tx, _, err := bind.DeployContract(opts, art.ABI, art.Bytecode, c.Client, args...)
	if err != nil {
		t.Fatalf("deploy %s: %v", name, err)
	}
	c.wait(t, tx)
	return &Contract{Addr: addr, ABI: art.ABI, chain: c}
}

func (c *Chain) opts(t testing.TB, key *ecdsa.PrivateKey) *bind.TransactOpts {
	t.Helper()
	o, err := bind.NewKeyedTransactorWithChainID(key, c.ChainID)
	if err != nil {
		t.Fatal(err)
	}
	o.GasPrice = big.NewInt(0)
	o.GasLimit = 8_000_000
	return o
}

func (c *Chain) wait(t testing.TB, tx *types.Transaction) *types.Receipt {
	t.Helper()
	return c.waitHash(t, tx.Hash())
}

// waitHash polls for a receipt every 10ms (bind.WaitMined polls once a second, too slow for hundreds of transactions).
func (c *Chain) waitHash(t testing.TB, hash common.Hash) *types.Receipt {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for {
		r, err := c.Client.TransactionReceipt(ctx, hash)
		if err == nil {
			return r
		}
		select {
		case <-ctx.Done():
			t.Fatalf("waiting for %s: %v", hash, ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// Call runs a view method at the head block and returns its decoded outputs.
func (k *Contract) Call(t testing.TB, method string, args ...any) []any {
	t.Helper()
	out, err := k.TryCall(method, args...)
	if err != nil {
		t.Fatalf("%s.%s: %v", k.Addr.Hex(), method, err)
	}
	return out
}

// TryCall is Call returning the error.
func (k *Contract) TryCall(method string, args ...any) ([]any, error) {
	data, err := k.ABI.Pack(method, args...)
	if err != nil {
		return nil, err
	}
	res, err := k.chain.Client.CallContract(context.Background(), ethereum.CallMsg{To: &k.Addr, Data: data}, nil)
	if err != nil {
		return nil, err
	}
	return k.ABI.Unpack(method, res)
}

// CallAt runs a view method at a past block.
func (k *Contract) CallAt(t testing.TB, block *big.Int, method string, args ...any) []any {
	t.Helper()
	data, err := k.ABI.Pack(method, args...)
	if err != nil {
		t.Fatal(err)
	}
	res, err := k.chain.Client.CallContract(context.Background(), ethereum.CallMsg{To: &k.Addr, Data: data}, block)
	if err != nil {
		t.Fatalf("%s.%s at %v: %v", k.Addr.Hex(), method, block, err)
	}
	out, err := k.ABI.Unpack(method, res)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Big returns the first output of a view method as a *big.Int (uintN outputs of any width are widened).
func (k *Contract) Big(t testing.TB, method string, args ...any) *big.Int {
	t.Helper()
	return toBig(t, k.Call(t, method, args...)[0])
}

// toBig widens an ABI-decoded unsigned or signed integer to a *big.Int.
func toBig(t testing.TB, v any) *big.Int {
	t.Helper()
	switch x := v.(type) {
	case *big.Int:
		return x
	case uint8:
		return new(big.Int).SetUint64(uint64(x))
	case uint16:
		return new(big.Int).SetUint64(uint64(x))
	case uint32:
		return new(big.Int).SetUint64(uint64(x))
	case uint64:
		return new(big.Int).SetUint64(x)
	case int8:
		return big.NewInt(int64(x))
	case int16:
		return big.NewInt(int64(x))
	case int32:
		return big.NewInt(int64(x))
	case int64:
		return big.NewInt(x)
	}
	t.Fatalf("unsupported integer type %T", v)
	return nil
}

// Bool returns the first output of a view method as a bool.
func (k *Contract) Bool(t testing.TB, method string, args ...any) bool {
	t.Helper()
	b, ok := k.Call(t, method, args...)[0].(bool)
	if !ok {
		t.Fatalf("%s did not return a bool", method)
	}
	return b
}

// Send sends a transaction signed with key, waits for the receipt and fails the test if it reverted.
func (k *Contract) Send(t testing.TB, key *ecdsa.PrivateKey, method string, args ...any) *types.Receipt {
	t.Helper()
	data, err := k.ABI.Pack(method, args...)
	if err != nil {
		t.Fatal(err)
	}
	o := k.chain.opts(t, key)
	bc := bind.NewBoundContract(k.Addr, k.ABI, k.chain.Client, k.chain.Client, k.chain.Client)
	tx, err := bc.RawTransact(o, data)
	if err != nil {
		t.Fatalf("%s.%s: %v", k.Addr.Hex(), method, err)
	}
	r := k.chain.wait(t, tx)
	if r.Status != types.ReceiptStatusSuccessful {
		t.Fatalf("%s.%s reverted", k.Addr.Hex(), method)
	}
	return r
}

// SendOperator is Send from the operator.
func (k *Contract) SendOperator(t testing.TB, method string, args ...any) *types.Receipt {
	t.Helper()
	return k.Send(t, k.chain.Operator, method, args...)
}

// SendAs sends a transaction from an impersonated address (anvil_impersonateAccount is called first).
func (k *Contract) SendAs(t testing.TB, from common.Address, method string, args ...any) *types.Receipt {
	t.Helper()
	data, err := k.ABI.Pack(method, args...)
	if err != nil {
		t.Fatal(err)
	}
	k.chain.Impersonate(t, from)
	var hash common.Hash
	err = k.chain.RPC.CallContext(context.Background(), &hash, "eth_sendTransaction", map[string]any{
		"from": from.Hex(), "to": k.Addr.Hex(), "data": hexutil.Encode(data), "gas": "0x7a1200", "gasPrice": "0x0",
	})
	if err != nil {
		t.Fatalf("%s.%s as %s: %v", k.Addr.Hex(), method, from.Hex(), err)
	}
	r := k.chain.waitHash(t, hash)
	if r.Status != types.ReceiptStatusSuccessful {
		t.Fatalf("%s.%s as %s reverted", k.Addr.Hex(), method, from.Hex())
	}
	return r
}

// Logs returns the logs of the contract in a block range.
func (k *Contract) Logs(t testing.TB, from, to uint64) []types.Log {
	t.Helper()
	logs, err := k.chain.Client.FilterLogs(context.Background(), ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(from), ToBlock: new(big.Int).SetUint64(to), Addresses: []common.Address{k.Addr},
	})
	if err != nil {
		t.Fatal(err)
	}
	return logs
}

func (k *Contract) String() string { return fmt.Sprintf("contract(%s)", k.Addr.Hex()) }

// CallFrom simulates a call from an address (eth_call with a from) at the head block and returns its error: nil means
// the call would succeed, a revert returns the error. State is not changed.
func (k *Contract) CallFrom(from common.Address, method string, args ...any) error {
	data, err := k.ABI.Pack(method, args...)
	if err != nil {
		return err
	}
	_, err = k.chain.Client.CallContract(context.Background(), ethereum.CallMsg{From: from, To: &k.Addr, Data: data}, nil)
	return err
}
