# liqfacility: rules for every agent

Committed Liquidation Capacity Facility for tokenized stocks. Go hexagonal service + Foundry contracts + backtest.

## Sources of truth (read these, never the PDF once docs/srs.md exists)
- `docs/srs.md`: the SRS with all amendments tagged `[AMENDED D-xx]`.
- `docs/decisions.md`: decisions D-01..D-43 and any `PROVISIONAL D-xx` added during the run.
- `docs/plan.md`: stages, lanes, gates.

## Toolchain
- Go 1.24.6 via gvm. Prefix Go commands with `export PATH=$HOME/.gvm/gos/go1.24.6/bin:$PATH;` or use `make` targets (the Makefile pins it).
- Foundry is installed at `~/.foundry/bin` (forge, anvil, cast). solc at `~/.local/bin/solc`.
- Module: `github.com/EggsyOnCode/liqfacility`.

## Hard rules
1. **Remote: private `origin` only.** The one remote is `origin` (github.com/EggsyOnCode/liqfacility, private). Push or use `gh` only when the user asks in this session, only to `origin`, and never change the repo's visibility, add another remote, or force-push. Lane work stays on local branches; only `main` is pushed, after the user's review. No curl/wget. The only network use allowed: Go module downloads through the default proxy + sum.golang.org, `forge install` of the pinned libraries below, and `anvil --fork-url https://mainnet.base.org` for the Stage 4 state dump. Also (D-99, user-approved): running `python3 scripts/fetch_benchmark.py`, which calls the Alpaca data API, Hyperliquid info, Kraken public and Jupiter lite-api; the script loads `.env` itself. Agents never open, print or copy `.env`.
2. **Never read `.env`** (it holds API keys). Use the committed data in `testdata/`.
3. **Dependency allowlist** (exact pinned versions, released at least weeks ago; never `@latest` in go.mod):
   - Go: `gopkg.in/yaml.v3`, `pgregory.net/rapid`, `golang.org/x/tools` (go/packages only), `github.com/prometheus/client_golang`, `go.opentelemetry.io/otel` (+ its stdout exporter and sdk), `github.com/ethereum/go-ethereum`.
   - Go tools (installed with `go install <mod>@<exact-version>` into GOBIN, not added to go.mod): `github.com/golangci/golangci-lint/cmd/golangci-lint`, `github.com/go-gremlins/gremlins/cmd/gremlins`, `github.com/ethereum/go-ethereum/cmd/abigen`, `honnef.co/go/tools/cmd/staticcheck`.
   - Solidity (`forge install --no-git` or submodule at a tagged commit): `foundry-rs/forge-std`, `morpho-org/morpho-blue`, `morpho-org/pre-liquidation`.
   - Anything else: do NOT add it. Append a request to `docs/decisions.md` and work around it.
   - Never set GONOSUMDB, GONOSUMCHECK, GOINSECURE, GOPRIVATE, or GOFLAGS=-mod=mod; never use `replace` directives pointing outside the repo.
4. **Domain purity.** `internal/domain/...` imports only the standard library and `domain/shared`, `domain/events`. No `float64` in domain or app. No `time.Now()` outside `adapters/clock`.
5. **TDD roles.** Test authors write only `*_test.go` (and testdata); implementers never modify `*_test.go` files written by the test author. Test names start with the requirement ID: `TestFR_COM_06_...`, `TestNFR_09_...`, `TestI5_...`, `TestD23_...`.
6. **Ambiguity.** If the spec is unclear and the choice is reversible and local, append `PROVISIONAL D-xx: <question> -> <chosen conservative option> (lane, reason)` to `docs/decisions.md` and continue. If it would change a frozen interface (`internal/domain/shared`, `internal/domain/events`, `internal/ports`, `contracts/src/interfaces`) or an invariant I1-I9, stop that piece of work and record `BLOCKED D-xx` instead.
7. **Commits.** Commit only on your own branch/worktree; message starts with the requirement IDs (e.g. `FR-COM-06: ...`). No `Co-Authored-By` trailer. Never commit a red suite except the test author's explicit `red:` commit.
8. **Gates.** `make ci` must pass before any merge. Do not weaken a gate, lower a threshold, add `//nolint`, skip tests, or delete failing tests to get green; record it as BLOCKED instead.
9. **Honest reporting.** Report what actually ran and its real output. A skipped or failed check is reported as such.
