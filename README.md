<p align="center"><img src="assets/liqfacility-mark.svg" alt="liqfacility" width="96" height="96"></p>

# liqfacility

A Committed Liquidation Capacity Facility for tokenized stocks.

Tokenized stocks trade 24/7 on-chain, but the underlying market is closed on nights, weekends and holidays. A lending venue that liquidates against a stale or reconstructed price during a closure either sells into thin on-chain liquidity or freezes and carries the risk to the open. This facility takes a third route:

- **Commitments:** capital providers sell firm, fully escrowed commitments to buy a stock token at a fixed discount during a capacity window.
- **During a closure:** lending venues route liquidations to that committed capacity, sized to restore each position to a target LTV.
- **Overflow:** whatever exceeds the capacity queues for the reopening auction.
- **Coverage:** a published coverage ratio (committed capacity over a stress-sized sale) lets a venue raise its LTV limit only while enough capacity is committed.

This repository holds:
- a Go service (`liqfacility`) and CLI (`liqctl`);
- Foundry contracts, including a Morpho Blue adapter;
- an offline Base-fork test suite;
- a backtest that compares the facility with five baseline liquidation strategies on real closures.

The specification is [`docs/srs.md`](docs/srs.md); amendments are tagged `[AMENDED D-xx]`. Decisions are in [`docs/decisions.md`](docs/decisions.md), and the benchmark result is [`docs/benchmark/report.md`](docs/benchmark/report.md).

## Architecture

The Go service is hexagonal. The domain core knows nothing about HTTP, chains or clocks; adapters plug into ports.

```
        driving adapters                                   driven adapters
  ┌──────────────────────────┐                      ┌───────────────────────────────┐
  │ HTTP API, liqctl CLI      │                      │ memstore, membus (outbox)     │
  │ scheduler (phase cursor)  │──▶ app use cases ──▶ │ simledger / evm Settlement    │
  │ evm watcher (cures,       │    (one file per     │ simvenue / evm VenueGateway   │
  │   liquidated elsewhere)   │     command, UoW)    │ pricefeed, calendar, halts,   │
  └──────────────────────────┘          │           │ pooldepth, clock              │
                                         ▼           └───────────────────────────────┘
                                   domain core
             schedule · capacity · liquidation · auction · escrow · coverage
                     shared value objects (fixed point) · events
```

| Layer | Path | Rule |
|---|---|---|
| Domain | `internal/domain/...` | Standard library only. Fixed-point value objects on `big.Int`, with explicit rounding on every lossy operation; no `float64` and no wall clock. |
| Application | `internal/app/...` | Use cases, unit of work, outbox, retries, idempotency, and the Settling flow with compensation. |
| Ports | `internal/ports` | Driven-port interfaces: `Settlement` (money and token movement), `VenueGateway` (phase, coverage, queue marks), `PriceFeed`, `MarketCalendar`, repositories. |
| Adapters | `internal/adapters/...` | HTTP, CLI, in-memory stores and bus, simulated ledger and venue, the `evm` adapter (abigen bindings) and its watcher. |
| Backtest | `internal/backtest/...` | Runner, baselines A, A-partial, B, C and E, the facility D (the real application services driven by the runner), the impact model and the report. |
| Composition | `cmd/liqfacility`, `cmd/liqctl` | The only places that wire concrete adapters. |

`internal/archtest` enforces the dependency rules. CI gates check them, along with test traceability and float bans.

### Domain modules

- **schedule**: an NYSE calendar with holidays and early closes. It derives the market phases Open, Closed and Reopening from sessions and halts.
- **capacity**: one book per asset of escrowed provider commitments, with windows, reservations and fees.
- **liquidation**: a request state machine with ten states, from Pending through Settling to Filled, Auctioned, Cured or Cancelled. It also holds the restore-to-target sizing rule.
- **auction**: the uniform-price reopening auction for whatever the committed capacity could not absorb.
- **escrow**: the provider lock ledger; the on-chain escrow holds the balance truth.
- **coverage**: `coverage_bp = floor(committed capacity × 10000 / stress-sale need)`, where the stress sale is computed per asset from a calibrated price drop.

### Contracts (`contracts/src`)

| Contract | Role |
|---|---|
| `FacilityEscrow` | Holds provider USDC. Settles fills by fill ID, exactly once, with an oracle-floor price check. Providers can withdraw free balance at any time. |
| `PhaseOracle` | Publishes the market phase and coverage per asset, each with a `validUntil`. An expired phase reads Open and expired coverage reads 0. |
| `RefVenue` | Reference lending venue. Queue marks block withdrawals while a phase is live. Borrowing above `lltvBase` up to `lltvBoost` is allowed only while coverage is at or above the minimum, and liquidation always uses `lltvBoost`. |
| `MorphoClosedMarketAdapter` | Fills liquidations on one Morpho Blue market from committed capacity during a closure, for borrowers who opted in with Morpho's `setAuthorization`. |

**Trust model (MVP).** `FacilityEscrow` and `PhaseOracle` take instructions from a single operator key. The operator can lock and unlock provider funds, settle fills and publish phases. The operator cannot withdraw provider funds to itself, because of these on-chain limits:
- locked funds leave only through `settleFill`, to a registered venue, at or above the oracle floor;
- each fill ID settles once;
- phases and queue marks expire.

A multisig or governance key must replace the single operator before production.

## Morpho

`MorphoClosedMarketAdapter` fills liquidations on one Morpho Blue market from committed capacity
while the reference market is closed. A borrower opts in with Morpho's own `setAuthorization`
(the mechanism Morpho's pre-liquidation contracts use) and revokes it there at any time. The
adapter acts only for authorized borrowers, only while `PhaseOracle` says `Closed` or `Reopening`,
only at or above a configured trigger LTV below the LLTV, with a discount of at most 1 minus the
LLTV (D-27), and a fill must leave the position no less healthy (FR-MOR-03). Fill IDs settle once
(D-23) and the USDC repaid never exceeds the remaining debt (D-28).

What the adapter cannot do (FR-MOR-04, covered by `contracts/test/fork/MorphoAdapter.t.sol`):

- Above the LLTV, Morpho's standard liquidation stays open to anyone, at any time, whatever the
  phase or the authorization. The adapter does not and cannot block it.
- The adapter cannot block withdrawals, borrows or supplier withdrawals. Morpho has no queue mark,
  so the queue is soft: `MarkQueued` and `ClearQueued` are no-ops on a Morpho venue.
- A position liquidated or repaid elsewhere is detected by the evm watcher, which follows the
  market's `Liquidate` events and cancels the live request with `LiquidatedElsewhere` after N
  confirmations (D-26). Morpho liquidates it first and the facility loses the race; a later fill
  of that position reverts with `InsufficientCollateral`.
- Morpho checks health after every collateral withdrawal. A fill that repays part of the debt of a
  position that is already above the LLTV can only release collateral through Morpho's own
  liquidation, so its discount is bounded by Morpho's liquidation incentive (6 percent at an LLTV of
  0.8), not by the cap (PROVISIONAL D-L14-03). A fill that repays the whole debt has no such bound.

Sizing and coverage (FR-COV-10, D-106). A Morpho fill is sized by the same Go restore-to-target rule
as every other fill (FR-LIQ-16): it restores the position to an LTV of at most the LLTV minus
`liquidation.target_buffer_bp`, and an underwater position follows D-93. Nothing in the adapter
contract changes for this. Morpho's LLTV is fixed per market and cannot be gated: Morpho enforces it
and no facility can move it. Coverage is published for Morpho assets but is informational only: the
adapter does not read it, so a fill settles whether coverage is unset, zero or expired. The
lltvBase/lltvBoost gate exists only on RefVenue.

The adapter has a single-operator trust assumption like the rest of the MVP: only the configured
`FacilityEscrow` calls it, and that escrow is instructed by one operator key.

Fork tests (D-29, D-31). `scripts/fork/setup.sh` is the only script that uses the network: it forks
Base at a pinned block with `anvil --fork-url https://mainnet.base.org --fork-block-number`, creates a
market on the real Morpho Blue deployment (MockStockToken collateral, real Base USDC, an LLTV of 0.80
and the zero IRM enabled by impersonating Morpho's owner, the `ReplayPriceOracle`), and dumps the state
to `testdata/fork/base-<block>.json` next to `manifest.json`. Both are committed. Go and forge tests
load the dump with `anvil --load-state` and make no network call (FR-MOR-06): `make forge-test` runs
`scripts/fork/forge-test.sh`, the Go tests start anvil themselves, and a missing anvil fails them.

## Reproduce

Prerequisites (versions are pinned in [`tools.md`](tools.md)):
- Go 1.24.6. The Makefile expects it at `~/.gvm/gos/go1.24.6`; to use another location, edit `GO_ROOT` in the Makefile.
- Foundry 1.2.3 (`forge`, `anvil`) in `~/.foundry/bin`.
- solc 0.8.19 at `~/.local/bin/solc`.

```sh
make tools                  # once: pinned golangci-lint, staticcheck, gremlins, abigen into .tools/bin
make ci                     # fmt, vet, lint, staticcheck, go test -race, coverage >= 90% (domain, app),
                            # archtest, traceability, nofloat, gate self-test, forge fmt, forge test
                            # (unit, fuzz, invariant, and the Base-fork suite, offline)
make trace-full             # every FR, NFR and invariant ID in docs/srs.md has a named test
make backtest-determinism   # two liqctl backtest runs of one scenario are byte-identical
make bench                  # regenerates docs/benchmark/report.md from the committed data
git diff --exit-code docs/benchmark/report.md   # the regenerated report matches the committed one
```

- **Single scenario:** to run one backtest scenario, use `go run ./cmd/liqctl backtest run testdata/scenarios/03_severe_shock.yaml -o out.txt`.
- **Network:** no step above uses the network. The Base-fork tests load a committed `anvil` state dump (`testdata/fork/base-41751727.json`, block 41751727).
- **Optional data refresh:** two scripts refresh the inputs and do use the network:
  - `scripts/fork/setup.sh` regenerates the fork dump.
  - `scripts/fetch_benchmark.py` re-collects the market data. It needs your own Alpaca data keys in a local, git-ignored `.env` (`ALPACA_KEY`, `ALPACA_SECRET_KEY`). Data sources and fetch times are listed in [`testdata/MANIFEST.md`](testdata/MANIFEST.md).

## Benchmark in one paragraph

The test covered 31 stressed real weekends, 52 stressed weeknights and 2 synthetic shocks, across TSLA, NVDA, META, COIN and MSTR. On the reference cell, the facility (D) cut borrower cost to 526 bp per dollar repaid, against 1362–1382 bp for the baselines. It left no unresolved exposure on weekends, where the frozen-feed and 24/7 baselines left hundreds of millions of USD-hours. Bad debt on real closures was zero in every cell except 3 of 390, all for Baseline B at an 85% LTV threshold. The required-capacity table is a stress result, not an observation: a calibrated drop needs 75% committed capacity at a 70% threshold and 100% at 75%, and 80% or higher is not achievable. The full grid is in [`docs/benchmark/report.md`](docs/benchmark/report.md), and the next section lists the limits on reading it.

## Known limits

Read the benchmark as a comparison of mechanisms on a stylized book, not as a measurement of a market.

1. **Stylized position book.** The market totals in `testdata/weekends/positions.yaml` are placeholders of the right order of magnitude, spread over LTV buckets by rule. They are not what was borrowed on any date. Today's book is replayed on historical closures, some of which predate the markets.
2. **Single depth snapshot.** All price impact comes from one Kraken order-book walk (plus Jupiter quotes), captured once in `testdata/pools/impact_curves.csv`, at three sale sizes ($50k, $250k, $1M). Real depth during each closure is not known. Interpolation holds the lower point's impact between sizes, so it understates impact for the baselines and creates a step, the "liquidity cliff" near $700k. Impact is swept at 0.5×, 1× and 2×.
3. **Perp-reconstructed reference.** Every 24/7 price during a closure is reconstructed from Hyperliquid perpetual futures, not from a production oracle. No Chainlink 24/7 data was collected, so the report has no oracle comparison. The facility itself has no impact model: it fills at the committed discount.
4. **Morpho underwater limitation.** Morpho Blue releases collateral only through a health-checked `withdrawCollateral` or through its own `liquidate`. On Morpho, a fill that repays only part of a position already above the LLTV is therefore limited by Morpho's liquidation incentive (6% at an LLTV of 0.80), not by the facility's discount cap. An underwater fill priced below that incentive reverts with `FillBelowLiquidationPrice` (D-93, D-L14-03). Full repayment has no such limit. `RefVenue` keeps the general rule, which allows a capped-loss underwater fill.
5. **Morpho cannot be gated or queued.** Above the LLTV, Morpho's own liquidation stays open to anyone. The adapter cannot block withdrawals or borrows, so `MarkQueued` is a no-op on Morpho. Coverage is published for Morpho assets but is informational only, and the LLTV is fixed per market. A position liquidated elsewhere is detected by the evm watcher and cancelled after confirmations.
6. **Other assumptions.**
   - Gas is 0 USD per liquidation in the benchmark.
   - Hedging cost is a flat 0, 50 or 150 bp of the seized value.
   - Stress is downside-only.
   - The `capacity.max_window` default of 120h is a configured value, not derived from the calendar. A longer closure fails the run loudly instead of being skipped.
   - The MVP uses a single operator key, hashed API keys for authentication, and in-memory stores.

## Layout

```
cmd/            liqfacility (service), liqctl (CLI: API client, backtest, bench)
internal/       domain, app, ports, adapters, backtest, config, archtest
contracts/      Foundry project: src, test (unit, fuzz, invariant, fork), lib (forge-std, morpho-blue)
configs/        liqfacility.example.yaml (the one strict YAML config)
testdata/       calendars, weekends, weeknights, pools, scenarios + goldens, fork state dump
docs/           srs.md, decisions.md, plan.md, benchmark/, verification/, review/
scripts/        gates (traceability, test integrity, nofloat), fork setup, data fetch
```

## How it was built

Each requirement was built test first. A test author wrote failing tests named after the requirement ID (`TestFR_COV_07_...`). An implementer made them pass without touching the tests, and an independent verifier checked each step. Every test change after a red commit is a separate `red-fix:` commit, and `scripts/gates/test_integrity.sh` enforces this. Contract line coverage on `src` is 100% for `FacilityEscrow` and `PhaseOracle` and 99.4% for `RefVenue` (`make forge-cover`).

## License

The original code is MIT; vendored libraries, Go dependencies and the market data in `testdata/` keep their own terms. See [`LICENSES.md`](LICENSES.md).
