# L4-escrow verification report (round 3)

Verdict: PASS.

## Gates (run on HEAD a189840 with a clean tree)
- make ci: exit 0 (fmt, vet, lint, staticcheck, race tests, coverage, arch, trace, nofloat, gates selftest, forge).
- STAGE=L4-escrow make trace: OK, 9 of 9 IDs covered.
- scripts/gates/test_integrity.sh from 33d00bd, de910cc and 409e349 to HEAD: OK each time, no test file changed after the red commits (the implementation commit a189840 touches no `_test.go`).
- Mutation (scripts/gates/mutation.sh ./internal/domain/escrow, workers 2, timeout coefficient 20, go1.24.6): killed 41, lived 0, not covered 0, timed out 0. Efficacy 100%, mutator coverage 100%. simledger is an adapter and is outside the mutation gate.
- Frozen packages: `git diff main --stat` for internal/domain/shared, events, ports, internal/app, contracts/src/interfaces is empty. Main merged: already up to date.

## Requirement review (code read, not just tests)
- FR-COM-01: NewProviderAccount validates ID, name, address, time; raises ProviderRegistered with ErrInvalidValue otherwise.
- FR-ESC-01: withdrawal limited to Free (ErrInsufficientEscrow); deposit adds Total; positive amounts only; events carry receipts.
- FR-ESC-02 / D-55 / D-56: lock idempotent per LockRef (same amount no-op, different amount ErrConflict, also after release, D-L4-02); lock capped by Free so locked <= total; Unlock releases the whole remainder, repeat is a no-op. simledger Lock/Unlock mirror this with AlreadySettled and owner check.
- I3 / D-16: RequiredEscrow uses the caller's stress price, discounted price rounded down, product rounded up (D-13); CheckFunded does not mutate.
- FR-COM-10 / D-17 / D-54 / D-60: fee = ceil(qty x price x bp) in one exact big.Int division; second accrual ErrConflict; FinalizeFee idempotent, no-op for unknown commitment.
- FR-ESC-03 / D-22 / D-23: InstructionForFill needs exactly one of commitment or bid ID, proceeds rounded down, carries venue and fill ID. simledger.Execute dedupes by fill ID (original receipt with AlreadySettled), FillSettled reports it, checks lock owner and remainder (I7), floor against its own oracle with the one-raw-unit tolerance (D-57, D-69b), debt cap repayment min(proceeds, debt) with excess recorded (D-28), bad debt written off when the last collateral leaves (D-53). Failures change nothing.
- FR-ESC-04 / D-58: Reconcile is pure, never fixes, ordered by provider then field, missing settlement entry is zero (D-L4-04).
- Determinism: no time.Now, rand or floats in non-test code; event IDs are derived from the provider ID and a counter; Locks() and Reconcile sort explicitly. Sentinels are the shared.Err* values.
- Rapid failure seeds (`testdata/rapid/*.fail`) are committed as regression seeds and the properties pass.

## Issues (none blocking)
1. Minor documentation: docs/decisions.md still lists D-L4-07 and D-L4-08 as describing defective tests, which red-fix de910cc has since corrected. Add a one-line "resolved by de910cc" note so a reader does not think the tests are still defective.
2. Minor: the commit order is odd (red-fix de910cc precedes the red commit 409e349). The gate passes from every candidate base, so there is no integrity impact.
3. Environment note: direct gremlins runs need GOROOT=$HOME/.gvm/gos/go1.24.6, GOTOOLCHAIN=local and that go on PATH; the worktree has no .tools/bin, so add the main checkout's .tools/bin to PATH.

No test defects found.
