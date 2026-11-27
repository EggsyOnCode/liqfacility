# Benchmark report

Five strategies read identical scenario inputs and are deterministic: A frozen feed, B blocked until open, C static LTV cap, D facility (the production application services driven through the backtest runner) and E 24/7 continuous. Every 24/7 price is the perp-reconstructed reference. All arithmetic is fixed point.

Run configuration: impact multipliers 0.5x, 1x, 2x; Baseline B participation 1000 bp per one-minute slice; Baseline C cap 6000 bp; hedging cost 0 bp of the seized value; gas 0.00 USD per liquidation. The impact curve is the Kraken order-book walk of the underlying market, interpolated so that it understates impact (D-33).

Covered: 6 real stressed weekends (5 with a perp-reconstructed reference) and 2 synthetic shocks. Stress thresholds 500 bp primary and 300 bp top-up (D-35).

## Comparison

Totals over the 7 weekends and shocks on which all five strategies run (real weekends with a perp-reconstructed reference, and both synthetic shocks), at multiplier 1x. Bad debt, fill count, fill volume, borrower loss, provider P&L and unresolved are sums; average discount is the mean over the runs; peak queue and time to resolution are the maximum; highest LTV with zero bad debt is the minimum, the level safe on every run.

| Strategy | Bad debt | Fill count | Fill volume | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Provider P&L | Time to resolution | Unresolved |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 9 | 4193.2829 | 363 | 5 | 5999 | 90651.57 | 78106.82 | 58h0m0s | 1 |
| B blocked until open | 0.00 | 12 | 20500.2192 | 363 | 5 | 5999 | 427674.19 | 410317.20 | 72h9m0s | 0 |
| C static LTV cap | 0.00 | 1 | 3751.4031 | 171 | 1 | 5999 | 88052.37 | 75507.62 | 52h0m0s | 1 |
| D facility | 0.00 | 15 | 18631.3120 | 253 | 2 | 6000 | 185753.41 | 185753.41 | 58h15m0s | 0 |
| E 24/7 continuous | 0.00 | 10 | 7749.9820 | 363 | 5 | 5999 | 175035.10 | 150468.29 | 52h15m0s | 3 |

## Impact sweep

Totals over the same 7 runs at each impact multiplier (0.5x, 1x and 2x of the measured impact; D-33). The facility has no impact model, so strategy D is identical on every row.

Borrower loss (USD)

| Multiplier | A frozen feed | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- |
| 0.5x | 295922.68 | 423161.37 | 293323.48 | 185753.41 | 577024.34 |
| 1x | 90651.57 | 427674.19 | 88052.37 | 185753.41 | 175035.10 |
| 2x | 96923.95 | 436352.68 | 94324.75 | 185753.41 | 187318.50 |

Bad debt (USD)

| Multiplier | A frozen feed | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- |
| 0.5x | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 1x | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 2x | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Provider P&L (USD)

| Multiplier | A frozen feed | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- |
| 0.5x | 134531.71 | 414830.02 | 131932.51 | 185753.41 | 260967.05 |
| 1x | 78106.82 | 410317.20 | 75507.62 | 185753.41 | 150468.29 |
| 2x | 71834.44 | 401638.71 | 69235.24 | 185753.41 | 138184.89 |

## LTV sensitivity

The position book is spread evenly over 5 LTV buckets from the start LTV to each market's maximum (D-36). Totals over the 5 real weekends with a perp-reconstructed reference, at multiplier 1x, for each start LTV in basis points. The synthetic shocks carry fixed positions and are not part of this run.

Bad debt (USD)

| Start LTV (bp) | A frozen feed | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- |
| 3000 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 5000 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 7000 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Borrower loss (USD)

| Start LTV (bp) | A frozen feed | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- |
| 3000 | 88052.37 | 217059.57 | 88052.37 | 107368.42 | 88052.37 |
| 5000 | 88052.37 | 425074.99 | 88052.37 | 184365.01 | 172435.90 |
| 7000 | 440261.88 | 1085297.85 | 440261.88 | 212455.64 | 440261.88 |

## Weekends

### Real weekend TSLA 2025-09-12

Window 2025-09-12T20:00:00Z to 2025-09-15T13:30:00Z. Friday close 395.940000, Monday open 423.130000.

Stress criterion: monday_gap (primary)

Monday gap +6.8672%; perp drawdown n/a.

This weekend has no perp-reconstructed reference (it predates the perp listing); stress is judged on the Monday gap alone.

Multiplier 1x, 10 positions.

| Strategy | Bad debt | Fill count | Fill volume | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Provider P&L | Time to resolution | Unresolved |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| B blocked until open | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| C static LTV cap | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| D facility | n/a (no perp-reconstructed reference path to build the facility scenario) | - | - | - | - | - | - | - | - | - |
| E 24/7 continuous | n/a (no perp-reconstructed reference) | - | - | - | - | - | - | - | - | - |

### Real weekend META 2026-11-06

Window 2026-11-06T21:00:00Z to 2026-11-09T14:30:00Z. Friday close 610.150000, Monday open 631.050000.

Stress criterion: monday_gap (top_up)

Monday gap +3.4254%; perp drawdown -0.7703%.

Perp-reconstructed reference path: `________________-_________________________________________________.-___-~~~~---_--~~+*#*`

The path runs 262 candles of 15m from 2026-11-06T21:00:00Z; one character per 3 candle(s); lowest -70 bp, highest 336 bp from the Friday close.

Multiplier 1x, 5 positions.

| Strategy | Bad debt | Fill count | Fill volume | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Provider P&L | Time to resolution | Unresolved |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| B blocked until open | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| C static LTV cap | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| D facility | 0.00 | 1 | 828.1102 | 500 | 0 | 6000 | 25263.15 | 25263.15 | 35h30m0s | 0 |
| E 24/7 continuous | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 1 |

### Real weekend NVDA 2026-11-06

Window 2026-11-06T21:00:00Z to 2026-11-09T14:30:00Z. Friday close 186.640000, Monday open 173.065000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Monday gap -7.2734%; perp drawdown -7.2546%.

Perp-reconstructed reference path: `*******#*******************************************************+==~~_-_---___..._._._...`

The path runs 262 candles of 15m from 2026-11-06T21:00:00Z; one character per 3 candle(s); lowest -716 bp, highest 112 bp from the Friday close.

Multiplier 1x, 10 positions.

| Strategy | Bad debt | Fill count | Fill volume | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Provider P&L | Time to resolution | Unresolved |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 3751.4031 | 1199 | 1 | 5999 | 88052.37 | 75507.62 | 52h0m0s | 1 |
| B blocked until open | 0.00 | 4 | 20058.3393 | 1199 | 4 | 5999 | 425074.99 | 407718.00 | 65h39m0s | 0 |
| C static LTV cap | 0.00 | 1 | 3751.4031 | 1199 | 1 | 5999 | 88052.37 | 75507.62 | 52h0m0s | 1 |
| D facility | 0.00 | 4 | 17413.2018 | 500 | 1 | 6000 | 159101.86 | 159101.86 | 58h15m0s | 0 |
| E 24/7 continuous | 0.00 | 2 | 7308.1021 | 1199 | 1 | 5999 | 172435.90 | 147869.09 | 52h15m0s | 2 |

### Real weekend META 2026-11-20

Window 2026-11-20T21:00:00Z to 2026-11-23T14:30:00Z. Friday close 560.840000, Monday open 591.715000.

Stress criterion: monday_gap (primary)

Monday gap +5.5051%; perp drawdown -0.1141%.

Perp-reconstructed reference path: `.________........._____--______---------________---~----------------~~~~-~~~=~~~=++==~=#`

The path runs 262 candles of 15m from 2026-11-20T21:00:00Z; one character per 3 candle(s); lowest 3 bp, highest 580 bp from the Friday close.

Multiplier 1x, 5 positions.

| Strategy | Bad debt | Fill count | Fill volume | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Provider P&L | Time to resolution | Unresolved |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| B blocked until open | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| C static LTV cap | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| D facility | 0.00 | 0 | 0.0000 | 0 | 0 | 6000 | 0.00 | 0.00 | 0s | 0 |
| E 24/7 continuous | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |

### Real weekend NVDA 2026-11-20

Window 2026-11-20T21:00:00Z to 2026-11-23T14:30:00Z. Friday close 125.530000, Monday open 167.035000.

Stress criterion: monday_gap (primary)

Monday gap +33.0638%; perp drawdown +0.1832%.

The Monday gap of this weekend is unverified: the perp-reconstructed reference and the official open agree, but a corporate action or a bad print cannot be ruled out offline (PROVISIONAL D-L7-04a).

Perp-reconstructed reference path: `.................................__.............____________________________________-__#`

The path runs 262 candles of 15m from 2026-11-20T21:00:00Z; one character per 3 candle(s); lowest 39 bp, highest 3303 bp from the Friday close.

Multiplier 1x, 10 positions.

| Strategy | Bad debt | Fill count | Fill volume | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Provider P&L | Time to resolution | Unresolved |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| B blocked until open | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| C static LTV cap | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| D facility | 0.00 | 0 | 0.0000 | 0 | 0 | 6000 | 0.00 | 0.00 | 0s | 0 |
| E 24/7 continuous | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |

### Real weekend TSLA 2026-11-20

Window 2026-11-20T21:00:00Z to 2026-11-23T14:30:00Z. Friday close 345.820000, Monday open 374.735000.

Stress criterion: monday_gap (primary)

Monday gap +8.3613%; perp drawdown -0.2198%.

Perp-reconstructed reference path: `.________....___.______---------------------------~~~~~~~~~~~~~~~~~~==~~~~~~=~=======~=#`

The path runs 262 candles of 15m from 2026-11-20T21:00:00Z; one character per 3 candle(s); lowest 13 bp, highest 832 bp from the Friday close.

Multiplier 1x, 10 positions.

| Strategy | Bad debt | Fill count | Fill volume | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Provider P&L | Time to resolution | Unresolved |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| B blocked until open | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| C static LTV cap | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |
| D facility | 0.00 | 0 | 0.0000 | 0 | 0 | 6000 | 0.00 | 0.00 | 0s | 0 |
| E 24/7 continuous | 0.00 | 0 | 0.0000 | 0 | 0 | 5999 | 0.00 | 0.00 | 0s | 0 |

### Synthetic shock moderate_shock

Window 2026-02-06T15:00:00Z to 2026-02-09T15:00:00Z. Reference price path of TSLAx from 100.000000 to 92.000000; official open 92.000000.

Multiplier 1x, 3 positions.

| Strategy | Bad debt | Fill count | Fill volume | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Provider P&L | Time to resolution | Unresolved |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 3 | 104.0673 | 599 | 3 | 7500 | 574.20 | 574.20 | 58h0m0s | 0 |
| B blocked until open | 0.00 | 3 | 104.0673 | 599 | 3 | 7500 | 574.20 | 574.20 | 72h9m0s | 0 |
| C static LTV cap | 0.00 | 0 | 0.0000 | 0 | 0 | 6000 | 0.00 | 0.00 | 0s | 0 |
| D facility | 0.00 | 3 | 90.0000 | 300 | 0 | 7500 | 248.40 | 248.40 | 21h5m0s | 0 |
| E 24/7 continuous | 0.00 | 3 | 104.0673 | 599 | 3 | 7500 | 574.20 | 574.20 | 21h0m0s | 0 |

### Synthetic shock severe_shock

Window 2026-02-06T15:00:00Z to 2026-02-09T15:00:00Z. Reference price path of TSLAx from 100.000000 to 80.000000; official open 80.000000.

Multiplier 1x, 5 positions.

| Strategy | Bad debt | Fill count | Fill volume | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Provider P&L | Time to resolution | Unresolved |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 5 | 337.8125 | 749 | 5 | 6250 | 2025.00 | 2025.00 | 58h0m0s | 0 |
| B blocked until open | 0.00 | 5 | 337.8125 | 749 | 5 | 6250 | 2025.00 | 2025.00 | 72h9m0s | 0 |
| C static LTV cap | 0.00 | 0 | 0.0000 | 0 | 0 | 6000 | 0.00 | 0.00 | 0s | 0 |
| D facility | 0.00 | 7 | 300.0000 | 475 | 2 | 6250 | 1140.00 | 1140.00 | 58h15m0s | 0 |
| E 24/7 continuous | 0.00 | 5 | 337.8125 | 749 | 5 | 6250 | 2025.00 | 2025.00 | 21h0m0s | 0 |

## Chainlink comparison

No comparison with Chainlink can be made: no Chainlink 24/7 data was collected, and testdata holds no Chainlink series. Every 24/7 price in this report is the perp-reconstructed reference.

## Caveats

- Honest framing: today's position book is replayed on historical weekends. It is not what was borrowed on those dates, and some of the weekends predate the markets (before the perp listings and before the tokenized-equity lending markets existed).
- 6 of 7 positions.yaml entries are UNVERIFIED placeholders (market totals and maximum LTVs written without network access; PROVISIONAL D-L7-04). Replace them with measured totals in positions.yaml before any number here is quoted.
- The Monday gap of NVDA 2026-11-20 is flagged unverified: it cannot be confirmed as a real market move offline (possible corporate action or bad print; PROVISIONAL D-L7-04a).
- One impact snapshot (the Kraken order-book walk captured when the data was collected) is applied to every weekend; the interpolation understates impact, so baselines are favoured (D-33). Depth beyond the largest measured sale is held flat, never extrapolated upward.
- Baseline C treats every borrower of a market whose cap is below the liquidation LTV as sitting at the cap; a cap at or above the liquidation LTV leaves the book unchanged (PROVISIONAL D-L15-03).
- Strategies E and D need a perp-reconstructed reference; weekends without one show n/a and are left out of the totals. Weekends before 2026-05-02 use 4h candles that leave the first hours after the Friday close and the last hours before the open uncovered.
- A position's token quantity is rounded up to the token unit, so its collateral is worth exactly its collateral_usd at the Friday close and the bucket at the maximum LTV is not liquidatable by rounding dust (PROVISIONAL D-L15-04).
- The book holds long collateral, so a Monday gap up is not adverse to it: weekends labelled stressed by a gap up show few or no liquidations. USD amounts are shown truncated to cents and token amounts to four decimals.

