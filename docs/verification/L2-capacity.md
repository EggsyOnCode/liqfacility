# Verification: lane L2-capacity (M2 Capacity context, domain), round 2

Verifier: independent. Result: **PASS** (no blocking issues; four non-blocking items for owners).

## State verified

Branch `lane/L2-capacity`, HEAD `1ab120e` ("verifier fixes round 1") on top of red commits `3014792` (invariants_test.go) and `4a11ac7` (post, reserve, lifecycle, property, NFR-09 tests, helpers). Working tree clean before this report. Round 1 blockers (lint errcheck in tests, uncommitted work) are resolved: all work is committed.

## Gate results

| Check | Result |
|---|---|
| `make ci` (PATH incl. main checkout `.tools/bin`, go1.24.6) | **OK**, exit 0: fmt, vet, golangci-lint, staticcheck, `go test -race ./...`, coverage (capacity 98.2%), arch, trace, nofloat, gates selftest, forge fmt/test. |
| `STAGE=L2-capacity make trace` | OK, 12 of 12 IDs covered (FR-COM-02..09, NFR-09, I1, I2, I4). |
| `test_integrity.sh 4a11ac7 HEAD` | OK: no test file changed after the last red commit. (Against `3014792` it reports the six files added by red commit `4a11ac7` itself, which is expected: they are authored in a red commit.) |
| `scripts/gates/mutation.sh ./internal/domain/capacity` (workers 2, test-cpu 2, timeout coeff 20; GOROOT/GOTOOLCHAIN as in Makefile) | Killed 83, Lived 0, Not covered 7, Timed out 0. Efficacy **100%** (>= 80%), mutator coverage 92.22%. `make mutation` on all of `./internal/domain`: killed 220, lived 0, not covered 21, efficacy 100%. |
| Frozen packages vs main | `git diff main --stat` touches nothing in `internal/domain/shared`, `events`, `ports`, `internal/app`, `contracts/src/interfaces`. Only capacity package, `docs/decisions.md` (D-L2-01..07), `docs/srs.md` (one annotation in 5.2), `scripts/gates/stage_ids/L2-capacity.txt`. |
| NFR-09 | `TestNFR_09_ReserveP99Under5msWith10000Commitments`: p99 = 14.9 us over 2000 samples (bound 5 ms); aged-book test p99 = 40.5 us; benchmark `BenchmarkNFR_09_Reserve` present. Bound asserted from a measured percentile. |

## Requirement review (code read)

- D-15: one Book per asset; windows are commitment attributes; Expired, Exhausted and Cancelled commitments pruned from `all`, `order`, indexes; IDs not reusable (`ErrConflict`). Price-priority list sorted by (discount, posting seq).
- FR-COM-02/03 validation (qty > 0, discount range, max window, lead time, positive Locked -> `ErrInsufficientEscrow`, duplicate ID). FR-COM-04 / I2: Cancel only Posted and before start, else `ErrWindowBinding`. FR-COM-05: new posts join price priority.
- FR-COM-06 / I1 / I4: allocation by (discount, seq), splits, Active and in-window only, big.Int free accounting, CapacityReserved with slices and average, CapacityExhausted on shortfall.
- FR-COM-07 / D-59 / D-63: TTL release ordered by (expiresAt, seq); Settling ignores TTL; Pin Held -> Settling with `debt_capped` remainder; release reason matrix enforced; Consume needs Settling and exact quantity.
- FR-COM-08 / D-54 / D-60: CommitmentExhausted on last unit and prune; CommitmentExpired once ended and no Held/Settling slice; `window_ended` reason after end.
- FR-COM-09: Curve groups free, reservable capacity by discount with cumulative quantity, non-mutating.
- D-17: Activate computes fee RoundUp, idempotent, posting order.
- Determinism: `all`/`order` are slices (no map iteration order leaks; maps used only as prune sets), per-book counters for IDs, no wall clock. Failed calls leave the book untouched.

## Issues (all non-blocking)

1. **Owner decision needed (D-L2-01/D-L2-05):** weighted average discount is rounded DOWN, while D-13 floors the price (opposite direction) and SRS says "facility's favour". Ambiguous; must be settled before M6 consumes `AverageDiscount`. One-line flip in `Book.reservedEvent` plus the pinning test.
2. **Owner decision needed (D-L2-06):** Tick expires a never-activated Posted commitment with `CommitmentExpired`, outside the SRS 5.2 table (annotated). Needed so escrow unlocks.
3. D-L2-07 clarifies D-60 (Settling slices also block expiry); consider folding into D-60 text.
4. Hygiene: five stale rapid `.fail` files are committed under `internal/domain/capacity/testdata/rapid/` (from the red phase); they are replayed on every run and pass, but can be deleted. Seven mutants are "not covered" (`commitment.go:34,38`, `lifecycle.go:139`): validation boundary conditions on multi-line switch cases; efficacy unaffected, but boundary tests there would be cheap.
5. Environment: worktree has no `.tools`; `make ci` and mutation need main's `.tools/bin` on PATH.
