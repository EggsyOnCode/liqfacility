# Verification: lane L1-schedule (M1 market schedule)

Verifier: independent. Verified commit: bff376e (red 63917fb). Result: FAIL (third verification, run on HEAD bff376e).

## Gates

| Check | Result |
|---|---|
| `make ci` | FAIL at `test`: 3 tests fail (below). Everything before `test` (fmt-check, vet, lint, staticcheck) passes with the main checkout's `.tools` symlinked in (removed afterwards) |
| `STAGE=L1-schedule make trace` | OK, 6 of 6 IDs covered |
| `scripts/gates/test_integrity.sh 63917fb HEAD` | FAIL: `filecalendar/trailing_doc_test.go` and `schedule/validity_extra_test.go` were added by the implementer in bff376e. The gate flags any test file touched after the red commit. They are additive and no red test was edited, but the process rule (tests only in red commits) is violated |
| Frozen packages vs main (`git diff main --stat`) | unchanged (shared, events, ports, app, contracts/src/interfaces) |
| `make mutation` | aborts: "failed to gather coverage", because the schedule package test run fails. Efficacy is not measurable on the committed tree. The earlier verifier measured 100% (60 killed, 0 lived, 11 not covered) on a scratch copy with the test bound patched; bff376e adds tests aimed at the not-covered mutants but this was not re-measured |
| Dependencies | only gopkg.in/yaml.v3 (allowlisted) |

## Failing tests (unchanged since the first verification)

1. `TestD11_WindowsAreAdjacentWithoutOverlapOrGap` (transitions_test.go:87) demands more than 1000 transitions in 2026 and gets 861. The arithmetic is consistent with D-07/D-08/D-L1a (3 per trading day, 2 per resumption day). The test bound is wrong.
2. `TestD51_HaltsBetweenSemantics/starts_after_to` (replayhalts_test.go:202). The RFC3339 row drops the nanosecond, so it is identical to the "starts exactly at to" row. Test defect.
3. `TestFR_MKT_05_ScheduleCatchUpSeesHaltBetweenTicks` (replayhalts_test.go:283). Under D-51 (resumption at or before `from` excluded), a halt that resumed at 15:10 is invisible to the window (15:20, 15:40], so the Reopening to Open transition at 15:25 is never emitted. This is a design gap: D-51 needs widening, or the M6 scheduler must persist last phase/validUntil (D-52). Owner decision needed. FR-MKT-05 exactly-once emission is not shown end to end until then.

The implementer recorded all three as BLOCKED D-L1d and made no production change. That is acceptable for 1 and 2 only if a test author issues a corrected red commit. None exists.

## Requirement review (code and tests read, previous round, code unchanged except a 4-line trailing-document check)

- FR-MKT-01, D-07, D-08: Open in session; Reopening for the auction duration clipped at the close; 20:00 resumption per D-L1a; Closed overnight. OK.
- FR-MKT-02, D-05, D-10: YAML versioned and strict (KnownFields, duplicate, weekend, out-of-year, bad time, now trailing document), 2025-2027 with early closes; dates match the published NYSE schedule. `Session` returns ErrNotFound outside loaded years. OK.
- FR-MKT-03, D-09: halts unioned, override the schedule, clipped at close. OK.
- FR-MKT-04: events at 09:30, in-session halt resumption and weekend resumption; none off-session. OK.
- FR-MKT-05, D-11: pure `Transitions` over (from, to], adjacency tested; deterministic event IDs. Catch-up gap in failing test 3.
- FR-MKT-06, D-06: injected `*time.Location`, no clock, rand, env or float. OK.
- D-13 rounding: not applicable (no value arithmetic). Error sentinels ErrInvalidValue and ErrNotFound used correctly.

## Open issues (actionable)

1. Test author: new red commit fixing bound 1000 to at most 800 and the `starts_after_to` row (start at least 1s after `to`).
2. Owner: decide D-51 widening vs scheduler persistence (failing test 3), and rewrite or retire that test accordingly.
3. Test integrity: the two post-red test files need to be moved into a red commit by the test author, or the gate exception recorded.
4. Owner: ratify PROVISIONAL D-L1a, D-L1b, D-L1c (the 24h re-evaluation interval is invented), D-L1e.
5. After 1 to 3, re-run `make ci` and `make mutation` (efficacy at least 80%) on the unmodified tree.

## Verdict

pass = false.
