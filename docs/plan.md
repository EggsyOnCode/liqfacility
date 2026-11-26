# Plan: implement the Committed Liquidation Capacity Facility (full SRS, M0–M10)

## Context
`liq-capacity/` holds the SRS (v2 PDF, 33 pages), a stdlib-only data collector (`scripts/fetch_benchmark.py`, Alpaca + Hyperliquid + Kraken + Jupiter) and its first output (`testdata/weekends/official_prices.csv`). No Go code, no git repo yet. The user has resolved 43 design questions (D-01…D-43 below) and wants the whole SRS built test-first through a staged multi-agent workflow, with human review between stages.

Outcome: a Go hexagonal service (`liqfacility`, `liqctl`), Foundry contracts (RefVenue, FacilityEscrow, PhaseOracle, MorphoClosedMarketAdapter), an offline Base-fork test suite, and a backtest that compares the facility against baselines A, B, C and E on real weekends.

## Decisions (ADRs, mirrored into `docs/decisions.md` and amended into `docs/srs.md`)
| ID | Decision |
|---|---|
| D-01 | Module `github.com/EggsyOnCode/liqfacility`; binaries `liqfacility`, `liqctl`; `git init` this folder. Existing `scripts/`, `testdata/weekends/`, `.gitignore` (.env) kept. |
| D-02 | Go via gvm: `gvm use go1.24.6`; go.mod `go 1.24`. golangci-lint pinned via `go run`/tools. |
| D-03 | GitHub Actions + `Makefile`: gofmt, vet, staticcheck, golangci-lint (forbidigo bans `float64` in domain/app), `go test -race`, 90% coverage on domain+app, archtest, traceability, `forge test`. |
| D-04 | One strict YAML config (`gopkg.in/yaml.v3`, unknown keys error), all SRS tunables declared in M0. |
| D-05 | NYSE calendar YAML, versioned, 2025–2027, holidays + early closes. |
| D-06 | Domain takes injected `*time.Location`; `cmd` imports `time/tzdata`. |
| D-07 | `Reopening` is a real phase: reopening event → event + auction duration. Same in Go and PhaseOracle. |
| D-08 | Overnight (after Sunday Reopening window, before 09:30) is `Closed`; weeknight 20:00 raises nothing. |
| D-09 | Halt ⇒ Closed; in-session resumption ⇒ reopening event, Reopening clipped at close; off-session resumption ⇒ no event. |
| D-10 | `MarketCalendar.Session(day) (open, close, ok, err)`; half days Closed after early close. |
| D-11 | Pure `schedule.Transitions(from, to)`; M6 scheduler persists a cursor for restart exactly-once. |
| D-12 | Value objects wrap immutable `big.Int`; Price>0 (6dp), Quantity≥0 (18dp), Money signed (6dp). Adapters convert external decimals (Chainlink 8, xStocks 8, mock ERC-20 18) with an explicit rounding mode; no implicit conversion anywhere. |
| D-13 | Every lossy op takes explicit `RoundDown`/`RoundUp`; `DiscountedPrice` rounds down. |
| D-14 | LiquidationRequest has **10 states**: Pending, Reserved, Queued, InAuction, Settling, Filled, Auctioned, ReturnedToVenue, Cured, Cancelled(reason: VenueCancelled \| LiquidatedElsewhere). Settling sits between Reserved→Filled and InAuction→Auctioned. New venue `Cancel` command. |
| D-15 | One `CapacityBook` per asset; window is a commitment attribute; repo keyed by asset. Expired / fully consumed commitments pruned from the live set (kept in event history) so NFR-09 holds as the book ages. |
| D-16 | `PostCommitment` reads `PriceFeed.Latest`, checks staleness, stress price = latest×(1+margin); stale ⇒ `ErrStalePrice`. |
| D-17 | Fee recorded at Posted→Active using that tick's reference price; escrow does not cover fees. |
| D-18 | `ports` may import domain aggregates (repos return them); archtest encodes this. |
| D-19 | Liquidators register as `ProviderAccount`s with no commitments; any registered escrow-backed bidder may bid. |
| D-20 | `replayopens` and `replayfeed` move into M6. |
| D-21 | No pre-reservation; flat fee per window. |
| D-22 | `Settlement` owns all money/token movement incl. `Lock/Unlock`; `VenueGateway` owns phase publish, queue marking, position reads, `Notify`; `VenueNotifier` and `VenueGateway.SettleFill` removed. `SettlementInstruction` carries venue ID; evm adapter routes RefVenue → `FacilityEscrow.settleFill`, Morpho → `MorphoClosedMarketAdapter`. |
| D-23 | Fill goes through `Settling`; `Filled` only on receipt. Every fill has an on-chain fill ID; `settleFill` rejects duplicates; adapter checks “already settled?” before retry ⇒ idempotent even with lost receipts. Settling reservations ignore TTL. After N failed retries: release, requeue at head, `SettlementFailed`. |
| D-24 | On-chain `FacilityEscrow` = balance truth; Go `ProviderAccount` = lock ledger. `PostCommitment` calls `Settlement.Lock`, waits for receipt, then domain `Post`; on Post failure the use case unlocks (compensation). FR-ESC-04 reports, never auto-fixes. |
| D-25 | PhaseOracle phase carries `validUntil`; expiry ⇒ Open. RefVenue queue marks (withdrawal blocks) also lapse at expiry. |
| D-26 | Driving `evm` watcher turns `Cured` events / position polls into `Cure` or `Cancel(LiquidatedElsewhere)`; acts only after N confirmations (default 10 on Base). |
| D-27 | Health check at **fill time** with the fill's reference price: fill allowed iff discount < 1 − LTV; submission keeps a sanity check. Underwater (LTV ≥ 1): fill allowed to cap loss, shortfall recorded (D-28). Per-market discount cap; Morpho cap ≤ 1 − LLTV. |
| D-28 | `settleFill` enforces implied price ≥ oracle×(1−maxDiscount). Fills sized so USDC paid ≤ remaining debt; excess-to-borrower path is a safety net, paid in USDC. Shortfall = bad debt socialised to suppliers (Morpho style). |
| D-29 | Fork tests run offline from a committed `anvil --dump-state` at a pinned block; refresh script. |
| D-30 | Mock ERC-20 stock token with optional transfer-allowlist mode (default off); one test covers provider eligibility for restricted tokens. |
| D-31 | Fork Morpho Blue on Base. |
| D-32 | 24/7 feed = Hyperliquid perps, named “perp-reconstructed reference” everywhere; if Chainlink 24/7 values exist for a weekend, report compares both. |
| D-33 | Impact model = empirical curves (Kraken book walk, Jupiter quotes); interpolation **understates** impact (conservative for baselines); sweep 0.5×/1×/2× and report all three. FR-BL-05 amended; CPMM/tick math dropped. |
| D-34 | Baseline B sells at open into underlying-market depth (configurable participation-rate impact). New Baseline E: 24/7 feed + continuous weekend DEX liquidation. |
| D-35 | Stress weekend iff Monday gap OR worst weekend perp drawdown from Friday close crosses threshold (5%, top-up at 3%, labelled); report the triggering criterion. |
| D-36 | Positions from Kamino/xStocks **and Aave V4 Base Equities Hub** totals in `testdata/weekends/positions.yaml`; configurable LTV distribution (default 50% → market max) + sensitivity run; report states today's book is replayed on historical weekends, some predating the markets. |
| D-37 | `docs/srs.md` is the only spec agents read; amendments tagged `[AMENDED D-xx]`. |
| D-38 | Glossary additions; fix §10.2 “auction on-chain” wording; §1.2 notes Morpho borrower opt-in. |
| D-39 | §11 amended: after Stage 0 freeze, M1–M5, Solidity and impact model run in parallel lanes, each with its own exit gate. |
| D-40 | Agents commit on worktree branches (FR IDs in messages, no Claude co-author trailer); nothing merges to `main` or gets tagged until the user reviews the merge diff. |
| D-41 | One Workflow run per stage/wave (≤ ~10 agents), user review between. |
| D-42 | Spec ambiguity ⇒ agent halts its lane and appends to `docs/decisions.md`; lane waits for the user. |
| D-43 | MVP auth: hashed API keys in config per provider/venue. Prometheus + OTel in M6 with stdout exporter. No pgstore. |

## Execution model (the agreed agent graph)
Each lane runs as a **trio** in its own git worktree:
1. **Test author**: reads `docs/srs.md` section + frozen interfaces only; writes failing `TestFR_XXX_NN_*` tests; commits “red”.
2. **Implementer**: makes them pass; may not touch `*_test.go` (gate: diff of test files vs the red commit must be empty).
3. **Verifier**: read-only; runs gates, writes `docs/verification/<lane>.md`; fail ⇒ back to implementer (max 3 loops) ⇒ escalate to user.

Plus a cross-cutting **invariant agent** that writes property tests for I1–I9 (`pgregory.net/rapid`) from the SRS alone, never reading implementation.

**Gates (code, not judgement)**, all in `make ci`:
- `go test -race ./...`, coverage ≥ 90% on `internal/domain`, `internal/app`
- `internal/archtest` (go/packages, encodes §6.3 + D-18)
- `scripts/gates/traceability.sh`: every FR/NFR ID in `docs/srs.md` has a test whose name starts with it (or is listed in an explicit “covered-by-benchmark/CI” allowlist)
- `scripts/gates/test_integrity.sh`: test files unchanged between red and green commits
- mutation testing (`gremlins`) on `internal/domain`, efficacy threshold ≥ 80%
- `forge test` (+ fuzz/invariant for FR-VEN-07), `forge fmt --check`
- golangci-lint incl. forbidigo `float64` in domain/app

## Stages
**Stage 0: freeze (single agent, sequential; user reviews before fan-out)**
- 0a `git init`, `docs/srs.md` (PDF → markdown + all D-xx amendments), `docs/decisions.md`, go.mod, §6.2 layout (+ `adapters/evm/watcher`, `backtest/{runner,baselines,impact,report}`), Makefile, CI, config loader + defaults, `fakeclock`/`systemclock`, archtest, gate scripts, Foundry project skeleton, `.claude` hook blocking test-file edits for implementers.
- 0b Shared kernel by trio (needed by every lane, so not parallel): `domain/shared` value objects (Price, Quantity, Money, BasisPoints, AssetID, CapacityWindow, DiscountedPrice, Sequence, MarketPhase, rounding modes), `domain/shared/errors.go`, `domain/events` (all events incl. SettlementFailed), every `ports` interface (D-10, D-22, D-24, D-26 shapes), Solidity interfaces (`IFacilityEscrow`, `IPhaseOracle`, `IRefVenue`, `IMorphoClosedMarketAdapter`) with fill-ID + validUntil semantics.
- Exit: `make ci` green; user signs off the frozen interfaces. Interface change after this = D-42 escalation.

**Stage 1: parallel lanes (three workflow waves)**
- Wave 1a: L1 schedule (M1: FR-MKT-01..06, D-07..11) · L2 capacity (M2: FR-COM-01..09, D-15, I1/I2/I4) · L3 liquidation (M3: FR-LIQ-01..11, D-14, D-27 domain part, I5) · invariant agent for I1, I2, I4, I5.
- Wave 1b: L4 escrow (M4: FR-ESC-01..04, FR-COM-10, simledger with Lock/Unlock + fill-ID idempotency, I3/I7) · L5 auction (M5: FR-AUC-01..08, I8/I9, NFR-09 `Clear` benchmark) · invariant agent for I3, I7, I8, I9.
- Wave 1c: L6 contracts (M8 Solidity: RefVenue share accounting, PhaseOracle validUntil, FacilityEscrow fill IDs + floor check, queue-mark lapse, MockStockToken allowlist mode, ReplayPriceOracle; FR-VEN-01..07, D-23/25/28/30) · L7 impact + data (empirical curve model with understating interpolation and 0.5/1/2× sweep, `filedepth` adapter, weekend/perp loaders, stress classifier D-35, positions.yaml schema D-36).
- Each lane merges to `main` only after user review of its diff.

**Stage 2: integration M6 (sequential)**
- Scenario author first: golden scenarios 1–7 as YAML + outcome assertions (red). Golden report files generated once, reviewed by user, then frozen.
- Implementer A: app use cases (one file per command), UoW, outbox, `membus`, scheduler with persisted cursor, retries/ErrConflict (NFR-04), idempotency (NFR-05), Settling flow + compensation (D-23/24), fill-time health check (D-27), `replayfeed`/`replayopens` (D-20), `simvenue`.
- Implementer B: HTTP API (FR-API-01/03), CLI (FR-API-02), auth (D-43), slog/Prometheus/OTel.
- Exit: FR-API-01..03, scenarios 1–7 end to end over HTTP.

**Stage 3 (parallel)**: M7 backtest harness (FR-BT-01/02/04; determinism: two runs byte-identical) ‖ M8 Go `evm` adapter (abigen bindings, Settlement routing per venue, VenueGateway, watcher with confirmations; exit: scenarios 2–4 settle on Anvil).

**Stage 4**: M9 Morpho: Base fork at pinned block, `MorphoClosedMarketAdapter` (LLTV-bounded cap, fill-time health), state dump for offline CI (D-29), FR-MOR-01..06 incl. “liquidated elsewhere”.

**Stage 5**: M10 baselines A, B (underlying-depth), C, E + facility D; FR-BL-01..07, FR-BT-03; report (Markdown + charts) with impact sweep, LTV sensitivity, stress-criterion labels, perp-reconstructed-reference wording, Chainlink comparison where available, honest-framing caveats (D-32/33/35/36).

## Critical files (created)
- `docs/srs.md`, `docs/decisions.md`, `docs/verification/*.md`
- `internal/domain/{shared,schedule,capacity,liquidation,auction,escrow,events}/`
- `internal/ports/ports.go`, `internal/app/*/`, `internal/adapters/{http,cli,clock,pricefeed,calendar,halts,pooldepth,memstore,membus,simledger,simvenue,evm}/`
- `internal/backtest/{runner,baselines,impact,report}/`, `internal/archtest/`, `internal/config/`
- `contracts/src/{RefVenue,FacilityEscrow,PhaseOracle,MorphoClosedMarketAdapter}.sol`, `contracts/src/oracles/ReplayPriceOracle.sol`, `contracts/src/mocks/MockStockToken.sol`
- `testdata/{scenarios,weekends,pools,calendars}/`, `scripts/gates/*.sh`, `Makefile`, `.github/workflows/ci.yml`
- Reuse: `scripts/fetch_benchmark.py` outputs (`testdata/weekends/*`, `testdata/pools/impact_curves.csv`, kraken books) are the inputs for L7 and Stage 5; no re-collection.

## Verification
- Per lane: `make ci` green, verifier report, user review of merge diff.
- End to end: `liqfacility` with in-memory adapters + `liqctl` drive scenarios 1–7 over HTTP; `liqctl backtest run testdata/scenarios/severe_shock.yaml` twice → `cmp` identical; `forge test` (unit, fuzz, invariant); fork suite offline from state dump; scenarios 2–4 settle on Anvil; `liqctl bench run` produces the comparison report across ≥3 real weekends + both synthetic shocks.
- NFR-09 benchmarks: `go test -bench` Reserve/Submit < 5 ms p99 at 10k commitments, Clear < 50 ms at 10k orders.

## Execution notes
- Workflow runs need explicit opt-in: user says “use a workflow” per stage (D-41).
- `.env` (Alpaca keys) stays gitignored; never read by agents.
