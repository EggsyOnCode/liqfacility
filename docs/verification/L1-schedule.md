# Verification: lane L1-schedule (M1 market schedule), round 4

Verifier: independent. Verified state: HEAD a71d601 plus the UNCOMMITTED working tree (test-author red-fix per D-L1g: 6 modified files, 1 new test file). Result: PASS on the working tree, conditional on those changes being committed (see issues).

## Gates

| Check | Result |
|---|---|
| `make ci` (working tree) | OK, rc=0. fmt, vet, lint, staticcheck, `go test -race ./...`, coverage (schedule 96.6%), arch, trace, nofloat, gates selftest, forge fmt/test all pass. The 3 tests that failed in round 3 now pass |
| `STAGE=L1-schedule make trace` | OK, 6 of 6 IDs covered |
| `scripts/gates/test_integrity.sh 63917fb HEAD` | OK on committed HEAD (D-91: added test files `filecalendar/trailing_doc_test.go`, `schedule/validity_extra_test.go` are allowed and listed). NOTE: the gate compares commits; the uncommitted edits to red-authored `transitions_test.go`, `replayhalts_test.go` and `validity_extra_test.go` are not yet seen by it and will fail it unless committed as a `red-fix:` commit by the test author |
| Frozen packages vs main (`git diff main --stat`) | unchanged (shared, events, ports, app, contracts/src/interfaces) |
| `make mutation` (workers 2, test-cpu 2, timeout coeff 20, whole ./internal/domain) | 417 killed, 0 lived, 33 not covered, 0 timed out; efficacy 100.00%. Schedule package: 64 killed, 0 lived, 6 not covered (timeline.go:16 constant arithmetic, timeline.go:84-86 suppressed-window branch) |
| Dependencies | only gopkg.in/yaml.v3 (allowlisted) |
| Purity | no time.Now, rand, env or float in schedule, filecalendar, halts |

## Requirement review

- FR-MKT-01, D-07, D-08: Open in session, Reopening for the auction duration clipped at close, 20:00 NY resumption, Closed otherwise. OK.
- FR-MKT-02, D-05, D-10: strict versioned YAML (unknown keys, duplicates, weekend, out-of-year, bad time, trailing document rejected); 2025-2027 holidays and 13:00 early closes match the published NYSE schedules (observed-day holidays included). ErrNotFound outside loaded years. OK.
- FR-MKT-03, D-09: halts override schedule, union, clipped at close. OK.
- FR-MKT-04: reopening events at open, in-session halt resumption, weekend resumption; none off-session. OK.
- FR-MKT-05, D-11, D-90: pure `Transitions` over (from, to], adjacency tested (exactly 861 transitions in 2026, arithmetic checked: 250*3 + 54*2 + 3), deterministic event IDs, halt look-back documented and covered by `halt_lookback_test.go`; the catch-up test now follows D-90 and passes. OK.
- FR-MKT-06, D-06, D-51: injected `*time.Location`, no clock; replayhalts `HaltsBetween` semantics (start <= to, resumption > from) as D-51. OK.
- D-67(c): transition Trigger set only for Reopening; ordering is the scheduler's (M6). OK.
- D-13 rounding: not applicable (no value arithmetic). Sentinels ErrInvalidValue and ErrNotFound wrapped correctly.
- D-L1g replaces the invented 24h interval with the 8 day lookahead horizon: no invented value remains.

## Issues (actionable)

1. Process: the red-fix is uncommitted. Commit it (tests as a test-author `red-fix:` commit, production change in timeline.go and the market.go comment and decisions.md separately) and re-run test_integrity against the new red-fix commit. Mixed test and production edits in one change by the same author should be split.
2. Minor, test comment: `transitions_test.go` comment says "251*3 + 54*2 + 3 = 864" while the asserted value is 861 (should read 250*3).
3. Owner: D-L1a, D-L1b, D-L1c, D-L1g and D-90 remain PROVISIONAL and need ratification.

## Test defects

None remaining in the working tree (the round-3 defects are fixed by the uncommitted red-fix). Only the stale arithmetic comment in issue 2.

## Verdict

pass = true for the working tree, provided issue 1 is done.
