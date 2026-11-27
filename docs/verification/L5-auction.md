# L5-auction verification (independent verifier, round 2)

Verdict: FAIL on one gate (test_integrity at HEAD). Behaviour, CI, trace and mutation are green.

## Commands and results
- `git merge --no-edit main`: already up to date. HEAD at verification: 884d92c (red-fix round 1), on top of b14dc0e and red commit caad8b3.
- Worktree state: the index holds UNCOMMITTED staged changes (A invariants_keep_test.go, M invariants_test.go re-adding `func invNoStep`, D three committed rapid `.fail` files). `make ci` ran against that working tree, not against HEAD.
- `make ci` (working tree): fmt, vet, lint, staticcheck, arch, trace, nofloat, gates-selftest, forge all OK. First run failed in `make cover` on TestNFR_09 (best 68 ms under -race while load average was ~7 from other lanes); re-run: auction 97.6% coverage, all gates OK. In isolation under -race: best 21.8 to 27.1 ms (3 runs); benchmark 5.4 ms/op (NFR-09 OK, but see issue 2).
- `STAGE=L5-auction make trace`: OK, 11 of 11 IDs covered.
- `scripts/gates/test_integrity.sh caad8b3 HEAD` (first red commit to HEAD): FAIL (rc=1), invariants_test.go modified: commit 884d92c deleted `func invNoStep(*rapid.T, *invModel, *Auction) {}` from the red-authored file. The other 8 test files are reported as added after caad8b3 (allowed, D-91). `test_integrity.sh caad8b3^ HEAD` passes only because the file is "added" in that range.
- Mutation (`scripts/gates/mutation.sh ./internal/domain/auction`, workers 2, test-cpu 2, timeout-coeff 20): killed 103, lived 0, not covered 8, timed out 0, efficacy 100%, mutator coverage 92.8%. `make mutation` over all of internal/domain: killed 456, lived 0, efficacy 100%.
- Frozen packages (`git diff main --stat` on domain/shared, domain/events, ports, app, contracts/src/interfaces): empty.

## Requirement review (code read)
- FR-AUC-01/03: floor = ref x (10000 - d)/10000 rounded UP (D-13); zero floor rejected (D-L5-02); one auction per asset; Scheduled -> Collecting -> Cleared guarded by ErrInvalidTransition.
- FR-AUC-02/D-66d: Indicative computed on read from bids placed at or before the last interval boundary; no stored state.
- FR-AUC-04: bid requires freeEscrow >= Notional(qty, limit, RoundUp) (D-L5-03); ErrInsufficientEscrow; duplicates ErrConflict.
- FR-AUC-05: max executed quantity, then min imbalance, then closest to reference, equidistant -> lower (D-L5-07); mutation 100% supports it.
- FR-AUC-06/07/08, D-56, D-46/D-49: sells in queue order, bids by limit desc then arrival; deterministic fill IDs; Unfilled in original order; zero-fill reasons no_orders/no_bids/no_crossing; BidOutcome per bid; D-62 zero Money/Quantity used.
- D-68: Withdraw during Collecting emits AuctionOrderWithdrawn; unknown request ErrNotFound.
- Determinism: no time.Now, rand, float or goroutines in non-test code; event IDs derive from auction id and sequence.

## Issues
1. test_integrity FAIL at HEAD: 884d92c modified red-authored invariants_test.go (removed invNoStep). The staged-but-uncommitted state restores it and adds invariants_keep_test.go to keep staticcheck U1000 quiet; commit exactly that (restore invariants_test.go byte-identical to caad8b3, commit invariants_keep_test.go, delete the committed rapid `.fail` files under internal/domain/auction/testdata) and re-run `test_integrity.sh caad8b3 HEAD`. This is a defect in how the red test file was handled, not in the implementation.
2. TestNFR_09_ClearUnder50msWith10000Orders is load-sensitive: failed once inside `make cover` (best 68 ms under -race at load ~7) even with best-of-9. Passes in isolation (22 to 27 ms under -race). Consider a looser bound under the race detector or a quieter measurement; test-author call.
3. Provisional decisions D-L5-01..07 need orchestrator confirmation (notably D-L5-07 int64 price range limit, D-L5-02, equidistant tie to lower price).
4. Nothing from the working tree's staged changes is committed; the lane must commit them before merge.

testDefects: invariants_test.go modified after red commit (invNoStep removal), see issue 1; NFR-09 test load sensitivity, see issue 2.
