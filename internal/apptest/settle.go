package apptest

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// ErrSettlementDown is the error injected by Settle.
var ErrSettlementDown = errors.New("settlement down (injected)")

// Call kinds recorded by Settle.
const (
	KindRegister   = "register"
	KindDeposit    = "deposit"
	KindWithdraw   = "withdraw"
	KindLock       = "lock"
	KindUnlock     = "unlock"
	KindExecute    = "execute"
	KindFillSettle = "fillsettled"
	KindBalances   = "balances"
)

// Call is one recorded Settlement call.
type Call struct {
	Kind string
	Ref  ports.LockRef
	// Provider is set for register, deposit, withdraw and lock.
	Provider shared.ProviderID
	// Address is set for register.
	Address string
	// Amount is set for deposit, withdraw and lock.
	Amount shared.Money
	// Fill is set for execute and fillsettled.
	Fill shared.FillID
	// Instruction is set for execute.
	Instruction ports.SettlementInstruction
	// Events is the number of events in the store's log when the call was made.
	Events int
	// InsideTx is true when the call ran while a UnitOfWork transaction held the store.
	InsideTx bool
	// Err is what the call returned.
	Err error
}

// Settle decorates a ports.Settlement: it records every call, can fail or
// swallow receipts, and runs a hook after a successful Lock.
type Settle struct {
	inner ports.Settlement
	probe func() (events int, insideTx bool)

	mu          sync.Mutex
	calls       []Call
	failExec    int
	failExecAll error
	lose        int
	failLock    error
	afterLock   func(ref ports.LockRef)
	failUnlock  error
	failIf      func(ports.SettlementInstruction) bool
}

// NewSettle wraps inner. probe reports the length of the event log and whether
// a transaction currently holds the store (see InsideTxProbe).
func NewSettle(inner ports.Settlement, probe func() (int, bool)) *Settle {
	return &Settle{inner: inner, probe: probe}
}

// FailExecute makes the next n Execute calls fail without reaching the ledger.
func (s *Settle) FailExecute(n int) { s.mu.Lock(); defer s.mu.Unlock(); s.failExec = n }

// FailAllExecute makes every Execute call fail until ClearFailures.
func (s *Settle) FailAllExecute() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failExecAll = ErrSettlementDown
}

// LoseReceipts makes the next n Execute calls settle on the ledger but return an
// error, as a lost receipt does (FR-ESC-05, D-23).
func (s *Settle) LoseReceipts(n int) { s.mu.Lock(); defer s.mu.Unlock(); s.lose = n }

// FailLocks makes every Lock call fail with err until ClearFailures.
func (s *Settle) FailLocks(err error) { s.mu.Lock(); defer s.mu.Unlock(); s.failLock = err }

// FailExecuteIf makes every Execute call whose instruction satisfies pred fail
// until ClearFailures (a leg that never settles).
func (s *Settle) FailExecuteIf(pred func(ports.SettlementInstruction) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failIf = pred
}

// FailUnlocks makes every Unlock call fail with err until ClearFailures.
func (s *Settle) FailUnlocks(err error) { s.mu.Lock(); defer s.mu.Unlock(); s.failUnlock = err }

// ClearFailures removes every injected failure.
func (s *Settle) ClearFailures() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failExec, s.failExecAll, s.lose, s.failLock, s.failUnlock, s.failIf = 0, nil, 0, nil, nil, nil
}

// OnLock sets a hook that runs after every successful Lock.
func (s *Settle) OnLock(fn func(ref ports.LockRef)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.afterLock = fn
}

// Calls returns the recorded calls.
func (s *Settle) Calls() []Call {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Call(nil), s.calls...)
}

// Of returns the recorded calls of one kind.
func (s *Settle) Of(kind string) []Call {
	var out []Call
	for _, c := range s.Calls() {
		if c.Kind == kind {
			out = append(out, c)
		}
	}
	return out
}

func (s *Settle) record(c Call) int {
	c.Events, c.InsideTx = s.probe()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, c)
	return len(s.calls) - 1
}

func (s *Settle) setErr(i int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls[i].Err = err
}

// RegisterProvider implements ports.Settlement.
func (s *Settle) RegisterProvider(ctx context.Context, p shared.ProviderID, addr string) error {
	i := s.record(Call{Kind: KindRegister, Provider: p, Address: addr})
	err := s.inner.RegisterProvider(ctx, p, addr)
	s.setErr(i, err)
	return err
}

// Execute implements ports.Settlement.
func (s *Settle) Execute(ctx context.Context, ins ports.SettlementInstruction) (ports.SettlementReceipt, error) {
	i := s.record(Call{Kind: KindExecute, Fill: ins.FillID, Instruction: ins})
	s.mu.Lock()
	fail := s.failExecAll
	if fail == nil && s.failIf != nil && s.failIf(ins) {
		fail = ErrSettlementDown
	}
	if fail == nil && s.failExec > 0 {
		s.failExec--
		fail = ErrSettlementDown
	}
	lose := false
	if fail == nil && s.lose > 0 {
		s.lose--
		lose = true
	}
	s.mu.Unlock()
	if fail != nil {
		s.setErr(i, fail)
		return ports.SettlementReceipt{}, fail
	}
	rc, err := s.inner.Execute(ctx, ins)
	if err == nil && lose {
		err = ErrSettlementDown
		rc = ports.SettlementReceipt{}
	}
	s.setErr(i, err)
	return rc, err
}

// FillSettled implements ports.Settlement.
func (s *Settle) FillSettled(ctx context.Context, id shared.FillID) (bool, error) {
	i := s.record(Call{Kind: KindFillSettle, Fill: id})
	ok, err := s.inner.FillSettled(ctx, id)
	s.setErr(i, err)
	return ok, err
}

// Balances implements ports.Settlement.
func (s *Settle) Balances(ctx context.Context, p shared.ProviderID) (ports.EscrowBalances, error) {
	i := s.record(Call{Kind: KindBalances, Provider: p})
	b, err := s.inner.Balances(ctx, p)
	s.setErr(i, err)
	return b, err
}

// Deposit implements ports.Settlement.
func (s *Settle) Deposit(ctx context.Context, p shared.ProviderID, a shared.Money) (ports.SettlementReceipt, error) {
	i := s.record(Call{Kind: KindDeposit, Provider: p, Amount: a})
	rc, err := s.inner.Deposit(ctx, p, a)
	s.setErr(i, err)
	return rc, err
}

// Withdraw implements ports.Settlement.
func (s *Settle) Withdraw(ctx context.Context, p shared.ProviderID, a shared.Money) (ports.SettlementReceipt, error) {
	i := s.record(Call{Kind: KindWithdraw, Provider: p, Amount: a})
	rc, err := s.inner.Withdraw(ctx, p, a)
	s.setErr(i, err)
	return rc, err
}

// Lock implements ports.Settlement.
func (s *Settle) Lock(ctx context.Context, ref ports.LockRef, p shared.ProviderID, a shared.Money) (ports.SettlementReceipt, error) {
	i := s.record(Call{Kind: KindLock, Ref: ref, Provider: p, Amount: a})
	s.mu.Lock()
	fail, hook := s.failLock, s.afterLock
	s.mu.Unlock()
	if fail != nil {
		s.setErr(i, fail)
		return ports.SettlementReceipt{}, fail
	}
	rc, err := s.inner.Lock(ctx, ref, p, a)
	s.setErr(i, err)
	if err == nil && hook != nil {
		hook(ref)
	}
	return rc, err
}

// Unlock implements ports.Settlement.
func (s *Settle) Unlock(ctx context.Context, ref ports.LockRef) (ports.SettlementReceipt, error) {
	i := s.record(Call{Kind: KindUnlock, Ref: ref})
	s.mu.Lock()
	fail := s.failUnlock
	s.mu.Unlock()
	if fail != nil {
		s.setErr(i, fail)
		return ports.SettlementReceipt{}, fail
	}
	rc, err := s.inner.Unlock(ctx, ref)
	s.setErr(i, err)
	return rc, err
}

var _ ports.Settlement = (*Settle)(nil)

// InsideTxProbe builds the probe of NewSettle from a function that reads the
// event log count. memstore serialises transactions under one lock, so a read
// that does not return within the grace period means a transaction is open;
// the count is then -1.
func InsideTxProbe(count func() int) func() (int, bool) {
	return func() (int, bool) {
		out := make(chan int, 1)
		go func() { out <- count() }()
		select {
		case n := <-out:
			return n, false
		case <-time.After(250 * time.Millisecond):
			return -1, true
		}
	}
}
