# L10-api verification (round 2, re-run on HEAD 063d862; no red-fix landed, results identical to round 1)

Verdict: FAIL. The implementation is sound; `make ci` is red only because of defects in red-authored tests (already recorded by the implementer as D-L10-04). Needs a `red-fix:` commit by the test author.

Environment note: the shell exports GOROOT=go1.22.2; verification used GOROOT=$HOME/.gvm/gos/go1.24.6 GOTOOLCHAIN=local.

## Gates (committed HEAD fce9857, git status clean)
- make ci: FAIL at `lint` (34 errcheck findings, all in test files: fr_api_01_test.go 22, fr_api_03_test.go 2, fr_api_04_test.go 9, helpers_test.go 1). Remaining steps run by hand: staticcheck FAIL (ST1018 nfr_08_test.go:71, literal U+202E); go test -race: all packages ok except adapters/http (3 failing tests, below); coverage gate OK; archtest OK; nofloat OK.
- STAGE=L10-api make trace: OK, 7 of 7 IDs covered.
- test_integrity 9999ca9..HEAD: OK, no test file modified.
- Frozen packages (domain/shared, domain/events, ports, app interfaces, contracts/src/interfaces): git diff main --stat shows no change.
- Mutation: skipped, lane has no internal/domain code (adapters only).
- Dependencies: go.mod adds only prometheus client_golang, otel (+ sdk, stdout exporter, trace) and their transitive deps; within allowlist, pinned.

## Failing tests (all test defects, confirmed against Go net/http client behaviour)
1. TestFR_API_03_MalformedIdempotencyKeyRejected: header values "new\nline" and "tab\t" are rejected or trimmed by the Go client before reaching the server.
2. TestNFR_07_ConstantTimeishAuthDoesNotAcceptPrefixes: keys with leading/trailing space are trimmed by the client, so the server sees the exact secret.
3. TestNFR_10_HTTPLatencyHistogramByRouteNotRawPath: regex `\{[^}]*\}` cannot match a label containing `{id}`.
Plus lint/staticcheck defects in test files listed above.

## Spec review (implementation)
- StatusFor table matches FR-API-01 (409/409/422/404/409/409/503/400, errors.Is on wrapped errors, 500 otherwise); client message is sentinel text only.
- Auth: sha256 hashed keys from config, constant-time compare over all keys, kind and principal enforced (NFR-07, FR-API-04); only /healthz unauthenticated.
- Idempotency: per principal+method+path+key slot, fingerprint mismatch gives 422, concurrent duplicate waits for owner, 2xx replayed without a second service call; command key namespaced (D-L10-03).
- No JSON floats on the wire; float64 only for Prometheus values and duration_ms log field.
- CLI: backtest/bench go through injected Runner, nil gives ErrNotWired.
- Decisions D-L10-01..04 recorded.

## Required to pass
Test author `red-fix:` commit: fix the three tests, replace unchecked type assertions and `res.Body.Close`, use "‮" escape. Then re-run make ci.
