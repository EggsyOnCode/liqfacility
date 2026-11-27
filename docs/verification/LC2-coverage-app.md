# Verification: LC2-coverage-app (round 1) - FAIL

Verifier: independent. Base commit under test: e36e599. Red commit: 63bc629.

## Checks
- git status --porcelain: clean before the report.
- make ci (GOROOT=go1.24.6): FAIL. vet, golangci-lint and staticcheck pass; `go test -race ./...` fails in cmd/liqfacility:
  - TestNFR_11_ComposeWiresTheServicesFromConfig: `Tick: simvenue: PublishCoverage unimplemented` (compose_test.go:136)
  - TestNFR_10_BusinessSeriesAreFedFromTheCompositionRoot: `simvenue: PublishCoverage unimplemented` (telemetry_test.go:82)
  Cause: the scheduler Tick now publishes coverage through VenueGateway.PublishCoverage, and internal/adapters/simvenue (the venue
  composed by cmd/liqfacility) still returns errCoverageUnimplemented (simvenue.go:159-164). The lane's change turned previously
  green tests red; the lane did not wire or stub the simulated venue, and an unpublished-coverage error aborts the whole Tick.
  All other packages pass.
- STAGE=LC2-coverage-app make trace: OK, 3 of 3 IDs covered.
- scripts/gates/test_integrity.sh 63bc629 HEAD: OK (only contracts/test/*.t.sol additions from LC3 merge, allowed).
- make cover: OK; domain/app >= 90% (scheduler 90.3%, auction 92.2%, escrow 93.0%, coverage domain 98.2%, others higher).
- Frozen surfaces vs stage6/coverage (domain/shared, domain/events, ports, contracts/src/interfaces, domain/coverage): no diff.
- `git diff stage6/coverage | grep nolint`: none.
- make mutation: not run; the lane adds no domain package (internal/domain/coverage belongs to LC1, unchanged here).
- Solidity: not applicable to this lane.
- Code reading (scheduler/coverage.go): triggers keyed transition/interval/event and persisted, interval instant is a multiple since epoch,
  stale price and position-read failure skip with a counter and record no key, expiry clamps to target window end. No defect found there;
  not exercised end to end because of the failure above.

## Defects
1. make ci red: cmd/liqfacility compose tests fail because simvenue.PublishCoverage is unimplemented (see above). Fix is in production
   code (implement or accept coverage in simvenue, or make the composition root tolerate it) with no change to the existing tests.

## Test defects (red-authored)
None found. The failing tests are pre-existing (not red-authored by this lane) and correct.
