# L4-escrow verification report (round 2)

Verdict: FAIL (one blocking process issue; every technical gate passes on the working tree).

## Gates (run against the working tree)
- make ci: exit 0 (lint, vet, staticcheck, race tests, coverage: domain/escrow 96.3%, selftests, forge).
- STAGE=L4-escrow make trace: OK, 9 of 9 IDs covered.
- test_integrity.sh de910cc HEAD: OK. The two round-1 test defects (D-L4-07, D-L4-08) were corrected in `red-fix: L4-escrow round 1` (de910cc). Working-tree test files tracked in git are unmodified against HEAD.
- make mutation on ./internal/domain/escrow (workers 2, timeout coefficient 20): killed 41, lived 0, not covered 0, efficacy 100%.
- Frozen packages: `git diff main --stat` for internal/domain/shared, events, ports, internal/app, contracts/src/interfaces is empty.
- Round-1 minor issue (double rounding in AccrueFee) is fixed: feeRoundedUpOnce does one exact ceiling division (D-L4-05).

## Requirement review (code read)
FR-COM-01, FR-ESC-01..04, FR-COM-10, D-17, D-54, D-55, D-57, D-60 implemented as in round 1; no time.Now, rand or floats in non-test code; fee and required escrow round per D-13; sentinels are shared.Err*.

## Issues
1. BLOCKING: the lane implementation and most tests are still uncommitted. `git log main..HEAD` holds only the `red-fix` commit. Untracked: all of internal/adapters/simledger/*.go (non-test), internal/domain/escrow/{api,fees,instruction,ledger,reconcile}.go, ~12 test files, testdata, scripts/gates/stage_ids/L4-escrow.txt, docs/decisions.md and escrow/account.go modifications. The committed HEAD does not compile its own tests, a merge of the branch would lose the lane, and test_integrity cannot cover untracked red tests. Commit tests (red) and implementation, then re-run test_integrity over the red commit and the new HEAD.
2. Environment note: the shell exports GOROOT=go1.22.2; gremlins needs GOROOT=$HOME/.gvm/gos/go1.24.6 GOTOOLCHAIN=local (make sets this; direct script runs do not).
