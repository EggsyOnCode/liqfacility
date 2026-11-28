# Verification: LC4-coverage-adapters

Verifier round 1. Result: PASS.

- Worktree clean (git status --porcelain empty) before the report.
- make ci: exit 0 (forge suite 65 passed, 0 failed, 0 skipped in the tail).
- STAGE=LC4-coverage-adapters make trace: OK, 2 of 2 IDs covered (FR-COV-05, FR-COV-07).
- scripts/gates/test_integrity.sh 225e4d6 HEAD: OK, no test file changed between red and green.
- Lane tests (GOROOT go1.24.6): `go test -v -run 'COV|NFR_02_GatewayPublishCoverage'` on evm and simvenue: 28 PASS, 0 skipped (Anvil harness ran).
- Frozen surfaces: git diff stage6/coverage --stat over internal/domain, internal/ports, internal/app, contracts/src/interfaces is empty; the coverage package is untouched. No nolint added.
- Mutation: not run; the lane adds no domain package (adapters only). No Solidity changed, so forge coverage is unchanged from LC3; make ci forge tests green.
- Code review: simvenue CoverageOf is exclusive (`!now.Before(validUntil)` reads 0), fail-safe 0 for no publication; publish rejects out-of-range, invalid asset, validUntil not after now, keeping the old value. evm PublishCoverage checks [0, MaxBP] (ErrInvalidValue), token from the asset table (ErrNotFound), validUntil after chain clock, sends setCoverage with validUntil-1s via the same sender as setPhase (receipt awaited, revert mapping shared). Tests cover on-chain coverageOf before/after expiry, one-second horizon, RefVenue gate flip and close on expiry.

No defects found. testDefects: none.
