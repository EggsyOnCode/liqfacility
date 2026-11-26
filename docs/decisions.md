# Decision log

Decisions D-01..D-43 as approved in `docs/plan.md`. They are applied in place in `docs/srs.md`, tagged `[AMENDED D-xx]`. Agents record ambiguities and dependency requests at the end of this file.

## D-01

Module `github.com/EggsyOnCode/liqfacility`; binaries `liqfacility`, `liqctl`; `git init` this folder. Existing `scripts/`, `testdata/weekends/`, `.gitignore` (.env) kept.

## D-02

Go via gvm: `gvm use go1.24.6`; go.mod `go 1.24`. golangci-lint pinned via `go run`/tools.

## D-03

GitHub Actions + `Makefile`: gofmt, vet, staticcheck, golangci-lint (forbidigo bans `float64` in domain/app), `go test -race`, 90% coverage on domain+app, archtest, traceability, `forge test`.

## D-04

One strict YAML config (`gopkg.in/yaml.v3`, unknown keys error), all SRS tunables declared in M0.

## D-05

NYSE calendar YAML, versioned, 2025–2027, holidays + early closes.

## D-06

Domain takes injected `*time.Location`; `cmd` imports `time/tzdata`.

## D-07

`Reopening` is a real phase: reopening event → event + auction duration. Same in Go and PhaseOracle.

## D-08

Overnight (after Sunday Reopening window, before 09:30) is `Closed`; weeknight 20:00 raises nothing.

## D-09

Halt ⇒ Closed; in-session resumption ⇒ reopening event, Reopening clipped at close; off-session resumption ⇒ no event.

## D-10

`MarketCalendar.Session(day) (open, close, ok, err)`; half days Closed after early close.

## D-11

Pure `schedule.Transitions(from, to)`; M6 scheduler persists a cursor for restart exactly-once.

## D-12

Value objects wrap immutable `big.Int`; Price>0 (6dp), Quantity≥0 (18dp), Money signed (6dp). Adapters convert external decimals (Chainlink 8, xStocks 8, mock ERC-20 18) with an explicit rounding mode; no implicit conversion anywhere.

## D-13

Every lossy op takes explicit `RoundDown`/`RoundUp`; `DiscountedPrice` rounds down.

## D-14

LiquidationRequest has **10 states**: Pending, Reserved, Queued, InAuction, Settling, Filled, Auctioned, ReturnedToVenue, Cured, Cancelled(reason: VenueCancelled or LiquidatedElsewhere). Settling sits between Reserved→Filled and InAuction→Auctioned. New venue `Cancel` command.

## D-15

One `CapacityBook` per asset; window is a commitment attribute; repo keyed by asset. Expired / fully consumed commitments pruned from the live set (kept in event history) so NFR-09 holds as the book ages.

## D-16

`PostCommitment` reads `PriceFeed.Latest`, checks staleness, stress price = latest×(1+margin); stale ⇒ `ErrStalePrice`.

## D-17

Fee recorded at Posted→Active using that tick's reference price; escrow does not cover fees.

## D-18

`ports` may import domain aggregates (repos return them); archtest encodes this.

## D-19

Liquidators register as `ProviderAccount`s with no commitments; any registered escrow-backed bidder may bid.

## D-20

`replayopens` and `replayfeed` move into M6.

## D-21

No pre-reservation; flat fee per window.

## D-22

`Settlement` owns all money/token movement incl. `Lock/Unlock`; `VenueGateway` owns phase publish, queue marking, position reads, `Notify`; `VenueNotifier` and `VenueGateway.SettleFill` removed. `SettlementInstruction` carries venue ID; evm adapter routes RefVenue → `FacilityEscrow.settleFill`, Morpho → `MorphoClosedMarketAdapter`.

## D-23

Fill goes through `Settling`; `Filled` only on receipt. Every fill has an on-chain fill ID; `settleFill` rejects duplicates; adapter checks “already settled?” before retry ⇒ idempotent even with lost receipts. Settling reservations ignore TTL. After N failed retries: release, requeue at head, `SettlementFailed`.

## D-24

On-chain `FacilityEscrow` = balance truth; Go `ProviderAccount` = lock ledger. `PostCommitment` calls `Settlement.Lock`, waits for receipt, then domain `Post`; on Post failure the use case unlocks (compensation). FR-ESC-04 reports, never auto-fixes.

## D-25

PhaseOracle phase carries `validUntil`; expiry ⇒ Open. RefVenue queue marks (withdrawal blocks) also lapse at expiry.

## D-26

Driving `evm` watcher turns `Cured` events / position polls into `Cure` or `Cancel(LiquidatedElsewhere)`; acts only after N confirmations (default 10 on Base).

## D-27

Health check at **fill time** with the fill's reference price: fill allowed iff discount < 1 − LTV; submission keeps a sanity check. Underwater (LTV ≥ 1): fill allowed to cap loss, shortfall recorded (D-28). Per-market discount cap; Morpho cap ≤ 1 − LLTV.

## D-28

`settleFill` enforces implied price ≥ oracle×(1−maxDiscount). Fills sized so USDC paid ≤ remaining debt; excess-to-borrower path is a safety net, paid in USDC. Shortfall = bad debt socialised to suppliers (Morpho style).

## D-29

Fork tests run offline from a committed `anvil --dump-state` at a pinned block; refresh script.

## D-30

Mock ERC-20 stock token with optional transfer-allowlist mode (default off); one test covers provider eligibility for restricted tokens.

## D-31

Fork Morpho Blue on Base.

## D-32

24/7 feed = Hyperliquid perps, named “perp-reconstructed reference” everywhere; if Chainlink 24/7 values exist for a weekend, report compares both.

## D-33

Impact model = empirical curves (Kraken book walk, Jupiter quotes); interpolation **understates** impact (conservative for baselines); sweep 0.5×/1×/2× and report all three. FR-BL-05 amended; CPMM/tick math dropped.

## D-34

Baseline B sells at open into underlying-market depth (configurable participation-rate impact). New Baseline E: 24/7 feed + continuous weekend DEX liquidation.

## D-35

Stress weekend iff Monday gap OR worst weekend perp drawdown from Friday close crosses threshold (5%, top-up at 3%, labelled); report the triggering criterion.

## D-36

Positions from Kamino/xStocks **and Aave V4 Base Equities Hub** totals in `testdata/weekends/positions.yaml`; configurable LTV distribution (default 50% → market max) + sensitivity run; report states today's book is replayed on historical weekends, some predating the markets.

## D-37

`docs/srs.md` is the only spec agents read; amendments tagged `[AMENDED D-xx]`.

## D-38

Glossary additions; fix §10.2 “auction on-chain” wording; §1.2 notes Morpho borrower opt-in.

## D-39

§11 amended: after Stage 0 freeze, M1–M5, Solidity and impact model run in parallel lanes, each with its own exit gate.

## D-40

Agents commit on worktree branches (FR IDs in messages, no Claude co-author trailer); nothing merges to `main` or gets tagged until the user reviews the merge diff.

## D-41

One Workflow run per stage/wave (≤ ~10 agents), user review between.

## D-42

Spec ambiguity ⇒ agent halts its lane and appends to `docs/decisions.md`; lane waits for the user.

## D-43

MVP auth: hashed API keys in config per provider/venue. Prometheus + OTel in M6 with stdout exporter. No pgstore.

## Provisional decisions (added during implementation)

