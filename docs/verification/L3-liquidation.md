# Verification report: lane L3-liquidation (M3)

Verifier: independent. HEAD 3b7213d (red commits 7447142, 3e4f06e). Result: PASS.

## Gates
- `make ci` (with .tools/bin from the main checkout on PATH; the worktree has no .tools): exit 0. Liquidation coverage 94.6% (gate 90%).
- `STAGE=L3-liquidation make trace`: OK, 20 of 20 IDs covered.
- `scripts/gates/test_integrity.sh 3e4f06e HEAD`: OK. From 7447142 to HEAD it reports invariants_i5_test.go only because that file was added in the second red commit 3e4f06e; no test file changed after its own red commit.
- `scripts/gates/mutation.sh ./internal/domain/liquidation` (workers 2, test-cpu 2, timeout coefficient 20): killed 133, lived 0, timed out 0, not covered 6; efficacy 100% (threshold 80%).
- NFR-09 benchmark (enqueue with 10 000 queued): about 44 us/op, roughly 100x under the 5 ms bound.
- `git diff main --stat`: only docs/decisions.md (adds PROVISIONAL D-70), scripts/gates/stage_ids/L3-liquidation.txt and internal/domain/liquidation. Nothing in shared, events, ports, app or contracts changed.

## Requirement review (code read, not only tests)
- FR-LIQ-01/02/03: NewRequest validates fields, HF < 10 000, rejects Open with ErrMarketOpen, emits LiquidationRequested.
- FR-LIQ-04/06 + D-49: Reserve with partial slices splits a child (parent's sequence, head requeue) and emits Split then Queued.
- FR-LIQ-05/14 + D-27/D-59: staleness check, post-refusal observation must be later, exact integer health check (equality refused, underwater allowed), refusal emits FillRefused then Queued with head and sequence kept.
- D-28: debt-capped legs sized in order with RoundDown and no child.
- FR-LIQ-07/09, I5: queue is a pure total order (slot and shortfall only when the flag is on, then eligibility, sequence, ID); Enqueue/Remove/Drain/Snapshot.
- FR-LIQ-08/12 + D-68: Cure and Cancel allowed from Pending, Reserved, Queued and InAuction only while collecting; Settling and finals give ErrInvalidTransition.
- FR-LIQ-11 + D-67: route() sends any requeue to ReturnedToVenue when the phase is Open.
- FR-LIQ-13 + D-23/D-49/D-61: per-leg attempts, backoff, 1+N attempts, resolve into Filled/Auctioned/requeue/split; DueLegs sorted for determinism.
- D-65: QueueMarkAction is pure.
- Determinism: no wall clock, no float, IDs via IDSource, no map iteration affecting output.

## Issues (none blocking)
1. Minor: requeueWhole after a debt-capped fill keeps the reduced quantity, so the capped-off quantity is not requeued on a settlement failure. This is consistent with D-59 ("the debt is covered") but is worth a test.
2. Minor: refuse() has an unreachable Open branch, because checkDecision rejects Open first.
3. Tooling: the worktree has no .tools/bin, so `make ci` fails at golangci-lint until it is put on PATH (environment, not code).
