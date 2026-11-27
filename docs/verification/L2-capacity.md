# Verification: lane L2-capacity (M2 Capacity context, domain)

Verifier: independent. Result: **FAIL** (two blocking issues, both process/gate level; the domain behaviour itself checks out).

## State verified

Branch `lane/L2-capacity`, HEAD `3014792` (the only commit on top of main: the red commit adding `invariants_test.go`).
The implementation and almost all tests are **uncommitted** in the worktree (modified `book.go`, `docs/decisions.md`; untracked `api.go commitment.go lifecycle.go reserve.go views.go`, `helpers_test.go lifecycle_test.go nfr09_test.go post_test.go property_test.go reserve_test.go`, `testdata/`, `scripts/gates/stage_ids/L2-capacity.txt`). I verified the working tree as it stood. Nothing but this report was committed by me.

## Gate results

| Check | Result |
|---|---|
| `make ci` | **FAIL** at `lint`: 29 errcheck findings (check-type-assertions) in test files: `lifecycle_test.go` 18, `post_test.go` 6, `reserve_test.go` 5. With `make -k`, every other step passes: fmt-check, vet, staticcheck, `go test -race ./...`, coverage (capacity 98.2%), arch, trace (stage0), nofloat, gates-selftest, forge fmt/test. Production code has no findings. Recorded by the implementer as BLOCKED D-L2-05 (not fixed because tests are frozen). |
| `STAGE=L2-capacity make trace` | OK, 12 of 12 IDs covered (FR-COM-02..09, NFR-09, I1, I2, I4). |
| `test_integrity.sh 3014792 HEAD` | OK, but vacuous: HEAD is the red commit. `git diff 3014792 -- '*_test.go'` is empty, so `invariants_test.go` is unchanged in the working tree. All other test files were never committed in a red commit, so the gate cannot attest that they were not shaped to the implementation. |
| `make mutation` on `./internal/domain/capacity` (workers 2, test-cpu 2, timeout coefficient 20) | Killed 83, Lived 0, Not covered 7, Timed out 0. Efficacy 100.00% (>= 80%), mutator coverage 92.22%. (Run with GOROOT/GOTOOLCHAIN set as the Makefile does; the first attempt without them failed to gather coverage, a tooling issue only.) |
| Frozen packages vs main (`git diff main --stat`) | Clean: only `book.go`, `invariants_test.go` (capacity) and `docs/decisions.md` differ. `internal/domain/shared`, `events`, `ports`, `internal/app` interfaces and `contracts/src/interfaces` untouched. |
| NFR-09 | `TestNFR_09_ReserveP99Under5msWith10000Commitments`: p99 = 15 us over 2000 samples (bound 5 ms); aged-book test p99 = 14 us; `BenchmarkNFR_09_Reserve` 2174 ns/op. Test asserts the bound with a measured percentile. |
| `go test -count=3` | Stable. |

## Requirement review (code read, not just tests)

- D-15: one Book per asset, window is a commitment attribute; Expired, Exhausted and Cancelled commitments pruned from `all`, `order`, `byID` and slice indexes; IDs never reusable after pruning (`used`, `ErrConflict`). Price-priority slice kept sorted by (discount, posting seq): Reserve is a short walk.
- FR-COM-02/03: validation of quantity > 0, discount 1..5000, window <= MaxWindow, lead time, positive Locked (`ErrInsufficientEscrow`), duplicate ID (`ErrConflict`). Book takes Locked as input only, as scoped. Note `Start().After(now)` is also required, so lead time 0 still forbids a window already started.
- FR-COM-04 / I2: Cancel only in Posted and before start, else `ErrWindowBinding`; Reduce after start `ErrWindowBinding`, before start `ErrInvalidTransition` (D-L2-03, provisional, reasonable).
- FR-COM-05: a new Post joins price priority.
- FR-COM-06 / I4 / I1: allocation by (discount, seq), split across commitments, only Active and before window end, `free` accounting with big.Int, no over-reservation; CapacityReserved carries slices and weighted average; CapacityExhausted when short (no slices, no Reserved event when nothing available).
- FR-COM-07 / D-59 / D-63: TTL release in (ExpiresAt, seq) order; Settling ignores TTL; Pin Held -> Settling, partial pin releases rest with `debt_capped`; Release reason/state matrix enforced (Held: cured, cancelled, fill_refused; Settling: settlement_failed); Consume requires Settling and exact quantity.
- FR-COM-08 / D-54 / D-60: Exhausted raised on last unit consumed and commitment pruned; Expired raised once window ended and no Held or Settling slice remains (from Tick, Release or Consume); releases at or after window end get `window_ended`; ExpiredQuantity = total - consumed.
- FR-COM-09: Curve groups Active, in-window, free > 0 by discount ascending with cumulative quantities, non-mutating.
- D-17: Activate uses fee bp x qty x ref, `RoundUp` to micro-dollar, idempotent, in posting order.
- Determinism: no wall clock; IDs from per-book counters; map iteration only where result is order-independent (prune set, Clone). Event IDs `<asset>#e<n>`. Failed calls leave the book untouched (checks precede mutation; Activate computes all fees before mutating).
- Rounding (D-13): fee rounds up; average discount rounds down (see issue 3).

## Issues (actionable)

1. **BLOCKING: `make ci` fails (lint).** 29 unchecked type assertions in `lifecycle_test.go`, `post_test.go`, `reserve_test.go` (e.g. `evs[0].(events.CapacityReserved)`). Fix: a test-author red-style commit introducing a comma-ok helper (e.g. `as[T](t, evs, i)` in `helpers_test.go`) and rewriting the call sites; then re-run `make ci`. The lint gate must not be weakened.
2. **BLOCKING: nothing but the first red commit is committed.** Implementation, `api.go`, six test files, testdata, the stage id file and the decision entries are untracked/uncommitted. Required: commit the remaining tests as red commit(s) (author role) and the implementation as green commit(s) (implementer role) so `scripts/gates/test_integrity.sh <last-red> HEAD` is meaningful for all test files, not just `invariants_test.go`. (Fixing issue 1 changes test files, so the integrity baseline must be the commit that contains the final tests.) Do not leave `docs/decisions.md` changes uncommitted.
3. Non-blocking, needs owner confirmation: PROVISIONAL D-L2-01 rounds the weighted average discount **down** with the justification that a lower discount is cheaper for the liquidated position. D-13 says DiscountedPrice rounds down (a lower price, hence a higher discount) so the two readings of "facility's favour" point in opposite directions. The choice is local to `reservedEvent` and pinned by a test; the decisions owner should confirm or flip it before M6 consumes `AverageDiscount`.
4. Non-blocking: Tick expires a Posted commitment that was never activated (window ended) with `CommitmentExpired`, which is outside the SRS 5.2 state machine (Posted -> Active or Cancelled only). Documented in D-L2-04 and sensible for unlocking escrow, but the SRS state table should be amended or the decision confirmed.
5. Non-blocking: D-60 text says `CommitmentExpired` waits for "none of its slices is Held"; the code also waits for Settling slices (consistent with "lets Settling slices resolve"). Worth a one-line clarification in the decision.
6. Environment note: `make ci` needs `.tools/bin` (golangci-lint, staticcheck, gremlins), which exists only in the main checkout; the worktree has no `.tools`. I ran with main's `.tools/bin` appended to PATH. Not a lane defect.

pass = false until issues 1 and 2 are resolved; no domain-logic defects were found.
