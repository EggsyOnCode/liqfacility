package evmtest

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

// operatorKeyHex is the well-known private key of Anvil's first dev account. It only ever exists on a throwaway local chain.
const operatorKeyHex = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

var (
	buildOnce sync.Once
	buildErr  error
)

// home returns the user's home directory.
func home() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return h
}

// AnvilPath is where the Foundry install keeps anvil.
func AnvilPath() string { return filepath.Join(home(), ".foundry", "bin", "anvil") }

// ForgePath is where the Foundry install keeps forge.
func ForgePath() string { return filepath.Join(home(), ".foundry", "bin", "forge") }

// RepoRoot is the repository root (two levels above internal/adapters/evm/evmtest's package directory is found by walking up to go.mod).
func RepoRoot() string {
	dir, _ := os.Getwd()
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d
		}
		if d == filepath.Dir(d) {
			return dir
		}
	}
}

// Main is the TestMain of every package that needs Anvil: it checks the anvil binary, builds the contracts once with the
// local solc (never downloading a compiler) and runs the tests. A missing anvil or a failing build fails the package.
func Main(m *testing.M) {
	if _, err := os.Stat(AnvilPath()); err != nil {
		fmt.Fprintf(os.Stderr, "evmtest: anvil not found at %s (%v): the evm integration tests need Foundry's anvil, install it with foundryup; this is a failure, not a skip\n", AnvilPath(), err)
		os.Exit(1)
	}
	if err := BuildContracts(); err != nil {
		fmt.Fprintf(os.Stderr, "evmtest: forge build failed: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// BuildContracts runs `forge build` in contracts/ once per process, pointing FOUNDRY_SOLC at the local solc when present.
func BuildContracts() error {
	buildOnce.Do(func() {
		cmd := exec.Command(ForgePath(), "build")
		cmd.Dir = filepath.Join(RepoRoot(), "contracts")
		cmd.Env = os.Environ()
		if solc := filepath.Join(home(), ".local", "bin", "solc"); fileExists(solc) {
			cmd.Env = append(cmd.Env, "FOUNDRY_SOLC="+solc)
		}
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		if err := cmd.Run(); err != nil {
			buildErr = fmt.Errorf("%w\n%s", err, out.String())
		}
	})
	return buildErr
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// Chain is one running Anvil.
type Chain struct {
	// URL is the HTTP JSON-RPC endpoint.
	URL string
	// Client is connected to URL.
	Client *ethclient.Client
	// RPC is the raw JSON-RPC client.
	RPC *rpc.Client
	// ChainID is the chain ID (31337).
	ChainID *big.Int
	// Operator is the key of Anvil's first account; it deploys and operates the contracts.
	Operator *ecdsa.PrivateKey
	cmd      *exec.Cmd
}

// StartAnvil starts anvil on a free port with its genesis block at the given instant and stops it when the test ends.
// Automine is on: every transaction is mined in its own block. A missing anvil binary fails the test.
func StartAnvil(t testing.TB, genesis time.Time) *Chain {
	t.Helper()
	if _, err := os.Stat(AnvilPath()); err != nil {
		t.Fatalf("anvil not found at %s (%v): the evm integration tests need Foundry's anvil; this is a failure, not a skip", AnvilPath(), err)
	}
	key, err := crypto.HexToECDSA(operatorKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		port, err := freePort()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(AnvilPath(), "--port", strconv.Itoa(port), "--timestamp", strconv.FormatInt(genesis.Unix(), 10),
			"--base-fee", "0", "--gas-price", "0", "--disable-code-size-limit", "--silent")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Start(); err != nil {
			t.Fatalf("starting anvil: %v", err)
		}
		url := "http://127.0.0.1:" + strconv.Itoa(port)
		c, err := waitReady(url, cmd)
		if err != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
			lastErr = fmt.Errorf("%w: %s", err, stderr.String())
			continue
		}
		c.Operator, c.cmd = key, cmd
		t.Cleanup(c.Stop)
		return c
	}
	t.Fatalf("anvil did not become ready: %v", lastErr)
	return nil
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }()
	addr, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		return 0, fmt.Errorf("unexpected listener address %T", l.Addr())
	}
	return addr.Port, nil
}

func waitReady(url string, cmd *exec.Cmd) (*Chain, error) {
	const poll = 50 * time.Millisecond
	for waited := time.Duration(0); waited < 15*time.Second; waited += poll {
		cl, err := rpc.DialHTTP(url)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			var id string
			err = cl.CallContext(ctx, &id, "eth_chainId")
			cancel()
			if err == nil {
				n, _ := new(big.Int).SetString(id[2:], 16)
				return &Chain{URL: url, RPC: cl, Client: ethclient.NewClient(cl), ChainID: n}, nil
			}
			cl.Close()
		}
		time.Sleep(poll)
	}
	return nil, fmt.Errorf("no RPC answer from %s within 15s", url)
}

// Stop kills the anvil process.
func (c *Chain) Stop() {
	c.Client.Close()
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
		_, _ = c.cmd.Process.Wait()
	}
}

// OperatorAddress is the operator's address.
func (c *Chain) OperatorAddress() common.Address { return crypto.PubkeyToAddress(c.Operator.PublicKey) }

func (c *Chain) must(t testing.TB, result any, method string, args ...any) {
	t.Helper()
	if err := c.RPC.CallContext(context.Background(), result, method, args...); err != nil {
		t.Fatalf("%s: %v", method, err)
	}
}

// SetTime mines one empty block whose timestamp is exactly at. Block time cannot go back: when at is not later than the
// head block's timestamp and the head is within 10 seconds ahead (wall-clock drift of the automining chain) it does nothing;
// a head further ahead fails the test.
func (c *Chain) SetTime(t testing.TB, at time.Time) {
	t.Helper()
	head := c.HeadTime(t)
	if !at.After(head) {
		if head.Sub(at) > 10*time.Second {
			t.Fatalf("SetTime(%v): head block is already at %v", at, head)
		}
		return
	}
	c.must(t, nil, "evm_setNextBlockTimestamp", at.Unix())
	c.must(t, nil, "evm_mine")
}

// FollowClock returns a hook for evm.Config.BeforeSend that moves the next block's timestamp to now() whenever the
// clock is ahead of the head block, so chain time follows a fake clock without a mined block per tick.
func (c *Chain) FollowClock(now func() time.Time) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		n, err := c.Client.BlockNumber(ctx)
		if err != nil {
			return err
		}
		h, err := c.Client.HeaderByNumber(ctx, new(big.Int).SetUint64(n))
		if err != nil {
			return err
		}
		if want := now().Unix(); want > int64(h.Time) {
			return c.RPC.CallContext(ctx, nil, "evm_setNextBlockTimestamp", want)
		}
		return nil
	}
}

// Mine mines n empty blocks.
func (c *Chain) Mine(t testing.TB, n int) {
	t.Helper()
	c.must(t, nil, "anvil_mine", fmt.Sprintf("0x%x", n))
}

// HeadNumber is the head block number.
func (c *Chain) HeadNumber(t testing.TB) uint64 {
	t.Helper()
	n, err := c.Client.BlockNumber(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// HeadTime is the head block's timestamp.
func (c *Chain) HeadTime(t testing.TB) time.Time {
	t.Helper()
	h, err := c.Client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	return time.Unix(int64(h.Time), 0).UTC()
}

// SetBalance gives an account wei.
func (c *Chain) SetBalance(t testing.TB, a common.Address, wei *big.Int) {
	t.Helper()
	c.must(t, nil, "anvil_setBalance", a.Hex(), "0x"+wei.Text(16))
}

// Impersonate lets the test send transactions from an address it holds no key for.
func (c *Chain) Impersonate(t testing.TB, a common.Address) {
	t.Helper()
	c.must(t, nil, "anvil_impersonateAccount", a.Hex())
}
