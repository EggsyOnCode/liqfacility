# L11-scenarios verification

Result: FAIL (process: no red commit, test_integrity unverifiable)

Verified on committed HEAD cf25a95 (git status --porcelain clean; `git merge main` already up to date).

## Passed
- `make ci`: exit 0 (fmt, vet, lint, staticcheck, race tests incl. internal/scenario, arch, nofloat, trace, forge 153 tests).
- `go test -count=1 -race ./internal/scenario/`: all pass: TestScenario_01..07, TestScenario_Golden_Reports (7 goldens),
  TestNFR_02_ScenarioReportsAreByteIdentical (7 scenarios, run twice), TestNFR_02_RunDoesNotMutateTheScenario,
  TestNFR_02_ReportJSONIsCanonical, TestFR_BT_02_* loader/shape/real-calendar-date tests.
- `STAGE=L11-scenarios make trace`: 2 of 2 IDs covered (FR-BT-02, NFR-02).
- Frozen packages (internal/domain/shared, internal/domain/events, internal/ports, internal/app, contracts/src/interfaces):
  `git diff main --stat` shows no change.
- Dependencies in go.mod (prometheus client_golang, otel + stdout exporter + sdk) are on the CLAUDE.md allowlist.
- Mutation: skipped, the lane changes no internal/domain code.
- Requirement review: the seven scenario tests assert srs 9.4 outcomes explicitly (not only goldens): quiet weekend (no
  liquidations, commitments expire, fees accrue 10 each), moderate shock (3 requests filled from commitments at 89.24, queue
  empty), severe shock (commitment exhaustion, split s4/c1, queue 2 until Sunday 20:00 NY auction, I8 uniform price),
  thin auction (partial Sunday clear, Monday open clear, residual LiquidationReturnedToVenue), cures (queued and in-auction
  cures, withdraw, order preserved, 409 on cure of filled), halt (halt_resumption trigger, same path), stale price (no fills,
  TTL release, requeue at head in order). Driver boots through shared boot.Compose (same code as cmd/liqfacility),
  uses httptest with API keys and Idempotency-Keys (replay checked).

## Issues
1. No red commit exists. Branch history is only 21ef012 (prior fail report) and cf25a95, one commit holding tests, driver,
   HTTP adapter, goldens and decisions together. test_integrity.sh cannot be run between a red commit and HEAD, so the
   test-integrity gate has no evidence. The previous report asked for separate red/implementation commits; not done.
2. docs/decisions.md D-L11-05 (BLOCKED, unused `refs` in helpers_test.go) is stale: `func refs` is gone from HEAD, so a
   red-authored test file was edited after the fact with no red-fix commit to show it. Remove or resolve the entry and
   record the test change in a red-fix commit.
3. internal/adapters/http (13 production files) has no unit tests of its own; coverage rests on the scenario tests only.
   Not a gate failure, noted for follow-up.
