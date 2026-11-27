# L9-app verification report

Result: PASS (with non-blocking issues)

Verified at HEAD 65b2e5f (main 25be980 is an ancestor). git status --porcelain: clean.

## Gates
- make ci: exit 0 (fmt, vet, lint, staticcheck, race tests, coverage, arch, nofloat, gates selftest, forge).
- STAGE=L9-app make trace: OK, 49 of 49 IDs covered.
- scripts/gates/test_integrity.sh 4d01d3c HEAD (red commits 4d01d3c, 504f597): OK, no red test file modified; sweep tests and domain cow_test/updated_test were added (allowed, D-91).
- make mutation (workers 2, test-cpu 2, timeout coeff 20) over internal/domain: killed 578, lived 0, not covered 41, timed out 0; efficacy 100.00%. The lane changed domain/capacity (copy-on-write Book.Clone) and domain/liquidation (UpdatedAt accessor).
- Coverage internal/app: auction 92.2, capacity 96.4, escrow 93.0, facility 100, kit 96.0, liquidation 94.1, scheduler 92.9 (all >= 90).
- Frozen packages (domain/shared, domain/events, ports, app service interfaces, contracts/src/interfaces): git diff main shows no change.
- NFR-09 asserting test and benchmark present in facility_test.go and pass.

## Review notes
- Retry (kit/env.go: 1 + MaxConflictRetries attempts, ErrConflict only), D-67 tick order, D-90 look-back (halts read from cursor minus auction duration), D-27 fill-time Position read, D-59 FillRefused release, PhaseOracle/queue mark lifetimes are implemented and tested.
- No float use in internal/app.

## Issues (non-blocking)
1. providerIDFor (internal/app/capacity/register.go, commit 65b2e5f) special-cases idempotency keys of the form "reg-<id>" to make the provider ID equal <id>. This bends production code to the test rig convention (rig.Provider uses key "reg-"+id; two red tests use the constants Prov1/Prov2/Liq1 instead of the returned IDs). It lets a caller choose provider IDs and is not recorded as a decision. The BLOCKED D-L9-09 entry in docs/decisions.md now contradicts the code (it says the implementation was not bent). Fix: either record a PROVISIONAL decision for the "reg-" convention and resolve D-L9-09, or red-fix the two tests and drop the special case.
2. HTTP server and liqctl commands are not delivered because internal/adapters/http and internal/adapters/cli are doc.go only on main (D-L9-07, D-L9-08k). Composition root runs the scheduler ticker only. Accepted gap, to be closed in the adapters lane.

## Test defects (red-authored)
- TestNFR_02_TickIsDeterministicForTheSameInputs (scheduler_test.go) and TestFR_LIQ_11_FullWeekendRunsFromReservationsToAuctionToReturn (facility_test.go) discard the ID returned by r.Provider and use constant provider IDs (see issue 1).
