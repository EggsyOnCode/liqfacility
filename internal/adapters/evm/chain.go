package evm

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rpc"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/bindings"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const (
	defaultReceiptTimeout = 30 * time.Second
	// receiptPollMax bounds the pause between receipt polls (go-ethereum's bind.WaitMined polls once a second).
	receiptPollMax = 25 * time.Millisecond
	// gasMarginPercent is added to the estimated gas of every transaction.
	gasMarginPercent = 20
)

// signerLocks serialises the transactions of one signing key across every adapter in the process: a nonce is taken from
// the chain's pending state, so two concurrent senders of one key would collide.
var signerLocks sync.Map

func signerLock(a common.Address) *sync.Mutex {
	m, _ := signerLocks.LoadOrStore(a, &sync.Mutex{})
	mu, ok := m.(*sync.Mutex)
	if !ok {
		panic("evm: signerLocks holds a non-mutex")
	}
	return mu
}

// sender signs, sends and confirms transactions; every write waits for its receipt.
type sender struct {
	cfg  Config
	errs []*abi.ABI
}

func newSender(cfg Config) (*sender, error) {
	var errs []*abi.ABI
	for _, get := range []func() (*abi.ABI, error){
		bindings.FacilityEscrowMetaData.GetAbi, bindings.RefVenueMetaData.GetAbi, bindings.PhaseOracleMetaData.GetAbi,
	} {
		a, err := get()
		if err != nil {
			return nil, fmt.Errorf("evm: contract ABI: %w", err)
		}
		errs = append(errs, a)
	}
	return &sender{cfg: cfg, errs: errs}, nil
}

func (s *sender) timeout() time.Duration {
	if s.cfg.ReceiptTimeout > 0 {
		return s.cfg.ReceiptTimeout
	}
	return defaultReceiptTimeout
}

// lock takes the signer's lock; the caller must call the returned function.
func (s *sender) lock(key *ecdsa.PrivateKey) func() {
	mu := signerLock(crypto.PubkeyToAddress(key.PublicKey))
	mu.Lock()
	return mu.Unlock
}

// send locks the signer and sends one transaction.
func (s *sender) send(ctx context.Context, key *ecdsa.PrivateKey, to common.Address, data []byte) (*types.Receipt, error) {
	defer s.lock(key)()
	return s.sendLocked(ctx, key, to, data)
}

// sendLocked sends one transaction with the signer's lock already held: BeforeSend, a gas estimate that doubles as a
// simulation (a revert is mapped to a domain error and nothing is sent), then the signed transaction and its receipt.
func (s *sender) sendLocked(ctx context.Context, key *ecdsa.PrivateKey, to common.Address, data []byte) (*types.Receipt, error) {
	from := crypto.PubkeyToAddress(key.PublicKey)
	if s.cfg.BeforeSend != nil {
		if err := s.cfg.BeforeSend(ctx); err != nil {
			return nil, fmt.Errorf("evm: before send: %w", err)
		}
	}
	gas, err := s.estimate(ctx, from, to, data)
	if err != nil {
		return nil, err
	}
	nonce, err := s.cfg.Client.PendingNonceAt(ctx, from)
	if err != nil {
		return nil, fmt.Errorf("evm: nonce of %s: %w", from, err)
	}
	gasPrice, err := s.cfg.Client.SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("evm: gas price: %w", err)
	}
	tx, err := types.SignNewTx(key, types.LatestSignerForChainID(s.cfg.ChainID), &types.LegacyTx{
		Nonce: nonce, GasPrice: gasPrice, Gas: gas + gas*gasMarginPercent/100, To: &to, Data: data,
	})
	if err != nil {
		return nil, fmt.Errorf("evm: signing: %w", err)
	}
	if err := s.cfg.Client.SendTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("evm: sending %s: %w", tx.Hash(), err)
	}
	return s.wait(ctx, tx.Hash())
}

// simulate runs a call as from without sending it and maps a revert to a domain error.
func (s *sender) simulate(ctx context.Context, from, to common.Address, data []byte) error {
	_, err := s.estimate(ctx, from, to, data)
	return err
}

func (s *sender) estimate(ctx context.Context, from, to common.Address, data []byte) (uint64, error) {
	msg := ethereum.CallMsg{From: from, To: &to, Data: data}
	gas, err := s.cfg.Client.EstimateGas(ctx, msg)
	if err == nil {
		return gas, nil
	}
	return 0, s.mapRevert(err)
}

// wait polls for the receipt until ReceiptTimeout; a reverted transaction is an error.
func (s *sender) wait(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout())
	defer cancel()
	pause := time.Millisecond
	for {
		r, err := s.cfg.Client.TransactionReceipt(ctx, hash)
		if err == nil {
			if r.Status != types.ReceiptStatusSuccessful {
				return nil, fmt.Errorf("evm: transaction %s reverted on chain", hash)
			}
			return r, nil
		}
		if !errors.Is(err, ethereum.NotFound) {
			return nil, fmt.Errorf("evm: receipt of %s: %w", hash, err)
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("evm: waiting for the receipt of %s: %w", hash, ctx.Err())
		case <-time.After(pause):
		}
		pause = min(pause*2, receiptPollMax)
	}
}

// errFillAlreadySettled marks the FacilityEscrow revert FillAlreadySettled so a racing settlement can answer from chain.
var errFillAlreadySettled = errors.New("evm: fill already settled")

// revertErrors maps a contract error name to the domain error it stands for (PROVISIONAL D-L13-02 f).
var revertErrors = map[string]error{
	"InsufficientFreeBalance":   shared.ErrInsufficientEscrow,
	"InsufficientLockedBalance": shared.ErrInsufficientEscrow,
	"LockConflict":              shared.ErrConflict,
	"LockNotFound":              shared.ErrNotFound,
	"VenueNotAllowed":           shared.ErrNotFound,
	"FillAlreadySettled":        errFillAlreadySettled,
	"ZeroAmount":                shared.ErrInvalidValue,
	"ValidUntilNotInFuture":     shared.ErrInvalidValue,
	"InvalidDiscount":           shared.ErrInvalidValue,
	"BelowFloor":                shared.ErrInvalidValue,
	"InsufficientCollateral":    shared.ErrInvalidValue,
	"InconsistentInput":         shared.ErrInvalidValue,
}

// mapRevert turns an RPC error that carries revert data into a domain error; other errors are wrapped as they are.
func (s *sender) mapRevert(err error) error {
	var de rpc.DataError
	if !errors.As(err, &de) {
		return fmt.Errorf("evm: call failed: %w", err)
	}
	hexData, ok := de.ErrorData().(string)
	if !ok {
		return fmt.Errorf("evm: call failed: %w", err)
	}
	data, derr := hexutil.Decode(hexData)
	if derr != nil || len(data) < 4 {
		return fmt.Errorf("evm: call reverted: %w", err)
	}
	for _, a := range s.errs {
		for _, ce := range a.Errors {
			if string(ce.ID[:4]) != string(data[:4]) {
				continue
			}
			if sentinel, known := revertErrors[ce.Name]; known {
				return fmt.Errorf("%w: contract error %s", sentinel, ce.Name)
			}
			return fmt.Errorf("evm: call reverted with %s: %w", ce.Name, err)
		}
	}
	return fmt.Errorf("evm: call reverted: %w", err)
}

// validateConfig checks what every evm adapter needs.
func validateConfig(cfg Config) error {
	switch {
	case cfg.Client == nil:
		return fmt.Errorf("%w: evm config has no client", shared.ErrInvalidValue)
	case cfg.ChainID == nil:
		return fmt.Errorf("%w: evm config has no chain ID", shared.ErrInvalidValue)
	case cfg.Operator == nil:
		return fmt.Errorf("%w: evm config has no operator key", shared.ErrInvalidValue)
	case cfg.Clock == nil:
		return fmt.Errorf("%w: evm config has no clock", shared.ErrInvalidValue)
	}
	seen := map[marketKey]bool{}
	for _, m := range cfg.Markets {
		k := marketKey{m.Venue, m.Asset}
		if !m.Venue.IsValid() || !m.Asset.IsValid() || seen[k] {
			return fmt.Errorf("%w: market %s/%s is blank or listed twice", shared.ErrInvalidValue, m.Venue, m.Asset)
		}
		seen[k] = true
	}
	for _, m := range cfg.MorphoMarkets {
		k := marketKey{m.Venue, m.Asset}
		if !m.Venue.IsValid() || !m.Asset.IsValid() || seen[k] {
			return fmt.Errorf("%w: Morpho market %s/%s is blank or listed twice", shared.ErrInvalidValue, m.Venue, m.Asset)
		}
		seen[k] = true
	}
	return nil
}

type marketKey struct {
	venue shared.VenueID
	asset shared.AssetID
}

func operatorAddress(cfg Config) common.Address {
	return crypto.PubkeyToAddress(cfg.Operator.PublicKey)
}
