# L5-auction verification (independent verifier)

Verdict: FAIL (lint gate red, work not committed). Behaviour itself looks correct.

## Commands and results
- `git merge --no-edit main`: already up to date.
- `git status`: implementation (auction.go, api.go, bid.go, clearing.go), all test files except invariants_test.go, and the docs/decisions.md additions (D-L5-01..07) are UNCOMMITTED. Only commit on the branch is caad8b3 (red: invariants_test.go).
- `make ci`: FAILS at lint. 12 findings, all in test files: errcheck on unchecked type assertions `evs[0].(events.AuctionCleared|AuctionOpened|AuctionOrderWithdrawn)` (bid_test.go:24, clear_test.go:65,247, helpers_test.go:122, nfr09_test.go:107, open_test.go:65,168, property_test.go:171,207, withdraw_test.go:24,44) and staticcheck SA4006 (property_test.go:172, `want` never used).
- `go test -race ./internal/domain/auction`: ok. `go vet`: clean. `make nofloat`, `make arch`, `make trace`: OK. `make cover`: auction 98.0% (gate OK).
- `STAGE=L5-auction make trace`: OK, 11 of 11 IDs covered.
- `scripts/gates/test_integrity.sh caad8b3^ HEAD`: OK (invariants_test.go added). Not meaningful for the other test files: they are untracked, so the gate cannot show they were unchanged after red.
- `make mutation` on ./internal/domain/auction (gremlins from main checkout .tools/bin, workers 2, test-cpu 2, timeout-coeff 20): killed 103, lived 0, not covered 8, efficacy 100%, mutator coverage 92.8% (>= 80% required). Note `scripts/gates/mutation.sh` itself reports "gremlins not installed" in the worktree because .tools is not present there.
- Frozen packages: `git diff main --stat` on internal/domain/shared, events, ports, app, contracts/src/interfaces is empty. Only docs/decisions.md, auction.go, invariants_test.go differ among committed files (plus the uncommitted ones).
- NFR-09: benchmark ~8.3 ms/op for Clear with 10 000 orders and 10 000 bids; asserting test passes in isolation (0.21 s total).

## Requirement review (code read, not only tests)
- FR-AUC-01/03: floor = ref x (10000 - d)/10000 rounded UP via DivMod (D-13, protects seller); zero floor rejected (D-L5-02). One auction per asset, state Scheduled -> Collecting -> Cleared with ErrInvalidTransition guards. OK.
- FR-AUC-02/D-66d: Indicative computed on read from bids with PlacedAt <= latest boundary; pure, no stored state. OK.
- FR-AUC-04: bid needs freeEscrow >= Notional(qty, limit, RoundUp); ErrInsufficientEscrow, duplicate bid ErrConflict; no bids at/after cutoff. OK.
- FR-AUC-05: single merge sweep over plateaus; max exec, then min imbalance, then closest to ref, lower on equidistant (D-L5-07). Mutation 100% supports this. OK.
- FR-AUC-06/07/08, D-56: sells in queue order x bids by limit desc then arrival; fill IDs `<auction>#f<n>` deterministic; Unfilled in queue order; zero-fill outcomes no_orders/no_bids/no_crossing; BidOutcome for every bid. OK.
- D-68: Withdraw during Collecting emits AuctionOrderWithdrawn with reason; unknown request ErrNotFound. OK.
- Determinism: no time.Now/rand/float/goroutines in non-test code; event IDs from auction id + sequence. OK.

## Issues (actionable)
1. `make ci` fails at lint: fix the 12 errcheck/SA4006 findings listed above (checked type assertions `c, ok := ...; if !ok { t.Fatal }`, drop dead `want` assignment at property_test.go:172). These are defects in the test files, not the implementation.
2. Nothing but invariants_test.go is committed. Commit the implementation, the tests and decisions.md so the integrity gate and merge operate on real commits. Red tests should be committed in a red commit first (D-91) so test_integrity can verify they stayed unchanged.
3. Flakiness risk: TestNFR_09_ClearUnder50msWith10000Orders failed once in 3 runs of `make cover` (-race, 12-core box shared with other lanes; median over 5 runs was >= 50 ms). Passes in isolation at ~8 ms/op. Consider a CPU-quiet guard or a looser race-mode bound; test-author call.
4. Provisional decisions D-L5-01..07 need orchestrator confirmation (notably D-L5-07 int64 price range limit and D-L5-02).
