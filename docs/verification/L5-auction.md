# L5-auction verification (independent verifier, round 3)

Verdict: PASS. All gates hold at HEAD 72298ad with a clean working tree.

## Commands and results
- `git merge --no-edit main`: already up to date. `git status` clean before and after all runs.
- `make ci` (HEAD): exit 0 (fmt, vet, lint, staticcheck, test, cover, arch, trace, nofloat, gates-selftest, forge).
- `STAGE=L5-auction make trace`: OK, 11 of 11 IDs covered.
- `scripts/gates/test_integrity.sh caad8b3 HEAD` (first red commit to HEAD): OK, no test file changed (the other test files are additions, allowed by D-91). The round-2 failure (invNoStep removal, `.fail` files) is fixed in 72298ad.
- Mutation (`scripts/gates/mutation.sh ./internal/domain/auction`, workers 2, test-cpu 2, timeout-coeff 20, gremlins from the main checkout's .tools/bin): killed 103, lived 0, not covered 8, timed out 0, efficacy 100%, mutator coverage 92.79%.
- NFR-09: `TestNFR_09_ClearUnder50msWith10000Orders` under -race, 3 runs: best 21.8 to 22.0 ms (bound 50 ms, now best of 15 runs). `BenchmarkNFR_09_Clear`: about 5.0 ms/op.
- Frozen packages (`git diff main --stat` on domain/shared, domain/events, ports, app, contracts/src/interfaces): empty.

## Requirement review (code read)
- FR-AUC-01/03: floor = reference x (10000 - max discount)/10000 rounded up (D-13); one auction per asset; Scheduled -> Collecting -> Cleared guarded by ErrInvalidTransition.
- FR-AUC-02/D-66d: Indicative computed on read, no stored state.
- FR-AUC-04: bid needs escrow input covering notional (rounded up); ErrInsufficientEscrow; duplicates ErrConflict.
- FR-AUC-05: max executed quantity, then min imbalance, then closest to reference; mutation 100% supports it.
- FR-AUC-06/07/08, D-56, D-46/D-49: sells in queue order, bids by limit then arrival; deterministic fill IDs; unfilled in original order; zero-fill reasons; BidOutcome per bid.
- D-68: Withdraw during Collecting emits AuctionOrderWithdrawn.
- Determinism: no wall clock, rand, float or goroutines in non-test code.

## Issues (non-blocking)
1. Provisional decisions D-L5-01..07 (notably D-L5-07 int64 price range limit, equidistant tie to the lower price) need orchestrator confirmation.
2. NFR-09 test was load-sensitive in an earlier round; it now uses best of 15 and a race slowdown factor. Passes with wide margin in isolation.

testDefects: none.
