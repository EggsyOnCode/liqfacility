# Benchmark report

Six strategies read identical scenario inputs and are deterministic: A frozen feed (then continuous from the feed resumption at Morpho's liquidation incentive, D-94), A-partial restore-to-target (A's mechanics, each liquidation repaying only what restores the position to LLTV minus 500 bp, D-96), B blocked until open, C static LTV cap, D facility (the production application services driven through the backtest runner; a fill sells only what restores the position to LLTV minus the same buffer, D-95) and E 24/7 continuous. One rule triggers every strategy: a position is liquidatable iff its LTV is strictly above its LLTV (Morpho convention). Every 24/7 price is the perp-reconstructed reference. All arithmetic is fixed point.

Position book: stylized (not measured). The market totals in positions.yaml are placeholders of the right order of magnitude, spread over LTV buckets by rule; they are not what was borrowed on any date. Read every figure as a comparison of mechanisms on a stylized book, not as a measurement of a market.

Run configuration: impact multipliers 0.5x, 1x, 2x; Baseline B participation 1000 bp per one-minute slice; Baseline C cap 6000 bp; hedging cost swept over 0, 50, 150 bp of the seized value (headline tables use 0 bp); gas 0.00 USD per liquidation. The impact curve is the Kraken order-book walk of the underlying market, interpolated so that it understates impact (D-33).

Covered: 31 real stressed weekend names (30 with a perp-reconstructed reference), 52 stressed weeknight names (50 with one) and 2 synthetic shocks. Stress is downside-only (D-99): a closure counts when the Monday gap or the perp drawdown is at or below -500 bp (primary) or -300 bp (top-up) (D-35); upside moves never count.

The benchmark grid (FR-BL-14, D-108) runs strategies A, A-partial, B, C, E, D and D+coverage over lltvBoost 60%, 70%, 75%, 80%, 85% with lltvBase 60% fixed (the book of each lltvBoost is spread evenly from lltvBoost - 1000 bp to lltvBoost, FR-BL-12), committed capacity 5%, 10%, 25%, 50%, 75% (capital-heavy), 100% (capital-heavy), 150% (capital-heavy) of the asset's total collateral (levels from 75% are labelled capital-heavy, D-130), provider discount 200, 300, 500 bp, hedging cost 0, 50, 150 bp of seized value and impact multipliers 0.5x, 1x, 2x, on 31 stressed weekend names, 52 stressed weeknight names and 2 synthetic shocks (downside-only stress, D-99; stylized positions, not measured). Grid: full.

D+coverage (FR-BL-13) is the facility with the coverage gate. At the window start the benchmark computes the asset's coverage with coverage.Compute: committed capacity is the capacity share of the asset's total collateral, the positions carry the liquidation threshold lltvBoost and the market's discount cap (10000 - (lltvBoost - 500 bp) - 1 bp at most, D-106), and the stress drop is the asset's calibrated drop (1.5 x its worst observed downside closure move, floored at 5%; table below) or the 1500 bp sensitivity, both reported everywhere the stress level matters (D+coverage rows are labelled with the stress level). Coverage at or above 10000 bp lets the book sit up to lltvBoost, so D+coverage is D. Below it, debts above lltvBase x collateral value at the window start are cut to it (as in Baseline C) and the facility is replayed on the cut book. The liquidation threshold is lltvBoost in both cases. A level counts as having opened the gate only if coverage is at or above the minimum at the window start in every scenario of the run (D-130); otherwise some scenarios would run capped at lltvBase and the boost would not have been tested throughout.

Parameters that do not change a strategy's mechanics are applied without re-running it: the impact multiplier never re-runs D or D+coverage (the facility has no impact model) and the hedging cost only changes provider P&L. Single-cell tables use the reference cell of capacity 25% and discount 500 bp; the baselines do not depend on capacity or discount. Cost and exposure figures aggregate every scenario of the run (sum over sum); n/a means the strategy could not run on any scenario.

### Stress calibration

D+coverage's coverage is computed at a stress drop calibrated per asset: 1.5 x the worst observed downside closure move of the asset over the committed weekends and weeknights (the same downside measure as the stress tag, D-99: the worse of the Monday or next-open gap and the perp drawdown, downside only), floored at 500 bp and rounded up to a whole bp. The 15% drop of coverage.stress_drop_bp is kept as a sensitivity. The calibrated drop feeds the coverage computation only; the price paths are unchanged (D-130).

| Asset | Calibrated stress drop (bp) | Worst downside move (ppm) | Closure | Worst move | Floored |
| --- | --- | --- | --- | --- | --- |
| TSLA | 1324 | 88260 | night TSLA 2026-07-22 | monday gap | no |
| NVDA | 2006 | 133713 | night NVDA 2026-11-11 | perp drawdown | no |
| META | 1713 | 114154 | night META 2026-07-29 | perp drawdown | no |
| COIN | 1653 | 110188 | COIN 2026-11-13 | perp drawdown | no |
| MSTR | 2207 | 147106 | MSTR 2026-11-13 | perp drawdown | no |

## 1. Borrower cost per dollar repaid

Borrower cost per dollar of debt repaid, in bp: the penalty over the debt repaid for A, A-partial, C and E, the penalty plus slippage for B, and the discount captured by the providers over the USDC paid for D and D+coverage. A's bonus is Morpho's liquidation incentive minus 1 at that LLTV.

| Strategy | Impact | lltvBoost 60% | lltvBoost 70% | lltvBoost 75% | lltvBoost 80% | lltvBoost 85% |
| --- | --- | --- | --- | --- | --- | --- |
| A's bonus (bp) | - | 1363 | 989 | 810 | 638 | 471 |
| A frozen feed | 0.5x | 1363 | 989 | 810 | 638 | 471 |
| A frozen feed | 1x | 1363 | 989 | 810 | 638 | 471 |
| A frozen feed | 2x | 1363 | 989 | 810 | 638 | 471 |
| A-partial restore-to-target | 0.5x | 1362 | 988 | 809 | 637 | 470 |
| A-partial restore-to-target | 1x | 1362 | 988 | 809 | 637 | 470 |
| A-partial restore-to-target | 2x | 1362 | 988 | 809 | 637 | 470 |
| B blocked until open | 0.5x | 1372 | 998 | 818 | 646 | 479 |
| B blocked until open | 1x | 1382 | 1007 | 828 | 655 | 488 |
| B blocked until open | 2x | 1401 | 1026 | 846 | 673 | 506 |
| C static LTV cap | 0.5x | 1363 | 989 | - | - | - |
| C static LTV cap | 1x | 1363 | 989 | - | - | - |
| C static LTV cap | 2x | 1363 | 989 | - | - | - |
| E 24/7 continuous | 0.5x | 1363 | 989 | 810 | 638 | 471 |
| E 24/7 continuous | 1x | 1363 | 989 | 810 | 638 | 471 |
| E 24/7 continuous | 2x | 1363 | 989 | 810 | 638 | 471 |
| D facility | n/a | 526 | 526 | 526 | 526 | 526 |
| D+coverage gated facility (calibrated stress) | n/a | 526 | 526 | - | - | - |
| D+coverage gated facility (15% stress) | n/a | 526 | 526 | - | - | - |

Facility borrower cost at the reference cell (capacity 25%, discount 500 bp): the commitment fees per dollar of debt across all borrowers of the market sit beside the per-fill discount cost; a headline cell is valid only if the cost including fees is below A's bonus (D-109).

| Strategy | lltvBoost | Discount cost per $ repaid (bp) | Commitment fees per $ of debt (bp) | Borrower cost including fees (bp) | A's bonus (bp) |
| --- | --- | --- | --- | --- | --- |
| D facility | 60% | 526 | 4 | 530 | 1363 |
| D facility | 70% | 526 | 3 | 529 | 989 |
| D facility | 75% | 526 | 3 | 529 | 810 |
| D facility | 80% | 526 | 3 | 529 | 638 |
| D facility | 85% | 526 | 3 | 529 | 471 |
| D+coverage gated facility (calibrated stress) | 60% | 526 | 4 | 530 | 1363 |
| D+coverage gated facility (calibrated stress) | 70% | 526 | 4 | 530 | 989 |
| D+coverage gated facility (calibrated stress) | 75% | 0 | 4 | 4 | 810 |
| D+coverage gated facility (calibrated stress) | 80% | 0 | 4 | 4 | 638 |
| D+coverage gated facility (calibrated stress) | 85% | 0 | 4 | 4 | 471 |
| D+coverage gated facility (15% stress) | 60% | 526 | 4 | 530 | 1363 |
| D+coverage gated facility (15% stress) | 70% | 526 | 4 | 530 | 989 |
| D+coverage gated facility (15% stress) | 75% | 0 | 4 | 4 | 810 |
| D+coverage gated facility (15% stress) | 80% | 0 | 4 | 4 | 638 |
| D+coverage gated facility (15% stress) | 85% | 0 | 4 | 4 | 471 |

Facility borrower cost including fees (bp) over the whole grid, one column per capacity and discount (capacity/discount):

| Strategy | lltvBoost | 5% / 200 bp | 5% / 300 bp | 5% / 500 bp | 10% / 200 bp | 10% / 300 bp | 10% / 500 bp | 25% / 200 bp | 25% / 300 bp | 25% / 500 bp | 50% / 200 bp | 50% / 300 bp | 50% / 500 bp | 75% (capital-heavy) / 200 bp | 75% (capital-heavy) / 300 bp | 75% (capital-heavy) / 500 bp | 100% (capital-heavy) / 200 bp | 100% (capital-heavy) / 300 bp | 100% (capital-heavy) / 500 bp | 150% (capital-heavy) / 200 bp | 150% (capital-heavy) / 300 bp | 150% (capital-heavy) / 500 bp |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D facility | 60% | 204 | 309 | 526 | 205 | 310 | 527 | 208 | 313 | 530 | 213 | 318 | 535 | 217 | 322 | 539 | 222 | 327 | 544 | 231 | 336 | 553 |
| D facility | 70% | 204 | 309 | 526 | 205 | 310 | 527 | 207 | 312 | 529 | 211 | 316 | 533 | 215 | 320 | 537 | 219 | 324 | 541 | 227 | 332 | 549 |
| D facility | 75% | 204 | 309 | 526 | 205 | 310 | 527 | 207 | 312 | 529 | 211 | 316 | 533 | 214 | 319 | 536 | 218 | 323 | 540 | 225 | 330 | 547 |
| D facility | 80% | 204 | 309 | 526 | 205 | 310 | 527 | 207 | 312 | 529 | 210 | 315 | 532 | 214 | 319 | 536 | 217 | 322 | 539 | 224 | 329 | 546 |
| D facility | 85% | 204 | 309 | 526 | 205 | 310 | 527 | 207 | 312 | 529 | 210 | 315 | 532 | 213 | 318 | 535 | 216 | 321 | 538 | 222 | 327 | 544 |
| D+coverage gated facility (calibrated stress) | 60% | 204 | 309 | 526 | 205 | 310 | 527 | 208 | 313 | 530 | 213 | 318 | 535 | 217 | 322 | 539 | 222 | 327 | 544 | 231 | 336 | 553 |
| D+coverage gated facility (calibrated stress) | 70% | 215 | 317 | 527 | 209 | 313 | 527 | 208 | 313 | 530 | 212 | 317 | 534 | 215 | 320 | 537 | 219 | 324 | 541 | 227 | 332 | 549 |
| D+coverage gated facility (calibrated stress) | 75% | 0 | 0 | 0 | 1 | 1 | 1 | 4 | 4 | 4 | 212 | 317 | 534 | 215 | 320 | 537 | 218 | 323 | 540 | 225 | 330 | 547 |
| D+coverage gated facility (calibrated stress) | 80% | 0 | 0 | 0 | 1 | 1 | 1 | 4 | 4 | 4 | 8 | 8 | 8 | 215 | 320 | 537 | 217 | 322 | 539 | 224 | 329 | 546 |
| D+coverage gated facility (calibrated stress) | 85% | 0 | 0 | 0 | 1 | 1 | 1 | 4 | 4 | 4 | 8 | 8 | 8 | 12 | 12 | 12 | 216 | 321 | 538 | 222 | 327 | 544 |
| D+coverage gated facility (15% stress) | 60% | 204 | 309 | 526 | 205 | 310 | 527 | 208 | 313 | 530 | 213 | 318 | 535 | 217 | 322 | 539 | 222 | 327 | 544 | 231 | 336 | 553 |
| D+coverage gated facility (15% stress) | 70% | 215 | 317 | 527 | 209 | 313 | 527 | 208 | 313 | 530 | 211 | 316 | 533 | 215 | 320 | 537 | 219 | 324 | 541 | 227 | 332 | 549 |
| D+coverage gated facility (15% stress) | 75% | 0 | 0 | 0 | 1 | 1 | 1 | 4 | 4 | 4 | 8 | 8 | 8 | 214 | 319 | 536 | 218 | 323 | 540 | 225 | 330 | 547 |
| D+coverage gated facility (15% stress) | 80% | 0 | 0 | 0 | 1 | 1 | 1 | 4 | 4 | 4 | 8 | 8 | 8 | 12 | 12 | 12 | 217 | 322 | 539 | 224 | 329 | 546 |
| D+coverage gated facility (15% stress) | 85% | 0 | 0 | 0 | 1 | 1 | 1 | 4 | 4 | 4 | 8 | 8 | 8 | 12 | 12 | 12 | 216 | 321 | 538 | 222 | 327 | 544 |

## 2. Unresolved exposure and worst LTV at the open

Unresolved exposure (USD-h): the debt of each position still above its LLTV at the Monday open times the hours from when it first became liquidatable to the open, summed over the run (D-97). Worst LTV at the open (bp): the highest LTV at the open among the unresolved positions of any scenario (0 when none; PROVISIONAL D-122).

Unresolved exposure (USD-h):

| Strategy | Impact | lltvBoost 60% | lltvBoost 70% | lltvBoost 75% | lltvBoost 80% | lltvBoost 85% |
| --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.5x | 692778125.00 | 858472500.00 | 944432500.00 | 1318387500.00 | 1463624375.00 |
| A frozen feed | 1x | 874798125.00 | 1091012500.00 | 1194042500.00 | 1318387500.00 | 2033231875.00 |
| A frozen feed | 2x | 874798125.00 | 1492663750.00 | 1660356250.00 | 1849503750.00 | 2033231875.00 |
| A-partial restore-to-target | 0.5x | 65880000.00 | 214365000.00 | 416310000.00 | 516698335.54 | 725154537.74 |
| A-partial restore-to-target | 1x | 65880000.00 | 214365000.00 | 416310000.00 | 516698335.54 | 1128665225.06 |
| A-partial restore-to-target | 2x | 65880000.00 | 299090000.00 | 592360000.00 | 882786131.58 | 1128665225.06 |
| B blocked until open | 0.5x | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| B blocked until open | 1x | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| B blocked until open | 2x | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| C static LTV cap | 0.5x | 605328750.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| C static LTV cap | 1x | 744468750.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| C static LTV cap | 2x | 744468750.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| E 24/7 continuous | 0.5x | 1386168125.00 | 1681777500.00 | 1829494375.00 | 2534324375.00 | 2795708750.00 |
| E 24/7 continuous | 1x | 1729368125.00 | 2106327500.00 | 2284854375.00 | 2534324375.00 | 4226893750.00 |
| E 24/7 continuous | 2x | 1729368125.00 | 3078085000.00 | 3413534375.00 | 3851881875.00 | 4226893750.00 |
| D facility | n/a | 457550819.69 | 562329366.03 | 625418747.20 | 918213066.97 | 1074197579.42 |
| D+coverage gated facility (calibrated stress) | n/a | 457550819.69 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | n/a | 457550819.69 | 0.00 | 0.00 | 0.00 | 0.00 |

Worst LTV at the open (bp):

| Strategy | Impact | lltvBoost 60% | lltvBoost 70% | lltvBoost 75% | lltvBoost 80% | lltvBoost 85% |
| --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.5x | 6739 | 7863 | 8424 | 9203 | 9779 |
| A frozen feed | 1x | 6902 | 8053 | 8628 | 9203 | 9779 |
| A frozen feed | 2x | 6902 | 8053 | 8628 | 9203 | 9779 |
| A-partial restore-to-target | 0.5x | 6739 | 7863 | 8424 | 8986 | 9779 |
| A-partial restore-to-target | 1x | 6739 | 7863 | 8424 | 8986 | 9779 |
| A-partial restore-to-target | 2x | 6739 | 7863 | 8424 | 8986 | 9779 |
| B blocked until open | 0.5x | 0 | 0 | 0 | 0 | 0 |
| B blocked until open | 1x | 0 | 0 | 0 | 0 | 0 |
| B blocked until open | 2x | 0 | 0 | 0 | 0 | 0 |
| C static LTV cap | 0.5x | 6739 | 0 | 0 | 0 | 0 |
| C static LTV cap | 1x | 6902 | 0 | 0 | 0 | 0 |
| C static LTV cap | 2x | 6902 | 0 | 0 | 0 | 0 |
| E 24/7 continuous | 0.5x | 6679 | 7793 | 8349 | 9203 | 9779 |
| E 24/7 continuous | 1x | 6902 | 8053 | 8628 | 9203 | 9779 |
| E 24/7 continuous | 2x | 6902 | 8053 | 8628 | 9203 | 9779 |
| D facility | n/a | 6355 | 7414 | 9375 | 10427 | 15000 |
| D+coverage gated facility (calibrated stress) | n/a | 6355 | 0 | 0 | 0 | 0 |
| D+coverage gated facility (15% stress) | n/a | 6355 | 0 | 0 | 0 | 0 |

## 3. Highest LLTV with zero bad debt

The highest swept lltvBoost such that it and every lower swept lltvBoost have zero bad debt (zero over every scenario of the run), per strategy and capacity level. The baselines do not depend on the capacity, so their cells repeat; D and D+coverage are read at the 500 bp reference discount. "none" means bad debt already at the lowest lltvBoost.

| Strategy | Impact | Capacity 5% | Capacity 10% | Capacity 25% | Capacity 50% | Capacity 75% (capital-heavy) | Capacity 100% (capital-heavy) | Capacity 150% (capital-heavy) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.5x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| A frozen feed | 1x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| A frozen feed | 2x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| A-partial restore-to-target | 0.5x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| A-partial restore-to-target | 1x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| A-partial restore-to-target | 2x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| B blocked until open | 0.5x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| B blocked until open | 1x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| B blocked until open | 2x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| C static LTV cap | 0.5x | 85% | 85% | 85% | 85% | 85% | 85% | 85% |
| C static LTV cap | 1x | 85% | 85% | 85% | 85% | 85% | 85% | 85% |
| C static LTV cap | 2x | 85% | 85% | 85% | 85% | 85% | 85% | 85% |
| E 24/7 continuous | 0.5x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| E 24/7 continuous | 1x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| E 24/7 continuous | 2x | 70% | 70% | 70% | 70% | 70% | 70% | 70% |
| D facility | n/a | 85% | 80% | 80% | 75% | 75% | 75% | 75% |
| D+coverage gated facility (calibrated stress) | n/a | 85% | 85% | 85% | 85% | 75% | 75% | 75% |
| D+coverage gated facility (15% stress) | n/a | 85% | 85% | 85% | 85% | 85% | 75% | 75% |

## 4. Provider P&L after hedging

Aggregate provider P&L in USD over every scenario of the run, per discount and hedging cost (bp of seized value, applied to the fill notional). For D and D+coverage the first table includes the commitment fees providers earn whether or not their capacity is used, the second excludes them (discount captured minus hedging cost, on fills only). Every negative cell is flagged [NEG].

Facility providers, including fees:

| Strategy | lltvBoost | Capacity | 200 bp discount, 0 bp hedging | 200 bp discount, 50 bp hedging | 200 bp discount, 150 bp hedging | 300 bp discount, 0 bp hedging | 300 bp discount, 50 bp hedging | 300 bp discount, 150 bp hedging | 500 bp discount, 0 bp hedging | 500 bp discount, 50 bp hedging | 500 bp discount, 150 bp hedging |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D facility | 60% | 5% | 699924.88 | 537522.24 | 212716.96 | 1031245.61 | 870499.57 | 549007.48 | 1693884.23 | 1536451.39 | 1221585.70 |
| D facility | 60% | 10% | 1062690.86 | 820346.28 | 335657.13 | 1568241.52 | 1326583.23 | 843266.65 | 2604267.47 | 2363823.79 | 1882936.43 |
| D facility | 60% | 25% | 732375.95 | 597839.56 | 328766.78 | 1026546.32 | 890208.76 | 617533.65 | 1658964.77 | 1518763.60 | 1238361.26 |
| D facility | 60% | 50% | 911516.59 | 777938.77 | 510783.13 | 1203596.37 | 1068233.62 | 797508.11 | 1831567.90 | 1692367.54 | 1413966.83 |
| D facility | 60% | 75% (capital-heavy) | 1094654.59 | 961076.77 | 693921.13 | 1386734.37 | 1251371.62 | 980646.11 | 2014705.90 | 1875505.54 | 1597104.83 |
| D facility | 60% | 100% (capital-heavy) | 1277792.59 | 1144214.77 | 877059.13 | 1569872.37 | 1434509.62 | 1163784.11 | 2197843.90 | 2058643.54 | 1780242.83 |
| D facility | 60% | 150% (capital-heavy) | 1644068.59 | 1510490.77 | 1243335.13 | 1936148.37 | 1800785.62 | 1530060.11 | 2564119.90 | 2424919.54 | 2146518.83 |
| D facility | 70% | 5% | 700125.18 | 537706.64 | 212869.57 | 1031446.05 | 870684.11 | 549160.23 | 1694084.52 | 1536635.78 | 1221738.29 |
| D facility | 70% | 10% | 1245151.38 | 958170.01 | 384207.27 | 1848491.79 | 1561559.50 | 987694.91 | 3093994.52 | 2807033.80 | 2233112.35 |
| D facility | 70% | 25% | 1012643.21 | 809493.18 | 403193.12 | 1467732.39 | 1260093.69 | 844816.29 | 2478216.52 | 2260188.17 | 1824131.48 |
| D facility | 70% | 50% | 1186484.46 | 985540.72 | 583653.26 | 1635020.20 | 1429912.25 | 1019696.35 | 2621768.21 | 2407498.82 | 1978960.05 |
| D facility | 70% | 75% (capital-heavy) | 1369608.89 | 1168667.27 | 766784.02 | 1818139.30 | 1613032.75 | 1202819.65 | 2804906.21 | 2590636.82 | 2162098.05 |
| D facility | 70% | 100% (capital-heavy) | 1552746.89 | 1351805.27 | 949922.02 | 2001277.30 | 1796170.75 | 1385957.65 | 2988044.21 | 2773774.82 | 2345236.05 |
| D facility | 70% | 150% (capital-heavy) | 1919022.89 | 1718081.27 | 1316198.02 | 2367553.30 | 2162446.75 | 1752233.65 | 3354320.21 | 3140050.82 | 2711512.05 |
| D facility | 75% | 5% | 700165.20 | 537743.22 | 212899.26 | 1031484.50 | 870719.12 | 549188.36 | 1694123.59 | 1536671.41 | 1221767.05 |
| D facility | 75% | 10% | 1319716.80 | 1014481.56 | 404011.08 | 1957481.68 | 1652936.58 | 1043846.40 | 3260365.70 | 2957601.05 | 2352071.75 |
| D facility | 75% | 25% | 1197472.24 | 949026.52 | 452135.08 | 1763057.91 | 1507668.68 | 996890.24 | 3009454.80 | 2740957.41 | 2203962.62 |
| D facility | 75% | 50% | 1357790.26 | 1114914.11 | 629161.81 | 1908474.16 | 1659174.51 | 1160575.21 | 3141969.24 | 2878280.76 | 2350903.79 |
| D facility | 75% | 75% (capital-heavy) | 1540749.08 | 1297878.11 | 812136.17 | 2091476.91 | 1842180.78 | 1343588.52 | 3325107.24 | 3061418.76 | 2534041.79 |
| D facility | 75% | 100% (capital-heavy) | 1723887.08 | 1481016.11 | 995274.17 | 2274614.91 | 2025318.78 | 1526726.52 | 3508245.24 | 3244556.76 | 2717179.79 |
| D facility | 75% | 150% (capital-heavy) | 2090163.08 | 1847292.11 | 1361550.17 | 2640890.91 | 2391594.78 | 1893002.52 | 3874521.24 | 3610832.76 | 3083455.79 |
| D facility | 80% | 5% | 699829.07 | 537431.56 | 212636.53 | 1031148.45 | 870407.53 | 548925.70 | 1693788.54 | 1536360.83 | 1221505.39 |
| D facility | 80% | 10% | 1380344.24 | 1060231.12 | 420004.87 | 2050214.89 | 1730665.48 | 1091566.66 | 3387159.95 | 3072346.40 | 2442719.32 |
| D facility | 80% | 25% | 1490510.60 | 1170293.31 | 529858.74 | 2231548.80 | 1900431.97 | 1238198.33 | 3919253.62 | 3564328.18 | 2854477.30 |
| D facility | 80% | 50% | 1658901.00 | 1342267.47 | 709000.40 | 2393147.04 | 2065499.97 | 1410205.85 | 4081910.28 | 3728932.10 | 3022975.76 |
| D facility | 80% | 75% (capital-heavy) | 1841990.25 | 1525326.04 | 891997.62 | 2576365.17 | 2248686.69 | 1593329.73 | 4265001.22 | 3912022.81 | 3206065.99 |
| D facility | 80% | 100% (capital-heavy) | 2025084.90 | 1708420.46 | 1075091.59 | 2759455.66 | 2431776.95 | 1776419.51 | 4448139.22 | 4095160.81 | 3389203.99 |
| D facility | 80% | 150% (capital-heavy) | 2391360.90 | 2074696.46 | 1441367.59 | 3125731.66 | 2798052.95 | 2142695.51 | 4814415.22 | 4461436.81 | 3755479.99 |
| D facility | 85% | 5% | 700023.82 | 537614.21 | 212795.01 | 1031343.24 | 870590.23 | 549084.23 | 1693983.26 | 1536543.45 | 1221663.84 |
| D facility | 85% | 10% | 1399282.99 | 1074529.45 | 425022.36 | 2061922.51 | 1740482.16 | 1097601.47 | 3387201.54 | 3072387.58 | 2442759.68 |
| D facility | 85% | 25% | 1976296.21 | 1537108.74 | 658733.78 | 3014651.87 | 2556956.92 | 1641567.02 | 5485418.09 | 4981713.71 | 3974304.95 |
| D facility | 85% | 50% | 2172499.74 | 1730105.15 | 845315.98 | 3237213.11 | 2773145.31 | 1845009.71 | 5788462.69 | 5273366.60 | 4243174.43 |
| D facility | 85% | 75% (capital-heavy) | 2352974.88 | 1911153.72 | 1027511.40 | 3413689.87 | 2950658.00 | 2024594.26 | 5958953.23 | 5445049.38 | 4417241.67 |
| D facility | 85% | 100% (capital-heavy) | 2535932.41 | 2094110.33 | 1210466.18 | 3596695.82 | 3133663.28 | 2207598.19 | 6142091.23 | 5628187.38 | 4600379.67 |
| D facility | 85% | 150% (capital-heavy) | 2902208.41 | 2460386.33 | 1576742.18 | 3962971.82 | 3499939.28 | 2573874.19 | 6508367.23 | 5994463.38 | 4966655.67 |
| D+coverage gated facility (calibrated stress) | 60% | 5% | 699924.88 | 537522.24 | 212716.96 | 1031245.61 | 870499.57 | 549007.48 | 1693884.23 | 1536451.39 | 1221585.70 |
| D+coverage gated facility (calibrated stress) | 60% | 10% | 1062690.86 | 820346.28 | 335657.13 | 1568241.52 | 1326583.23 | 843266.65 | 2604267.47 | 2363823.79 | 1882936.43 |
| D+coverage gated facility (calibrated stress) | 60% | 25% | 732375.95 | 597839.56 | 328766.78 | 1026546.32 | 890208.76 | 617533.65 | 1658964.77 | 1518763.60 | 1238361.26 |
| D+coverage gated facility (calibrated stress) | 60% | 50% | 911516.59 | 777938.77 | 510783.13 | 1203596.37 | 1068233.62 | 797508.11 | 1831567.90 | 1692367.54 | 1413966.83 |
| D+coverage gated facility (calibrated stress) | 60% | 75% (capital-heavy) | 1094654.59 | 961076.77 | 693921.13 | 1386734.37 | 1251371.62 | 980646.11 | 2014705.90 | 1875505.54 | 1597104.83 |
| D+coverage gated facility (calibrated stress) | 60% | 100% (capital-heavy) | 1277792.59 | 1144214.77 | 877059.13 | 1569872.37 | 1434509.62 | 1163784.11 | 2197843.90 | 2058643.54 | 1780242.83 |
| D+coverage gated facility (calibrated stress) | 60% | 150% (capital-heavy) | 1644068.59 | 1510490.77 | 1243335.13 | 1936148.37 | 1800785.62 | 1530060.11 | 2564119.90 | 2424919.54 | 2146518.83 |
| D+coverage gated facility (calibrated stress) | 70% | 5% | 43211.63 | 41688.03 | 38640.84 | 46222.74 | 44714.20 | 41697.11 | 52243.74 | 50765.30 | 47808.42 |
| D+coverage gated facility (calibrated stress) | 70% | 10% | 85791.47 | 82797.93 | 76810.85 | 91812.55 | 88849.12 | 82922.25 | 103854.72 | 100951.50 | 95145.05 |
| D+coverage gated facility (calibrated stress) | 70% | 25% | 202058.13 | 197447.14 | 188225.18 | 212320.59 | 207615.21 | 198204.44 | 234880.41 | 229967.25 | 220140.94 |
| D+coverage gated facility (calibrated stress) | 70% | 50% | 525602.28 | 486574.68 | 408519.48 | 612718.08 | 572882.30 | 493210.76 | 804342.21 | 762728.30 | 679500.47 |
| D+coverage gated facility (calibrated stress) | 70% | 75% (capital-heavy) | 1369608.89 | 1168667.27 | 766784.02 | 1818139.30 | 1613032.75 | 1202819.65 | 2804906.21 | 2590636.82 | 2162098.05 |
| D+coverage gated facility (calibrated stress) | 70% | 100% (capital-heavy) | 1552746.89 | 1351805.27 | 949922.02 | 2001277.30 | 1796170.75 | 1385957.65 | 2988044.21 | 2773774.82 | 2345236.05 |
| D+coverage gated facility (calibrated stress) | 70% | 150% (capital-heavy) | 1919022.89 | 1718081.27 | 1316198.02 | 2367553.30 | 2162446.75 | 1752233.65 | 3354320.21 | 3140050.82 | 2711512.05 |
| D+coverage gated facility (calibrated stress) | 75% | 5% | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 |
| D+coverage gated facility (calibrated stress) | 75% | 10% | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 |
| D+coverage gated facility (calibrated stress) | 75% | 25% | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 |
| D+coverage gated facility (calibrated stress) | 75% | 50% | 533687.81 | 492716.76 | 410774.65 | 626537.01 | 584483.86 | 500377.57 | 834482.35 | 790005.12 | 701050.67 |
| D+coverage gated facility (calibrated stress) | 75% | 75% (capital-heavy) | 1086805.65 | 955150.82 | 691841.16 | 1385342.68 | 1250204.92 | 979929.39 | 2054065.63 | 1911126.10 | 1625247.04 |
| D+coverage gated facility (calibrated stress) | 75% | 100% (capital-heavy) | 1723887.08 | 1481016.11 | 995274.17 | 2274614.91 | 2025318.78 | 1526726.52 | 3508245.24 | 3244556.76 | 2717179.79 |
| D+coverage gated facility (calibrated stress) | 75% | 150% (capital-heavy) | 2090163.08 | 1847292.11 | 1361550.17 | 2640890.91 | 2391594.78 | 1893002.52 | 3874521.24 | 3610832.76 | 3083455.79 |
| D+coverage gated facility (calibrated stress) | 80% | 5% | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 |
| D+coverage gated facility (calibrated stress) | 80% | 10% | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 |
| D+coverage gated facility (calibrated stress) | 80% | 25% | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 |
| D+coverage gated facility (calibrated stress) | 80% | 50% | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 |
| D+coverage gated facility (calibrated stress) | 80% | 75% (capital-heavy) | 769541.62 | 715627.32 | 607798.74 | 894570.72 | 838782.35 | 727205.60 | 1181711.41 | 1121645.53 | 1001513.77 |
| D+coverage gated facility (calibrated stress) | 80% | 100% (capital-heavy) | 2025084.90 | 1708420.46 | 1075091.59 | 2759455.66 | 2431776.95 | 1776419.51 | 4448139.22 | 4095160.81 | 3389203.99 |
| D+coverage gated facility (calibrated stress) | 80% | 150% (capital-heavy) | 2391360.90 | 2074696.46 | 1441367.59 | 3125731.66 | 2798052.95 | 2142695.51 | 4814415.22 | 4461436.81 | 3755479.99 |
| D+coverage gated facility (calibrated stress) | 85% | 5% | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 |
| D+coverage gated facility (calibrated stress) | 85% | 10% | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 |
| D+coverage gated facility (calibrated stress) | 85% | 25% | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 |
| D+coverage gated facility (calibrated stress) | 85% | 50% | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 |
| D+coverage gated facility (calibrated stress) | 85% | 75% (capital-heavy) | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 |
| D+coverage gated facility (calibrated stress) | 85% | 100% (capital-heavy) | 2535932.41 | 2094110.33 | 1210466.18 | 3596695.82 | 3133663.28 | 2207598.19 | 6142091.23 | 5628187.38 | 4600379.67 |
| D+coverage gated facility (calibrated stress) | 85% | 150% (capital-heavy) | 2902208.41 | 2460386.33 | 1576742.18 | 3962971.82 | 3499939.28 | 2573874.19 | 6508367.23 | 5994463.38 | 4966655.67 |
| D+coverage gated facility (15% stress) | 60% | 5% | 699924.88 | 537522.24 | 212716.96 | 1031245.61 | 870499.57 | 549007.48 | 1693884.23 | 1536451.39 | 1221585.70 |
| D+coverage gated facility (15% stress) | 60% | 10% | 1062690.86 | 820346.28 | 335657.13 | 1568241.52 | 1326583.23 | 843266.65 | 2604267.47 | 2363823.79 | 1882936.43 |
| D+coverage gated facility (15% stress) | 60% | 25% | 732375.95 | 597839.56 | 328766.78 | 1026546.32 | 890208.76 | 617533.65 | 1658964.77 | 1518763.60 | 1238361.26 |
| D+coverage gated facility (15% stress) | 60% | 50% | 911516.59 | 777938.77 | 510783.13 | 1203596.37 | 1068233.62 | 797508.11 | 1831567.90 | 1692367.54 | 1413966.83 |
| D+coverage gated facility (15% stress) | 60% | 75% (capital-heavy) | 1094654.59 | 961076.77 | 693921.13 | 1386734.37 | 1251371.62 | 980646.11 | 2014705.90 | 1875505.54 | 1597104.83 |
| D+coverage gated facility (15% stress) | 60% | 100% (capital-heavy) | 1277792.59 | 1144214.77 | 877059.13 | 1569872.37 | 1434509.62 | 1163784.11 | 2197843.90 | 2058643.54 | 1780242.83 |
| D+coverage gated facility (15% stress) | 60% | 150% (capital-heavy) | 1644068.59 | 1510490.77 | 1243335.13 | 1936148.37 | 1800785.62 | 1530060.11 | 2564119.90 | 2424919.54 | 2146518.83 |
| D+coverage gated facility (15% stress) | 70% | 5% | 43211.63 | 41688.03 | 38640.84 | 46222.74 | 44714.20 | 41697.11 | 52243.74 | 50765.30 | 47808.42 |
| D+coverage gated facility (15% stress) | 70% | 10% | 85791.47 | 82797.93 | 76810.85 | 91812.55 | 88849.12 | 82922.25 | 103854.72 | 100951.50 | 95145.05 |
| D+coverage gated facility (15% stress) | 70% | 25% | 202058.13 | 197447.14 | 188225.18 | 212320.59 | 207615.21 | 198204.44 | 234880.41 | 229967.25 | 220140.94 |
| D+coverage gated facility (15% stress) | 70% | 50% | 1186484.46 | 985540.72 | 583653.26 | 1635020.20 | 1429912.25 | 1019696.35 | 2621768.21 | 2407498.82 | 1978960.05 |
| D+coverage gated facility (15% stress) | 70% | 75% (capital-heavy) | 1369608.89 | 1168667.27 | 766784.02 | 1818139.30 | 1613032.75 | 1202819.65 | 2804906.21 | 2590636.82 | 2162098.05 |
| D+coverage gated facility (15% stress) | 70% | 100% (capital-heavy) | 1552746.89 | 1351805.27 | 949922.02 | 2001277.30 | 1796170.75 | 1385957.65 | 2988044.21 | 2773774.82 | 2345236.05 |
| D+coverage gated facility (15% stress) | 70% | 150% (capital-heavy) | 1919022.89 | 1718081.27 | 1316198.02 | 2367553.30 | 2162446.75 | 1752233.65 | 3354320.21 | 3140050.82 | 2711512.05 |
| D+coverage gated facility (15% stress) | 75% | 5% | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 |
| D+coverage gated facility (15% stress) | 75% | 10% | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 |
| D+coverage gated facility (15% stress) | 75% | 25% | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 |
| D+coverage gated facility (15% stress) | 75% | 50% | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 |
| D+coverage gated facility (15% stress) | 75% | 75% (capital-heavy) | 1540749.08 | 1297878.11 | 812136.17 | 2091476.91 | 1842180.78 | 1343588.52 | 3325107.24 | 3061418.76 | 2534041.79 |
| D+coverage gated facility (15% stress) | 75% | 100% (capital-heavy) | 1723887.08 | 1481016.11 | 995274.17 | 2274614.91 | 2025318.78 | 1526726.52 | 3508245.24 | 3244556.76 | 2717179.79 |
| D+coverage gated facility (15% stress) | 75% | 150% (capital-heavy) | 2090163.08 | 1847292.11 | 1361550.17 | 2640890.91 | 2391594.78 | 1893002.52 | 3874521.24 | 3610832.76 | 3083455.79 |
| D+coverage gated facility (15% stress) | 80% | 5% | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 |
| D+coverage gated facility (15% stress) | 80% | 10% | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 |
| D+coverage gated facility (15% stress) | 80% | 25% | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 |
| D+coverage gated facility (15% stress) | 80% | 50% | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 |
| D+coverage gated facility (15% stress) | 80% | 75% (capital-heavy) | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 |
| D+coverage gated facility (15% stress) | 80% | 100% (capital-heavy) | 2025084.90 | 1708420.46 | 1075091.59 | 2759455.66 | 2431776.95 | 1776419.51 | 4448139.22 | 4095160.81 | 3389203.99 |
| D+coverage gated facility (15% stress) | 80% | 150% (capital-heavy) | 2391360.90 | 2074696.46 | 1441367.59 | 3125731.66 | 2798052.95 | 2142695.51 | 4814415.22 | 4461436.81 | 3755479.99 |
| D+coverage gated facility (15% stress) | 85% | 5% | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 | 36652.60 |
| D+coverage gated facility (15% stress) | 85% | 10% | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 | 73280.20 |
| D+coverage gated facility (15% stress) | 85% | 25% | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 | 183163.00 |
| D+coverage gated facility (15% stress) | 85% | 50% | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 | 366301.00 |
| D+coverage gated facility (15% stress) | 85% | 75% (capital-heavy) | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 | 549439.00 |
| D+coverage gated facility (15% stress) | 85% | 100% (capital-heavy) | 2535932.41 | 2094110.33 | 1210466.18 | 3596695.82 | 3133663.28 | 2207598.19 | 6142091.23 | 5628187.38 | 4600379.67 |
| D+coverage gated facility (15% stress) | 85% | 150% (capital-heavy) | 2902208.41 | 2460386.33 | 1576742.18 | 3962971.82 | 3499939.28 | 2573874.19 | 6508367.23 | 5994463.38 | 4966655.67 |

Facility providers, excluding fees:

| Strategy | lltvBoost | Capacity | 200 bp discount, 0 bp hedging | 200 bp discount, 50 bp hedging | 200 bp discount, 150 bp hedging | 300 bp discount, 0 bp hedging | 300 bp discount, 50 bp hedging | 300 bp discount, 150 bp hedging | 500 bp discount, 0 bp hedging | 500 bp discount, 50 bp hedging | 500 bp discount, 150 bp hedging |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D facility | 60% | 5% | 663272.28 | 500869.64 | 176064.36 | 994593.01 | 833846.97 | 512354.88 | 1657231.63 | 1499798.79 | 1184933.10 |
| D facility | 60% | 10% | 989410.66 | 747066.08 | 262376.93 | 1494961.32 | 1253303.03 | 769986.45 | 2530987.27 | 2290543.59 | 1809656.23 |
| D facility | 60% | 25% | 549212.95 | 414676.56 | 145603.78 | 843383.32 | 707045.76 | 434370.65 | 1475801.77 | 1335600.60 | 1055198.26 |
| D facility | 60% | 50% | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D facility | 60% | 75% (capital-heavy) | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D facility | 60% | 100% (capital-heavy) | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D facility | 60% | 150% (capital-heavy) | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D facility | 70% | 5% | 663472.58 | 501054.04 | 176216.97 | 994793.45 | 834031.51 | 512507.63 | 1657431.92 | 1499983.18 | 1185085.69 |
| D facility | 70% | 10% | 1171871.18 | 884889.81 | 310927.07 | 1775211.59 | 1488279.30 | 914414.71 | 3020714.32 | 2733753.60 | 2159832.15 |
| D facility | 70% | 25% | 829480.21 | 626330.18 | 220030.12 | 1284569.39 | 1076930.69 | 661653.29 | 2295053.52 | 2077025.17 | 1640968.48 |
| D facility | 70% | 50% | 820183.46 | 619239.72 | 217352.26 | 1268719.20 | 1063611.25 | 653395.35 | 2255467.21 | 2041197.82 | 1612659.05 |
| D facility | 70% | 75% (capital-heavy) | 820169.89 | 619228.27 | 217345.02 | 1268700.30 | 1063593.75 | 653380.65 | 2255467.21 | 2041197.82 | 1612659.05 |
| D facility | 70% | 100% (capital-heavy) | 820169.89 | 619228.27 | 217345.02 | 1268700.30 | 1063593.75 | 653380.65 | 2255467.21 | 2041197.82 | 1612659.05 |
| D facility | 70% | 150% (capital-heavy) | 820169.89 | 619228.27 | 217345.02 | 1268700.30 | 1063593.75 | 653380.65 | 2255467.21 | 2041197.82 | 1612659.05 |
| D facility | 75% | 5% | 663512.60 | 501090.62 | 176246.66 | 994831.90 | 834066.52 | 512535.76 | 1657470.99 | 1500018.81 | 1185114.45 |
| D facility | 75% | 10% | 1246436.60 | 941201.36 | 330730.88 | 1884201.48 | 1579656.38 | 970566.20 | 3187085.50 | 2884320.85 | 2278791.55 |
| D facility | 75% | 25% | 1014309.24 | 765863.52 | 268972.08 | 1579894.91 | 1324505.68 | 813727.24 | 2826291.80 | 2557794.41 | 2020799.62 |
| D facility | 75% | 50% | 991489.26 | 748613.11 | 262860.81 | 1542173.16 | 1292873.51 | 794274.21 | 2775668.24 | 2511979.76 | 1984602.79 |
| D facility | 75% | 75% (capital-heavy) | 991310.08 | 748439.11 | 262697.17 | 1542037.91 | 1292741.78 | 794149.52 | 2775668.24 | 2511979.76 | 1984602.79 |
| D facility | 75% | 100% (capital-heavy) | 991310.08 | 748439.11 | 262697.17 | 1542037.91 | 1292741.78 | 794149.52 | 2775668.24 | 2511979.76 | 1984602.79 |
| D facility | 75% | 150% (capital-heavy) | 991310.08 | 748439.11 | 262697.17 | 1542037.91 | 1292741.78 | 794149.52 | 2775668.24 | 2511979.76 | 1984602.79 |
| D facility | 80% | 5% | 663176.47 | 500778.96 | 175983.93 | 994495.85 | 833754.93 | 512273.10 | 1657135.94 | 1499708.23 | 1184852.79 |
| D facility | 80% | 10% | 1307064.04 | 986950.92 | 346724.67 | 1976934.69 | 1657385.28 | 1018286.46 | 3313879.75 | 2999066.20 | 2369439.12 |
| D facility | 80% | 25% | 1307347.60 | 987130.31 | 346695.74 | 2048385.80 | 1717268.97 | 1055035.33 | 3736090.62 | 3381165.18 | 2671314.30 |
| D facility | 80% | 50% | 1292600.00 | 975966.47 | 342699.40 | 2026846.04 | 1699198.97 | 1043904.85 | 3715609.28 | 3362631.10 | 2656674.76 |
| D facility | 80% | 75% (capital-heavy) | 1292551.25 | 975887.04 | 342558.62 | 2026926.17 | 1699247.69 | 1043890.73 | 3715562.22 | 3362583.81 | 2656626.99 |
| D facility | 80% | 100% (capital-heavy) | 1292507.90 | 975843.46 | 342514.59 | 2026878.66 | 1699199.95 | 1043842.51 | 3715562.22 | 3362583.81 | 2656626.99 |
| D facility | 80% | 150% (capital-heavy) | 1292507.90 | 975843.46 | 342514.59 | 2026878.66 | 1699199.95 | 1043842.51 | 3715562.22 | 3362583.81 | 2656626.99 |
| D facility | 85% | 5% | 663371.22 | 500961.61 | 176142.41 | 994690.64 | 833937.63 | 512431.63 | 1657330.66 | 1499890.85 | 1185011.24 |
| D facility | 85% | 10% | 1326002.79 | 1001249.25 | 351742.16 | 1988642.31 | 1667201.96 | 1024321.27 | 3313921.34 | 2999107.38 | 2369479.48 |
| D facility | 85% | 25% | 1793133.21 | 1353945.74 | 475570.78 | 2831488.87 | 2373793.92 | 1458404.02 | 5302255.09 | 4798550.71 | 3791141.95 |
| D facility | 85% | 50% | 1806198.74 | 1363804.15 | 479014.98 | 2870912.11 | 2406844.31 | 1478708.71 | 5422161.69 | 4907065.60 | 3876873.43 |
| D facility | 85% | 75% (capital-heavy) | 1803535.88 | 1361714.72 | 478072.40 | 2864250.87 | 2401219.00 | 1475155.26 | 5409514.23 | 4895610.38 | 3867802.67 |
| D facility | 85% | 100% (capital-heavy) | 1803355.41 | 1361533.33 | 477889.18 | 2864118.82 | 2401086.28 | 1475021.19 | 5409514.23 | 4895610.38 | 3867802.67 |
| D facility | 85% | 150% (capital-heavy) | 1803355.41 | 1361533.33 | 477889.18 | 2864118.82 | 2401086.28 | 1475021.19 | 5409514.23 | 4895610.38 | 3867802.67 |
| D+coverage gated facility (calibrated stress) | 60% | 5% | 663272.28 | 500869.64 | 176064.36 | 994593.01 | 833846.97 | 512354.88 | 1657231.63 | 1499798.79 | 1184933.10 |
| D+coverage gated facility (calibrated stress) | 60% | 10% | 989410.66 | 747066.08 | 262376.93 | 1494961.32 | 1253303.03 | 769986.45 | 2530987.27 | 2290543.59 | 1809656.23 |
| D+coverage gated facility (calibrated stress) | 60% | 25% | 549212.95 | 414676.56 | 145603.78 | 843383.32 | 707045.76 | 434370.65 | 1475801.77 | 1335600.60 | 1055198.26 |
| D+coverage gated facility (calibrated stress) | 60% | 50% | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D+coverage gated facility (calibrated stress) | 60% | 75% (capital-heavy) | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D+coverage gated facility (calibrated stress) | 60% | 100% (capital-heavy) | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D+coverage gated facility (calibrated stress) | 60% | 150% (capital-heavy) | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D+coverage gated facility (calibrated stress) | 70% | 5% | 6559.03 | 5035.43 | 1988.24 | 9570.14 | 8061.60 | 5044.51 | 15591.14 | 14112.70 | 11155.82 |
| D+coverage gated facility (calibrated stress) | 70% | 10% | 12511.27 | 9517.73 | 3530.65 | 18532.35 | 15568.92 | 9642.05 | 30574.52 | 27671.30 | 21864.84 |
| D+coverage gated facility (calibrated stress) | 70% | 25% | 18895.13 | 14284.14 | 5062.18 | 29157.59 | 24452.21 | 15041.44 | 51717.41 | 46804.25 | 36977.94 |
| D+coverage gated facility (calibrated stress) | 70% | 50% | 159301.28 | 120273.68 | 42218.48 | 246417.08 | 206581.30 | 126909.76 | 438041.21 | 396427.30 | 313199.47 |
| D+coverage gated facility (calibrated stress) | 70% | 75% (capital-heavy) | 820169.89 | 619228.27 | 217345.02 | 1268700.30 | 1063593.75 | 653380.65 | 2255467.21 | 2041197.82 | 1612659.05 |
| D+coverage gated facility (calibrated stress) | 70% | 100% (capital-heavy) | 820169.89 | 619228.27 | 217345.02 | 1268700.30 | 1063593.75 | 653380.65 | 2255467.21 | 2041197.82 | 1612659.05 |
| D+coverage gated facility (calibrated stress) | 70% | 150% (capital-heavy) | 820169.89 | 619228.27 | 217345.02 | 1268700.30 | 1063593.75 | 653380.65 | 2255467.21 | 2041197.82 | 1612659.05 |
| D+coverage gated facility (calibrated stress) | 75% | 5% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 75% | 10% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 75% | 25% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 75% | 50% | 167386.81 | 126415.76 | 44473.65 | 260236.01 | 218182.86 | 134076.57 | 468181.35 | 423704.12 | 334749.67 |
| D+coverage gated facility (calibrated stress) | 75% | 75% (capital-heavy) | 537366.65 | 405711.82 | 142402.16 | 835903.68 | 700765.92 | 430490.39 | 1504626.63 | 1361687.10 | 1075808.04 |
| D+coverage gated facility (calibrated stress) | 75% | 100% (capital-heavy) | 991310.08 | 748439.11 | 262697.17 | 1542037.91 | 1292741.78 | 794149.52 | 2775668.24 | 2511979.76 | 1984602.79 |
| D+coverage gated facility (calibrated stress) | 75% | 150% (capital-heavy) | 991310.08 | 748439.11 | 262697.17 | 1542037.91 | 1292741.78 | 794149.52 | 2775668.24 | 2511979.76 | 1984602.79 |
| D+coverage gated facility (calibrated stress) | 80% | 5% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 80% | 10% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 80% | 25% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 80% | 50% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 80% | 75% (capital-heavy) | 220102.62 | 166188.32 | 58359.74 | 345131.72 | 289343.35 | 177766.60 | 632272.41 | 572206.53 | 452074.77 |
| D+coverage gated facility (calibrated stress) | 80% | 100% (capital-heavy) | 1292507.90 | 975843.46 | 342514.59 | 2026878.66 | 1699199.95 | 1043842.51 | 3715562.22 | 3362583.81 | 2656626.99 |
| D+coverage gated facility (calibrated stress) | 80% | 150% (capital-heavy) | 1292507.90 | 975843.46 | 342514.59 | 2026878.66 | 1699199.95 | 1043842.51 | 3715562.22 | 3362583.81 | 2656626.99 |
| D+coverage gated facility (calibrated stress) | 85% | 5% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 85% | 10% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 85% | 25% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 85% | 50% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 85% | 75% (capital-heavy) | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (calibrated stress) | 85% | 100% (capital-heavy) | 1803355.41 | 1361533.33 | 477889.18 | 2864118.82 | 2401086.28 | 1475021.19 | 5409514.23 | 4895610.38 | 3867802.67 |
| D+coverage gated facility (calibrated stress) | 85% | 150% (capital-heavy) | 1803355.41 | 1361533.33 | 477889.18 | 2864118.82 | 2401086.28 | 1475021.19 | 5409514.23 | 4895610.38 | 3867802.67 |
| D+coverage gated facility (15% stress) | 60% | 5% | 663272.28 | 500869.64 | 176064.36 | 994593.01 | 833846.97 | 512354.88 | 1657231.63 | 1499798.79 | 1184933.10 |
| D+coverage gated facility (15% stress) | 60% | 10% | 989410.66 | 747066.08 | 262376.93 | 1494961.32 | 1253303.03 | 769986.45 | 2530987.27 | 2290543.59 | 1809656.23 |
| D+coverage gated facility (15% stress) | 60% | 25% | 549212.95 | 414676.56 | 145603.78 | 843383.32 | 707045.76 | 434370.65 | 1475801.77 | 1335600.60 | 1055198.26 |
| D+coverage gated facility (15% stress) | 60% | 50% | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D+coverage gated facility (15% stress) | 60% | 75% (capital-heavy) | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D+coverage gated facility (15% stress) | 60% | 100% (capital-heavy) | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D+coverage gated facility (15% stress) | 60% | 150% (capital-heavy) | 545215.59 | 411637.77 | 144482.13 | 837295.37 | 701932.62 | 431207.11 | 1465266.90 | 1326066.54 | 1047665.83 |
| D+coverage gated facility (15% stress) | 70% | 5% | 6559.03 | 5035.43 | 1988.24 | 9570.14 | 8061.60 | 5044.51 | 15591.14 | 14112.70 | 11155.82 |
| D+coverage gated facility (15% stress) | 70% | 10% | 12511.27 | 9517.73 | 3530.65 | 18532.35 | 15568.92 | 9642.05 | 30574.52 | 27671.30 | 21864.84 |
| D+coverage gated facility (15% stress) | 70% | 25% | 18895.13 | 14284.14 | 5062.18 | 29157.59 | 24452.21 | 15041.44 | 51717.41 | 46804.25 | 36977.94 |
| D+coverage gated facility (15% stress) | 70% | 50% | 820183.46 | 619239.72 | 217352.26 | 1268719.20 | 1063611.25 | 653395.35 | 2255467.21 | 2041197.82 | 1612659.05 |
| D+coverage gated facility (15% stress) | 70% | 75% (capital-heavy) | 820169.89 | 619228.27 | 217345.02 | 1268700.30 | 1063593.75 | 653380.65 | 2255467.21 | 2041197.82 | 1612659.05 |
| D+coverage gated facility (15% stress) | 70% | 100% (capital-heavy) | 820169.89 | 619228.27 | 217345.02 | 1268700.30 | 1063593.75 | 653380.65 | 2255467.21 | 2041197.82 | 1612659.05 |
| D+coverage gated facility (15% stress) | 70% | 150% (capital-heavy) | 820169.89 | 619228.27 | 217345.02 | 1268700.30 | 1063593.75 | 653380.65 | 2255467.21 | 2041197.82 | 1612659.05 |
| D+coverage gated facility (15% stress) | 75% | 5% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 75% | 10% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 75% | 25% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 75% | 50% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 75% | 75% (capital-heavy) | 991310.08 | 748439.11 | 262697.17 | 1542037.91 | 1292741.78 | 794149.52 | 2775668.24 | 2511979.76 | 1984602.79 |
| D+coverage gated facility (15% stress) | 75% | 100% (capital-heavy) | 991310.08 | 748439.11 | 262697.17 | 1542037.91 | 1292741.78 | 794149.52 | 2775668.24 | 2511979.76 | 1984602.79 |
| D+coverage gated facility (15% stress) | 75% | 150% (capital-heavy) | 991310.08 | 748439.11 | 262697.17 | 1542037.91 | 1292741.78 | 794149.52 | 2775668.24 | 2511979.76 | 1984602.79 |
| D+coverage gated facility (15% stress) | 80% | 5% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 80% | 10% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 80% | 25% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 80% | 50% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 80% | 75% (capital-heavy) | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 80% | 100% (capital-heavy) | 1292507.90 | 975843.46 | 342514.59 | 2026878.66 | 1699199.95 | 1043842.51 | 3715562.22 | 3362583.81 | 2656626.99 |
| D+coverage gated facility (15% stress) | 80% | 150% (capital-heavy) | 1292507.90 | 975843.46 | 342514.59 | 2026878.66 | 1699199.95 | 1043842.51 | 3715562.22 | 3362583.81 | 2656626.99 |
| D+coverage gated facility (15% stress) | 85% | 5% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 85% | 10% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 85% | 25% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 85% | 50% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 85% | 75% (capital-heavy) | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| D+coverage gated facility (15% stress) | 85% | 100% (capital-heavy) | 1803355.41 | 1361533.33 | 477889.18 | 2864118.82 | 2401086.28 | 1475021.19 | 5409514.23 | 4895610.38 | 3867802.67 |
| D+coverage gated facility (15% stress) | 85% | 150% (capital-heavy) | 1803355.41 | 1361533.33 | 477889.18 | 2864118.82 | 2401086.28 | 1475021.19 | 5409514.23 | 4895610.38 | 3867802.67 |

Baseline liquidators (the bonus replaces the discount; impact 1x), aggregate P&L after hedging:

| Strategy | lltvBoost | 0 bp hedging | 50 bp hedging | 150 bp hedging |
| --- | --- | --- | --- | --- |
| A frozen feed | 60% | 5465564.16 | 5129561.28 | 4457555.50 |
| A frozen feed | 70% | 4082584.33 | 3678431.66 | 2870126.32 |
| A frozen feed | 75% | 3097451.28 | 2654629.68 | 1768986.48 |
| A frozen feed | 80% | 1998869.75 | 1510319.53 | 533219.10 |
| A frozen feed | 85% | 1187069.06 | 1012929.06 | 664649.06 |
| A-partial restore-to-target | 60% | 4334065.39 | 4146336.96 | 3770880.10 |
| A-partial restore-to-target | 70% | 4249041.57 | 3990152.40 | 3472374.05 |
| A-partial restore-to-target | 75% | 3335065.82 | 3066015.58 | 2527915.09 |
| A-partial restore-to-target | 80% | 2696324.61 | 2360771.78 | 1689666.11 |
| A-partial restore-to-target | 85% | 2089968.73 | 1807223.88 | 1241734.18 |
| B blocked until open | 60% | 16104030.19 | 15423259.68 | 14061718.66 |
| B blocked until open | 70% | 15485839.09 | 14608939.64 | 12855140.73 |
| B blocked until open | 75% | 14243880.35 | 13271679.54 | 11327277.92 |
| B blocked until open | 80% | 12478656.60 | 11408300.86 | 9267589.40 |
| B blocked until open | 85% | 10236947.02 | 9054066.22 | 6688304.62 |
| C static LTV cap | 60% | 3323784.08 | 3122660.00 | 2720411.85 |
| C static LTV cap | 70% | 2373.60 | 2241.73 | 1977.99 |
| C static LTV cap | 75% | 0.00 | 0.00 | 0.00 |
| C static LTV cap | 80% | 0.00 | 0.00 | 0.00 |
| C static LTV cap | 85% | 0.00 | 0.00 | 0.00 |
| E 24/7 continuous | 60% | 5660839.26 | 5311314.40 | 4612264.69 |
| E 24/7 continuous | 70% | 4233780.54 | 3809627.89 | 2961322.58 |
| E 24/7 continuous | 75% | 3193772.74 | 2729763.54 | 1801745.14 |
| E 24/7 continuous | 80% | 2042285.36 | 1525810.39 | 492860.46 |
| E 24/7 continuous | 85% | 1187069.06 | 1012929.06 | 664649.06 |

## 5. Coverage and residual risk

Coverage per weekend and asset (FR-COV-01): committed capacity over the stress sale at the window start, in bp, at capacity 5% / 10% / 25% / 50% / 75% (capital-heavy) / 100% (capital-heavy) / 150% (capital-heavy) (a * marks a value below the minimum of 10000 bp, where D+coverage caps the book at lltvBase). Each scenario is one closure of one asset. One table per stress level: the asset's calibrated drop (table in the introduction) and the 15% sensitivity.

Coverage at the calibrated stress:

| Scenario | lltvBoost 60% | lltvBoost 70% | lltvBoost 75% | lltvBoost 80% | lltvBoost 85% |
| --- | --- | --- | --- | --- | --- |
| COIN 2025-11-28 | 1765* / 3531* / 8828* / 17656 / 26484 / 35312 / 52968 | 971* / 1942* / 4855* / 9710* / 14566 / 19421 / 29132 | 721* / 1442* / 3606* / 7213* / 10820 / 14427 / 21641 | 571* / 1143* / 2859* / 5718* / 8578* / 11437 / 17156 | 501* / 1002* / 2507* / 5014* / 7522* / 10029 / 15044 |
| MSTR 2025-11-28 | 1123* / 2247* / 5617* / 11235 / 16852 / 22470 / 33705 | 679* / 1358* / 3395* / 6790* / 10185 / 13580 / 20371 | 556* / 1112* / 2782* / 5564* / 8347* / 11129 / 16694 | 501* / 1002* / 2505* / 5011* / 7517* / 10023 / 15035 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| COIN 2026-01-16 | 1765* / 3531* / 8828* / 17656 / 26484 / 35312 / 52968 | 971* / 1942* / 4855* / 9710* / 14566 / 19421 / 29132 | 721* / 1442* / 3606* / 7213* / 10820 / 14427 / 21641 | 571* / 1143* / 2859* / 5718* / 8578* / 11437 / 17156 | 501* / 1002* / 2507* / 5014* / 7522* / 10029 / 15044 |
| META 2026-01-16 | 1539* / 3078* / 7696* / 15392 / 23089 / 30785 / 46178 | 930* / 1860* / 4651* / 9303* / 13954 / 18606 / 27909 | 695* / 1391* / 3479* / 6959* / 10439 / 13918 / 20878 | 560* / 1120* / 2800* / 5600* / 8401* / 11201 / 16802 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| MSTR 2026-01-16 | 1123* / 2247* / 5617* / 11235 / 16852 / 22470 / 33705 | 679* / 1358* / 3395* / 6790* / 10185 / 13580 / 20371 | 556* / 1112* / 2782* / 5564* / 8347* / 11129 / 16694 | 501* / 1002* / 2505* / 5011* / 7517* / 10023 / 15035 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| NVDA 2026-01-16 | 1267* / 2535* / 6339* / 12679 / 19019 / 25359 / 38039 | 766* / 1532* / 3831* / 7663* / 11495 / 15327 / 22990 | 600* / 1200* / 3000* / 6001* / 9001* / 12002 / 18003 | 516* / 1033* / 2583* / 5167* / 7751* / 10335 / 15503 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| TSLA 2026-01-16 | 2224* / 4448* / 11122 / 22244 / 33366 / 44488 / 66732 | 1375* / 2750* / 6877* / 13754 / 20631 / 27508 / 41262 | 1031* / 2062* / 5155* / 10310 / 15466 / 20621 / 30932 | 681* / 1363* / 3407* / 6815* / 10223 / 13631 / 20447 | 546* / 1092* / 2730* / 5461* / 8192* / 10923 / 16385 |
| COIN 2026-01-30 | 1765* / 3531* / 8828* / 17656 / 26484 / 35312 / 52968 | 971* / 1942* / 4855* / 9710* / 14566 / 19421 / 29132 | 721* / 1442* / 3606* / 7213* / 10820 / 14427 / 21641 | 571* / 1143* / 2859* / 5718* / 8578* / 11437 / 17156 | 501* / 1002* / 2507* / 5014* / 7522* / 10029 / 15044 |
| META 2026-01-30 | 1539* / 3078* / 7696* / 15392 / 23089 / 30785 / 46178 | 930* / 1860* / 4651* / 9303* / 13954 / 18606 / 27909 | 695* / 1391* / 3479* / 6959* / 10439 / 13918 / 20878 | 560* / 1120* / 2800* / 5600* / 8401* / 11201 / 16802 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| MSTR 2026-01-30 | 1123* / 2247* / 5617* / 11235 / 16852 / 22470 / 33705 | 679* / 1358* / 3395* / 6790* / 10185 / 13580 / 20371 | 556* / 1112* / 2782* / 5564* / 8347* / 11129 / 16694 | 501* / 1002* / 2505* / 5011* / 7517* / 10023 / 15035 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| NVDA 2026-01-30 | 1267* / 2535* / 6339* / 12679 / 19019 / 25359 / 38039 | 766* / 1532* / 3831* / 7663* / 11495 / 15327 / 22990 | 600* / 1200* / 3000* / 6001* / 9001* / 12002 / 18003 | 516* / 1033* / 2583* / 5167* / 7751* / 10335 / 15503 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| TSLA 2026-01-30 | 2224* / 4448* / 11122 / 22244 / 33366 / 44488 / 66732 | 1375* / 2750* / 6877* / 13754 / 20631 / 27508 / 41262 | 1031* / 2062* / 5155* / 10310 / 15466 / 20621 / 30932 | 681* / 1363* / 3407* / 6815* / 10223 / 13631 / 20447 | 546* / 1092* / 2730* / 5461* / 8192* / 10923 / 16385 |
| COIN 2026-02-06 | 1765* / 3531* / 8828* / 17656 / 26484 / 35312 / 52968 | 971* / 1942* / 4855* / 9710* / 14566 / 19421 / 29132 | 721* / 1442* / 3606* / 7213* / 10820 / 14427 / 21641 | 571* / 1143* / 2859* / 5718* / 8578* / 11437 / 17156 | 501* / 1002* / 2507* / 5014* / 7522* / 10029 / 15044 |
| MSTR 2026-02-06 | 1123* / 2247* / 5617* / 11235 / 16852 / 22470 / 33705 | 679* / 1358* / 3395* / 6790* / 10185 / 13580 / 20371 | 556* / 1112* / 2782* / 5564* / 8347* / 11129 / 16694 | 501* / 1002* / 2505* / 5011* / 7517* / 10023 / 15035 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| COIN 2026-03-06 | 1765* / 3531* / 8828* / 17656 / 26484 / 35312 / 52968 | 971* / 1942* / 4855* / 9710* / 14566 / 19421 / 29132 | 721* / 1442* / 3606* / 7213* / 10820 / 14427 / 21641 | 571* / 1143* / 2859* / 5718* / 8578* / 11437 / 17156 | 501* / 1002* / 2507* / 5014* / 7522* / 10029 / 15044 |
| MSTR 2026-03-06 | 1123* / 2247* / 5617* / 11235 / 16852 / 22470 / 33705 | 679* / 1358* / 3395* / 6790* / 10185 / 13580 / 20371 | 556* / 1112* / 2782* / 5564* / 8347* / 11129 / 16694 | 501* / 1002* / 2505* / 5011* / 7517* / 10023 / 15035 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| COIN 2026-04-17 | 1774* / 3549* / 8874* / 17749 / 26624 / 35499 / 53248 | 976* / 1953* / 4884* / 9768* / 14652 / 19536 / 29304 | 725* / 1451* / 3628* / 7256* / 10884 / 14512 / 21768 | 574* / 1148* / 2870* / 5740* / 8611* / 11481 / 17222 | 502* / 1004* / 2511* / 5023* / 7535* / 10047 / 15070 |
| MSTR 2026-04-17 | 1121* / 2243* / 5608* / 11216 / 16825 / 22433 / 33650 | 677* / 1355* / 3389* / 6779* / 10169 / 13558 / 20338 | 555* / 1111* / 2779* / 5559* / 8338* / 11118 / 16677 | 500* / 1001* / 2504* / 5009* / 7514* / 10019 / 15028 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| COIN 2026-05-15 | 1761* / 3522* / 8805* / 17611 / 26417 / 35223 / 52835 | 968* / 1936* / 4841* / 9683* / 14525 / 19367 / 29051 | 719* / 1438* / 3596* / 7193* / 10790 / 14387 / 21581 | 570* / 1141* / 2854* / 5708* / 8562* / 11416 / 17125 | 501* / 1002* / 2505* / 5010* / 7515* / 10021 / 15031 |
| MSTR 2026-05-15 | 1125* / 2250* / 5626* / 11252 / 16878 / 22504 / 33757 | 680* / 1360* / 3400* / 6800* / 10201 / 13601 / 20402 | 557* / 1114* / 2785* / 5570* / 8355* / 11140 / 16711 | 501* / 1002* / 2506* / 5013* / 7520* / 10027 / 15041 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| COIN 2026-05-29 | 1770* / 3541* / 8853* / 17707 / 26560 / 35414 / 53121 | 974* / 1948* / 4870* / 9741* / 14612 / 19483 / 29225 | 723* / 1447* / 3618* / 7236* / 10855 / 14473 / 21710 | 573* / 1146* / 2865* / 5730* / 8596* / 11461 / 17192 | 501* / 1003* / 2509* / 5019* / 7529* / 10039 / 15058 |
| MSTR 2026-05-29 | 1121* / 2243* / 5609* / 11219 / 16828 / 22438 / 33657 | 678* / 1356* / 3390* / 6780* / 10171 / 13561 / 20342 | 555* / 1111* / 2779* / 5559* / 8339* / 11119 / 16679 | 500* / 1001* / 2504* / 5009* / 7514* / 10019 / 15029 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| MSTR 2026-07-02 | 1117* / 2234* / 5587* / 11174 / 16762 / 22349 / 33524 | 675* / 1350* / 3376* / 6753* / 10130 / 13507 / 20261 | 554* / 1109* / 2772* / 5545* / 8318* / 11091 / 16637 | 500* / 1000* / 2502* / 5004* / 7506* / 10009 / 15013 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| COIN 2026-11-06 | 1764* / 3528* / 8820* / 17641 / 26462 / 35283 / 52925 | 970* / 1940* / 4851* / 9702* / 14553 / 19404 / 29106 | 720* / 1441* / 3603* / 7207* / 10810 / 14414 / 21621 | 571* / 1143* / 2857* / 5715* / 8573* / 11430 / 17146 | 501* / 1002* / 2506* / 5013* / 7520* / 10026 / 15040 |
| MSTR 2026-11-06 | 1125* / 2250* / 5627* / 11254 / 16882 / 22509 / 33764 | 680* / 1360* / 3401* / 6802* / 10203 / 13604 / 20407 | 557* / 1114* / 2785* / 5571* / 8356* / 11142 / 16713 | 501* / 1002* / 2507* / 5014* / 7521* / 10028 / 15042 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| NVDA 2026-11-06 | 1271* / 2542* / 6356* / 12713 / 19070 / 25427 / 38140 | 768* / 1536* / 3842* / 7684* / 11526 / 15368 / 23052 | 601* / 1202* / 3005* / 6011* / 9016* / 12022 / 18033 | 517* / 1034* / 2585* / 5171* / 7756* / 10342 / 15513 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| COIN 2026-11-13 | 1772* / 3545* / 8863* / 17727 / 26591 / 35455 / 53183 | 975* / 1950* / 4877* / 9754* / 14632 / 19509 / 29264 | 724* / 1449* / 3623* / 7246* / 10869 / 14492 / 21738 | 573* / 1147* / 2867* / 5735* / 8603* / 11471 / 17207 | 502* / 1004* / 2510* / 5021* / 7532* / 10043 / 15064 |
| MSTR 2026-11-13 | 1125* / 2250* / 5626* / 11253 / 16880 / 22506 / 33760 | 680* / 1360* / 3400* / 6801* / 10202 / 13602 / 20404 | 557* / 1114* / 2785* / 5570* / 8356* / 11141 / 16712 | 501* / 1002* / 2506* / 5013* / 7520* / 10027 / 15041 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| NVDA 2026-11-13 | 1266* / 2533* / 6334* / 12668 / 19002 / 25336 / 38004 | 765* / 1531* / 3828* / 7656* / 11484 / 15313 / 22969 | 599* / 1199* / 2998* / 5997* / 8996* / 11995 / 17993 | 516* / 1033* / 2583* / 5166* / 7749* / 10333 / 15499 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| COIN 2026-11-20 | 1769* / 3538* / 8846* / 17693 / 26540 / 35387 / 53081 | 973* / 1946* / 4866* / 9733* / 14600 / 19467 / 29201 | 723* / 1446* / 3615* / 7230* / 10846 / 14461 / 21692 | 572* / 1145* / 2863* / 5727* / 8591* / 11455 / 17183 | 501* / 1003* / 2509* / 5018* / 7527* / 10036 / 15054 |
| MSTR 2026-11-20 | 1131* / 2262* / 5656* / 11312 / 16969 / 22625 / 33938 | 683* / 1367* / 3418* / 6837* / 10256 / 13674 / 20512 | 558* / 1117* / 2794* / 5589* / 8384* / 11178 / 16768 | 502* / 1004* / 2510* / 5020* / 7531* / 10041 / 15062 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night META 2025-10-29 | 1539* / 3078* / 7696* / 15392 / 23089 / 30785 / 46178 | 930* / 1860* / 4651* / 9303* / 13954 / 18606 / 27909 | 695* / 1391* / 3479* / 6959* / 10439 / 13918 / 20878 | 560* / 1120* / 2800* / 5600* / 8401* / 11201 / 16802 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night MSTR 2025-11-06 | 1123* / 2247* / 5617* / 11235 / 16852 / 22470 / 33705 | 679* / 1358* / 3395* / 6790* / 10185 / 13580 / 20371 | 556* / 1112* / 2782* / 5564* / 8347* / 11129 / 16694 | 501* / 1002* / 2505* / 5011* / 7517* / 10023 / 15035 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night COIN 2026-02-04 | 1765* / 3531* / 8828* / 17656 / 26484 / 35312 / 52968 | 971* / 1942* / 4855* / 9710* / 14566 / 19421 / 29132 | 721* / 1442* / 3606* / 7213* / 10820 / 14427 / 21641 | 571* / 1143* / 2859* / 5718* / 8578* / 11437 / 17156 | 501* / 1002* / 2507* / 5014* / 7522* / 10029 / 15044 |
| night MSTR 2026-02-04 | 1123* / 2247* / 5617* / 11235 / 16852 / 22470 / 33705 | 679* / 1358* / 3395* / 6790* / 10185 / 13580 / 20371 | 556* / 1112* / 2782* / 5564* / 8347* / 11129 / 16694 | 501* / 1002* / 2505* / 5011* / 7517* / 10023 / 15035 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night META 2026-02-05 | 1539* / 3078* / 7696* / 15392 / 23089 / 30785 / 46178 | 930* / 1860* / 4651* / 9303* / 13954 / 18606 / 27909 | 695* / 1391* / 3479* / 6959* / 10439 / 13918 / 20878 | 560* / 1120* / 2800* / 5600* / 8401* / 11201 / 16802 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| night MSTR 2026-02-05 | 1123* / 2247* / 5617* / 11235 / 16852 / 22470 / 33705 | 679* / 1358* / 3395* / 6790* / 10185 / 13580 / 20371 | 556* / 1112* / 2782* / 5564* / 8347* / 11129 / 16694 | 501* / 1002* / 2505* / 5011* / 7517* / 10023 / 15035 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night COIN 2026-03-02 | 1765* / 3531* / 8828* / 17656 / 26484 / 35312 / 52968 | 971* / 1942* / 4855* / 9710* / 14566 / 19421 / 29132 | 721* / 1442* / 3606* / 7213* / 10820 / 14427 / 21641 | 571* / 1143* / 2859* / 5718* / 8578* / 11437 / 17156 | 501* / 1002* / 2507* / 5014* / 7522* / 10029 / 15044 |
| night MSTR 2026-03-02 | 1123* / 2247* / 5617* / 11235 / 16852 / 22470 / 33705 | 679* / 1358* / 3395* / 6790* / 10185 / 13580 / 20371 | 556* / 1112* / 2782* / 5564* / 8347* / 11129 / 16694 | 501* / 1002* / 2505* / 5011* / 7517* / 10023 / 15035 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| night NVDA 2026-03-02 | 1267* / 2535* / 6339* / 12679 / 19019 / 25359 / 38039 | 766* / 1532* / 3831* / 7663* / 11495 / 15327 / 22990 | 600* / 1200* / 3000* / 6001* / 9001* / 12002 / 18003 | 516* / 1033* / 2583* / 5167* / 7751* / 10335 / 15503 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| night TSLA 2026-03-02 | 2224* / 4448* / 11122 / 22244 / 33366 / 44488 / 66732 | 1375* / 2750* / 6877* / 13754 / 20631 / 27508 / 41262 | 1031* / 2062* / 5155* / 10310 / 15466 / 20621 / 30932 | 681* / 1363* / 3407* / 6815* / 10223 / 13631 / 20447 | 546* / 1092* / 2730* / 5461* / 8192* / 10923 / 16385 |
| night META 2026-04-29 | 1550* / 3101* / 7753* / 15506 / 23259 / 31012 / 46518 | 937* / 1874* / 4685* / 9371* / 14057 / 18743 / 28115 | 699* / 1399* / 3499* / 6999* / 10499 / 13999 / 20999 | 561* / 1123* / 2809* / 5618* / 8428* / 11237 / 16856 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night MSTR 2026-05-05 | 1124* / 2249* / 5624* / 11248 / 16873 / 22497 / 33746 | 679* / 1359* / 3399* / 6798* / 10198 / 13597 / 20396 | 556* / 1113* / 2784* / 5569* / 8353* / 11138 / 16707 | 501* / 1002* / 2506* / 5013* / 7520* / 10026 / 15040 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night COIN 2026-05-07 | 1762* / 3525* / 8813* / 17626 / 26439 / 35252 / 52878 | 969* / 1938* / 4846* / 9692* / 14538 / 19385 / 29077 | 720* / 1440* / 3600* / 7200* / 10800 / 14400 / 21600 | 571* / 1142* / 2855* / 5711* / 8567* / 11423 / 17135 | 501* / 1002* / 2505* / 5011* / 7517* / 10023 / 15035 |
| night COIN 2026-06-03 | 1770* / 3541* / 8854* / 17709 / 26563 / 35418 / 53127 | 974* / 1948* / 4871* / 9743* / 14614 / 19486 / 29229 | 723* / 1447* / 3618* / 7237* / 10856 / 14475 / 21713 | 573* / 1146* / 2865* / 5731* / 8597* / 11462 / 17194 | 501* / 1003* / 2509* / 5019* / 7529* / 10039 / 15059 |
| night MSTR 2026-06-03 | 1126* / 2252* / 5630* / 11261 / 16891 / 22522 / 33783 | 680* / 1361* / 3403* / 6806* / 10209 / 13612 / 20418 | 557* / 1114* / 2786* / 5573* / 8359* / 11146 / 16719 | 501* / 1002* / 2507* / 5014* / 7522* / 10029 / 15044 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| night COIN 2026-06-22 | 1771* / 3542* / 8857* / 17714 / 26571 / 35429 / 53143 | 974* / 1949* / 4873* / 9746* / 14619 / 19493 / 29239 | 724* / 1448* / 3620* / 7240* / 10860 / 14480 / 21720 | 573* / 1146* / 2866* / 5732* / 8598* / 11465 / 17197 | 502* / 1004* / 2510* / 5020* / 7530* / 10040 / 15060 |
| night MSTR 2026-06-22 | 1122* / 2245* / 5612* / 11225 / 16838 / 22451 / 33677 | 678* / 1356* / 3392* / 6784* / 10177 / 13569 / 20354 | 556* / 1112* / 2780* / 5561* / 8342* / 11123 / 16685 | 501* / 1002* / 2505* / 5010* / 7515* / 10021 / 15031 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| night NVDA 2026-06-22 | 1278* / 2557* / 6394* / 12789 / 19184 / 25579 / 38368 | 772* / 1545* / 3864* / 7729* / 11594 / 15459 / 23189 | 603* / 1206* / 3016* / 6032* / 9049* / 12065 / 18098 | 517* / 1035* / 2589* / 5178* / 7767* / 10356 / 15535 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| night TSLA 2026-06-22 | 2209* / 4419* / 11048 / 22096 / 33144 / 44193 / 66289 | 1366* / 2732* / 6830* / 13661 / 20491 / 27322 / 40983 | 1024* / 2048* / 5120* / 10240 / 15360 / 20481 / 30721 | 677* / 1354* / 3386* / 6773* / 10160 / 13546 / 20320 | 544* / 1088* / 2720* / 5440* / 8160* / 10881 / 16321 |
| night COIN 2026-06-29 | 1772* / 3545* / 8862* / 17725 / 26588 / 35451 / 53177 | 975* / 1950* / 4876* / 9753* / 14630 / 19507 / 29260 | 724* / 1449* / 3622* / 7245* / 10868 / 14490 / 21736 | 573* / 1147* / 2867* / 5735* / 8603* / 11470 / 17206 | 502* / 1004* / 2510* / 5021* / 7532* / 10042 / 15064 |
| night MSTR 2026-06-29 | 1122* / 2245* / 5614* / 11229 / 16844 / 22459 / 33688 | 678* / 1357* / 3393* / 6787* / 10180 / 13574 / 20361 | 556* / 1112* / 2781* / 5563* / 8344* / 11126 / 16689 | 501* / 1002* / 2505* / 5011* / 7516* / 10022 / 15033 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| night COIN 2026-07-07 | 1776* / 3552* / 8881* / 17762 / 26643 / 35524 / 53287 | 977* / 1955* / 4887* / 9775* / 14663 / 19551 / 29327 | 726* / 1452* / 3631* / 7262* / 10893 / 14524 / 21786 | 574* / 1148* / 2871* / 5743* / 8615* / 11487 / 17231 | 502* / 1004* / 2512* / 5024* / 7537* / 10049 / 15074 |
| night MSTR 2026-07-07 | 1128* / 2256* / 5641* / 11283 / 16925 / 22567 / 33851 | 681* / 1363* / 3409* / 6819* / 10229 / 13639 / 20459 | 558* / 1116* / 2790* / 5580* / 8370* / 11160 / 16740 | 501* / 1003* / 2508* / 5017* / 7526* / 10034 / 15052 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night MSTR 2026-07-22 | 1124* / 2249* / 5622* / 11245 / 16867 / 22490 / 33735 | 679* / 1359* / 3398* / 6796* / 10194 / 13593 / 20389 | 556* / 1113* / 2784* / 5568* / 8352* / 11136 / 16704 | 501* / 1002* / 2506* / 5012* / 7519* / 10025 / 15038 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| night TSLA 2026-07-22 | 2226* / 4452* / 11131 / 22263 / 33395 / 44527 / 66791 | 1376* / 2753* / 6883* / 13766 / 20650 / 27533 / 41300 | 1032* / 2064* / 5160* / 10320 / 15480 / 20640 / 30960 | 682* / 1364* / 3410* / 6821* / 10232 / 13643 / 20464 | 546* / 1092* / 2732* / 5464* / 8196* / 10929 / 16393 |
| night META 2026-07-29 | 1559* / 3119* / 7799* / 15599 / 23398 / 31198 / 46797 | 942* / 1885* / 4714* / 9428* / 14142 / 18856 / 28284 | 703* / 1406* / 3516* / 7033* / 10549 / 14066 / 21099 | 563* / 1126* / 2816* / 5633* / 8450* / 11266 / 16900 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| night COIN 2026-07-30 | 1770* / 3541* / 8854* / 17709 / 26563 / 35418 / 53127 | 974* / 1948* / 4871* / 9743* / 14614 / 19486 / 29229 | 723* / 1447* / 3618* / 7237* / 10856 / 14475 / 21713 | 573* / 1146* / 2865* / 5731* / 8597* / 11462 / 17194 | 501* / 1003* / 2509* / 5019* / 7529* / 10039 / 15059 |
| night COIN 2026-09-03 | 1770* / 3540* / 8850* / 17701 / 26551 / 35402 / 53103 | 973* / 1947* / 4869* / 9738* / 14607 / 19476 / 29214 | 723* / 1446* / 3617* / 7234* / 10851 / 14468 / 21702 | 572* / 1145* / 2864* / 5729* / 8594* / 11458 / 17188 | 501* / 1003* / 2509* / 5019* / 7528* / 10038 / 15057 |
| night MSTR 2026-09-03 | 1122* / 2244* / 5612* / 11224 / 16836 / 22449 / 33673 | 678* / 1356* / 3392* / 6784* / 10176 / 13568 / 20352 | 556* / 1112* / 2780* / 5561* / 8342* / 11123 / 16684 | 501* / 1002* / 2505* / 5010* / 7515* / 10021 / 15031 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night TSLA 2026-09-03 | 2222* / 4445* / 11113 / 22226 / 33340 / 44453 / 66680 | 1374* / 2748* / 6871* / 13743 / 20614 / 27486 / 41229 | 1030* / 2060* / 5151* / 10302 / 15453 / 20605 / 30907 | 681* / 1362* / 3405* / 6810* / 10216 / 13621 / 20432 | 545* / 1091* / 2729* / 5459* / 8188* / 10918 / 16377 |
| night COIN 2026-09-14 | 1757* / 3515* / 8788* / 17576 / 26364 / 35152 / 52728 | 966* / 1932* / 4830* / 9661* / 14492 / 19323 / 28985 | 717* / 1435* / 3588* / 7177* / 10766 / 14354 / 21532 | 569* / 1139* / 2849* / 5699* / 8549* / 11399 / 17099 | 500* / 1001* / 2503* / 5007* / 7510* / 10014 / 15021 |
| night MSTR 2026-09-14 | 1125* / 2250* / 5625* / 11250 / 16875 / 22500 / 33750 | 679* / 1359* / 3399* / 6799* / 10199 / 13598 / 20398 | 556* / 1113* / 2784* / 5569* / 8354* / 11139 / 16708 | 501* / 1002* / 2506* / 5013* / 7520* / 10027 / 15040 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night COIN 2026-10-21 | 1769* / 3539* / 8849* / 17699 / 26549 / 35399 / 53098 | 973* / 1947* / 4868* / 9737* / 14606 / 19474 / 29212 | 723* / 1446* / 3616* / 7233* / 10850 / 14466 / 21700 | 572* / 1145* / 2864* / 5729* / 8593* / 11458 / 17187 | 501* / 1003* / 2509* / 5018* / 7528* / 10037 / 15056 |
| night META 2026-10-21 | 1546* / 3093* / 7732* / 15465 / 23197 / 30930 / 46395 | 934* / 1869* / 4673* / 9347* / 14020 / 18694 / 28041 | 698* / 1397* / 3492* / 6985* / 10477 / 13970 / 20955 | 561* / 1122* / 2806* / 5612* / 8418* / 11224 / 16836 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| night MSTR 2026-10-21 | 1120* / 2241* / 5602* / 11205 / 16807 / 22410 / 33615 | 677* / 1354* / 3386* / 6772* / 10158 / 13544 / 20317 | 555* / 1111* / 2777* / 5555* / 8333* / 11110 / 16666 | 500* / 1001* / 2504* / 5008* / 7512* / 10016 / 15024 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| night TSLA 2026-10-21 | 2224* / 4448* / 11122 / 22244 / 33366 / 44488 / 66732 | 1375* / 2750* / 6877* / 13754 / 20631 / 27508 / 41262 | 1031* / 2062* / 5155* / 10310 / 15466 / 20621 / 30932 | 681* / 1363* / 3407* / 6815* / 10223 / 13631 / 20447 | 546* / 1092* / 2730* / 5461* / 8192* / 10923 / 16385 |
| night COIN 2026-10-29 | 1774* / 3549* / 8873* / 17746 / 26619 / 35492 / 53238 | 976* / 1953* / 4882* / 9765* / 14648 / 19531 / 29297 | 725* / 1450* / 3627* / 7254* / 10882 / 14509 / 21764 | 574* / 1148* / 2870* / 5740* / 8610* / 11480 / 17220 | 502* / 1004* / 2511* / 5023* / 7534* / 10046 / 15069 |
| night MSTR 2026-10-29 | 1120* / 2240* / 5601* / 11202 / 16804 / 22405 / 33608 | 677* / 1354* / 3385* / 6770* / 10156 / 13541 / 20312 | 555* / 1110* / 2777* / 5554* / 8332* / 11109 / 16664 | 500* / 1001* / 2503* / 5007* / 7511* / 10015 / 15023 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night NVDA 2026-10-29 | 1267* / 2534* / 6336* / 12673 / 19010 / 25347 / 38021 | 765* / 1531* / 3829* / 7659* / 11489 / 15319 / 22979 | 599* / 1199* / 2999* / 5999* / 8999* / 11999 / 17998 | 516* / 1033* / 2583* / 5167* / 7750* / 10334 / 15501 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| night COIN 2026-11-03 | 1774* / 3549* / 8874* / 17748 / 26623 / 35497 / 53246 | 976* / 1953* / 4883* / 9767* / 14651 / 19535 / 29302 | 725* / 1451* / 3627* / 7255* / 10883 / 14511 / 21767 | 574* / 1148* / 2870* / 5740* / 8611* / 11481 / 17222 | 502* / 1004* / 2511* / 5023* / 7535* / 10046 / 15070 |
| night MSTR 2026-11-03 | 1124* / 2249* / 5623* / 11246 / 16869 / 22492 / 33739 | 679* / 1359* / 3398* / 6797* / 10195 / 13594 / 20391 | 556* / 1113* / 2784* / 5568* / 8352* / 11136 / 16705 | 501* / 1002* / 2506* / 5013* / 7519* / 10026 / 15039 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| night TSLA 2026-11-03 | 2213* / 4426* / 11065 / 22130 / 33195 / 44261 / 66391 | 1368* / 2736* / 6841* / 13682 / 20524 / 27365 / 41048 | 1025* / 2051* / 5128* / 10256 / 15385 / 20513 / 30770 | 678* / 1356* / 3391* / 6783* / 10174 / 13566 / 20349 | 544* / 1089* / 2722* / 5445* / 8168* / 10891 / 16336 |
| night COIN 2026-11-11 | 1764* / 3528* / 8821* / 17642 / 26463 / 35284 / 52926 | 970* / 1940* / 4851* / 9702* / 14553 / 19404 / 29106 | 720* / 1441* / 3603* / 7207* / 10810 / 14414 / 21621 | 571* / 1143* / 2857* / 5715* / 8573* / 11431 / 17146 | 501* / 1002* / 2506* / 5013* / 7520* / 10026 / 15040 |
| night MSTR 2026-11-11 | 1124* / 2249* / 5623* / 11247 / 16871 / 22495 / 33742 | 679* / 1359* / 3399* / 6798* / 10197 / 13596 / 20394 | 556* / 1113* / 2784* / 5568* / 8353* / 11137 / 16706 | 501* / 1002* / 2506* / 5013* / 7519* / 10026 / 15039 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| night NVDA 2026-11-11 | 1274* / 2548* / 6370* / 12741 / 19112 / 25483 / 38225 | 770* / 1540* / 3850* / 7701* / 11551 / 15402 / 23103 | 601* / 1203* / 3009* / 6019* / 9028* / 12038 / 18057 | 517* / 1034* / 2586* / 5173* / 7760* / 10347 / 15521 | 499* / 1000* / 2499* / 5000* / 7499* / 10000 / 15000 |
| night COIN 2026-11-23 | 1772* / 3545* / 8863* / 17726 / 26590 / 35453 / 53180 | 975* / 1950* / 4877* / 9754* / 14631 / 19508 / 29262 | 724* / 1449* / 3622* / 7245* / 10868 / 14491 / 21737 | 573* / 1147* / 2867* / 5735* / 8603* / 11471 / 17206 | 502* / 1004* / 2510* / 5021* / 7532* / 10042 / 15064 |
| night MSTR 2026-11-23 | 1125* / 2250* / 5626* / 11252 / 16878 / 22505 / 33757 | 680* / 1360* / 3400* / 6801* / 10201 / 13602 / 20403 | 557* / 1114* / 2785* / 5570* / 8355* / 11140 / 16711 | 501* / 1002* / 2506* / 5013* / 7520* / 10027 / 15041 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night NVDA 2026-11-23 | 1270* / 2540* / 6351* / 12702 / 19054 / 25405 / 38108 | 767* / 1535* / 3838* / 7677* / 11516 / 15354 / 23032 | 600* / 1201* / 3003* / 6007* / 9011* / 12015 / 18023 | 516* / 1033* / 2584* / 5169* / 7754* / 10339 / 15509 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night COIN 2026-11-24 | 1767* / 3535* / 8839* / 17679 / 26519 / 35359 / 53038 | 972* / 1945* / 4862* / 9725* / 14587 / 19450 / 29175 | 722* / 1444* / 3612* / 7224* / 10836 / 14448 / 21673 | 572* / 1144* / 2862* / 5724* / 8586* / 11448 / 17173 | 501* / 1003* / 2508* / 5016* / 7525* / 10033 / 15050 |
| night MSTR 2026-11-24 | 1125* / 2251* / 5629* / 11258 / 16887 / 22516 / 33774 | 680* / 1360* / 3402* / 6804* / 10206 / 13608 / 20413 | 557* / 1114* / 2786* / 5572* / 8358* / 11144 / 16716 | 501* / 1002* / 2507* / 5014* / 7521* / 10028 / 15043 | 500* / 1000* / 2500* / 5000* / 7500* / 10000 / 15000 |
| night NVDA 2026-11-24 | 1271* / 2543* / 6358* / 12716 / 19074 / 25432 / 38149 | 768* / 1537* / 3842* / 7685* / 11528 / 15371 / 23057 | 601* / 1202* / 3005* / 6011* / 9017* / 12023 / 18035 | 517* / 1034* / 2585* / 5171* / 7757* / 10342 / 15514 | 499* / 999* / 2499* / 4999* / 7499* / 10000 / 14999 |
| night TSLA 2026-11-24 | 2222* / 4444* / 11110 / 22221 / 33332 / 44442 / 66664 | 1373* / 2747* / 6869* / 13739 / 20609 / 27479 / 41219 | 1030* / 2060* / 5150* / 10300 / 15450 / 20600 / 30900 | 680* / 1361* / 3404* / 6809* / 10213 / 13618 / 20427 | 545* / 1091* / 2729* / 5458* / 8187* / 10917 / 16375 |
| moderate_shock | 2224* / 4448* / 11122 / 22244 / 33366 / 44488 / 66732 | 1375* / 2750* / 6877* / 13754 / 20631 / 27508 / 41262 | 1031* / 2062* / 5155* / 10310 / 15466 / 20621 / 30932 | 681* / 1363* / 3407* / 6815* / 10223 / 13631 / 20447 | 546* / 1092* / 2730* / 5461* / 8192* / 10923 / 16385 |
| severe_shock | 2224* / 4448* / 11122 / 22244 / 33366 / 44488 / 66732 | 1375* / 2750* / 6877* / 13754 / 20631 / 27508 / 41262 | 1031* / 2062* / 5155* / 10310 / 15466 / 20621 / 30932 | 681* / 1363* / 3407* / 6815* / 10223 / 13631 / 20447 | 546* / 1092* / 2730* / 5461* / 8192* / 10923 / 16385 |

Coverage at the 15% stress:

| Scenario | lltvBoost 60% | lltvBoost 70% | lltvBoost 75% | lltvBoost 80% | lltvBoost 85% |
| --- | --- | --- | --- | --- | --- |
| COIN 2025-11-28 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| MSTR 2025-11-28 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| COIN 2026-01-16 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| META 2026-01-16 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| MSTR 2026-01-16 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| NVDA 2026-01-16 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| TSLA 2026-01-16 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| COIN 2026-01-30 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| META 2026-01-30 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| MSTR 2026-01-30 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| NVDA 2026-01-30 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| TSLA 2026-01-30 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| COIN 2026-02-06 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| MSTR 2026-02-06 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| COIN 2026-03-06 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| MSTR 2026-03-06 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| COIN 2026-04-17 | 1968* / 3937* / 9842* / 19685 / 29527 / 39370 / 59055 | 1096* / 2193* / 5484* / 10968 / 16452 / 21936 / 32904 | 814* / 1629* / 4073* / 8147* / 12221 / 16295 / 24443 | 618* / 1236* / 3092* / 6184* / 9276* / 12369 / 18553 | 519* / 1038* / 2596* / 5192* / 7788* / 10384 / 15576 |
| MSTR 2026-04-17 | 1953* / 3906* / 9765* / 19530 / 29296 / 39061 / 58592 | 1087* / 2174* / 5435* / 10871 / 16306 / 21742 / 32613 | 807* / 1615* / 4037* / 8075* / 12113 / 16151 / 24227 | 615* / 1230* / 3075* / 6150* / 9225* / 12300 / 18450 | 517* / 1035* / 2589* / 5179* / 7769* / 10359 / 15538 |
| COIN 2026-05-15 | 1951* / 3903* / 9759* / 19519 / 29278 / 39038 / 58557 | 1086* / 2172* / 5432* / 10864 / 16296 / 21728 / 32592 | 807* / 1614* / 4035* / 8070* / 12105 / 16140 / 24211 | 614* / 1229* / 3073* / 6147* / 9221* / 12295 / 18442 | 517* / 1035* / 2589* / 5178* / 7767* / 10357 / 15535 |
| MSTR 2026-05-15 | 1961* / 3922* / 9805* / 19611 / 29417 / 39223 / 58834 | 1092* / 2184* / 5461* / 10922 / 16383 / 21844 / 32766 | 811* / 1622* / 4056* / 8113* / 12170 / 16227 / 24340 | 616* / 1233* / 3084* / 6168* / 9252* / 12336 / 18504 | 518* / 1037* / 2593* / 5186* / 7779* / 10372 / 15558 |
| COIN 2026-05-29 | 1963* / 3926* / 9816* / 19633 / 29450 / 39267 / 58901 | 1093* / 2187* / 5467* / 10935 / 16403 / 21871 / 32807 | 812* / 1624* / 4061* / 8123* / 12185 / 16247 / 24371 | 617* / 1234* / 3086* / 6173* / 9259* / 12346 / 18519 | 518* / 1037* / 2593* / 5187* / 7781* / 10375 / 15563 |
| MSTR 2026-05-29 | 1953* / 3907* / 9768* / 19536 / 29304 / 39072 / 58608 | 1087* / 2174* / 5437* / 10874 / 16311 / 21749 / 32623 | 807* / 1615* / 4039* / 8078* / 12117 / 16156 / 24234 | 615* / 1230* / 3075* / 6151* / 9226* / 12302 / 18453 | 517* / 1035* / 2589* / 5179* / 7769* / 10359 / 15539 |
| MSTR 2026-07-02 | 1943* / 3887* / 9717* / 19435 / 29152 / 38870 / 58305 | 1081* / 2162* / 5405* / 10811 / 16217 / 21623 / 32434 | 803* / 1606* / 4015* / 8031* / 12047 / 16062 / 24094 | 612* / 1225* / 3064* / 6128* / 9193* / 12257 / 18386 | 517* / 1034* / 2585* / 5171* / 7757* / 10343 / 15514 |
| COIN 2026-11-06 | 1955* / 3911* / 9777* / 19555 / 29332 / 39110 / 58665 | 1088* / 2177* / 5443* / 10886 / 16329 / 21773 / 32659 | 808* / 1617* / 4043* / 8087* / 12130 / 16174 / 24261 | 615* / 1231* / 3077* / 6155* / 9233* / 12311 / 18466 | 518* / 1036* / 2590* / 5181* / 7772* / 10363 / 15544 |
| MSTR 2026-11-06 | 1961* / 3923* / 9808* / 19617 / 29426 / 39234 / 58852 | 1092* / 2185* / 5462* / 10925 / 16388 / 21851 / 32777 | 811* / 1623* / 4058* / 8116* / 12174 / 16232 / 24348 | 616* / 1233* / 3084* / 6169* / 9254* / 12338 / 18508 | 518* / 1037* / 2593* / 5186* / 7779* / 10373 / 15559 |
| NVDA 2026-11-06 | 1963* / 3926* / 9817* / 19634 / 29451 / 39269 / 58903 | 1093* / 2187* / 5468* / 10936 / 16404 / 21872 / 32809 | 812* / 1624* / 4062* / 8124* / 12186 / 16248 / 24372 | 617* / 1234* / 3086* / 6173* / 9259* / 12346 / 18519 | 518* / 1037* / 2594* / 5188* / 7782* / 10376 / 15564 |
| COIN 2026-11-13 | 1965* / 3931* / 9829* / 19658 / 29488 / 39317 / 58976 | 1095* / 2190* / 5475* / 10951 / 16427 / 21903 / 32855 | 813* / 1627* / 4067* / 8135* / 12203 / 16271 / 24406 | 617* / 1235* / 3089* / 6178* / 9268* / 12357 / 18536 | 518* / 1037* / 2594* / 5189* / 7784* / 10379 / 15569 |
| MSTR 2026-11-13 | 1961* / 3922* / 9806* / 19613 / 29420 / 39227 / 58841 | 1092* / 2184* / 5461* / 10923 / 16385 / 21847 / 32770 | 811* / 1622* / 4057* / 8114* / 12171 / 16229 / 24343 | 616* / 1233* / 3084* / 6168* / 9253* / 12337 / 18506 | 518* / 1037* / 2593* / 5186* / 7779* / 10372 / 15558 |
| NVDA 2026-11-13 | 1955* / 3910* / 9775* / 19551 / 29326 / 39102 / 58653 | 1088* / 2176* / 5442* / 10884 / 16326 / 21768 / 32652 | 808* / 1617* / 4042* / 8085* / 12127 / 16170 / 24255 | 615* / 1230* / 3077* / 6154* / 9231* / 12309 / 18463 | 518* / 1036* / 2590* / 5181* / 7771* / 10362 / 15543 |
| COIN 2026-11-20 | 1961* / 3923* / 9808* / 19617 / 29426 / 39235 / 58853 | 1092* / 2185* / 5462* / 10925 / 16388 / 21851 / 32777 | 811* / 1623* / 4058* / 8116* / 12174 / 16232 / 24349 | 616* / 1233* / 3084* / 6169* / 9254* / 12339 / 18508 | 518* / 1037* / 2593* / 5186* / 7779* / 10373 / 15559 |
| MSTR 2026-11-20 | 1974* / 3949* / 9874* / 19749 / 29624 / 39498 / 59248 | 1100* / 2201* / 5504* / 11008 / 16512 / 22017 / 33025 | 817* / 1635* / 4088* / 8177* / 12266 / 16355 / 24533 | 619* / 1239* / 3099* / 6198* / 9298* / 12397 / 18596 | 519* / 1039* / 2598* / 5197* / 7795* / 10394 / 15591 |
| night META 2025-10-29 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night MSTR 2025-11-06 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night COIN 2026-02-04 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night MSTR 2026-02-04 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night META 2026-02-05 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night MSTR 2026-02-05 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night COIN 2026-03-02 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night MSTR 2026-03-02 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night NVDA 2026-03-02 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night TSLA 2026-03-02 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night META 2026-04-29 | 1971* / 3943* / 9859* / 19718 / 29578 / 39437 / 59156 | 1098* / 2197* / 5494* / 10989 / 16483 / 21978 / 32967 | 816* / 1632* / 4081* / 8163* / 12245 / 16326 / 24490 | 619* / 1238* / 3096* / 6192* / 9288* / 12384 / 18576 | 519* / 1038* / 2597* / 5194* / 7792* / 10389 / 15584 |
| night MSTR 2026-05-05 | 1960* / 3920* / 9801* / 19603 / 29405 / 39206 / 58810 | 1091* / 2183* / 5458* / 10916 / 16375 / 21833 / 32750 | 810* / 1621* / 4054* / 8109* / 12164 / 16219 / 24329 | 616* / 1233* / 3083* / 6166* / 9249* / 12332 / 18499 | 518* / 1037* / 2592* / 5185* / 7778* / 10370 / 15556 |
| night COIN 2026-05-07 | 1953* / 3907* / 9768* / 19536 / 29304 / 39072 / 58609 | 1087* / 2174* / 5437* / 10874 / 16312 / 21749 / 32624 | 807* / 1615* / 4039* / 8078* / 12117 / 16156 / 24235 | 615* / 1230* / 3075* / 6151* / 9227* / 12302 / 18454 | 517* / 1035* / 2589* / 5179* / 7769* / 10359 / 15539 |
| night COIN 2026-06-03 | 1963* / 3927* / 9818* / 19636 / 29454 / 39272 / 58909 | 1093* / 2187* / 5468* / 10937 / 16406 / 21875 / 32812 | 812* / 1625* / 4062* / 8125* / 12187 / 16250 / 24375 | 617* / 1234* / 3086* / 6173* / 9260* / 12347 / 18521 | 518* / 1037* / 2594* / 5188* / 7782* / 10376 / 15564 |
| night MSTR 2026-06-03 | 1963* / 3926* / 9816* / 19632 / 29448 / 39264 / 58896 | 1093* / 2186* / 5467* / 10934 / 16402 / 21869 / 32804 | 812* / 1624* / 4061* / 8123* / 12184 / 16246 / 24369 | 617* / 1234* / 3086* / 6172* / 9259* / 12345 / 18518 | 518* / 1037* / 2593* / 5187* / 7781* / 10375 / 15563 |
| night COIN 2026-06-22 | 1964* / 3928* / 9821* / 19642 / 29464 / 39285 / 58928 | 1094* / 2188* / 5470* / 10941 / 16412 / 21883 / 32824 | 812* / 1625* / 4064* / 8128* / 12192 / 16256 / 24384 | 617* / 1235* / 3087* / 6175* / 9262* / 12350 / 18525 | 518* / 1037* / 2594* / 5188* / 7783* / 10377 / 15566 |
| night MSTR 2026-06-22 | 1955* / 3910* / 9775* / 19551 / 29326 / 39102 / 58653 | 1088* / 2176* / 5442* / 10884 / 16326 / 21768 / 32652 | 808* / 1617* / 4042* / 8085* / 12128 / 16170 / 24256 | 615* / 1230* / 3077* / 6154* / 9232* / 12309 / 18464 | 518* / 1036* / 2590* / 5181* / 7771* / 10362 / 15543 |
| night NVDA 2026-06-22 | 1977* / 3954* / 9887* / 19774 / 29661 / 39548 / 59322 | 1102* / 2204* / 5512* / 11024 / 16536 / 22048 / 33072 | 818* / 1637* / 4094* / 8189* / 12283 / 16378 / 24567 | 620* / 1240* / 3102* / 6204* / 9306* / 12408 / 18613 | 519* / 1039* / 2599* / 5199* / 7798* / 10398 / 15597 |
| night TSLA 2026-06-22 | 1945* / 3891* / 9727* / 19455 / 29183 / 38911 / 58366 | 1082* / 2164* / 5412* / 10824 / 16236 / 21648 / 32472 | 804* / 1608* / 4020* / 8040* / 12061 / 16081 / 24122 | 613* / 1226* / 3066* / 6133* / 9199* / 12266 / 18399 | 517* / 1034* / 2586* / 5173* / 7760* / 10346 / 15520 |
| night COIN 2026-06-29 | 1965* / 3931* / 9828* / 19656 / 29485 / 39313 / 58970 | 1095* / 2190* / 5475* / 10950 / 16425 / 21900 / 32851 | 813* / 1626* / 4067* / 8134* / 12201 / 16269 / 24403 | 617* / 1235* / 3089* / 6178* / 9267* / 12356 / 18534 | 518* / 1037* / 2594* / 5189* / 7784* / 10379 / 15569 |
| night MSTR 2026-06-29 | 1955* / 3911* / 9779* / 19559 / 29339 / 39119 / 58679 | 1088* / 2177* / 5444* / 10889 / 16334 / 21779 / 32668 | 808* / 1617* / 4044* / 8089* / 12134 / 16178 / 24268 | 615* / 1231* / 3078* / 6156* / 9234* / 12313 / 18469 | 518* / 1036* / 2590* / 5181* / 7772* / 10363 / 15545 |
| night COIN 2026-07-07 | 1970* / 3940* / 9850* / 19700 / 29550 / 39401 / 59101 | 1097* / 2195* / 5488* / 10977 / 16466 / 21955 / 32933 | 815* / 1631* / 4077* / 8155* / 12232 / 16310 / 24465 | 618* / 1237* / 3094* / 6188* / 9282* / 12376 / 18564 | 519* / 1038* / 2596* / 5193* / 7790* / 10386 / 15580 |
| night MSTR 2026-07-07 | 1968* / 3936* / 9841* / 19683 / 29525 / 39367 / 59050 | 1096* / 2193* / 5483* / 10967 / 16450 / 21934 / 32901 | 814* / 1629* / 4073* / 8147* / 12220 / 16294 / 24441 | 618* / 1236* / 3092* / 6184* / 9276* / 12368 / 18552 | 519* / 1038* / 2595* / 5191* / 7787* / 10383 / 15575 |
| night MSTR 2026-07-22 | 1959* / 3919* / 9797* / 19595 / 29393 / 39191 / 58786 | 1091* / 2182* / 5455* / 10911 / 16367 / 21823 / 32735 | 810* / 1621* / 4053* / 8106* / 12159 / 16212 / 24318 | 616* / 1232* / 3082* / 6164* / 9246* / 12329 / 18493 | 518* / 1036* / 2592* / 5184* / 7777* / 10369 / 15554 |
| night TSLA 2026-07-22 | 1958* / 3917* / 9793* / 19587 / 29381 / 39175 / 58763 | 1090* / 2181* / 5453* / 10907 / 16360 / 21814 / 32721 | 810* / 1620* / 4051* / 8102* / 12153 / 16204 / 24307 | 616* / 1232* / 3081* / 6162* / 9244* / 12325 / 18488 | 518* / 1036* / 2592* / 5184* / 7776* / 10368 / 15552 |
| night META 2026-07-29 | 1983* / 3967* / 9919* / 19838 / 29757 / 39677 / 59515 | 1106* / 2212* / 5532* / 11064 / 16596 / 22129 / 33193 | 821* / 1643* / 4109* / 8219* / 12329 / 16438 / 24658 | 621* / 1243* / 3109* / 6218* / 9327* / 12437 / 18655 | 520* / 1040* / 2602* / 5204* / 7806* / 10409 / 15613 |
| night COIN 2026-07-30 | 1963* / 3927* / 9818* / 19636 / 29454 / 39272 / 58908 | 1093* / 2187* / 5468* / 10937 / 16406 / 21875 / 32812 | 812* / 1625* / 4062* / 8125* / 12187 / 16250 / 24375 | 617* / 1234* / 3086* / 6173* / 9260* / 12347 / 18521 | 518* / 1037* / 2594* / 5188* / 7782* / 10376 / 15564 |
| night COIN 2026-09-03 | 1962* / 3925* / 9813* / 19626 / 29439 / 39253 / 58879 | 1093* / 2186* / 5465* / 10931 / 16397 / 21862 / 32794 | 812* / 1624* / 4060* / 8120* / 12180 / 16241 / 24361 | 617* / 1234* / 3085* / 6171* / 9257* / 12343 / 18514 | 518* / 1037* / 2593* / 5187* / 7781* / 10374 / 15562 |
| night MSTR 2026-09-03 | 1954* / 3909* / 9774* / 19548 / 29322 / 39096 / 58645 | 1088* / 2176* / 5441* / 10882 / 16323 / 21764 / 32647 | 808* / 1616* / 4042* / 8084* / 12126 / 16168 / 24252 | 615* / 1230* / 3077* / 6154* / 9231* / 12308 / 18462 | 518* / 1036* / 2590* / 5180* / 7771* / 10361 / 15542 |
| night TSLA 2026-09-03 | 1955* / 3911* / 9779* / 19558 / 29337 / 39117 / 58675 | 1088* / 2177* / 5444* / 10888 / 16333 / 21777 / 32666 | 808* / 1617* / 4044* / 8088* / 12133 / 16177 / 24266 | 615* / 1231* / 3078* / 6156* / 9234* / 12312 / 18468 | 518* / 1036* / 2590* / 5181* / 7772* / 10363 / 15545 |
| night COIN 2026-09-14 | 1947* / 3895* / 9737* / 19475 / 29213 / 38951 / 58427 | 1083* / 2167* / 5418* / 10837 / 16255 / 21674 / 32511 | 805* / 1610* / 4025* / 8050* / 12075 / 16100 / 24151 | 613* / 1227* / 3068* / 6137* / 9206* / 12275 / 18413 | 517* / 1035* / 2587* / 5175* / 7762* / 10350 / 15525 |
| night MSTR 2026-09-14 | 1960* / 3921* / 9803* / 19606 / 29409 / 39212 / 58818 | 1091* / 2183* / 5459* / 10918 / 16378 / 21837 / 32756 | 811* / 1622* / 4055* / 8111* / 12166 / 16222 / 24333 | 616* / 1233* / 3083* / 6166* / 9250* / 12333 / 18500 | 518* / 1037* / 2592* / 5185* / 7778* / 10371 / 15557 |
| night COIN 2026-10-21 | 1962* / 3924* / 9812* / 19624 / 29437 / 39249 / 58874 | 1093* / 2186* / 5465* / 10930 / 16395 / 21860 / 32791 | 811* / 1623* / 4059* / 8119* / 12179 / 16239 / 24359 | 617* / 1234* / 3085* / 6171* / 9256* / 12342 / 18513 | 518* / 1037* / 2593* / 5187* / 7780* / 10374 / 15561 |
| night META 2026-10-21 | 1966* / 3933* / 9832* / 19665 / 29498 / 39331 / 58997 | 1095* / 2191* / 5478* / 10956 / 16434 / 21912 / 32868 | 813* / 1627* / 4069* / 8138* / 12208 / 16277 / 24416 | 618* / 1236* / 3090* / 6180* / 9270* / 12360 / 18540 | 519* / 1038* / 2595* / 5190* / 7785* / 10381 / 15571 |
| night MSTR 2026-10-21 | 1950* / 3900* / 9752* / 19504 / 29256 / 39009 / 58513 | 1085* / 2170* / 5427* / 10854 / 16282 / 21709 / 32564 | 806* / 1612* / 4031* / 8063* / 12095 / 16127 / 24191 | 614* / 1228* / 3072* / 6144* / 9216* / 12288 / 18432 | 517* / 1035* / 2588* / 5177* / 7766* / 10354 / 15532 |
| night TSLA 2026-10-21 | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| night COIN 2026-10-29 | 1968* / 3936* / 9840* / 19681 / 29521 / 39362 / 59043 | 1096* / 2193* / 5482* / 10965 / 16448 / 21931 / 32896 | 814* / 1629* / 4072* / 8145* / 12218 / 16291 / 24437 | 618* / 1236* / 3091* / 6183* / 9275* / 12367 / 18551 | 519* / 1038* / 2595* / 5191* / 7787* / 10383 / 15575 |
| night MSTR 2026-10-29 | 1949* / 3899* / 9749* / 19498 / 29248 / 38997 / 58496 | 1085* / 2170* / 5425* / 10851 / 16277 / 21702 / 32554 | 806* / 1612* / 4030* / 8061* / 12091 / 16122 / 24183 | 614* / 1228* / 3071* / 6143* / 9214* / 12286 / 18429 | 517* / 1035* / 2588* / 5176* / 7765* / 10353 / 15530 |
| night NVDA 2026-10-29 | 1956* / 3912* / 9780* / 19561 / 29342 / 39123 / 58684 | 1089* / 2178* / 5445* / 10890 / 16335 / 21781 / 32671 | 809* / 1618* / 4045* / 8090* / 12135 / 16180 / 24270 | 615* / 1231* / 3078* / 6156* / 9235* / 12313 / 18470 | 518* / 1036* / 2591* / 5182* / 7773* / 10364 / 15546 |
| night COIN 2026-11-03 | 1968* / 3936* / 9842* / 19684 / 29526 / 39368 / 59053 | 1096* / 2193* / 5483* / 10967 / 16451 / 21935 / 32903 | 814* / 1629* / 4073* / 8147* / 12221 / 16294 / 24442 | 618* / 1236* / 3092* / 6184* / 9276* / 12368 / 18553 | 519* / 1038* / 2596* / 5192* / 7788* / 10384 / 15576 |
| night MSTR 2026-11-03 | 1959* / 3919* / 9799* / 19598 / 29397 / 39196 / 58794 | 1091* / 2182* / 5456* / 10913 / 16370 / 21827 / 32740 | 810* / 1621* / 4053* / 8107* / 12160 / 16214 / 24321 | 616* / 1233* / 3082* / 6165* / 9247* / 12330 / 18495 | 518* / 1037* / 2592* / 5185* / 7777* / 10370 / 15555 |
| night TSLA 2026-11-03 | 1948* / 3896* / 9741* / 19482 / 29223 / 38965 / 58447 | 1084* / 2168* / 5420* / 10841 / 16261 / 21682 / 32523 | 805* / 1610* / 4026* / 8053* / 12080 / 16106 / 24160 | 613* / 1227* / 3069* / 6139* / 9208* / 12278 / 18417 | 517* / 1035* / 2587* / 5175* / 7763* / 10351 / 15526 |
| night COIN 2026-11-11 | 1955* / 3911* / 9777* / 19555 / 29333 / 39110 / 58666 | 1088* / 2177* / 5443* / 10886 / 16330 / 21773 / 32660 | 808* / 1617* / 4043* / 8087* / 12130 / 16174 / 24261 | 615* / 1231* / 3077* / 6155* / 9233* / 12311 / 18466 | 518* / 1036* / 2590* / 5181* / 7772* / 10363 / 15544 |
| night MSTR 2026-11-11 | 1960* / 3920* / 9800* / 19600 / 29401 / 39201 / 58802 | 1091* / 2183* / 5457* / 10915 / 16372 / 21830 / 32745 | 810* / 1621* / 4054* / 8108* / 12162 / 16216 / 24325 | 616* / 1233* / 3082* / 6165* / 9248* / 12331 / 18497 | 518* / 1037* / 2592* / 5185* / 7777* / 10370 / 15555 |
| night NVDA 2026-11-11 | 1968* / 3937* / 9843* / 19686 / 29529 / 39372 / 59058 | 1096* / 2193* / 5484* / 10968 / 16453 / 21937 / 32906 | 814* / 1629* / 4074* / 8148* / 12222 / 16296 / 24445 | 618* / 1236* / 3092* / 6184* / 9277* / 12369 / 18554 | 519* / 1038* / 2596* / 5192* / 7788* / 10384 / 15576 |
| night COIN 2026-11-23 | 1965* / 3931* / 9828* / 19657 / 29486 / 39315 / 58973 | 1095* / 2190* / 5475* / 10951 / 16426 / 21902 / 32853 | 813* / 1627* / 4067* / 8135* / 12202 / 16270 / 24405 | 617* / 1235* / 3089* / 6178* / 9267* / 12357 / 18535 | 518* / 1037* / 2594* / 5189* / 7784* / 10379 / 15569 |
| night MSTR 2026-11-23 | 1961* / 3922* / 9806* / 19612 / 29418 / 39224 / 58836 | 1092* / 2184* / 5461* / 10922 / 16383 / 21844 / 32767 | 811* / 1622* / 4056* / 8113* / 12170 / 16227 / 24341 | 616* / 1233* / 3084* / 6168* / 9252* / 12336 / 18504 | 518* / 1037* / 2593* / 5186* / 7779* / 10372 / 15558 |
| night NVDA 2026-11-23 | 1961* / 3922* / 9807* / 19614 / 29421 / 39229 / 58843 | 1092* / 2184* / 5461* / 10923 / 16385 / 21847 / 32771 | 811* / 1622* / 4057* / 8114* / 12172 / 16229 / 24344 | 616* / 1233* / 3084* / 6168* / 9253* / 12337 / 18506 | 518* / 1037* / 2593* / 5186* / 7779* / 10372 / 15559 |
| night COIN 2026-11-24 | 1960* / 3920* / 9800* / 19600 / 29401 / 39201 / 58802 | 1091* / 2183* / 5457* / 10915 / 16372 / 21830 / 32745 | 810* / 1621* / 4054* / 8108* / 12162 / 16216 / 24325 | 616* / 1233* / 3082* / 6165* / 9248* / 12331 / 18497 | 518* / 1037* / 2592* / 5185* / 7777* / 10370 / 15555 |
| night MSTR 2026-11-24 | 1962* / 3924* / 9812* / 19624 / 29437 / 39249 / 58874 | 1093* / 2186* / 5465* / 10930 / 16395 / 21860 / 32790 | 811* / 1623* / 4059* / 8119* / 12179 / 16239 / 24358 | 617* / 1234* / 3085* / 6171* / 9256* / 12342 / 18513 | 518* / 1037* / 2593* / 5187* / 7780* / 10374 / 15561 |
| night NVDA 2026-11-24 | 1963* / 3927* / 9819* / 19639 / 29459 / 39279 / 58919 | 1093* / 2187* / 5469* / 10939 / 16409 / 21879 / 32818 | 812* / 1625* / 4063* / 8126* / 12189 / 16253 / 24379 | 617* / 1234* / 3087* / 6174* / 9261* / 12348 / 18523 | 518* / 1037* / 2594* / 5188* / 7782* / 10376 / 15565 |
| night TSLA 2026-11-24 | 1955* / 3910* / 9777* / 19554 / 29331 / 39108 / 58662 | 1088* / 2177* / 5443* / 10886 / 16329 / 21772 / 32658 | 808* / 1617* / 4043* / 8086* / 12130 / 16173 / 24260 | 615* / 1231* / 3077* / 6155* / 9233* / 12310 / 18466 | 518* / 1036* / 2590* / 5181* / 7772* / 10362 / 15544 |
| moderate_shock | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |
| severe_shock | 1957* / 3914* / 9786* / 19572 / 29358 / 39144 / 58717 | 1089* / 2179* / 5448* / 10897 / 16346 / 21794 / 32692 | 809* / 1619* / 4047* / 8095* / 12142 / 16190 / 24285 | 615* / 1231* / 3079* / 6159* / 9239* / 12318 / 18478 | 518* / 1036* / 2591* / 5182* / 7774* / 10365 / 15548 |

Residual risk of existing boost positions (FR-COV-09): the gate limits new risk only, so on the scenarios where coverage fell below the minimum the positions opened while coverage was valid stay at their boost LTV. The first three result columns replay D on that uncapped boost book with the liquidation threshold lltvBoost (the 500 bp reference discount); the last three show D+coverage on the same scenarios, where the book was cut to lltvBase. Bad debt in USD, unresolved exposure in USD-h, worst LTV at the open in bp (the highest among unresolved positions). One row per stress level.

| lltvBoost | Capacity | Stress | Scenarios below the minimum | Bad debt (USD) | Unresolved exposure (USD-h) | Worst LTV at the open (bp) | D+coverage bad debt (USD) | D+coverage unresolved exposure (USD-h) | D+coverage worst LTV at the open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 60% | 5% | calibrated | 82 | 0.00 | 1400298125.00 | 6902 | 0.00 | 1400298125.00 | 6902 |
| 60% | 5% | 15% | 82 | 0.00 | 1400298125.00 | 6902 | 0.00 | 1400298125.00 | 6902 |
| 60% | 10% | calibrated | 82 | 0.00 | 589131875.00 | 6679 | 0.00 | 589131875.00 | 6679 |
| 60% | 10% | 15% | 82 | 0.00 | 589131875.00 | 6679 | 0.00 | 589131875.00 | 6679 |
| 60% | 25% | calibrated | 71 | 0.00 | 297410819.69 | 6355 | 0.00 | 297410819.69 | 6355 |
| 60% | 25% | 15% | 82 | 0.00 | 457550819.69 | 6355 | 0.00 | 457550819.69 | 6355 |
| 60% | 50% | calibrated | 0 | - | - | - | - | - | - |
| 60% | 50% | 15% | 0 | - | - | - | - | - | - |
| 60% | 75% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 60% | 75% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 60% | 100% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 60% | 100% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 60% | 150% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 60% | 150% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 70% | 5% | calibrated | 82 | 0.00 | 1736939800.00 | 8625 | 0.00 | 0.00 | 0 |
| 70% | 5% | 15% | 82 | 0.00 | 1736939800.00 | 8625 | 0.00 | 0.00 | 0 |
| 70% | 10% | calibrated | 82 | 0.00 | 777856035.90 | 7793 | 0.00 | 0.00 | 0 |
| 70% | 10% | 15% | 82 | 0.00 | 777856035.90 | 7793 | 0.00 | 0.00 | 0 |
| 70% | 25% | calibrated | 82 | 0.00 | 562329366.03 | 7414 | 0.00 | 0.00 | 0 |
| 70% | 25% | 15% | 82 | 0.00 | 562329366.03 | 7414 | 0.00 | 0.00 | 0 |
| 70% | 50% | calibrated | 71 | 0.00 | 375499366.03 | 7414 | 0.00 | 0.00 | 0 |
| 70% | 50% | 15% | 0 | - | - | - | - | - | - |
| 70% | 75% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 70% | 75% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 70% | 100% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 70% | 100% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 70% | 150% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 70% | 150% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 75% | 5% | calibrated | 82 | 0.00 | 1973115600.00 | 9375 | 0.00 | 0.00 | 0 |
| 75% | 5% | 15% | 82 | 0.00 | 1973115600.00 | 9375 | 0.00 | 0.00 | 0 |
| 75% | 10% | calibrated | 82 | 0.00 | 1032466226.12 | 9375 | 0.00 | 0.00 | 0 |
| 75% | 10% | 15% | 82 | 0.00 | 1032466226.12 | 9375 | 0.00 | 0.00 | 0 |
| 75% | 25% | calibrated | 82 | 0.00 | 625418747.20 | 9375 | 0.00 | 0.00 | 0 |
| 75% | 25% | 15% | 82 | 0.00 | 625418747.20 | 9375 | 0.00 | 0.00 | 0 |
| 75% | 50% | calibrated | 71 | 0.00 | 424940747.20 | 7944 | 0.00 | 0.00 | 0 |
| 75% | 50% | 15% | 82 | 0.00 | 625115747.20 | 7944 | 0.00 | 0.00 | 0 |
| 75% | 75% (capital-heavy) | calibrated | 38 | 0.00 | 274241997.20 | 7944 | 0.00 | 0.00 | 0 |
| 75% | 75% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 75% | 100% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 75% | 100% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 75% | 150% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 75% | 150% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 80% | 5% | calibrated | 82 | 0.00 | 2383662549.67 | 10000 | 0.00 | 0.00 | 0 |
| 80% | 5% | 15% | 82 | 0.00 | 2383662549.67 | 10000 | 0.00 | 0.00 | 0 |
| 80% | 10% | calibrated | 82 | 0.00 | 1608739427.02 | 10000 | 0.00 | 0.00 | 0 |
| 80% | 10% | 15% | 82 | 0.00 | 1608739427.02 | 10000 | 0.00 | 0.00 | 0 |
| 80% | 25% | calibrated | 82 | 0.00 | 918213066.97 | 10427 | 0.00 | 0.00 | 0 |
| 80% | 25% | 15% | 82 | 0.00 | 918213066.97 | 10427 | 0.00 | 0.00 | 0 |
| 80% | 50% | calibrated | 82 | 367.50 | 902057661.46 | 9687 | 0.00 | 0.00 | 0 |
| 80% | 50% | 15% | 82 | 367.50 | 902057661.46 | 9687 | 0.00 | 0.00 | 0 |
| 80% | 75% (capital-heavy) | calibrated | 71 | 0.00 | 661536337.55 | 8473 | 0.00 | 0.00 | 0 |
| 80% | 75% (capital-heavy) | 15% | 82 | 320.00 | 902057661.46 | 9687 | 0.00 | 0.00 | 0 |
| 80% | 100% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 80% | 100% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 80% | 150% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 80% | 150% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 85% | 5% | calibrated | 82 | 0.00 | 2896133035.72 | 13125 | 0.00 | 0.00 | 0 |
| 85% | 5% | 15% | 82 | 0.00 | 2896133035.72 | 13125 | 0.00 | 0.00 | 0 |
| 85% | 10% | calibrated | 82 | 400.00 | 2248410845.36 | 10625 | 0.00 | 0.00 | 0 |
| 85% | 10% | 15% | 82 | 400.00 | 2248410845.36 | 10625 | 0.00 | 0.00 | 0 |
| 85% | 25% | calibrated | 82 | 353.33 | 1074197579.42 | 15000 | 0.00 | 0.00 | 0 |
| 85% | 25% | 15% | 82 | 353.33 | 1074197579.42 | 15000 | 0.00 | 0.00 | 0 |
| 85% | 50% | calibrated | 82 | 1653.33 | 973810601.62 | 9687 | 0.00 | 0.00 | 0 |
| 85% | 50% | 15% | 82 | 1653.33 | 973810601.62 | 9687 | 0.00 | 0.00 | 0 |
| 85% | 75% (capital-heavy) | calibrated | 82 | 1560.00 | 973810601.62 | 9687 | 0.00 | 0.00 | 0 |
| 85% | 75% (capital-heavy) | 15% | 82 | 1560.00 | 973810601.62 | 9687 | 0.00 | 0.00 | 0 |
| 85% | 100% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 85% | 100% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |
| 85% | 150% (capital-heavy) | calibrated | 0 | - | - | - | - | - | - |
| 85% | 150% (capital-heavy) | 15% | 0 | - | - | - | - | - | - |

## 6. Summary: headline result

The headline of the benchmark is the required capacity: for each lltvBoost, how much committed capacity the facility needs before that lltvBoost is safe and affordable. A cell counts only if the coverage gate actually opened at that capacity (D-130): without the gate the book runs capped at lltvBase and a result says nothing about the boost. Subsections: required capacity, the same search per capacity level, the analytic model against the simulation, the 1 - d line and the method.

### Required capacity

Rows: lltvBoost above lltvBase. Columns: the stress level of D+coverage's coverage computation (the asset's calibrated drop, and 15%). Each cell is the lowest capacity level at which (1) the coverage gate opened (coverage at or above 10000 bp at the window start in every scenario) AND (2) D+coverage has zero bad debt over every scenario AND (3) the aggregate provider P&L is positive at 50 bp hedging AND (4) D's borrower cost including fees is below A's bonus at that LLTV; with the qualifying discount (the lowest that qualifies), the share of scenarios in which the gate opened at that level, and the marks: fee-dependent when the provider P&L excluding fees is zero or negative, fragile when the worst single scenario is negative. "not achievable" means no swept capacity level qualifies. Levels from 75% are capital-heavy: the providers commit most or all of the asset's collateral value.

| lltvBoost | Calibrated stress | 15% stress |
| --- | --- | --- |
| 70% | 75% (capital-heavy), discount 200 bp, gate open in 100% of scenarios | 50%, discount 200 bp, gate open in 100% of scenarios |
| 75% | 100% (capital-heavy), discount 200 bp, gate open in 100% of scenarios | 75% (capital-heavy), discount 200 bp, gate open in 100% of scenarios |
| 80% | not achievable | not achievable |
| 85% | not achievable | not achievable |

Sensitivity, worst case (cap at its D-106 maximum): the lowest swept capacity at which the coverage gate opens in every scenario (coverage only, facility outcomes not re-run), with the stress sale sized at the benchmark's discount cap of 1000 bp (backtest.stress_discount_cap_bp, D-135, clipped by D-106) and at the market's cap at its D-106 maximum, the old assumption.

| lltvBoost (gate only) | calibrated, benchmark cap | calibrated, worst case (cap at its D-106 maximum) | 15%, benchmark cap | 15%, worst case (cap at its D-106 maximum) |
| --- | --- | --- | --- | --- |
| 70% | 75% (capital-heavy) | 100% (capital-heavy) | 50% | 100% (capital-heavy) |
| 75% | 100% (capital-heavy) | 100% (capital-heavy) | 75% (capital-heavy) | 100% (capital-heavy) |
| 80% | 100% (capital-heavy) | 100% (capital-heavy) | 100% (capital-heavy) | 100% (capital-heavy) |
| 85% | 100% (capital-heavy) | 100% (capital-heavy) | 100% (capital-heavy) | 100% (capital-heavy) |

Figures of the qualifying cells (provider P&L in USD, aggregated over every scenario; borrower cost and A's bonus in bp):

- lltvBoost 70%, calibrated stress: capacity 75% (capital-heavy) at 200 bp discount; borrower cost including fees 215 bp against A's bonus 989 bp; provider P&L 0 bp 1369608.89, 50 bp 1168667.27, 150 bp 766784.02; excluding fees (50 bp) 619228.27; worst scenario 44.36 (moderate_shock); marks: -
- lltvBoost 70%, 15% stress: capacity 50% at 200 bp discount; borrower cost including fees 211 bp against A's bonus 989 bp; provider P&L 0 bp 1186484.46, 50 bp 985540.72, 150 bp 583653.26; excluding fees (50 bp) 619239.72; worst scenario 41.36 (moderate_shock); marks: -
- lltvBoost 75%, calibrated stress: capacity 100% (capital-heavy) at 200 bp discount; borrower cost including fees 218 bp against A's bonus 810 bp; provider P&L 0 bp 1723887.08, 50 bp 1481016.11, 150 bp 995274.17; excluding fees (50 bp) 748439.11; worst scenario 53.45 (moderate_shock); marks: -
- lltvBoost 75%, 15% stress: capacity 75% (capital-heavy) at 200 bp discount; borrower cost including fees 214 bp against A's bonus 810 bp; provider P&L 0 bp 1540749.08, 50 bp 1297878.11, 150 bp 812136.17; excluding fees (50 bp) 748439.11; worst scenario 50.45 (moderate_shock); marks: -

Share of scenarios in which the gate opened (coverage at or above the minimum at the window start), per capacity level, stress level and lltvBoost:

| Capacity | calibrated / 60% | calibrated / 70% | calibrated / 75% | calibrated / 80% | calibrated / 85% | 15% / 60% | 15% / 70% | 15% / 75% | 15% / 80% | 15% / 85% |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 5% | 0% | 0% | 0% | 0% | 0% | 0% | 0% | 0% | 0% | 0% |
| 10% | 0% | 0% | 0% | 0% | 0% | 0% | 0% | 0% | 0% | 0% |
| 25% | 13% | 0% | 0% | 0% | 0% | 0% | 0% | 0% | 0% | 0% |
| 50% | 100% | 13% | 13% | 0% | 0% | 100% | 100% | 0% | 0% | 0% |
| 75% (capital-heavy) | 100% | 100% | 53% | 13% | 0% | 100% | 100% | 100% | 0% | 0% |
| 100% (capital-heavy) | 100% | 100% | 100% | 100% | 100% | 100% | 100% | 100% | 100% | 100% |
| 150% (capital-heavy) | 100% | 100% | 100% | 100% | 100% | 100% | 100% | 100% | 100% | 100% |

### Headline by capacity level

For each capacity level and stress level, the highest lltvBoost at which the coverage gate opened (coverage at or above the minimum at the window start in every scenario) AND D+coverage has zero bad debt over every scenario AND the aggregate provider P&L after hedging is positive at 50 bp hedging (the other hedging costs are shown beside it, not gated; D-109) AND D's own borrower cost including fees, read from D's cells at the same capacity, discount and lltvBoost, not D+coverage's (discount cost per dollar repaid plus commitment fees per dollar of debt, each aggregated over the run) is below A's bonus (LIF - 1 at that LLTV). Among the discounts that qualify at that lltvBoost the lowest is shown (PROVISIONAL D-122). The cell prints the P&L excluding fees and the worst single-scenario P&L (including fees, 50 bp); it is marked fee-dependent when the P&L excluding fees is zero or negative and fragile when the worst scenario is negative; a mark never empties the cell. "not achievable: coverage gate never opened" means the gate did not open at any swept lltvBoost, so no cell can count; "not achievable" means the gate opened somewhere but no lltvBoost qualifies at any swept discount.

| Capacity | Stress | Headline lltvBoost | Discount (bp) | A's bonus (bp) | Borrower cost incl. fees (bp) | Provider P&L 0 bp | Provider P&L 50 bp | Provider P&L 150 bp | P&L excl. fees (50 bp) | Worst scenario P&L (50 bp) | Marks |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 5% | calibrated | not achievable: coverage gate never opened | - | - | - | - | - | - | - | - | - |
| 5% | 15% | not achievable: coverage gate never opened | - | - | - | - | - | - | - | - | - |
| 10% | calibrated | not achievable: coverage gate never opened | - | - | - | - | - | - | - | - | - |
| 10% | 15% | not achievable: coverage gate never opened | - | - | - | - | - | - | - | - | - |
| 25% | calibrated | not achievable: coverage gate never opened | - | - | - | - | - | - | - | - | - |
| 25% | 15% | not achievable: coverage gate never opened | - | - | - | - | - | - | - | - | - |
| 50% | calibrated | 60% | 200 | 1363 | 213 | 911516.59 | 777938.77 | 510783.13 | 411637.77 | 29.73 (moderate_shock) | - |
| 50% | 15% | 70% | 200 | 989 | 211 | 1186484.46 | 985540.72 | 583653.26 | 619239.72 | 41.36 (moderate_shock) | - |
| 75% (capital-heavy) | calibrated | 70% | 200 | 989 | 215 | 1369608.89 | 1168667.27 | 766784.02 | 619228.27 | 44.36 (moderate_shock) | - |
| 75% (capital-heavy) | 15% | 75% | 200 | 810 | 214 | 1540749.08 | 1297878.11 | 812136.17 | 748439.11 | 50.45 (moderate_shock) | - |
| 100% (capital-heavy) | calibrated | 75% | 200 | 810 | 218 | 1723887.08 | 1481016.11 | 995274.17 | 748439.11 | 53.45 (moderate_shock) | - |
| 100% (capital-heavy) | 15% | 75% | 200 | 810 | 218 | 1723887.08 | 1481016.11 | 995274.17 | 748439.11 | 53.45 (moderate_shock) | - |
| 150% (capital-heavy) | calibrated | 75% | 200 | 810 | 225 | 2090163.08 | 1847292.11 | 1361550.17 | 748439.11 | 59.45 (moderate_shock) | - |
| 150% (capital-heavy) | 15% | 75% | 200 | 810 | 225 | 2090163.08 | 1847292.11 | 1361550.17 | 748439.11 | 59.45 (moderate_shock) | - |

Why each cell qualifies or not, per discount (gate = the coverage gate did not open in every scenario, with the number of scenarios where it did; bad debt = bad debt in some scenario; P&L = aggregate provider P&L at 50 bp not positive; cost = borrower cost including fees not below A's bonus):

- lltvBoost 60%, capacity 5%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 60%, capacity 5%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 60%, capacity 10%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 60%, capacity 10%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 60%, capacity 25%, calibrated stress: gate open in 11 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 60%, capacity 25%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 60%, capacity 50%, calibrated stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 60%, capacity 50%, 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 60%, capacity 75% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 60%, capacity 75% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 60%, capacity 100% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 60%, capacity 100% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 60%, capacity 150% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 60%, capacity 150% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 70%, capacity 5%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 70%, capacity 5%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 70%, capacity 10%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 70%, capacity 10%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 70%, capacity 25%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 70%, capacity 25%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 70%, capacity 50%, calibrated stress: gate open in 11 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 70%, capacity 50%, 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 70%, capacity 75% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 70%, capacity 75% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 70%, capacity 100% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 70%, capacity 100% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 70%, capacity 150% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 70%, capacity 150% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 75%, capacity 5%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 75%, capacity 5%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 75%, capacity 10%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 75%, capacity 10%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 75%, capacity 25%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 75%, capacity 25%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 75%, capacity 50%, calibrated stress: gate open in 11 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 75%, capacity 50%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 75%, capacity 75% (capital-heavy), calibrated stress: gate open in 44 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 75%, capacity 75% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 75%, capacity 100% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 75%, capacity 100% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 75%, capacity 150% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 75%, capacity 150% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: ok; 300 bp: ok; 500 bp: ok
- lltvBoost 80%, capacity 5%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 80%, capacity 5%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 80%, capacity 10%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 80%, capacity 10%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 80%, capacity 25%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 80%, capacity 25%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 80%, capacity 50%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 80%, capacity 50%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 80%, capacity 75% (capital-heavy), calibrated stress: gate open in 11 of 82 scenarios; 200 bp: gate+bad debt; 300 bp: gate+bad debt; 500 bp: gate+bad debt
- lltvBoost 80%, capacity 75% (capital-heavy), 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate
- lltvBoost 80%, capacity 100% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: bad debt; 300 bp: bad debt; 500 bp: bad debt
- lltvBoost 80%, capacity 100% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: bad debt; 300 bp: bad debt; 500 bp: bad debt
- lltvBoost 80%, capacity 150% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: bad debt; 300 bp: bad debt; 500 bp: bad debt
- lltvBoost 80%, capacity 150% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: bad debt; 300 bp: bad debt; 500 bp: bad debt
- lltvBoost 85%, capacity 5%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate+cost
- lltvBoost 85%, capacity 5%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate+cost
- lltvBoost 85%, capacity 10%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate+cost
- lltvBoost 85%, capacity 10%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate+cost
- lltvBoost 85%, capacity 25%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate+cost
- lltvBoost 85%, capacity 25%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate+cost
- lltvBoost 85%, capacity 50%, calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate+cost
- lltvBoost 85%, capacity 50%, 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate+cost
- lltvBoost 85%, capacity 75% (capital-heavy), calibrated stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate+cost
- lltvBoost 85%, capacity 75% (capital-heavy), 15% stress: gate open in 0 of 82 scenarios; 200 bp: gate; 300 bp: gate; 500 bp: gate+cost
- lltvBoost 85%, capacity 100% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: bad debt; 300 bp: bad debt; 500 bp: bad debt+cost
- lltvBoost 85%, capacity 100% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: bad debt; 300 bp: bad debt; 500 bp: bad debt+cost
- lltvBoost 85%, capacity 150% (capital-heavy), calibrated stress: gate open in 82 of 82 scenarios; 200 bp: bad debt; 300 bp: bad debt; 500 bp: bad debt+cost
- lltvBoost 85%, capacity 150% (capital-heavy), 15% stress: gate open in 82 of 82 scenarios; 200 bp: bad debt; 300 bp: bad debt; 500 bp: bad debt+cost

### Analytic vs simulated required capacity

Required capacity is the stress sale as a share of the asset's total collateral, in bp: the capacity at which coverage reaches 10000 bp. Analytic = the formula of the method section integrated over the stylized book (LTV spread evenly from lltvBoost - 1000 bp to lltvBoost, equal collateral per bucket) at the stress drop of the row and the discount cap of the benchmark's markets, backtest.stress_discount_cap_bp = 1000 bp (D-135), clipped by D-106 to below 10000 - (lltvBoost - 500 bp) where the restore target leaves no room. Simulated = coverage.Compute on the actual positions at the window start, the maximum over the asset's scenarios in the run. Difference = simulated - analytic. The same series is written as chart-ready CSV to required_capacity.csv (columns lltv_bp, stress, asset, stress_drop_bp, analytic_bp, simulated_bp, difference_bp; an asset without a scenario has empty simulated and difference). The two series agree because both are computed on the same bucketed book (the stress sale of each bucket is the same formula, rounded up per position and per bucket), so a difference can only come from that rounding; the comparison checks the integration of the formula over the book, not an independent model of it.

| LLTV | Stress | Asset | Stress drop (bp) | Analytic required capacity (bp) | Simulated required capacity (bp) | Difference (bp) |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | calibrated | TSLA | 1324 | 2248 | 2263 | 15 |
| 60% | calibrated | NVDA | 2006 | 3944 | 3947 | 3 |
| 60% | calibrated | META | 1713 | 3249 | 3249 | 0 |
| 60% | calibrated | COIN | 1653 | 2832 | 2845 | 13 |
| 60% | calibrated | MSTR | 2207 | 4451 | 4475 | 24 |
| 60% | 15% | TSLA | 1500 | 2555 | 2570 | 15 |
| 60% | 15% | NVDA | 1500 | 2555 | 2558 | 3 |
| 60% | 15% | META | 1500 | 2555 | 2555 | 0 |
| 60% | 15% | COIN | 1500 | 2555 | 2568 | 13 |
| 60% | 15% | MSTR | 1500 | 2555 | 2573 | 18 |
| 70% | calibrated | TSLA | 1324 | 3636 | 3660 | 24 |
| 70% | calibrated | NVDA | 2006 | 6525 | 6531 | 6 |
| 70% | calibrated | META | 1713 | 5375 | 5375 | 0 |
| 70% | calibrated | COIN | 1653 | 5149 | 5175 | 26 |
| 70% | calibrated | MSTR | 2207 | 7364 | 7404 | 40 |
| 70% | 15% | TSLA | 1500 | 4589 | 4620 | 31 |
| 70% | 15% | NVDA | 1500 | 4589 | 4594 | 5 |
| 70% | 15% | META | 1500 | 4589 | 4589 | 0 |
| 70% | 15% | COIN | 1500 | 4589 | 4614 | 25 |
| 70% | 15% | MSTR | 1500 | 4589 | 4625 | 36 |
| 75% | calibrated | TSLA | 1324 | 4850 | 4883 | 33 |
| 75% | calibrated | NVDA | 2006 | 8332 | 8337 | 5 |
| 75% | calibrated | META | 1713 | 7185 | 7185 | 0 |
| 75% | calibrated | COIN | 1653 | 6932 | 6967 | 35 |
| 75% | calibrated | MSTR | 2207 | 8985 | 9016 | 31 |
| 75% | 15% | TSLA | 1500 | 6177 | 6219 | 42 |
| 75% | 15% | NVDA | 1500 | 6177 | 6185 | 8 |
| 75% | 15% | META | 1500 | 6177 | 6177 | 0 |
| 75% | 15% | COIN | 1500 | 6177 | 6211 | 34 |
| 75% | 15% | MSTR | 1500 | 6177 | 6226 | 49 |
| 80% | calibrated | TSLA | 1324 | 7336 | 7382 | 46 |
| 80% | calibrated | NVDA | 2006 | 9676 | 9678 | 2 |
| 80% | calibrated | META | 1713 | 8928 | 8928 | 0 |
| 80% | calibrated | COIN | 1653 | 8744 | 8773 | 29 |
| 80% | calibrated | MSTR | 2207 | 9977 | 9991 | 14 |
| 80% | 15% | TSLA | 1500 | 8118 | 8153 | 35 |
| 80% | 15% | NVDA | 1500 | 8118 | 8124 | 6 |
| 80% | 15% | META | 1500 | 8118 | 8118 | 0 |
| 80% | 15% | COIN | 1500 | 8118 | 8147 | 29 |
| 80% | 15% | MSTR | 1500 | 8118 | 8159 | 41 |
| 85% | calibrated | TSLA | 1324 | 9155 | 9191 | 36 |
| 85% | calibrated | NVDA | 2006 | 10000 | 10000 | 0 |
| 85% | calibrated | META | 1713 | 10000 | 10000 | 0 |
| 85% | calibrated | COIN | 1653 | 9971 | 9986 | 15 |
| 85% | calibrated | MSTR | 2207 | 10000 | 10000 | 0 |
| 85% | 15% | TSLA | 1500 | 9648 | 9665 | 17 |
| 85% | 15% | NVDA | 1500 | 9648 | 9651 | 3 |
| 85% | 15% | META | 1500 | 9648 | 9648 | 0 |
| 85% | 15% | COIN | 1500 | 9648 | 9662 | 14 |
| 85% | 15% | MSTR | 1500 | 9648 | 9669 | 21 |

Sensitivity, worst case (cap at its D-106 maximum): the same series with the stress sale sized at the market's discount cap at its D-106 maximum (10000 - (lltvBoost - 500 bp) - 1 bp, the old assumption: the denominator 1 - T/(1-d) is then close to zero and every breached position counts as a full sale). It is not written to the CSV.

| LLTV (worst case) | Stress | Asset | Stress drop (bp) | Analytic required capacity, worst case (cap at its D-106 maximum) (bp) | Simulated required capacity, worst case (cap at its D-106 maximum) (bp) | Difference (bp) |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | calibrated | TSLA | 1324 | 8000 | 8000 | 0 |
| 60% | calibrated | NVDA | 2006 | 10000 | 10000 | 0 |
| 60% | calibrated | META | 1713 | 10000 | 10000 | 0 |
| 60% | calibrated | COIN | 1653 | 8000 | 8000 | 0 |
| 60% | calibrated | MSTR | 2207 | 10000 | 10000 | 0 |
| 60% | 15% | TSLA | 1500 | 8000 | 8000 | 0 |
| 60% | 15% | NVDA | 1500 | 8000 | 8000 | 0 |
| 60% | 15% | META | 1500 | 8000 | 8000 | 0 |
| 60% | 15% | COIN | 1500 | 8000 | 8000 | 0 |
| 60% | 15% | MSTR | 1500 | 8000 | 8000 | 0 |
| 70% | calibrated | TSLA | 1324 | 8000 | 8000 | 0 |
| 70% | calibrated | NVDA | 2006 | 10000 | 10000 | 0 |
| 70% | calibrated | META | 1713 | 10000 | 10000 | 0 |
| 70% | calibrated | COIN | 1653 | 10000 | 10000 | 0 |
| 70% | calibrated | MSTR | 2207 | 10000 | 10000 | 0 |
| 70% | 15% | TSLA | 1500 | 10000 | 10000 | 0 |
| 70% | 15% | NVDA | 1500 | 10000 | 10000 | 0 |
| 70% | 15% | META | 1500 | 10000 | 10000 | 0 |
| 70% | 15% | COIN | 1500 | 10000 | 10000 | 0 |
| 70% | 15% | MSTR | 1500 | 10000 | 10000 | 0 |
| 75% | calibrated | TSLA | 1324 | 8000 | 8000 | 0 |
| 75% | calibrated | NVDA | 2006 | 10000 | 10000 | 0 |
| 75% | calibrated | META | 1713 | 10000 | 10000 | 0 |
| 75% | calibrated | COIN | 1653 | 10000 | 10000 | 0 |
| 75% | calibrated | MSTR | 2207 | 10000 | 10000 | 0 |
| 75% | 15% | TSLA | 1500 | 10000 | 10000 | 0 |
| 75% | 15% | NVDA | 1500 | 10000 | 10000 | 0 |
| 75% | 15% | META | 1500 | 10000 | 10000 | 0 |
| 75% | 15% | COIN | 1500 | 10000 | 10000 | 0 |
| 75% | 15% | MSTR | 1500 | 10000 | 10000 | 0 |
| 80% | calibrated | TSLA | 1324 | 10000 | 10000 | 0 |
| 80% | calibrated | NVDA | 2006 | 10000 | 10000 | 0 |
| 80% | calibrated | META | 1713 | 10000 | 10000 | 0 |
| 80% | calibrated | COIN | 1653 | 10000 | 10000 | 0 |
| 80% | calibrated | MSTR | 2207 | 10000 | 10000 | 0 |
| 80% | 15% | TSLA | 1500 | 10000 | 10000 | 0 |
| 80% | 15% | NVDA | 1500 | 10000 | 10000 | 0 |
| 80% | 15% | META | 1500 | 10000 | 10000 | 0 |
| 80% | 15% | COIN | 1500 | 10000 | 10000 | 0 |
| 80% | 15% | MSTR | 1500 | 10000 | 10000 | 0 |
| 85% | calibrated | TSLA | 1324 | 10000 | 10000 | 0 |
| 85% | calibrated | NVDA | 2006 | 10000 | 10000 | 0 |
| 85% | calibrated | META | 1713 | 10000 | 10000 | 0 |
| 85% | calibrated | COIN | 1653 | 10000 | 10000 | 0 |
| 85% | calibrated | MSTR | 2207 | 10000 | 10000 | 0 |
| 85% | 15% | TSLA | 1500 | 10000 | 10000 | 0 |
| 85% | 15% | NVDA | 1500 | 10000 | 10000 | 0 |
| 85% | 15% | META | 1500 | 10000 | 10000 | 0 |
| 85% | 15% | COIN | 1500 | 10000 | 10000 | 0 |
| 85% | 15% | MSTR | 1500 | 10000 | 10000 | 0 |

### The 1 - d line

A fill at discount d sells collateral worth c for c(1-d) of debt. The position's LTV falls only while debt / collateral value is below 1 - d: at or above the line 1 - d a fill cannot improve health, it raises the LTV. The line is a property of the discount, not of the market. The last column is the instant price drop that takes a position sitting exactly at lltvBoost 85% onto the line, 1 - L / (1 - d) rounded up.

| Discount (bp) | 1 - d line (bp) | 1 - d line (LTV) | Drop from lltvBoost 85% to the line (bp) | Beyond the 15% stress drop |
| --- | --- | --- | --- | --- |
| 200 | 9800 | 98% | 1327 | yes |
| 300 | 9700 | 97% | 1238 | yes |
| 500 | 9500 | 95% | 1053 | yes |

At the benchmark's discount cap of 1000 bp (backtest.stress_discount_cap_bp, D-135, clipped by D-106) the line is 9000 bp (90%): a position at lltvBoost 85% reaches it after an instant drop of 556 bp, and positions at or above it after the drop sell their full collateral in the stress sale.

For lltvBoost 85% every tested discount has its line within the 15% stress drop: a position at the threshold that is hit by the stress drop is on or past the line, where no fill can improve its health, and the stress sale of that position is its whole collateral (method section: the restore quantity reaches 100% exactly when the LTV after the drop is at or above the line).

### Method: the stress sale

For a position at LTV L (debt over collateral value before the drop) in a market with liquidation threshold LLTV, an instant price drop x, a restore target T = LLTV - 500 bp (liquidation.target_buffer_bp) and a sale filled at discount d, the proceeds needed to bring it back to T, as a share of the pre-drop collateral value, are

    proceeds = (L - T(1-x)) / (1 - T/(1-d))

(selling collateral worth c at the discount repays c(1-d) of the debt; solve (L - proceeds) / ((1-x) - proceeds/(1-d)) = T). The proceeds are capped at the debt (D-28). A position that is not above its LLTV after the drop, L/(1-x) <= LLTV, sells nothing; a position with L/(1-x) >= 1 is underwater after the drop and sells its full collateral. The quantity share of the position's collateral is proceeds / ((1-d)(1-x)), at most 100%: when it would exceed 100% the position sells all of its collateral, which happens exactly when L/(1-x) >= 1-d (the 1 - d line below: past it a fill cannot improve health). The coverage of FR-COV-01 is the committed capacity over the sum of these sales over the book (coverage.Compute rounds each sale up and coverage down).

A worked example you can check by hand: L = 80% (a position at its LLTV), T = 75%, x = 15%. After the drop the LTV is 80% / 85% = 94.1176% of the new value: above the LLTV, below 100%, so the position is liquidated. The numerator is L - T(1-x) = 80% - 75% x 85% = 16.2500% of the pre-drop value.

- At d = 500 bp (5%, the highest discount of the full grid): 1 - T/(1-d) = 1 - 75% / 95% = 21.0526%, so proceeds = 77.1875% of the pre-drop value (below the debt of 80%, so the cap does not bind) and the quantity share = 77.1875% / (95% x 85%) = 95.5883% of the collateral.
- At the benchmark's discount cap (backtest.stress_discount_cap_bp, D-135, clipped by D-106), d = 1000 bp: the 1 - d line is 90%. After the drop the position's LTV is 80% / 85% = 94.1176%, at or above the line, so a fill cannot improve its health and it sells its full collateral: 100% of the collateral, proceeds (1-x)(1-d) = 85% x 90% = 76.5000% of the pre-drop value, 3.5000% short of the debt of 80%.
- A position at L = 70%, same x and T, at d = 1000 bp: L / (1-x) = 82.3529% is above the LLTV and below the 90% line, so it is liquidated and sells 49.0197% of its collateral. Positions whose post-drop LTV is at or above 1 - d sell their full collateral; the rest sell this share.
- The sensitivity worst case (cap at its D-106 maximum) sizes the same sale at the D-106 maximum of the cap, 1 bp below 10000 - (lltvBoost - 500 bp); there 1 - d - T is close to zero and almost every breached position is on the full-sale side.

What this means for coverage: at the 15% stress a book at lltvBoost 85% needs 9648 bp of its collateral sold (analytic series above), because every position whose post-drop LTV is at or above the 1 - d line sells all of its collateral and the others sell the share of the method section. Coverage is committed capacity over that sale, so a capacity of 50% (5000 bp) covers floor(5000 x 10000 / 9648) = 5182 bp, below the 10000 bp minimum: the gate stays shut at 50% and below, and opens only once the capacity reaches the required capacity (about 9648 bp at this stress).

## Comparison

Positions are stylized (not measured): the totals below replay a stylized book (positions.yaml placeholders spread over LTV buckets), so they compare mechanisms, not markets. Totals over the 32 weekends and shocks on which all six strategies run (real weekends with a perp-reconstructed reference, and both synthetic shocks), at multiplier 1x. Bad debt, fill count, fill volume (USD: seized value at the reference price for the baselines, quantity times fill price for D), borrower loss, provider P&L, unresolved and unresolved exposure are sums; borrower loss per $ repaid is the total loss over the total debt repaid; average discount is the mean over the runs; peak queue and time to resolution are the maximum; highest LTV with zero bad debt is the minimum, the level safe on every run.

Borrower loss is the liquidation penalty (seized value minus debt repaid) for A, A-partial, C, E and D (D: the discount paid to the provider). Impact slippage is the liquidator's cost there and decides only whether the liquidator acts. Baseline B sells into the market on the borrower's behalf, so B's borrower loss also carries its slippage (D-94). Unresolved exposure is the debt of every position still above its LLTV at the Monday open, times the hours from when it first became liquidatable to the open (D-97).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 58 | 24961339.70 | 641 | 6 | 5999 | 2992339.70 | 1362 | 1943151.86 | 89h0m0s | 42 | 340300000.00 |
| A-partial restore-to-target | 0.00 | 95 | 13221336.32 | 1091 | 6 | 5999 | 1585161.45 | 1362 | 1518038.60 | 89h0m0s | 5 | 36720000.00 |
| B blocked until open | 0.00 | 80 | 43309743.95 | 1016 | 5 | 5999 | 5258039.18 | 1379 | 5128448.71 | 89h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 31 | 15499132.00 | 449 | 6 | 5999 | 1859132.00 | 1363 | 1216454.35 | 52h0m0s | 27 | 280136250.00 |
| D facility | 0.00 | 98 | 9359204.58 | 395 | 4 | 5999 | 492351.91 | 526 | 492351.91 | 71h0m0s | 17 | 438582500.00 |
| E 24/7 continuous | 0.00 | 64 | 27665733.70 | 679 | 5 | 5999 | 3316733.70 | 1362 | 2138426.96 | 83h0m0s | 48 | 1091793125.00 |

## Impact sweep

Totals over the same 32 runs at each impact multiplier (0.5x, 1x and 2x of the measured impact; D-33). The facility has no impact model, so strategy D is identical on every row.

The sweep is non-monotonic for A, A-partial, C and E, and that is correct. A liquidator acts only when the liquidation bonus exceeds the impact cost of selling the seized collateral plus gas. A higher multiplier therefore does not just raise the cost of each liquidation: past a point it makes the liquidator walk away from positions it liquidated at a lower multiplier. Those positions then carry no penalty and no fill, so borrower loss can fall as the multiplier rises while unresolved positions and exposure grow (compare the 0.5x and 1x rows). The step comes from the liquidity cliff in the Kraken book (see the Liquidity cliff section): a sale that crosses it flips from cheap to costlier than the bonus. Baseline B sells into the market on the borrower's behalf, so its loss includes the slippage and rises with the multiplier.

Borrower loss (USD)

| Multiplier | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 0.5x | 3766523.70 | 1585161.45 | 5224180.85 | 2251676.00 | 492351.91 | 4090917.70 |
| 1x | 2992339.70 | 1585161.45 | 5258039.18 | 1859132.00 | 492351.91 | 3316733.70 |
| 2x | 2992339.70 | 1585161.45 | 5322834.41 | 1859132.00 | 492351.91 | 3316733.70 |

Bad debt (USD)

| Multiplier | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 0.5x | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 1x | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 2x | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Provider P&L (USD)

| Multiplier | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 0.5x | 2783062.29 | 1552118.04 | 5162307.04 | 1697684.29 | 492351.91 | 3042908.77 |
| 1x | 1943151.86 | 1518038.60 | 5128448.71 | 1216454.35 | 492351.91 | 2138426.96 |
| 2x | 893964.03 | 1450915.74 | 5063653.48 | 573776.71 | 492351.91 | 960120.22 |

## Liquidity cliff

The Kraken order book that prices every baseline's sale has a liquidity cliff of about $700k. This is real data, not a bug (D-94): the curve is measured at three sale sizes ($50k, $250k and $1M, table below) and between them holds the lower point's impact, so it understates impact and the step sits at the next measured size. For NVDA the 1x impact is under 1% at $250k and 14% at $1M: in the NVDA 2026-11-06 run the largest positions seize $682k (impact 0.9%) and $1.09M (impact 14.2%). The thinner books are worse: TSLA fills only 44% of a $1M sale, and META and COIN fill about 58% and 60% of a $250k sale.

This is why A walks away. A's liquidator liquidates only when the bonus exceeds the impact cost of the sale plus gas. At the 60% LLTV of the stylized markets Morpho's incentive is 13.6% of the debt, 12% of the seized value, so a sale that costs 14.2% (the $1.09M NVDA position) is a loss: the liquidator walks away, the position stays above its LLTV, and it is counted as unresolved with its LTV at the Monday open (see the Per-position breakdown). The $682k position costs 0.9% and is liquidated. Facility D has no impact model: its provider commits capital at a fixed discount, so the cliff does not decide whether D liquidates.

| Asset | Sale (USD) | Impact at 1x (bp) | Filled share (bp) |
| --- | --- | --- | --- |
| TSLA | 50000 | 30 | 10000 |
| TSLA | 250000 | 132 | 10000 |
| TSLA | 1000000 | 3077 | 4372 |
| NVDA | 50000 | 25 | 10000 |
| NVDA | 250000 | 92 | 10000 |
| NVDA | 1000000 | 1422 | 10000 |
| META | 50000 | 18 | 10000 |
| META | 250000 | 3601 | 5781 |
| META | 1000000 | 3601 | 1445 |
| COIN | 50000 | 9 | 10000 |
| COIN | 250000 | 379 | 5956 |
| COIN | 1000000 | 379 | 1489 |
| MSTR | 50000 | 17 | 10000 |
| MSTR | 250000 | 522 | 10000 |
| MSTR | 1000000 | 1206 | 10000 |

## Hedging cost sweep

The hedging cost is a sweep, not a single number: 0, 50 and 150 bp of the seized value (D-94). It changes only the liquidator's Provider P&L, which is charged floor(seized value x cost / 10000) per liquidation; bad debt, fills and borrower loss do not move. Totals of Provider P&L (USD) over the same 32 runs, at multiplier 1x. For D the seized value is the fill notional.

| Hedging cost | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 0 bp | 1943151.86 | 1518038.60 | 5128448.71 | 1216454.35 | 492351.91 | 2138426.96 |
| 50 bp | 1818345.16 | 1451931.91 | 4911899.99 | 1138958.69 | 445555.89 | 2000098.29 |
| 150 bp | 1568731.77 | 1319718.55 | 4478802.55 | 983967.37 | 351963.84 | 1723440.95 |

## LTV sensitivity

The position book is spread evenly over 5 LTV buckets from the start LTV to each market's maximum (D-36). Totals over the 30 real weekends with a perp-reconstructed reference, at multiplier 1x, for each start LTV in basis points. The synthetic shocks carry fixed positions and are not part of this run.

Bad debt (USD)

| Start LTV (bp) | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 3000 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 5000 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 7000 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Borrower loss (USD)

| Start LTV (bp) | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 3000 | 1635600.00 | 995858.37 | 3869782.25 | 1210344.00 | 289704.27 | 1850272.50 |
| 5000 | 2989740.50 | 1584068.61 | 5255439.98 | 1859132.00 | 491909.62 | 3314134.50 |
| 7000 | 8178000.00 | 4979291.86 | 19348911.27 | 6051720.00 | 1422785.52 | 8750460.00 |

## LLTV sweep

Every report weekend and shock is repeated at LLTV 60%, 70%, 75%, 80%, 85% with the position book spread evenly from (LLTV - 1000 bp) to LLTV (D-98), 5 buckets per market and asset, so the top bucket sits exactly at the LLTV and bad debt is reachable when the price falls. Collateral totals stay the stylized (not measured) positions.yaml totals. The synthetic shocks are swept on a book built from their own collateral, at a five-minute tick (a run-time bound: the facility retries a refused fill every tick). Weekends without a perp-reconstructed reference are not (no facility scenario can be built) and weeknight closures are not (a run-time bound, PROVISIONAL D-101). Tables show Bad debt (USD) per strategy at multiplier 1x. The first table totals every swept run on which all six strategies are available.

Totals over 32 swept runs

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 79.55 | 79.55 | 79.55 | 0.00 | 0.00 | 79.55 |
| 80% | 567.66 | 567.66 | 567.66 | 0.00 | 0.00 | 567.66 |
| 85% | 1551.52 | 1551.52 | 1551.52 | 0.00 | 344.70 | 1551.52 |

Real weekend COIN 2025-11-28

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend COIN 2026-01-16

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend META 2026-01-16

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-01-16

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend NVDA 2026-01-16

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend TSLA 2026-01-16

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend COIN 2026-01-30

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend META 2026-01-30

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-01-30

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend NVDA 2026-01-30

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend TSLA 2026-01-30

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend COIN 2026-02-06

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-02-06

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend COIN 2026-03-06

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-03-06

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend COIN 2026-04-17

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-04-17

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend COIN 2026-05-15

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-05-15

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend COIN 2026-05-29

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-05-29

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-07-02

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend COIN 2026-11-06

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-11-06

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend NVDA 2026-11-06

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend COIN 2026-11-13

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-11-13

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend NVDA 2026-11-13

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend COIN 2026-11-20

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Real weekend MSTR 2026-11-20

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Synthetic shock moderate_shock

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 80% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 85% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

Synthetic shock severe_shock

| LLTV | A frozen feed | A-partial restore-to-target | B blocked until open | C static LTV cap | D facility | E 24/7 continuous |
| --- | --- | --- | --- | --- | --- | --- |
| 60% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 70% | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 75% | 79.55 | 79.55 | 79.55 | 0.00 | 0.00 | 79.55 |
| 80% | 567.66 | 567.66 | 567.66 | 0.00 | 0.00 | 567.66 |
| 85% | 1551.52 | 1551.52 | 1551.52 | 0.00 | 344.70 | 1551.52 |

## Weekends

### Real weekend COIN 2025-11-28

Window 2025-11-28T18:00:00Z to 2025-12-01T14:30:00Z. Friday close 272.820000, Monday open 260.525000.

Stress criterion: perp_drawdown (primary)

Gap -4.5066%; perp drawdown -6.9680%.

Perp-reconstructed reference path: `***#***+******.__`

The path runs 16 candles of 4h from 2025-11-28T20:00:00Z; one character per 1 candle(s); lowest -498 bp, highest 94 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 20973750.00 |
| A-partial restore-to-target | 0.00 | 3 | 387404.29 | 1199 | 3 | 5999 | 46469.42 | 1362 | 46120.75 | 58h0m0s | 1 | 7560000.00 |
| B blocked until open | 0.00 | 4 | 2269759.25 | 1199 | 4 | 5999 | 273701.21 | 1370 | 270817.28 | 68h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 524370.34 | 500 | 0 | 5999 | 27598.43 | 526 | 27598.43 | 64h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 20973750.00 |

### Real weekend MSTR 2025-11-28

Window 2025-11-28T18:00:00Z to 2025-12-01T14:30:00Z. Friday close 177.180000, Monday open 168.260000.

Stress criterion: monday_gap (primary)

Gap -5.0344%; perp drawdown n/a.

This closure has no perp-reconstructed reference (it predates the perp listing); stress is judged on the gap alone.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 68h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | n/a (no perp-reconstructed reference path to build the facility scenario) | - | - | - | - | - | - | - | - | - | - | - |
| E 24/7 continuous | n/a (no perp-reconstructed reference) | - | - | - | - | - | - | - | - | - | - | - |

### Real weekend COIN 2026-01-16

Window 2026-01-16T21:00:00Z to 2026-01-20T14:30:00Z. Friday close 241.150000, Monday open 232.640000.

Stress criterion: perp_drawdown (primary)

Gap -3.5289%; perp drawdown -5.5360%.

Perp-reconstructed reference path: `#*****++**+**+=-~=~-..`

The path runs 21 candles of 4h from 2026-01-17T00:00:00Z; one character per 1 candle(s); lowest -420 bp, highest 6 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 38250000.00 |
| A-partial restore-to-target | 0.00 | 4 | 519287.67 | 1199 | 2 | 5999 | 62288.92 | 1362 | 61821.57 | 87h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 89h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 38250000.00 |
| D facility | 0.00 | 0 | 0.00 | 0 | 4 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 84150000.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 84150000.00 |

### Real weekend META 2026-01-16

Window 2026-01-16T21:00:00Z to 2026-01-20T14:30:00Z. Friday close 620.250000, Monday open 607.880000.

Stress criterion: perp_drawdown (top_up)

Gap -1.9944%; perp drawdown -3.0617%.

Perp-reconstructed reference path: `**###*+++++++~~_--~_..`

The path runs 21 candles of 4h from 2026-01-17T00:00:00Z; one character per 1 candle(s); lowest -253 bp, highest 32 bp from the close.

Multiplier 1x, 5 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 18000000.00 |
| A-partial restore-to-target | 0.00 | 1 | 126481.42 | 1199 | 1 | 5999 | 15171.53 | 1362 | 14943.87 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 1 | 545424.00 | 1199 | 1 | 5999 | 66405.76 | 1383 | 64442.23 | 89h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 18000000.00 |
| D facility | 0.00 | 0 | 0.00 | 0 | 1 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 30000000.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 41520000.00 |

### Real weekend MSTR 2026-01-16

Window 2026-01-16T21:00:00Z to 2026-01-20T14:30:00Z. Friday close 173.710000, Monday open 165.170000.

Stress criterion: perp_drawdown (primary)

Gap -4.9162%; perp drawdown -6.3036%.

Perp-reconstructed reference path: `**#****+*++*+==~~=~_..`

The path runs 21 candles of 4h from 2026-01-17T00:00:00Z; one character per 1 candle(s); lowest -512 bp, highest 85 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 83h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 449080.15 | 1199 | 2 | 5999 | 53867.48 | 1362 | 53104.05 | 83h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 89h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 52h0m0s | 0 | 0.00 |
| D facility | 0.00 | 0 | 0.00 | 0 | 4 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 47652500.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 83h0m0s | 0 | 0.00 |

### Real weekend NVDA 2026-01-16

Window 2026-01-16T21:00:00Z to 2026-01-20T14:30:00Z. Friday close 186.230000, Monday open 181.900000.

Stress criterion: perp_drawdown (top_up)

Gap -2.3251%; perp drawdown -3.3453%.

Perp-reconstructed reference path: `**#*****++++==~._--_..`

The path runs 21 candles of 4h from 2026-01-17T00:00:00Z; one character per 1 candle(s); lowest -233 bp, highest 11 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 52h0m0s | 1 | 36000000.00 |
| A-partial restore-to-target | 0.00 | 2 | 421100.90 | 1199 | 2 | 5999 | 50511.35 | 1362 | 47722.37 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1772628.00 | 1199 | 2 | 5999 | 217059.57 | 1391 | 208196.43 | 89h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 52h0m0s | 1 | 36000000.00 |
| D facility | 0.00 | 0 | 0.00 | 0 | 2 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 116220000.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 15h0m0s | 1 | 71520000.00 |

### Real weekend TSLA 2026-01-16

Window 2026-01-16T21:00:00Z to 2026-01-20T14:30:00Z. Friday close 437.500000, Monday open 429.360000.

Stress criterion: perp_drawdown (top_up)

Gap -1.8606%; perp drawdown -3.5520%.

Perp-reconstructed reference path: `#*****++++++=~--++=~..`

The path runs 21 candles of 4h from 2026-01-17T00:00:00Z; one character per 1 candle(s); lowest -242 bp, highest 4 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 52h0m0s | 1 | 54000000.00 |
| A-partial restore-to-target | 0.00 | 2 | 565710.84 | 1199 | 2 | 5999 | 67857.42 | 1362 | 62087.17 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 2318052.00 | 1199 | 2 | 5999 | 285006.15 | 1397 | 271097.84 | 89h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 52h0m0s | 1 | 54000000.00 |
| D facility | 0.00 | 0 | 0.00 | 0 | 2 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 160140000.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 15h0m0s | 1 | 107280000.00 |

### Real weekend COIN 2026-01-30

Window 2026-01-30T21:00:00Z to 2026-02-02T14:30:00Z. Friday close 194.740000, Monday open 189.805000.

Stress criterion: perp_drawdown (primary)

Gap -2.5341%; perp drawdown -6.9683%.

Perp-reconstructed reference path: `*#**=____----._-`

The path runs 15 candles of 4h from 2026-01-31T00:00:00Z; one character per 1 candle(s); lowest -565 bp, highest -15 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 3 | 397726.61 | 1199 | 2 | 5999 | 47707.59 | 1362 | 47349.63 | 55h0m0s | 1 | 9720000.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 4 | 404299.41 | 500 | 0 | 5999 | 21278.91 | 526 | 21278.91 | 29h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 63750000.00 |

### Real weekend META 2026-01-30

Window 2026-01-30T21:00:00Z to 2026-02-02T14:30:00Z. Friday close 716.500000, Monday open 714.600000.

Stress criterion: perp_drawdown (top_up)

Gap -0.2652%; perp drawdown -3.2868%.

Perp-reconstructed reference path: `**#**+======~.-=`

The path runs 15 candles of 4h from 2026-01-31T00:00:00Z; one character per 1 candle(s); lowest -304 bp, highest -23 bp from the close.

Multiplier 1x, 5 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 6480000.00 |
| A-partial restore-to-target | 0.00 | 1 | 141995.75 | 1199 | 1 | 5999 | 17032.49 | 1362 | 16776.90 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 1 | 545424.00 | 1199 | 1 | 5999 | 66405.76 | 1383 | 64442.23 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 6480000.00 |
| D facility | 0.00 | 1 | 97844.03 | 500 | 0 | 5999 | 5149.68 | 526 | 5149.68 | 13h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 30000000.00 |

### Real weekend MSTR 2026-01-30

Window 2026-01-30T21:00:00Z to 2026-02-02T14:30:00Z. Friday close 149.710000, Monday open 139.765000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -6.6428%; perp drawdown -10.1797%.

Perp-reconstructed reference path: `*#**=_.____...__`

The path runs 15 candles of 4h from 2026-01-31T00:00:00Z; one character per 1 candle(s); lowest -893 bp, highest 6 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 6 | 2744164.50 | 1199 | 6 | 5999 | 329164.50 | 1363 | 198543.40 | 52h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 6 | 943182.90 | 1199 | 6 | 5999 | 113135.46 | 1362 | 96366.21 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 6 | 2744164.50 | 1199 | 6 | 5999 | 329164.50 | 1363 | 198543.40 | 52h0m0s | 0 | 0.00 |
| D facility | 0.00 | 6 | 532525.25 | 500 | 0 | 5999 | 28027.64 | 526 | 28027.64 | 33h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 6 | 2744164.50 | 1199 | 2 | 5999 | 329164.50 | 1363 | 198543.40 | 47h0m0s | 0 | 0.00 |

### Real weekend NVDA 2026-01-30

Window 2026-01-30T21:00:00Z to 2026-02-02T14:30:00Z. Friday close 191.130000, Monday open 187.200000.

Stress criterion: perp_drawdown (top_up)

Gap -2.0562%; perp drawdown -3.1497%.

Perp-reconstructed reference path: `*#**+=~~~--~=.-~`

The path runs 15 candles of 4h from 2026-01-31T00:00:00Z; one character per 1 candle(s); lowest -268 bp, highest -49 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 52h0m0s | 1 | 12960000.00 |
| A-partial restore-to-target | 0.00 | 2 | 450552.55 | 1199 | 2 | 5999 | 54044.10 | 1362 | 51060.05 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1772628.00 | 1199 | 2 | 5999 | 217059.57 | 1391 | 208196.43 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 52h0m0s | 1 | 12960000.00 |
| D facility | 0.00 | 2 | 325275.46 | 500 | 0 | 5999 | 17119.76 | 526 | 17119.76 | 13h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 3h0m0s | 1 | 60000000.00 |

### Real weekend TSLA 2026-01-30

Window 2026-01-30T21:00:00Z to 2026-02-02T14:30:00Z. Friday close 430.410000, Monday open 421.290000.

Stress criterion: perp_drawdown (top_up)

Gap -2.1189%; perp drawdown -3.1714%.

Perp-reconstructed reference path: `*#**+=~~--~~=...`

The path runs 15 candles of 4h from 2026-01-31T00:00:00Z; one character per 1 candle(s); lowest -268 bp, highest -10 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 52h0m0s | 1 | 19440000.00 |
| A-partial restore-to-target | 0.00 | 2 | 563122.37 | 1199 | 2 | 5999 | 67546.93 | 1362 | 61803.08 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 2318052.00 | 1199 | 2 | 5999 | 285006.15 | 1397 | 271097.84 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 52h0m0s | 1 | 19440000.00 |
| D facility | 0.00 | 2 | 408393.39 | 500 | 0 | 5999 | 21494.38 | 526 | 21494.38 | 13h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 3h0m0s | 1 | 90000000.00 |

### Real weekend COIN 2026-02-06

Window 2026-02-06T21:00:00Z to 2026-02-09T14:30:00Z. Friday close 165.120000, Monday open 160.095000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -3.0432%; perp drawdown -3.3975%.

Perp-reconstructed reference path: `=*..~~~~~**#=*=.`

The path runs 15 candles of 4h from 2026-02-07T00:00:00Z; one character per 1 candle(s); lowest -260 bp, highest 245 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 2550000.00 |
| A-partial restore-to-target | 0.00 | 2 | 331311.00 | 1199 | 2 | 5999 | 39740.99 | 1362 | 39442.81 | 63h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 2 | 244103.45 | 500 | 0 | 5999 | 12847.55 | 526 | 12847.55 | 17h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 55590000.00 |

### Real weekend MSTR 2026-02-06

Window 2026-02-06T21:00:00Z to 2026-02-09T14:30:00Z. Friday close 134.930000, Monday open 127.370000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -5.6029%; perp drawdown -6.2477%.

Perp-reconstructed reference path: `++__~~~~~**#++-.`

The path runs 15 candles of 4h from 2026-02-07T00:00:00Z; one character per 1 candle(s); lowest -444 bp, highest 206 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 63h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 460779.57 | 1199 | 2 | 5999 | 55270.84 | 1362 | 54487.51 | 63h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 378538.17 | 500 | 0 | 5999 | 19923.06 | 526 | 19923.06 | 69h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 63h0m0s | 0 | 0.00 |

### Real weekend COIN 2026-03-06

Window 2026-03-06T21:00:00Z to 2026-03-09T13:30:00Z. Friday close 197.220000, Monday open 198.000000.

Stress criterion: perp_drawdown (primary)

Gap +0.3955%; perp drawdown -5.3848%.

Perp-reconstructed reference path: `#*+*+====+~~.-~+`

The path runs 15 candles of 4h from 2026-03-07T00:00:00Z; one character per 1 candle(s); lowest -443 bp, highest -56 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 0.00 |
| A-partial restore-to-target | 0.00 | 3 | 366982.62 | 1199 | 3 | 5999 | 44019.82 | 1362 | 43689.54 | 51h0m0s | 1 | 0.00 |
| B blocked until open | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 0.00 |
| D facility | 0.00 | 4 | 415859.22 | 500 | 0 | 5999 | 21887.32 | 526 | 21887.32 | 57h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 0.00 |

### Real weekend MSTR 2026-03-06

Window 2026-03-06T21:00:00Z to 2026-03-09T13:30:00Z. Friday close 133.530000, Monday open 136.000000.

Stress criterion: perp_drawdown (top_up)

Gap +1.8498%; perp drawdown -4.8903%.

Perp-reconstructed reference path: `#*+++==~==~=.~=*`

The path runs 15 candles of 4h from 2026-03-07T00:00:00Z; one character per 1 candle(s); lowest -432 bp, highest -20 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 224213.50 | 1363 | 126640.55 | 51h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 519756.75 | 1199 | 4 | 5999 | 62345.19 | 1362 | 61461.60 | 51h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 224213.50 | 1363 | 126640.55 | 51h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 340723.47 | 500 | 0 | 5999 | 17932.81 | 526 | 17932.81 | 57h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 51h0m0s | 0 | 0.00 |

### Real weekend COIN 2026-04-17

Window 2026-04-17T20:00:00Z to 2026-04-20T13:30:00Z. Friday close 206.330000, Monday open 201.035000.

Stress criterion: perp_drawdown (primary)

Gap -2.5663%; perp drawdown -5.5881%.

Perp-reconstructed reference path: `#***==~~~-~=_._-~`

The path runs 16 candles of 4h from 2026-04-17T20:00:00Z; one character per 1 candle(s); lowest -431 bp, highest 9 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 3 | 362652.17 | 1199 | 3 | 5999 | 43500.38 | 1362 | 43174.00 | 52h0m0s | 1 | 9720000.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 13770000.00 |
| D facility | 0.00 | 4 | 399029.17 | 500 | 0 | 5999 | 21001.53 | 526 | 21001.53 | 58h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 58650000.00 |

### Real weekend MSTR 2026-04-17

Window 2026-04-17T20:00:00Z to 2026-04-20T13:30:00Z. Friday close 166.520000, Monday open 162.295000.

Stress criterion: perp_drawdown (primary)

Gap -2.5372%; perp drawdown -6.7559%.

Perp-reconstructed reference path: `#***==~~~-~=-.--~`

The path runs 16 candles of 4h from 2026-04-17T20:00:00Z; one character per 1 candle(s); lowest -521 bp, highest -3 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 224213.50 | 1363 | 126640.55 | 52h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 561352.04 | 1199 | 4 | 5999 | 67334.58 | 1362 | 66380.28 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 115651.02 | 1376 | 113332.97 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 224213.50 | 1363 | 126640.55 | 52h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 347775.19 | 500 | 0 | 5999 | 18303.95 | 526 | 18303.95 | 58h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 52h0m0s | 0 | 0.00 |

### Real weekend COIN 2026-05-15

Window 2026-05-15T20:00:00Z to 2026-05-18T13:30:00Z. Friday close 195.430000, Monday open 190.250000.

Stress criterion: perp_drawdown (top_up)

Gap -2.6506%; perp drawdown -4.1294%.

Perp-reconstructed reference path: `#***+++++++~~~-____---~-~~~--_._---------~------~~~-....._.._-_.~*`

The path runs 65 candles of 1h from 2026-05-15T20:00:00Z; one character per 1 candle(s); lowest -291 bp, highest -4 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 2 | 334799.80 | 1199 | 2 | 5999 | 40159.47 | 1362 | 39858.15 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 2 | 208919.91 | 500 | 0 | 5999 | 10995.78 | 526 | 10995.78 | 7h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 66810000.00 |

### Real weekend MSTR 2026-05-15

Window 2026-05-15T20:00:00Z to 2026-05-18T13:30:00Z. Friday close 177.420000, Monday open 169.175000.

Stress criterion: perp_drawdown (primary)

Gap -4.6472%; perp drawdown -5.1967%.

Perp-reconstructed reference path: `#*+*+++++++=~~-------~~~~~~~~---~~~~~~~~~=~~~~~~=~=-_...._..__.._-`

The path runs 65 candles of 1h from 2026-05-15T20:00:00Z; one character per 1 candle(s); lowest -428 bp, highest 3 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 53h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 496836.06 | 1199 | 2 | 5999 | 59595.84 | 1362 | 58751.22 | 53h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 52h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 334102.34 | 500 | 0 | 5999 | 17584.33 | 526 | 17584.33 | 59h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 53h0m0s | 0 | 0.00 |

### Real weekend COIN 2026-05-29

Window 2026-05-29T20:00:00Z to 2026-06-01T13:30:00Z. Friday close 189.030000, Monday open 179.210000.

Stress criterion: monday_gap (primary)

Gap -5.1949%; perp drawdown -4.5548%.

Perp-reconstructed reference path: `+=====++=====++++++*+++*++++++*+**++#*****+++=+++++*+*=++++=~~~--.`

The path runs 65 candles of 1h from 2026-05-29T20:00:00Z; one character per 1 candle(s); lowest -370 bp, highest 142 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 11730000.00 |
| A-partial restore-to-target | 0.00 | 2 | 260234.87 | 1199 | 2 | 5999 | 31215.36 | 1362 | 30981.14 | 54h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 2269759.25 | 1199 | 4 | 5999 | 273701.21 | 1370 | 270817.28 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 2 | 208218.63 | 500 | 0 | 5999 | 10958.87 | 526 | 10958.87 | 7h0m0s | 2 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 65790000.00 |

### Real weekend MSTR 2026-05-29

Window 2026-05-29T20:00:00Z to 2026-06-01T13:30:00Z. Friday close 159.090000, Monday open 148.465000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -6.6786%; perp drawdown -5.9715%.

Perp-reconstructed reference path: `++=++++*+++++++++**************************++++++++*+#+**++=~~~-_.`

The path runs 65 candles of 1h from 2026-05-29T20:00:00Z; one character per 1 candle(s); lowest -468 bp, highest 130 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 65h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 428265.15 | 1199 | 2 | 5999 | 51370.71 | 1362 | 50642.66 | 65h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 339726.21 | 500 | 0 | 5999 | 17880.32 | 526 | 17880.32 | 71h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 65h0m0s | 0 | 0.00 |

### Real weekend MSTR 2026-07-02

Window 2026-07-02T20:00:00Z to 2026-07-06T13:30:00Z. Friday close 100.770000, Monday open 95.135000.

Stress criterion: monday_gap (primary)

Gap -5.5919%; perp drawdown -4.5787%.

Perp-reconstructed reference path: `-----~~-~~~~~~=====+====+++++++++++=+=====++++****#**+*+++++++=======+++*++***++========~.`

The path runs 89 candles of 1h from 2026-07-02T20:00:00Z; one character per 1 candle(s); lowest -378 bp, highest 779 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 89h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 2 | 300343.36 | 1199 | 2 | 5999 | 36026.40 | 1362 | 35515.81 | 89h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 89h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 0 | 0.00 | 0 | 2 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 420000.00 |
| E 24/7 continuous | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 0s | 0 | 0.00 |

### Real weekend COIN 2026-11-06

Window 2026-11-06T21:00:00Z to 2026-11-09T14:30:00Z. Friday close 134.760000, Monday open 131.360000.

Stress criterion: perp_drawdown (top_up)

Gap -2.5230%; perp drawdown -3.6880%.

Perp-reconstructed reference path: `*#***++**+++******+**+**++****++++++++++++++*+++++++*++++++++++++=_-__-===~--_.._.__-~~~`

The path runs 262 candles of 15m from 2026-11-06T21:00:00Z; one character per 3 candle(s); lowest -350 bp, highest 2 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 2 | 310302.24 | 1199 | 2 | 5999 | 37220.97 | 1362 | 36941.70 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 2 | 204346.75 | 500 | 0 | 5999 | 10755.09 | 526 | 10755.09 | 6h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 66810000.00 |

### Real weekend MSTR 2026-11-06

Window 2026-11-06T21:00:00Z to 2026-11-09T14:30:00Z. Friday close 128.930000, Monday open 124.450000.

Stress criterion: perp_drawdown (primary)

Gap -3.4748%; perp drawdown -5.3673%.

Perp-reconstructed reference path: `*******#*************+***++++++=============+++++*+**+*++++=++++==_-_--~~~~-_...___._---`

The path runs 262 candles of 15m from 2026-11-06T21:00:00Z; one character per 3 candle(s); lowest -511 bp, highest 46 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 57h45m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 475017.72 | 1199 | 2 | 5999 | 56978.71 | 1362 | 56171.18 | 57h45m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 115651.02 | 1376 | 113332.97 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 52h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 328238.33 | 500 | 0 | 5999 | 17275.70 | 526 | 17275.70 | 63h45m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 57h45m0s | 0 | 0.00 |

### Real weekend NVDA 2026-11-06

Window 2026-11-06T21:00:00Z to 2026-11-09T14:30:00Z. Friday close 186.640000, Monday open 173.065000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -7.2734%; perp drawdown -7.2546%.

Perp-reconstructed reference path: `*******#*******************************************************+==~~_-_---___..._._._...`

The path runs 262 candles of 15m from 2026-11-06T21:00:00Z; one character per 3 candle(s); lowest -716 bp, highest 112 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 147869.09 | 52h15m0s | 2 | 25150000.00 |
| A-partial restore-to-target | 0.00 | 4 | 886568.94 | 1199 | 2 | 5999 | 106344.58 | 1362 | 102035.16 | 52h15m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 3471396.50 | 1199 | 4 | 5999 | 425074.99 | 1391 | 407718.00 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 52h0m0s | 1 | 12960000.00 |
| D facility | 0.00 | 4 | 606697.72 | 500 | 0 | 5999 | 31931.45 | 526 | 31931.45 | 58h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 147869.09 | 52h15m0s | 2 | 32350000.00 |

### Real weekend COIN 2026-11-13

Window 2026-11-13T21:00:00Z to 2026-11-16T14:30:00Z. Friday close 127.645000, Monday open 119.310000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -6.5298%; perp drawdown -11.0188%.

Perp-reconstructed reference path: `#*******+===+======+====~~--~~~~--____..-------_--------------------~-~~~~~---~~--------`

The path runs 262 candles of 15m from 2026-11-13T21:00:00Z; one character per 3 candle(s); lowest -1094 bp, highest 7 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 26966250.00 |
| A-partial restore-to-target | 0.00 | 3 | 415185.00 | 1199 | 3 | 5999 | 49801.73 | 1362 | 49428.07 | 52h0m0s | 1 | 9720000.00 |
| B blocked until open | 0.00 | 4 | 2269759.25 | 1199 | 4 | 5999 | 273701.21 | 1370 | 270817.28 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 26966250.00 |
| D facility | 0.00 | 6 | 597950.60 | 500 | 0 | 5999 | 31471.08 | 526 | 31471.08 | 31h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 6 | 113719375.00 |

### Real weekend MSTR 2026-11-13

Window 2026-11-13T21:00:00Z to 2026-11-16T14:30:00Z. Friday close 111.620000, Monday open 103.735000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -7.0641%; perp drawdown -14.7106%.

Perp-reconstructed reference path: `#**+***++===+==+==+++===~~--~---__.._..._______.___-______________----~~~~~---~~~-~~~---`

The path runs 262 candles of 15m from 2026-11-13T21:00:00Z; one character per 3 candle(s); lowest -1431 bp, highest 3 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 6 | 2744164.50 | 1199 | 6 | 5999 | 329164.50 | 1363 | 198543.40 | 52h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 6 | 938271.04 | 1199 | 6 | 5999 | 112546.28 | 1362 | 95844.44 | 52h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 6 | 2744164.50 | 1199 | 6 | 5999 | 329164.50 | 1363 | 198543.40 | 52h0m0s | 0 | 0.00 |
| D facility | 0.00 | 8 | 655991.93 | 500 | 0 | 5999 | 34525.89 | 526 | 34525.89 | 31h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 8 | 3579345.00 | 1199 | 2 | 5999 | 429345.00 | 1363 | 267177.94 | 25h15m0s | 0 | 0.00 |

### Real weekend NVDA 2026-11-13

Window 2026-11-13T21:00:00Z to 2026-11-16T14:30:00Z. Friday close 162.850000, Monday open 159.015000.

Stress criterion: perp_drawdown (top_up)

Gap -2.3549%; perp drawdown -4.4458%.

Perp-reconstructed reference path: `==~~~~==~~~===========~~~-------_--_--_--~~~-----~~~-~~~--~~--++***#**==+==~-~===---__..`

The path runs 262 candles of 15m from 2026-11-13T21:00:00Z; one character per 3 candle(s); lowest -442 bp, highest 197 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 147869.09 | 63h30m0s | 2 | 12720000.00 |
| A-partial restore-to-target | 0.00 | 4 | 791691.48 | 1199 | 2 | 5999 | 94963.96 | 1362 | 92984.73 | 63h30m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1772628.00 | 1199 | 2 | 5999 | 217059.57 | 1391 | 208196.43 | 65h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 628088.69 | 500 | 0 | 5999 | 33057.29 | 526 | 33057.29 | 69h30m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 147869.09 | 63h30m0s | 2 | 62880000.00 |

### Real weekend COIN 2026-11-20

Window 2026-11-20T21:00:00Z to 2026-11-23T14:30:00Z. Friday close 101.970000, Monday open 109.560000.

Stress criterion: perp_drawdown (primary)

Gap +7.4434%; perp drawdown -5.7027%.

Perp-reconstructed reference path: `---------_..._______---~~~~~~~~~~~~~~~~~~~~~~~~~~~==================+=======+++++++++==#`

The path runs 262 candles of 15m from 2026-11-20T21:00:00Z; one character per 3 candle(s); lowest -524 bp, highest 851 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| B blocked until open | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 419778.04 | 500 | 0 | 5999 | 22093.58 | 526 | 22093.58 | 13h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 0.00 |

### Real weekend MSTR 2026-11-20

Window 2026-11-20T21:00:00Z to 2026-11-23T14:30:00Z. Friday close 77.800000, Monday open 91.110000.

Stress criterion: perp_drawdown (primary)

Gap +17.1080%; perp drawdown -6.9010%.

Perp-reconstructed reference path: `_--------....._______--~~~-~-~~~~~~~~~~~--------~~~~=~~====~~~~~~=~~===~~========+=====#`

The path runs 262 candles of 15m from 2026-11-20T21:00:00Z; one character per 3 candle(s); lowest -636 bp, highest 1704 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| B blocked until open | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 395486.95 | 500 | 0 | 5999 | 20815.10 | 526 | 20815.10 | 13h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 7h15m0s | 0 | 0.00 |

### Synthetic shock moderate_shock

Window 2026-02-06T15:00:00Z to 2026-02-09T15:00:00Z. Reference price path of TSLAx from 100.000000 to 92.000000; official open 92.000000.

Multiplier 1x, 3 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 3 | 9574.20 | 599 | 3 | 7500 | 574.20 | 638 | 574.20 | 58h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 3 | 3788.94 | 599 | 3 | 7500 | 227.23 | 637 | 227.23 | 58h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 3 | 9574.20 | 599 | 3 | 7500 | 574.20 | 638 | 574.20 | 72h9m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 6000 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 3 | 3174.54 | 300 | 0 | 7500 | 98.18 | 309 | 98.18 | 21h5m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 3 | 9574.20 | 599 | 3 | 7500 | 574.20 | 638 | 574.20 | 21h0m0s | 0 | 0.00 |

### Synthetic shock severe_shock

Window 2026-02-06T15:00:00Z to 2026-02-09T15:00:00Z. Reference price path of TSLAx from 100.000000 to 80.000000; official open 80.000000.

Multiplier 1x, 5 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 5 | 27025.00 | 749 | 5 | 6250 | 2025.00 | 810 | 2025.00 | 58h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 5 | 11551.99 | 749 | 5 | 6250 | 865.59 | 809 | 865.59 | 58h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 5 | 27025.00 | 749 | 5 | 6250 | 2025.00 | 810 | 2025.00 | 72h9m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 6000 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 6 | 9747.25 | 341 | 0 | 6250 | 344.11 | 353 | 344.11 | 21h5m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 5 | 27025.00 | 749 | 5 | 6250 | 2025.00 | 810 | 2025.00 | 21h0m0s | 0 | 0.00 |

## Weeknight closures

Each weeknight from the regular close to the next regular open (Monday to Thursday, NYSE calendar, early closes handled) is an additional closure window (D-99), selected like the weekends: every downside-primary date plus, only when fewer than three exist, the worst top-ups. The facility acts overnight because the overnight phase is Closed (D-08). A's feed resumption is 20:00 New York of the close date (PROVISIONAL D-101). Positions are stylized (not measured).

Totals over the 50 weeknight names with a perp-reconstructed reference, at multiplier 1x.

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 79 | 42247634.00 | 719 | 4 | 5999 | 5067634.00 | 1363 | 3521628.53 | 17h30m0s | 73 | 534498125.00 |
| A-partial restore-to-target | 0.00 | 149 | 24325173.84 | 1199 | 6 | 5999 | 2917822.04 | 1362 | 2815378.35 | 17h30m0s | 3 | 29160000.00 |
| B blocked until open | 0.00 | 131 | 87546233.50 | 1103 | 8 | 5999 | 10657728.14 | 1383 | 10344738.85 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 45 | 24697480.50 | 599 | 4 | 5999 | 2962480.50 | 1363 | 2103946.76 | 4h0m0s | 54 | 464332500.00 |
| D facility | 0.00 | 150 | 18682571.85 | 490 | 2 | 5999 | 983293.25 | 526 | 983293.25 | 23h0m0s | 10 | 18968319.69 |
| E 24/7 continuous | 0.00 | 79 | 42247634.00 | 719 | 2 | 5999 | 5067634.00 | 1363 | 3521628.53 | 17h30m0s | 73 | 637575000.00 |

### Weeknight META 2025-10-29

Closure Wed 2025-10-29: window 2025-10-29T20:00:00Z to 2025-10-30T13:30:00Z. Close 751.670000, next open 669.150000.

Stress criterion: monday_gap (primary)

Gap -10.9782%; perp drawdown n/a.

This closure has no perp-reconstructed reference (it predates the perp listing); stress is judged on the gap alone.

Multiplier 1x, 5 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| B blocked until open | 0.00 | 3 | 1568094.00 | 1199 | 3 | 5999 | 190016.61 | 1376 | 186171.38 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | n/a (no perp-reconstructed reference path to build the facility scenario) | - | - | - | - | - | - | - | - | - | - | - |
| E 24/7 continuous | n/a (no perp-reconstructed reference) | - | - | - | - | - | - | - | - | - | - | - |

### Weeknight MSTR 2025-11-06

Closure Thu 2025-11-06: window 2025-11-06T21:00:00Z to 2025-11-07T14:30:00Z. Close 237.200000, next open 222.660000.

Stress criterion: monday_gap (primary)

Gap -6.1298%; perp drawdown n/a.

This closure has no perp-reconstructed reference (it predates the perp listing); stress is judged on the gap alone.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | n/a (no perp-reconstructed reference path to build the facility scenario) | - | - | - | - | - | - | - | - | - | - | - |
| E 24/7 continuous | n/a (no perp-reconstructed reference) | - | - | - | - | - | - | - | - | - | - | - |

### Weeknight COIN 2026-02-04

Closure Wed 2026-02-04: window 2026-02-04T21:00:00Z to 2026-02-05T14:30:00Z. Close 168.620000, next open 160.430000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -4.8571%; perp drawdown -3.6828%.

Perp-reconstructed reference path: `#_-.`

The path runs 3 candles of 4h from 2026-02-05T00:00:00Z; one character per 1 candle(s); lowest -315 bp, highest -63 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 2 | 275513.89 | 1199 | 2 | 5999 | 33048.08 | 1362 | 32800.12 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 2269759.25 | 1199 | 4 | 5999 | 273701.21 | 1370 | 270817.28 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 2 | 261269.01 | 500 | 0 | 5999 | 13751.00 | 526 | 13751.00 | 13h0m0s | 2 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 14790000.00 |

### Weeknight MSTR 2026-02-04

Closure Wed 2026-02-04: window 2026-02-04T21:00:00Z to 2026-02-05T14:30:00Z. Close 129.090000, next open 120.250000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -6.8479%; perp drawdown -6.2050%.

Perp-reconstructed reference path: `#__.`

The path runs 3 candles of 4h from 2026-02-05T00:00:00Z; one character per 1 candle(s); lowest -513 bp, highest -112 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 7h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 443738.49 | 1199 | 2 | 5999 | 53226.75 | 1362 | 52472.39 | 7h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 404922.87 | 500 | 0 | 5999 | 21311.73 | 526 | 21311.73 | 13h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 7h0m0s | 0 | 0.00 |

### Weeknight META 2026-02-05

Closure Thu 2026-02-05: window 2026-02-05T21:00:00Z to 2026-02-06T14:30:00Z. Close 670.210000, next open 665.490000.

Stress criterion: perp_drawdown (top_up)

Gap -0.7043%; perp drawdown -3.3348%.

Perp-reconstructed reference path: `.-=#`

The path runs 3 candles of 4h from 2026-02-06T00:00:00Z; one character per 1 candle(s); lowest -288 bp, highest -4 bp from the close.

Multiplier 1x, 5 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 6480000.00 |
| A-partial restore-to-target | 0.00 | 1 | 159604.10 | 1199 | 1 | 5999 | 19144.62 | 1362 | 18857.33 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 1 | 545424.00 | 1199 | 1 | 5999 | 66405.76 | 1383 | 64442.23 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 6480000.00 |
| D facility | 0.00 | 1 | 115597.20 | 500 | 0 | 5999 | 6084.06 | 526 | 6084.06 | 13h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 6960000.00 |

### Weeknight MSTR 2026-02-05

Closure Thu 2026-02-05: window 2026-02-05T21:00:00Z to 2026-02-06T14:30:00Z. Close 106.990000, next open 114.950000.

Stress criterion: perp_drawdown (primary)

Gap +7.4399%; perp drawdown -6.5333%.

Perp-reconstructed reference path: `._-#`

The path runs 3 candles of 4h from 2026-02-06T00:00:00Z; one character per 1 candle(s); lowest -178 bp, highest 802 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 2 | 253738.30 | 1199 | 2 | 5999 | 30436.09 | 1362 | 30004.73 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 3h0m0s | 0 | 0.00 |

### Weeknight COIN 2026-03-02

Closure Mon 2026-03-02: window 2026-03-02T21:00:00Z to 2026-03-03T14:30:00Z. Close 185.240000, next open 177.180000.

Stress criterion: perp_drawdown (primary)

Gap -4.3511%; perp drawdown -5.8627%.

Perp-reconstructed reference path: `#~-.`

The path runs 3 candles of 4h from 2026-03-03T00:00:00Z; one character per 1 candle(s); lowest -395 bp, highest -26 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 2 | 265030.95 | 1199 | 2 | 5999 | 31790.65 | 1362 | 31552.12 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 2269759.25 | 1199 | 4 | 5999 | 273701.21 | 1370 | 270817.28 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 2 | 244311.90 | 500 | 0 | 5999 | 12858.52 | 526 | 12858.52 | 13h0m0s | 2 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 14790000.00 |

### Weeknight MSTR 2026-03-02

Closure Mon 2026-03-02: window 2026-03-02T21:00:00Z to 2026-03-03T14:30:00Z. Close 137.650000, next open 133.335000.

Stress criterion: perp_drawdown (primary)

Gap -3.1348%; perp drawdown -5.0781%.

Perp-reconstructed reference path: `#=~.`

The path runs 3 candles of 4h from 2026-03-03T00:00:00Z; one character per 1 candle(s); lowest -334 bp, highest -23 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 2 | 217513.11 | 1199 | 2 | 5999 | 26090.85 | 1362 | 25721.08 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 115651.02 | 1376 | 113332.97 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 2 | 188968.21 | 500 | 0 | 5999 | 9945.69 | 526 | 9945.69 | 13h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 3h0m0s | 0 | 0.00 |

### Weeknight NVDA 2026-03-02

Closure Mon 2026-03-02: window 2026-03-02T21:00:00Z to 2026-03-03T14:30:00Z. Close 182.480000, next open 178.490000.

Stress criterion: perp_drawdown (top_up)

Gap -2.1865%; perp drawdown -3.3648%.

Perp-reconstructed reference path: `#=-.`

The path runs 3 candles of 4h from 2026-03-03T00:00:00Z; one character per 1 candle(s); lowest -295 bp, highest -28 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 4h0m0s | 1 | 12960000.00 |
| A-partial restore-to-target | 0.00 | 2 | 406227.11 | 1199 | 2 | 5999 | 48727.23 | 1362 | 47711.66 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1772628.00 | 1199 | 2 | 5999 | 217059.57 | 1391 | 208196.43 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 4h0m0s | 1 | 12960000.00 |
| D facility | 0.00 | 2 | 348951.11 | 500 | 0 | 5999 | 18365.84 | 526 | 18365.84 | 13h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 3h0m0s | 1 | 13920000.00 |

### Weeknight TSLA 2026-03-02

Closure Mon 2026-03-02: window 2026-03-02T21:00:00Z to 2026-03-03T14:30:00Z. Close 403.320000, next open 395.090000.

Stress criterion: perp_drawdown (top_up)

Gap -2.0406%; perp drawdown -3.2778%.

Perp-reconstructed reference path: `#=_.`

The path runs 3 candles of 4h from 2026-03-03T00:00:00Z; one character per 1 candle(s); lowest -252 bp, highest -9 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| A-partial restore-to-target | 0.00 | 2 | 520412.81 | 1199 | 2 | 5999 | 62423.89 | 1362 | 57115.67 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 2318052.00 | 1199 | 2 | 5999 | 285006.15 | 1397 | 271097.84 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| D facility | 0.00 | 2 | 440639.28 | 500 | 0 | 5999 | 23191.54 | 526 | 23191.54 | 13h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 3h0m0s | 1 | 20880000.00 |

### Weeknight META 2026-04-29

Closure Wed 2026-04-29: window 2026-04-29T20:00:00Z to 2026-04-30T13:30:00Z. Close 669.120000, next open 619.320000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -7.4426%; perp drawdown -9.4139%.

Perp-reconstructed reference path: `#___.`

The path runs 4 candles of 4h from 2026-04-29T20:00:00Z; one character per 1 candle(s); lowest -929 bp, highest 12 bp from the close.

Multiplier 1x, 5 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 3 | 12690000.00 |
| A-partial restore-to-target | 0.00 | 3 | 489293.33 | 1199 | 2 | 5999 | 58691.08 | 1362 | 57810.35 | 16h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1068122.00 | 1199 | 2 | 5999 | 130044.61 | 1383 | 126199.38 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 12690000.00 |
| D facility | 0.00 | 4 | 482868.39 | 500 | 0 | 5999 | 25414.12 | 526 | 25414.12 | 22h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 3 | 12690000.00 |

### Weeknight MSTR 2026-05-05

Closure Tue 2026-05-05: window 2026-05-05T20:00:00Z to 2026-05-06T13:30:00Z. Close 186.900000, next open 184.565000.

Stress criterion: perp_drawdown (primary)

Gap -1.2493%; perp drawdown -5.2381%.

Perp-reconstructed reference path: `=~~_._---___-=++#=`

The path runs 17 candles of 1h from 2026-05-05T20:00:00Z; one character per 1 candle(s); lowest -439 bp, highest 218 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 224213.50 | 1363 | 126640.55 | 4h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 523347.10 | 1199 | 4 | 5999 | 62775.86 | 1362 | 61886.17 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 115651.02 | 1376 | 113332.97 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 224213.50 | 1363 | 126640.55 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 349667.60 | 500 | 0 | 5999 | 18403.55 | 526 | 18403.55 | 10h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 4h0m0s | 0 | 0.00 |

### Weeknight COIN 2026-05-07

Closure Thu 2026-05-07: window 2026-05-07T20:00:00Z to 2026-05-08T13:30:00Z. Close 192.960000, next open 186.045000.

Stress criterion: perp_drawdown (primary)

Gap -3.5836%; perp drawdown -6.5972%.

Perp-reconstructed reference path: `#_._.____-___~~--~`

The path runs 17 candles of 1h from 2026-05-07T20:00:00Z; one character per 1 candle(s); lowest -522 bp, highest -3 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 3 | 372849.36 | 1199 | 3 | 5999 | 44723.54 | 1362 | 44387.98 | 4h0m0s | 1 | 9720000.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 13770000.00 |
| D facility | 0.00 | 4 | 506507.89 | 500 | 0 | 5999 | 26658.31 | 526 | 26658.31 | 8h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 17850000.00 |

### Weeknight COIN 2026-06-03

Closure Wed 2026-06-03: window 2026-06-03T20:00:00Z to 2026-06-04T13:30:00Z. Close 163.220000, next open 164.190000.

Stress criterion: perp_drawdown (top_up)

Gap +0.5943%; perp drawdown -4.2764%.

Perp-reconstructed reference path: `=~=~--.~*+++=~=-~#`

The path runs 17 candles of 1h from 2026-06-03T20:00:00Z; one character per 1 candle(s); lowest -293 bp, highest 166 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 0.00 |
| A-partial restore-to-target | 0.00 | 2 | 287910.98 | 1199 | 2 | 5999 | 34535.12 | 1362 | 34276.00 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 0.00 |
| D facility | 0.00 | 2 | 213439.33 | 500 | 0 | 5999 | 11233.64 | 526 | 11233.64 | 7h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 0.00 |

### Weeknight MSTR 2026-06-03

Closure Wed 2026-06-03: window 2026-06-03T20:00:00Z to 2026-06-04T13:30:00Z. Close 126.545000, next open 126.745000.

Stress criterion: perp_drawdown (primary)

Gap +0.1580%; perp drawdown -5.2116%.

Perp-reconstructed reference path: `+=*=-_.~#*+*+==-~*`

The path runs 17 candles of 1h from 2026-06-03T20:00:00Z; one character per 1 candle(s); lowest -418 bp, highest 157 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 6h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 460829.02 | 1199 | 2 | 5999 | 55276.77 | 1362 | 54493.36 | 6h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 343598.00 | 500 | 0 | 5999 | 18084.10 | 526 | 18084.10 | 12h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 6h0m0s | 0 | 0.00 |

### Weeknight COIN 2026-06-22

Closure Mon 2026-06-22: window 2026-06-22T20:00:00Z to 2026-06-23T13:30:00Z. Close 164.840000, next open 156.980000.

Stress criterion: perp_drawdown (primary)

Gap -4.7683%; perp drawdown -5.0959%.

Perp-reconstructed reference path: `#*****+++~-__...-.`

The path runs 17 candles of 1h from 2026-06-22T20:00:00Z; one character per 1 candle(s); lowest -428 bp, highest 6 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 18168750.00 |
| A-partial restore-to-target | 0.00 | 4 | 521558.33 | 1199 | 2 | 5999 | 62561.29 | 1362 | 62091.89 | 13h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 2269759.25 | 1199 | 4 | 5999 | 273701.21 | 1370 | 270817.28 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 4 | 399941.26 | 500 | 0 | 5999 | 21049.54 | 526 | 21049.54 | 19h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 21228750.00 |

### Weeknight MSTR 2026-06-22

Closure Mon 2026-06-22: window 2026-06-22T20:00:00Z to 2026-06-23T13:30:00Z. Close 109.460000, next open 106.535000.

Stress criterion: perp_drawdown (top_up)

Gap -2.6722%; perp drawdown -4.0654%.

Perp-reconstructed reference path: `=+#=+++==-_._._._.`

The path runs 17 candles of 1h from 2026-06-22T20:00:00Z; one character per 1 candle(s); lowest -352 bp, highest 163 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 8h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 2 | 220188.70 | 1199 | 2 | 5999 | 26411.79 | 1362 | 26037.47 | 8h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 115651.02 | 1376 | 113332.97 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 2 | 172765.73 | 500 | 0 | 5999 | 9092.93 | 526 | 9092.93 | 14h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 0s | 0 | 0.00 |

### Weeknight NVDA 2026-06-22

Closure Mon 2026-06-22: window 2026-06-22T20:00:00Z to 2026-06-23T13:30:00Z. Close 208.650000, next open 202.170000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -3.1057%; perp drawdown -3.3214%.

Perp-reconstructed reference path: `#**++*==~~-....._.`

The path runs 17 candles of 1h from 2026-06-22T20:00:00Z; one character per 1 candle(s); lowest -309 bp, highest 17 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 4h0m0s | 1 | 12960000.00 |
| A-partial restore-to-target | 0.00 | 2 | 410700.48 | 1199 | 2 | 5999 | 49263.81 | 1362 | 46543.71 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1772628.00 | 1199 | 2 | 5999 | 217059.57 | 1391 | 208196.43 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 4h0m0s | 1 | 12960000.00 |
| D facility | 0.00 | 2 | 315586.44 | 500 | 0 | 5999 | 16609.81 | 526 | 16609.81 | 7h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 1h0m0s | 1 | 15840000.00 |

### Weeknight TSLA 2026-06-22

Closure Mon 2026-06-22: window 2026-06-22T20:00:00Z to 2026-06-23T13:30:00Z. Close 405.050000, next open 392.610000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -3.0712%; perp drawdown -3.6489%.

Perp-reconstructed reference path: `#*****+=~---_..._.`

The path runs 17 candles of 1h from 2026-06-22T20:00:00Z; one character per 1 candle(s); lowest -307 bp, highest -10 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| A-partial restore-to-target | 0.00 | 2 | 535077.36 | 1199 | 2 | 5999 | 64182.91 | 1362 | 58725.12 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 2318052.00 | 1199 | 2 | 5999 | 285006.15 | 1397 | 271097.84 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| D facility | 0.00 | 2 | 415153.28 | 500 | 0 | 5999 | 21850.17 | 526 | 21850.17 | 7h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 0s | 1 | 25200000.00 |

### Weeknight COIN 2026-06-29

Closure Mon 2026-06-29: window 2026-06-29T20:00:00Z to 2026-06-30T13:30:00Z. Close 151.650000, next open 148.180000.

Stress criterion: perp_drawdown (top_up)

Gap -2.2882%; perp drawdown -3.6597%.

Perp-reconstructed reference path: `**#*+=+*++++=~=~-.`

The path runs 17 candles of 1h from 2026-06-29T20:00:00Z; one character per 1 candle(s); lowest -365 bp, highest 21 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 2 | 268558.83 | 1199 | 2 | 5999 | 32213.82 | 1362 | 31972.12 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 2 | 205682.20 | 500 | 0 | 5999 | 10825.37 | 526 | 10825.37 | 7h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 16830000.00 |

### Weeknight MSTR 2026-06-29

Closure Mon 2026-06-29: window 2026-06-29T20:00:00Z to 2026-06-30T13:30:00Z. Close 92.680000, next open 86.205000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -6.9864%; perp drawdown -6.3865%.

Perp-reconstructed reference path: `*+**#+++====~-~~-.`

The path runs 17 candles of 1h from 2026-06-29T20:00:00Z; one character per 1 candle(s); lowest -627 bp, highest 96 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 17h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 481705.04 | 1199 | 2 | 5999 | 57780.86 | 1362 | 56961.96 | 17h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 371298.24 | 500 | 0 | 5999 | 19542.01 | 526 | 19542.01 | 23h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 17h0m0s | 0 | 0.00 |

### Weeknight COIN 2026-07-07

Closure Tue 2026-07-07: window 2026-07-07T20:00:00Z to 2026-07-08T13:30:00Z. Close 163.510000, next open 159.285000.

Stress criterion: perp_drawdown (top_up)

Gap -2.5839%; perp drawdown -4.4951%.

Perp-reconstructed reference path: `*#**+*+*++=~=.._-_`

The path runs 17 candles of 1h from 2026-07-07T20:00:00Z; one character per 1 candle(s); lowest -387 bp, highest 26 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 2 | 267586.14 | 1199 | 2 | 5999 | 32097.15 | 1362 | 31856.32 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 2 | 203640.52 | 500 | 0 | 5999 | 10717.92 | 526 | 10717.92 | 8h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 15810000.00 |

### Weeknight MSTR 2026-07-07

Closure Tue 2026-07-07: window 2026-07-07T20:00:00Z to 2026-07-08T13:30:00Z. Close 97.360000, next open 93.681000.

Stress criterion: perp_drawdown (primary)

Gap -3.7788%; perp drawdown -5.1037%.

Perp-reconstructed reference path: `#*++~*=+~=~~+...-_`

The path runs 17 candles of 1h from 2026-07-07T20:00:00Z; one character per 1 candle(s); lowest -404 bp, highest 9 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 2 | 260182.19 | 1199 | 2 | 5999 | 31209.04 | 1362 | 30766.73 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 115651.02 | 1376 | 113332.97 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 2 | 169931.54 | 500 | 0 | 5999 | 8943.76 | 526 | 8943.76 | 7h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 1h0m0s | 0 | 0.00 |

### Weeknight MSTR 2026-07-22

Closure Wed 2026-07-22: window 2026-07-22T20:00:00Z to 2026-07-23T13:30:00Z. Close 100.010000, next open 97.000000.

Stress criterion: monday_gap (top_up)

Gap -3.0097%; perp drawdown -2.7357%.

Perp-reconstructed reference path: `*++**#++===+~===-.`

The path runs 17 candles of 1h from 2026-07-22T20:00:00Z; one character per 1 candle(s); lowest -229 bp, highest 33 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 6h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 2 | 221630.49 | 1199 | 2 | 5999 | 26584.73 | 1362 | 26207.96 | 6h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 115651.02 | 1376 | 113332.97 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 2 | 168389.42 | 500 | 0 | 5999 | 8862.60 | 526 | 8862.60 | 7h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 1h0m0s | 0 | 0.00 |

### Weeknight TSLA 2026-07-22

Closure Wed 2026-07-22: window 2026-07-22T20:00:00Z to 2026-07-23T13:30:00Z. Close 374.010000, next open 341.000000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -8.8260%; perp drawdown -7.7137%.

Perp-reconstructed reference path: `#=~~~~~~--~~-___..`

The path runs 17 candles of 1h from 2026-07-22T20:00:00Z; one character per 1 candle(s); lowest -754 bp, highest 1 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 142528.48 | 8h0m0s | 2 | 32550000.00 |
| A-partial restore-to-target | 0.00 | 4 | 1250709.52 | 1199 | 2 | 5999 | 150023.50 | 1362 | 137266.26 | 8h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 6 | 6664399.50 | 1199 | 6 | 5999 | 819392.69 | 1397 | 779406.30 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| D facility | 0.00 | 4 | 907004.44 | 500 | 0 | 5999 | 47737.07 | 526 | 47737.07 | 14h0m0s | 2 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 142528.48 | 8h0m0s | 2 | 36870000.00 |

### Weeknight META 2026-07-29

Closure Wed 2026-07-29: window 2026-07-29T20:00:00Z to 2026-07-30T13:30:00Z. Close 585.610000, next open 526.000000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -10.1791%; perp drawdown -11.4154%.

Perp-reconstructed reference path: `#_.__--_-____.._..`

The path runs 17 candles of 1h from 2026-07-29T20:00:00Z; one character per 1 candle(s); lowest -987 bp, highest 22 bp from the close.

Multiplier 1x, 5 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 3 | 14670000.00 |
| A-partial restore-to-target | 0.00 | 3 | 496287.87 | 1199 | 2 | 5999 | 59530.08 | 1362 | 58636.76 | 13h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 3 | 1568094.00 | 1199 | 3 | 5999 | 190016.61 | 1376 | 186171.38 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 12690000.00 |
| D facility | 0.00 | 4 | 522269.64 | 500 | 0 | 5999 | 27487.87 | 526 | 27487.87 | 8h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 3 | 22330000.00 |

### Weeknight COIN 2026-07-30

Closure Thu 2026-07-30: window 2026-07-30T20:00:00Z to 2026-07-31T13:30:00Z. Close 163.580000, next open 153.100000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -6.4067%; perp drawdown -7.3664%.

Perp-reconstructed reference path: `#..__________-_...`

The path runs 17 candles of 1h from 2026-07-30T20:00:00Z; one character per 1 candle(s); lowest -612 bp, highest 5 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 26966250.00 |
| A-partial restore-to-target | 0.00 | 3 | 387170.92 | 1199 | 3 | 5999 | 46441.43 | 1362 | 46092.97 | 4h0m0s | 1 | 9720000.00 |
| B blocked until open | 0.00 | 4 | 2269759.25 | 1199 | 4 | 5999 | 273701.21 | 1370 | 270817.28 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 26966250.00 |
| D facility | 0.00 | 4 | 561826.59 | 500 | 0 | 5999 | 29569.82 | 526 | 29569.82 | 7h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 32958750.00 |

### Weeknight COIN 2026-09-03

Closure Thu 2026-09-03: window 2026-09-03T20:00:00Z to 2026-09-04T13:30:00Z. Close 192.700000, next open 184.970000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -4.0114%; perp drawdown -4.4058%.

Perp-reconstructed reference path: `#+*+*+++++++=+++=.`

The path runs 17 candles of 1h from 2026-09-03T20:00:00Z; one character per 1 candle(s); lowest -373 bp, highest 4 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 2 | 269886.25 | 1199 | 2 | 5999 | 32373.05 | 1362 | 32130.15 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 2 | 212707.31 | 500 | 0 | 5999 | 11195.12 | 526 | 11195.12 | 7h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 16830000.00 |

### Weeknight MSTR 2026-09-03

Closure Thu 2026-09-03: window 2026-09-03T20:00:00Z to 2026-09-04T13:30:00Z. Close 144.820000, next open 137.350000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -5.1581%; perp drawdown -6.5046%.

Perp-reconstructed reference path: `#**+++==++=======.`

The path runs 17 candles of 1h from 2026-09-03T20:00:00Z; one character per 1 candle(s); lowest -541 bp, highest -2 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 17h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 466019.96 | 1199 | 2 | 5999 | 55899.42 | 1362 | 55107.19 | 17h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 361888.20 | 500 | 0 | 5999 | 19046.74 | 526 | 19046.74 | 23h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 17h0m0s | 0 | 0.00 |

### Weeknight TSLA 2026-09-03

Closure Thu 2026-09-03: window 2026-09-03T20:00:00Z to 2026-09-04T13:30:00Z. Close 376.365000, next open 362.070000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -3.7982%; perp drawdown -3.4634%.

Perp-reconstructed reference path: `*#+++==_---~~~--..`

The path runs 17 candles of 1h from 2026-09-03T20:00:00Z; one character per 1 candle(s); lowest -314 bp, highest 23 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| A-partial restore-to-target | 0.00 | 2 | 542548.24 | 1199 | 2 | 5999 | 65079.05 | 1362 | 59545.05 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 2318052.00 | 1199 | 2 | 5999 | 285006.15 | 1397 | 271097.84 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| D facility | 0.00 | 2 | 422925.61 | 500 | 0 | 5999 | 22259.24 | 526 | 22259.24 | 8h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 0s | 1 | 25200000.00 |

### Weeknight COIN 2026-09-14

Closure Mon 2026-09-14: window 2026-09-14T20:00:00Z to 2026-09-15T13:30:00Z. Close 191.450000, next open 183.621000.

Stress criterion: perp_drawdown (primary)

Gap -4.0893%; perp drawdown -5.1032%.

Perp-reconstructed reference path: `#*+==~~~-__.......`

The path runs 17 candles of 1h from 2026-09-14T20:00:00Z; one character per 1 candle(s); lowest -423 bp, highest -8 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 4 | 558248.57 | 1199 | 2 | 5999 | 66962.31 | 1362 | 66459.89 | 12h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 4 | 406275.41 | 500 | 0 | 5999 | 21382.91 | 526 | 21382.91 | 18h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 17850000.00 |

### Weeknight MSTR 2026-09-14

Closure Mon 2026-09-14: window 2026-09-14T20:00:00Z to 2026-09-15T13:30:00Z. Close 136.940000, next open 131.680000.

Stress criterion: perp_drawdown (primary)

Gap -3.8411%; perp drawdown -5.2359%.

Perp-reconstructed reference path: `#**+~~~~___....___`

The path runs 17 candles of 1h from 2026-09-14T20:00:00Z; one character per 1 candle(s); lowest -418 bp, highest 2 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 12h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 458004.36 | 1199 | 2 | 5999 | 54937.95 | 1362 | 54159.34 | 12h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 115651.02 | 1376 | 113332.97 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 327631.71 | 500 | 0 | 5999 | 17243.77 | 526 | 17243.77 | 18h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 12h0m0s | 0 | 0.00 |

### Weeknight COIN 2026-10-21

Closure Wed 2026-10-21: window 2026-10-21T20:00:00Z to 2026-10-22T13:30:00Z. Close 177.080000, next open 170.250000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -3.8570%; perp drawdown -4.7097%.

Perp-reconstructed reference path: `***#**#****++++++++++++=~~--~---~---~--------_____..._..__.............`

The path runs 70 candles of 15m from 2026-10-21T20:00:00Z; one character per 1 candle(s); lowest -467 bp, highest 35 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 4 | 534126.65 | 1199 | 2 | 5999 | 64068.87 | 1362 | 63588.16 | 12h30m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 4 | 402632.77 | 500 | 0 | 5999 | 21191.19 | 526 | 21191.19 | 18h30m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 15300000.00 |

### Weeknight META 2026-10-21

Closure Wed 2026-10-21: window 2026-10-21T20:00:00Z to 2026-10-22T13:30:00Z. Close 697.520000, next open 676.350000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -3.0350%; perp drawdown -3.3963%.

Perp-reconstructed reference path: `-=+#*++=+~~~~============~~~~~~~~~~~~~~~~~--~-~~~___.__._____..........`

The path runs 70 candles of 15m from 2026-10-21T20:00:00Z; one character per 1 candle(s); lowest -315 bp, highest 606 bp from the close.

Multiplier 1x, 5 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 2520000.00 |
| A-partial restore-to-target | 0.00 | 1 | 128953.69 | 1199 | 1 | 5999 | 15468.08 | 1362 | 15235.97 | 12h15m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 1 | 545424.00 | 1199 | 1 | 5999 | 66405.76 | 1383 | 64442.23 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 1 | 101112.51 | 500 | 0 | 5999 | 5321.71 | 526 | 5321.71 | 18h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 1 | 2520000.00 |

### Weeknight MSTR 2026-10-21

Closure Wed 2026-10-21: window 2026-10-21T20:00:00Z to 2026-10-22T13:30:00Z. Close 153.480000, next open 145.030000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -5.5056%; perp drawdown -6.5741%.

Perp-reconstructed reference path: `***#*******++++++++++++==~~~~-------------_______.........._...........`

The path runs 70 candles of 15m from 2026-10-21T20:00:00Z; one character per 1 candle(s); lowest -626 bp, highest 67 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 10h30m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 449315.30 | 1199 | 2 | 5999 | 53895.69 | 1362 | 53131.85 | 10h30m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 333854.00 | 500 | 0 | 5999 | 17571.26 | 526 | 17571.26 | 16h30m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 10h30m0s | 0 | 0.00 |

### Weeknight TSLA 2026-10-21

Closure Wed 2026-10-21: window 2026-10-21T20:00:00Z to 2026-10-22T13:30:00Z. Close 386.470000, next open 374.285000.

Stress criterion: perp_drawdown (primary)

Gap -3.1529%; perp drawdown -5.4830%.

Perp-reconstructed reference path: `+*#*+++~~~~~-----------___________.._......._............_____________-`

The path runs 70 candles of 15m from 2026-10-21T20:00:00Z; one character per 1 candle(s); lowest -544 bp, highest 144 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 142528.48 | 6h45m0s | 2 | 19440000.00 |
| A-partial restore-to-target | 0.00 | 4 | 1207587.16 | 1199 | 2 | 5999 | 144850.94 | 1362 | 132533.55 | 6h45m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 2318052.00 | 1199 | 2 | 5999 | 285006.15 | 1397 | 271097.84 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| D facility | 0.00 | 4 | 822820.70 | 500 | 0 | 5999 | 43306.35 | 526 | 43306.35 | 12h45m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 142528.48 | 6h45m0s | 2 | 23400000.00 |

### Weeknight COIN 2026-10-29

Closure Thu 2026-10-29: window 2026-10-29T20:00:00Z to 2026-10-30T13:30:00Z. Close 160.590000, next open 148.230000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -7.6966%; perp drawdown -7.9021%.

Perp-reconstructed reference path: `*#*=~===~~~~~~~---________------~~~~-~~~~~~--------------_-----____....`

The path runs 70 candles of 15m from 2026-10-29T20:00:00Z; one character per 1 candle(s); lowest -775 bp, highest 95 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 26966250.00 |
| A-partial restore-to-target | 0.00 | 3 | 381211.85 | 1199 | 3 | 5999 | 45726.63 | 1362 | 45383.54 | 4h0m0s | 1 | 9720000.00 |
| B blocked until open | 0.00 | 4 | 2269759.25 | 1199 | 4 | 5999 | 273701.21 | 1370 | 270817.28 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 26966250.00 |
| D facility | 0.00 | 4 | 455749.24 | 500 | 0 | 5999 | 23986.80 | 526 | 23986.80 | 9h45m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 30525625.00 |

### Weeknight MSTR 2026-10-29

Closure Thu 2026-10-29: window 2026-10-29T20:00:00Z to 2026-10-30T13:30:00Z. Close 141.620000, next open 131.700000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -7.0047%; perp drawdown -7.4636%.

Perp-reconstructed reference path: `#**~====~-~~~~~-______.___~---~~~~~~~~~~~~~~~-~------__....____........`

The path runs 70 candles of 15m from 2026-10-29T20:00:00Z; one character per 1 candle(s); lowest -725 bp, highest -6 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 224213.50 | 1363 | 126640.55 | 4h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 581381.72 | 1199 | 4 | 5999 | 69737.15 | 1362 | 68748.80 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 224213.50 | 1363 | 126640.55 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 337442.18 | 500 | 0 | 5999 | 17760.11 | 526 | 17760.11 | 8h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 2h15m0s | 0 | 0.00 |

### Weeknight NVDA 2026-10-29

Closure Thu 2026-10-29: window 2026-10-29T20:00:00Z to 2026-10-30T13:30:00Z. Close 213.660000, next open 208.940000.

Stress criterion: perp_drawdown (top_up)

Gap -2.2091%; perp drawdown -3.3698%.

Perp-reconstructed reference path: `#===~~~~~~~-_---~~-__...._________-----___-----__..______.........._-_-`

The path runs 70 candles of 15m from 2026-10-29T20:00:00Z; one character per 1 candle(s); lowest -324 bp, highest 0 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 4h0m0s | 1 | 12960000.00 |
| A-partial restore-to-target | 0.00 | 2 | 467085.65 | 1199 | 2 | 5999 | 56027.25 | 1362 | 52933.71 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1772628.00 | 1199 | 2 | 5999 | 217059.57 | 1391 | 208196.43 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 4h0m0s | 1 | 12960000.00 |
| D facility | 0.00 | 2 | 352462.84 | 500 | 0 | 5999 | 18550.67 | 526 | 18550.67 | 6h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 0s | 1 | 16800000.00 |

### Weeknight COIN 2026-11-03

Closure Tue 2026-11-03: window 2026-11-03T21:00:00Z to 2026-11-04T14:30:00Z. Close 145.450000, next open 142.000000.

Stress criterion: perp_drawdown (top_up)

Gap -2.3719%; perp drawdown -4.2351%.

Perp-reconstructed reference path: `=+++++++++++=~~-~-----__.._.____---~~~~~~~=~~=======++**++#**+++~~~~--_`

The path runs 70 candles of 15m from 2026-11-03T21:00:00Z; one character per 1 candle(s); lowest -389 bp, highest 207 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 2 | 294932.88 | 1199 | 2 | 5999 | 35377.41 | 1362 | 35111.97 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 2 | 208287.25 | 500 | 0 | 5999 | 10962.48 | 526 | 10962.48 | 9h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 14790000.00 |

### Weeknight MSTR 2026-11-03

Closure Tue 2026-11-03: window 2026-11-03T21:00:00Z to 2026-11-04T14:30:00Z. Close 135.630000, next open 136.600000.

Stress criterion: perp_drawdown (top_up)

Gap +0.7152%; perp drawdown -4.7113%.

Perp-reconstructed reference path: `===+========~~---______......___--~=~~====+==++++++++*****#**+++==+====`

The path runs 70 candles of 15m from 2026-11-03T21:00:00Z; one character per 1 candle(s); lowest -396 bp, highest 252 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 2 | 240643.36 | 1199 | 2 | 5999 | 28865.34 | 1362 | 28456.25 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 2 | 177171.53 | 500 | 0 | 5999 | 9324.81 | 526 | 9324.81 | 9h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 3h0m0s | 0 | 0.00 |

### Weeknight TSLA 2026-11-03

Closure Tue 2026-11-03: window 2026-11-03T21:00:00Z to 2026-11-04T14:30:00Z. Close 398.500000, next open 379.800000.

Stress criterion: perp_drawdown (primary)

Gap -4.6926%; perp drawdown -6.2760%.

Perp-reconstructed reference path: `#*************+==~~~~~-_---__..__-------_-___--__---~-----___....._____`

The path runs 70 candles of 15m from 2026-11-03T21:00:00Z; one character per 1 candle(s); lowest -598 bp, highest -7 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 142528.48 | 5h45m0s | 2 | 35655000.00 |
| A-partial restore-to-target | 0.00 | 4 | 1121518.37 | 1199 | 2 | 5999 | 134526.93 | 1362 | 123087.44 | 5h45m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 4539518.50 | 1199 | 4 | 5999 | 558137.05 | 1397 | 530899.94 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| D facility | 0.00 | 4 | 804896.14 | 500 | 0 | 5999 | 42362.95 | 526 | 42362.95 | 11h45m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 142528.48 | 5h45m0s | 2 | 41415000.00 |

### Weeknight COIN 2026-11-11

Closure Wed 2026-11-11: window 2026-11-11T21:00:00Z to 2026-11-12T14:30:00Z. Close 136.270000, next open 129.930000.

Stress criterion: perp_drawdown (primary)

Gap -4.6525%; perp drawdown -5.4157%.

Perp-reconstructed reference path: `*#****+==-~==~===~~~~=========~~~~~~~~~-~~~~~~--~--~~-~~--_______......`

The path runs 70 candles of 15m from 2026-11-11T21:00:00Z; one character per 1 candle(s); lowest -471 bp, highest 24 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 14991875.00 |
| A-partial restore-to-target | 0.00 | 4 | 560309.45 | 1199 | 2 | 5999 | 67209.52 | 1362 | 66705.24 | 16h15m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 2269759.25 | 1199 | 4 | 5999 | 273701.21 | 1370 | 270817.28 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 4 | 408246.15 | 500 | 0 | 5999 | 21486.63 | 526 | 21486.63 | 22h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 4 | 19071875.00 |

### Weeknight MSTR 2026-11-11

Closure Wed 2026-11-11: window 2026-11-11T21:00:00Z to 2026-11-12T14:30:00Z. Close 122.350000, next open 114.120000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -6.7266%; perp drawdown -7.3805%.

Perp-reconstructed reference path: `*#**+*+==~====++==============~~~~---------------___-----__.._._.......`

The path runs 70 candles of 15m from 2026-11-11T21:00:00Z; one character per 1 candle(s); lowest -673 bp, highest 49 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 8h45m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 455043.43 | 1199 | 2 | 5999 | 54582.78 | 1362 | 53809.21 | 8h45m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 328145.02 | 500 | 0 | 5999 | 17270.79 | 526 | 17270.79 | 14h45m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 8h45m0s | 0 | 0.00 |

### Weeknight NVDA 2026-11-11

Closure Wed 2026-11-11: window 2026-11-11T21:00:00Z to 2026-11-12T14:30:00Z. Close 173.730000, next open 151.005000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -13.0806%; perp drawdown -13.3713%.

Perp-reconstructed reference path: `***#++---------------~~~~----~-----------~~--~~~~~~~~~~~~~-~--------_..`

The path runs 70 candles of 15m from 2026-11-11T21:00:00Z; one character per 1 candle(s); lowest -1289 bp, highest 60 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 6 | 4511111.00 | 1199 | 4 | 5999 | 541111.00 | 1363 | 499608.77 | 17h30m0s | 2 | 25380000.00 |
| A-partial restore-to-target | 0.00 | 8 | 2052337.01 | 1199 | 6 | 5999 | 246179.29 | 1362 | 233629.64 | 17h30m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 8 | 6647355.00 | 1199 | 8 | 5999 | 813973.38 | 1391 | 780736.61 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 4 | 2960061.50 | 1199 | 4 | 5999 | 355061.50 | 1363 | 327828.93 | 4h0m0s | 2 | 25380000.00 |
| D facility | 0.00 | 6 | 1146167.50 | 500 | 2 | 5999 | 60324.60 | 526 | 60324.60 | 8h15m0s | 4 | 18968319.69 |
| E 24/7 continuous | 0.00 | 6 | 4511111.00 | 1199 | 2 | 5999 | 541111.00 | 1363 | 499608.77 | 17h30m0s | 2 | 30560000.00 |

### Weeknight COIN 2026-11-23

Closure Mon 2026-11-23: window 2026-11-23T21:00:00Z to 2026-11-24T14:30:00Z. Close 108.780000, next open 107.200000.

Stress criterion: perp_drawdown (top_up)

Gap -1.4525%; perp drawdown -3.6863%.

Perp-reconstructed reference path: `++*+++++*+*+++++*#**===~-_--~~~~-~~~~--~~-----_--.._._....._-__-_...._-`

The path runs 70 candles of 15m from 2026-11-23T21:00:00Z; one character per 1 candle(s); lowest -331 bp, highest 109 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 12750000.00 |
| A-partial restore-to-target | 0.00 | 2 | 262485.38 | 1199 | 2 | 5999 | 31485.31 | 1362 | 31249.07 | 5h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 2 | 204324.66 | 500 | 0 | 5999 | 10753.92 | 526 | 10753.92 | 8h45m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 15045000.00 |

### Weeknight MSTR 2026-11-23

Closure Mon 2026-11-23: window 2026-11-23T21:00:00Z to 2026-11-24T14:30:00Z. Close 84.400000, next open 82.240000.

Stress criterion: perp_drawdown (primary)

Gap -2.5592%; perp drawdown -5.1706%.

Perp-reconstructed reference path: `++++*++++++++++++#**==~~-_----~~-~~~~---------_-_..__......_-__-_..___-`

The path runs 70 candles of 15m from 2026-11-23T21:00:00Z; one character per 1 candle(s); lowest -475 bp, highest 175 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 13h30m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 418612.98 | 1199 | 2 | 5999 | 50212.92 | 1362 | 49501.28 | 13h30m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 115651.02 | 1376 | 113332.97 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 334962.23 | 500 | 0 | 5999 | 17629.59 | 526 | 17629.59 | 19h45m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 13h30m0s | 0 | 0.00 |

### Weeknight NVDA 2026-11-23

Closure Mon 2026-11-23: window 2026-11-23T21:00:00Z to 2026-11-24T14:30:00Z. Close 165.050000, next open 159.100000.

Stress criterion: perp_drawdown (primary)

Gap -3.6050%; perp drawdown -6.1739%.

Perp-reconstructed reference path: `+++++++*++++++++*#*+++++==============~=======~~~_____.....__..._...._-`

The path runs 70 candles of 15m from 2026-11-23T21:00:00Z; one character per 1 candle(s); lowest -582 bp, highest 185 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 147869.09 | 13h0m0s | 2 | 11760000.00 |
| A-partial restore-to-target | 0.00 | 4 | 783501.36 | 1199 | 2 | 5999 | 93981.55 | 1362 | 92022.79 | 13h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1772628.00 | 1199 | 2 | 5999 | 217059.57 | 1391 | 208196.43 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 618893.63 | 500 | 0 | 5999 | 32573.34 | 526 | 32573.34 | 19h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 147869.09 | 13h0m0s | 2 | 16560000.00 |

### Weeknight COIN 2026-11-24

Closure Tue 2026-11-24: window 2026-11-24T21:00:00Z to 2026-11-25T14:30:00Z. Close 102.345000, next open 98.120000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -4.1282%; perp drawdown -4.0432%.

Perp-reconstructed reference path: `++*****#***++=+++++======+=+=+=~==~~~=~===~-~~~==~~-~~~~~~~-------~_...`

The path runs 70 candles of 15m from 2026-11-24T21:00:00Z; one character per 1 candle(s); lowest -401 bp, highest 82 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| A-partial restore-to-target | 0.00 | 2 | 262104.49 | 1199 | 2 | 5999 | 31439.62 | 1362 | 31203.72 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 1159026.00 | 1199 | 2 | 5999 | 139762.32 | 1370 | 138289.67 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 13770000.00 |
| D facility | 0.00 | 2 | 204804.15 | 500 | 0 | 5999 | 10779.16 | 526 | 10779.16 | 6h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 0 | 0.00 | 0 | 0 | 5999 | 0.00 | 0 | 0.00 | 0s | 2 | 14790000.00 |

### Weeknight MSTR 2026-11-24

Closure Tue 2026-11-24: window 2026-11-24T21:00:00Z to 2026-11-25T14:30:00Z. Close 77.550000, next open 74.290000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -4.2037%; perp drawdown -4.6860%.

Perp-reconstructed reference path: `++*****#*****++++*======~======~~~~~~=~~~~---~~==~--~~----_______--....`

The path runs 70 candles of 15m from 2026-11-24T21:00:00Z; one character per 1 candle(s); lowest -458 bp, highest 113 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 17h0m0s | 0 | 0.00 |
| A-partial restore-to-target | 0.00 | 4 | 427879.36 | 1199 | 2 | 5999 | 51324.43 | 1362 | 50597.04 | 17h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 1869213.50 | 1199 | 4 | 5999 | 226483.25 | 1376 | 221943.74 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 2 | 954492.00 | 1199 | 2 | 5999 | 114492.00 | 1363 | 64667.51 | 4h0m0s | 0 | 0.00 |
| D facility | 0.00 | 4 | 339291.48 | 500 | 0 | 5999 | 17857.44 | 526 | 17857.44 | 23h0m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 4 | 1869213.50 | 1199 | 2 | 5999 | 224213.50 | 1363 | 126640.55 | 17h0m0s | 0 | 0.00 |

### Weeknight NVDA 2026-11-24

Closure Tue 2026-11-24: window 2026-11-24T21:00:00Z to 2026-11-25T14:30:00Z. Close 155.380000, next open 144.060000.

Stress criterion: monday_gap_and_perp_drawdown (primary)

Gap -7.2854%; perp drawdown -7.9997%.

Perp-reconstructed reference path: `#**+++****+++====+++=======++++=+====+====~-~~~~~-__-__------_____-_._.`

The path runs 70 candles of 15m from 2026-11-24T21:00:00Z; one character per 1 candle(s); lowest -716 bp, highest 5 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 147869.09 | 10h45m0s | 2 | 19170000.00 |
| A-partial restore-to-target | 0.00 | 4 | 871617.29 | 1199 | 2 | 5999 | 104551.11 | 1362 | 100361.77 | 10h45m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 4 | 3471396.50 | 1199 | 4 | 5999 | 425074.99 | 1391 | 407718.00 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 75507.62 | 4h0m0s | 1 | 12960000.00 |
| D facility | 0.00 | 4 | 641046.70 | 500 | 0 | 5999 | 33739.30 | 526 | 33739.30 | 16h45m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 2 | 1335152.50 | 1199 | 1 | 5999 | 160152.50 | 1363 | 147869.09 | 10h45m0s | 2 | 22770000.00 |

### Weeknight TSLA 2026-11-24

Closure Tue 2026-11-24: window 2026-11-24T21:00:00Z to 2026-11-25T14:30:00Z. Close 384.680000, next open 370.515000.

Stress criterion: monday_gap_and_perp_drawdown (top_up)

Gap -3.6823%; perp drawdown -4.0371%.

Perp-reconstructed reference path: `*********#***+*+****++++=++++++=+=======~=~-~~~=~-______--_____-__-_...`

The path runs 70 candles of 15m from 2026-11-24T21:00:00Z; one character per 1 candle(s); lowest -370 bp, highest 22 bp from the close.

Multiplier 1x, 10 positions (stylized, not measured).

| Strategy | Bad debt | Fill count | Fill volume (USD) | Average discount (bp) | Peak queue | Highest LTV with zero bad debt (bp) | Borrower loss | Borrower loss per $ repaid (bp) | Provider P&L | Time to resolution | Unresolved | Unresolved exposure (USD-h) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| A-partial restore-to-target | 0.00 | 2 | 532454.41 | 1199 | 2 | 5999 | 63868.28 | 1362 | 58437.25 | 4h0m0s | 0 | 0.00 |
| B blocked until open | 0.00 | 2 | 2318052.00 | 1199 | 2 | 5999 | 285006.15 | 1397 | 271097.84 | 17h39m0s | 0 | 0.00 |
| C static LTV cap | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 4h0m0s | 1 | 19440000.00 |
| D facility | 0.00 | 2 | 414602.59 | 500 | 0 | 5999 | 21821.18 | 526 | 21821.18 | 6h15m0s | 0 | 0.00 |
| E 24/7 continuous | 0.00 | 1 | 681780.00 | 1199 | 1 | 5999 | 81780.00 | 1363 | 72780.50 | 0s | 1 | 25200000.00 |

## Per-position breakdown

For every closure and shock, each strategy's treatment of every position at multiplier 1x. LTV before is at the closing price; trigger time is the instant the strategy first found the position liquidatable (for D the instant the venue submitted it); quantity and price are the collateral taken and the reference price at the trigger; penalty is the liquidation penalty paid by the borrower (seized value minus debt repaid; for D the discount paid to the provider); slippage is the impact cost (the liquidator's for A, A-partial, C and E, the borrower's for B; D has no impact model); LTV at Monday open is what is left of the position (debt left over collateral left) at the official open price, 0 when no debt is left. Outcome is healthy, liquidated, or unresolved (still above the LLTV at the open); exposure is the debt left times the hours from the trigger to the open, for unresolved positions only. A position that was never triggered and stayed healthy is summarised in one row per strategy. Positions are stylized (not measured).

#### COIN 2025-11-28

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2025-12-01T04:00:00Z | 0.0000 | 259.210000 | 0.00 | 0.00 | unresolved | 7245000.00 | 6021 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2025-12-01T04:00:00Z | 0.0000 | 259.210000 | 0.00 | 0.00 | unresolved | 7560000.00 | 6283 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2025-12-01T04:00:00Z | 0.0000 | 259.210000 | 0.00 | 0.00 | unresolved | 3018750.00 | 6021 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2025-12-01T04:00:00Z | 0.0000 | 259.210000 | 0.00 | 0.00 | unresolved | 3150000.00 | 6283 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2025-12-01T04:00:00Z | 735.5170 | 259.210000 | 22869.00 | 171.58 | liquidated | 0.00 | 5472 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2025-12-01T04:00:00Z | 0.0000 | 259.210000 | 0.00 | 0.00 | unresolved | 7560000.00 | 6283 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2025-12-01T04:00:00Z | 306.4654 | 259.210000 | 9528.75 | 71.49 | liquidated | 0.00 | 5472 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2025-12-01T04:00:00Z | 452.5752 | 259.210000 | 14071.66 | 105.58 | liquidated | 0.00 | 5472 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/3 | 5749 | 2025-12-01T14:30:00Z | 3009.4885 | 260.525000 | 94047.00 | 705.64 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2025-12-01T14:30:00Z | 3140.3358 | 260.525000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/3 | 5749 | 2025-12-01T14:30:00Z | 1253.9535 | 260.525000 | 39186.25 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2025-12-01T14:30:00Z | 1308.4732 | 260.525000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6021 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6283 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6021 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6283 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2025-12-01T04:00:00Z | 606.8921 | 259.210000 | 7865.62 | 0.00 | liquidated | 0.00 | 5472 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2025-12-01T04:00:00Z | 896.2328 | 259.210000 | 11615.62 | 0.00 | liquidated | 0.00 | 5472 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2025-12-01T04:00:00Z | 252.8717 | 259.210000 | 3277.34 | 0.00 | liquidated | 0.00 | 5472 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2025-12-01T04:00:00Z | 373.4303 | 259.210000 | 4839.84 | 0.00 | liquidated | 0.00 | 5472 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2025-12-01T04:00:00Z | 0.0000 | 259.210000 | 0.00 | 0.00 | unresolved | 7245000.00 | 6021 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2025-12-01T04:00:00Z | 0.0000 | 259.210000 | 0.00 | 0.00 | unresolved | 7560000.00 | 6283 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2025-12-01T04:00:00Z | 0.0000 | 259.210000 | 0.00 | 0.00 | unresolved | 3018750.00 | 6021 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2025-12-01T04:00:00Z | 0.0000 | 259.210000 | 0.00 | 0.00 | unresolved | 3150000.00 | 6283 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2025-11-28

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6054 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6318 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6054 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6318 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6054 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6318 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6054 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6318 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2025-12-01T14:30:00Z | 3883.1124 | 168.260000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2025-12-01T14:30:00Z | 4051.9434 | 168.260000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2025-12-01T14:30:00Z | 1553.2449 | 168.260000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2025-12-01T14:30:00Z | 1620.7773 | 168.260000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6054 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6318 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6054 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6318 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | n/a (no perp-reconstructed reference path to build the facility scenario) | - | - | - | - | - | - | - | - | - |
| E 24/7 continuous | n/a (no perp-reconstructed reference) | - | - | - | - | - | - | - | - | - |

#### COIN 2026-01-16

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-01-20T12:00:00Z | 0.0000 | 231.000000 | 0.00 | 0.00 | healthy | 0.00 | 5960 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-01-19T01:00:00Z | 0.0000 | 239.980000 | 0.00 | 0.00 | unresolved | 27000000.00 | 6219 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-01-20T12:00:00Z | 0.0000 | 231.000000 | 0.00 | 0.00 | healthy | 0.00 | 5960 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-01-19T01:00:00Z | 0.0000 | 239.980000 | 0.00 | 0.00 | unresolved | 11250000.00 | 6219 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-01-20T12:00:00Z | 757.8481 | 231.000000 | 20998.92 | 157.55 | liquidated | 0.00 | 5461 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-01-19T01:00:00Z | 797.9543 | 239.980000 | 22969.73 | 172.34 | liquidated | 0.00 | 5673 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-01-20T12:00:00Z | 315.7700 | 231.000000 | 8749.55 | 65.64 | liquidated | 0.00 | 5461 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-01-19T01:00:00Z | 332.4809 | 239.980000 | 9570.72 | 71.80 | liquidated | 0.00 | 5673 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-01-20T14:30:00Z | 3516.7469 | 232.640000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-01-20T14:30:00Z | 1465.3112 | 232.640000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-01-19T01:00:00Z | 0.0000 | 239.980000 | 0.00 | 0.00 | unresolved | 27000000.00 | 6219 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-01-19T01:00:00Z | 0.0000 | 239.980000 | 0.00 | 0.00 | unresolved | 11250000.00 | 6219 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-01-20T12:00:00Z | 0.0000 | 231.000000 | 0.00 | 0.00 | healthy | 0.00 | 5960 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-01-17T04:00:00Z | 0.0000 | 240.800000 | 0.00 | 0.00 | unresolved | 59400000.00 | 6219 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-01-20T12:00:00Z | 0.0000 | 231.000000 | 0.00 | 0.00 | healthy | 0.00 | 5960 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-01-17T04:00:00Z | 0.0000 | 240.800000 | 0.00 | 0.00 | unresolved | 24750000.00 | 6219 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-01-20T12:00:00Z | 0.0000 | 231.000000 | 0.00 | 0.00 | healthy | 0.00 | 5960 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-01-17T04:00:00Z | 0.0000 | 240.820000 | 0.00 | 0.00 | unresolved | 59400000.00 | 6219 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-01-20T12:00:00Z | 0.0000 | 231.000000 | 0.00 | 0.00 | healthy | 0.00 | 5960 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-01-17T04:00:00Z | 0.0000 | 240.820000 | 0.00 | 0.00 | unresolved | 24750000.00 | 6219 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### META 2026-01-16

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/META/4 | 5999 | 2026-01-19T01:00:00Z | 0.0000 | 617.790000 | 0.00 | 0.00 | unresolved | 18000000.00 | 6122 |
| A frozen feed | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/META/4 | 5999 | 2026-01-19T01:00:00Z | 204.7320 | 617.790000 | 15171.53 | 227.66 | liquidated | 0.00 | 5589 |
| A-partial restore-to-target | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/META/4 | 5999 | 2026-01-20T14:30:00Z | 897.2560 | 607.880000 | 65424.00 | 981.76 | liquidated | 0.00 | 0 |
| B blocked until open | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/META/4 | 5999 | 2026-01-19T01:00:00Z | 0.0000 | 617.790000 | 0.00 | 0.00 | unresolved | 18000000.00 | 6122 |
| C static LTV cap | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-META-b4 | 5999 | 2026-01-18T00:00:00Z | 0.0000 | 619.500000 | 0.00 | 0.00 | unresolved | 30000000.00 | 6122 |
| D facility | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/META/4 | 5999 | 2026-01-17T00:00:00Z | 0.0000 | 620.210000 | 0.00 | 0.00 | unresolved | 41520000.00 | 6122 |
| E 24/7 continuous | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-01-16

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-01-20T08:00:00Z | 3955.2787 | 165.190000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-01-19T01:00:00Z | 3952.8061 | 172.480000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-01-20T08:00:00Z | 1582.1115 | 165.190000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-01-19T01:00:00Z | 1581.1224 | 172.480000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-01-20T08:00:00Z | 953.3234 | 165.190000 | 18889.77 | 267.71 | liquidated | 0.00 | 5500 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-01-19T01:00:00Z | 946.7303 | 172.480000 | 19586.99 | 277.59 | liquidated | 0.00 | 5743 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-01-20T08:00:00Z | 381.3293 | 165.190000 | 7555.91 | 107.08 | liquidated | 0.00 | 5500 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-01-19T01:00:00Z | 378.6921 | 172.480000 | 7834.79 | 111.03 | liquidated | 0.00 | 5743 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-01-20T14:30:00Z | 3955.7577 | 165.170000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-01-20T14:30:00Z | 4127.7471 | 165.170000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-01-20T14:30:00Z | 1582.3030 | 165.170000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-01-20T14:30:00Z | 1651.0988 | 165.170000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6047 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-01-19T01:00:00Z | 3952.8061 | 172.480000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6047 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-01-19T01:00:00Z | 1581.1224 | 172.480000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-01-20T08:00:00Z | 0.0000 | 165.220000 | 0.00 | 0.00 | unresolved | 3737500.00 | 6047 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-01-18T12:00:00Z | 0.0000 | 172.970000 | 0.00 | 0.00 | unresolved | 30300000.00 | 6310 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-01-20T08:00:00Z | 0.0000 | 165.220000 | 0.00 | 0.00 | unresolved | 1495000.00 | 6047 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-01-18T12:00:00Z | 0.0000 | 172.970000 | 0.00 | 0.00 | unresolved | 12120000.00 | 6310 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-01-20T08:00:00Z | 3955.2787 | 165.190000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-01-18T04:00:00Z | 3932.5142 | 173.370000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-01-20T08:00:00Z | 1582.1115 | 165.190000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-01-18T04:00:00Z | 1573.0057 | 173.370000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### NVDA 2026-01-16

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/NVDA/4 | 5999 | 2026-01-19T01:00:00Z | 0.0000 | 185.060000 | 0.00 | 0.00 | unresolved | 36000000.00 | 6142 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-01-19T01:00:00Z | 3684.1024 | 185.060000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/NVDA/4 | 5999 | 2026-01-19T01:00:00Z | 1400.2973 | 185.060000 | 31083.91 | 2384.07 | liquidated | 0.00 | 5595 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-01-19T01:00:00Z | 875.1858 | 185.060000 | 19427.44 | 404.90 | liquidated | 0.00 | 5595 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/NVDA/4 | 5999 | 2026-01-20T14:30:00Z | 5996.9653 | 181.900000 | 130848.00 | 2727.12 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-01-20T14:30:00Z | 3748.1033 | 181.900000 | 81780.00 | 1704.45 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/NVDA/4 | 5999 | 2026-01-19T01:00:00Z | 0.0000 | 185.060000 | 0.00 | 0.00 | unresolved | 36000000.00 | 6142 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-01-19T01:00:00Z | 3684.1024 | 185.060000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-NVDA-b4 | 5999 | 2026-01-17T12:00:00Z | 0.0000 | 186.150000 | 0.00 | 0.00 | unresolved | 71520000.00 | 6142 |
| D facility | aave-v4-base-equities-hub-NVDA-b4 | 5999 | 2026-01-17T12:00:00Z | 0.0000 | 186.150000 | 0.00 | 0.00 | unresolved | 44700000.00 | 6142 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/NVDA/4 | 5999 | 2026-01-17T12:00:00Z | 0.0000 | 186.160000 | 0.00 | 0.00 | unresolved | 71520000.00 | 6142 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-01-17T12:00:00Z | 3662.3334 | 186.160000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### TSLA 2026-01-16

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/TSLA/4 | 5999 | 2026-01-19T01:00:00Z | 0.0000 | 433.590000 | 0.00 | 0.00 | unresolved | 54000000.00 | 6113 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-01-19T01:00:00Z | 1572.4071 | 433.590000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/TSLA/4 | 5999 | 2026-01-19T01:00:00Z | 920.9744 | 433.590000 | 47899.35 | 5271.09 | liquidated | 0.00 | 5554 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-01-19T01:00:00Z | 383.7393 | 433.590000 | 19958.06 | 499.15 | liquidated | 0.00 | 5554 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/TSLA/4 | 5999 | 2026-01-20T14:30:00Z | 3810.9558 | 429.360000 | 196272.00 | 4908.81 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-01-20T14:30:00Z | 1587.8982 | 429.360000 | 81780.00 | 2045.34 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/TSLA/4 | 5999 | 2026-01-19T01:00:00Z | 0.0000 | 433.590000 | 0.00 | 0.00 | unresolved | 54000000.00 | 6113 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-01-19T01:00:00Z | 1572.4071 | 433.590000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-TSLA-b4 | 5999 | 2026-01-17T08:00:00Z | 0.0000 | 437.490000 | 0.00 | 0.00 | unresolved | 113040000.00 | 6113 |
| D facility | aave-v4-base-equities-hub-TSLA-b4 | 5999 | 2026-01-17T08:00:00Z | 0.0000 | 437.490000 | 0.00 | 0.00 | unresolved | 47100000.00 | 6113 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/TSLA/4 | 5999 | 2026-01-17T12:00:00Z | 0.0000 | 437.260000 | 0.00 | 0.00 | unresolved | 107280000.00 | 6113 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-01-17T12:00:00Z | 1559.2096 | 437.260000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### COIN 2026-01-30

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-02-02T04:00:00Z | 0.0000 | 183.720000 | 0.00 | 0.00 | healthy | 0.00 | 5899 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 187.050000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6156 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-02-02T04:00:00Z | 0.0000 | 183.720000 | 0.00 | 0.00 | healthy | 0.00 | 5899 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 187.050000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6156 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-02-02T04:00:00Z | 1110.6856 | 183.720000 | 24476.56 | 183.64 | liquidated | 0.00 | 5323 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 187.050000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6156 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-02-02T04:00:00Z | 462.7856 | 183.720000 | 10198.56 | 76.52 | liquidated | 0.00 | 5323 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-02T01:00:00Z | 580.8525 | 187.050000 | 13032.46 | 97.78 | liquidated | 0.00 | 5420 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-02-02T14:30:00Z | 4310.4027 | 189.805000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-02T14:30:00Z | 1796.0011 | 189.805000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 187.050000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6156 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 187.050000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6156 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-01-31T20:00:00Z | 796.3745 | 186.100000 | 7410.26 | 0.00 | liquidated | 0.00 | 5392 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-01-31T04:00:00Z | 782.6148 | 194.480000 | 7610.14 | 0.00 | liquidated | 0.00 | 5635 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-01-31T20:00:00Z | 331.8227 | 186.100000 | 3087.61 | 0.00 | liquidated | 0.00 | 5392 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-01-31T04:00:00Z | 326.0895 | 194.480000 | 3170.89 | 0.00 | liquidated | 0.00 | 5635 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-01-31T20:00:00Z | 0.0000 | 186.100000 | 0.00 | 0.00 | healthy | 0.00 | 5899 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-01-31T00:00:00Z | 0.0000 | 194.320000 | 0.00 | 0.00 | unresolved | 45000000.00 | 6156 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-01-31T20:00:00Z | 0.0000 | 186.100000 | 0.00 | 0.00 | healthy | 0.00 | 5899 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-01-31T00:00:00Z | 0.0000 | 194.320000 | 0.00 | 0.00 | unresolved | 18750000.00 | 6156 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### META 2026-01-30

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/META/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 705.320000 | 0.00 | 0.00 | unresolved | 6480000.00 | 6015 |
| A frozen feed | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/META/4 | 5999 | 2026-02-02T01:00:00Z | 201.3210 | 705.320000 | 17032.49 | 255.59 | liquidated | 0.00 | 5428 |
| A-partial restore-to-target | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/META/4 | 5999 | 2026-02-02T14:30:00Z | 763.2577 | 714.600000 | 65424.00 | 981.76 | liquidated | 0.00 | 0 |
| B blocked until open | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/META/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 705.320000 | 0.00 | 0.00 | unresolved | 6480000.00 | 6015 |
| C static LTV cap | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-META-b4 | 5999 | 2026-01-31T04:00:00Z | 144.1378 | 714.550000 | 5149.68 | 0.00 | liquidated | 0.00 | 5499 |
| D facility | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/META/4 | 5999 | 2026-01-31T00:00:00Z | 0.0000 | 714.500000 | 0.00 | 0.00 | unresolved | 30000000.00 | 6015 |
| E 24/7 continuous | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-01-30

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/2 | 5499 | 2026-02-02T01:00:00Z | 4583.8712 | 136.340000 | 74965.00 | 32623.17 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-02-02T01:00:00Z | 4792.2289 | 136.340000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-02-02T01:00:00Z | 5000.5867 | 136.340000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/2 | 5499 | 2026-02-02T01:00:00Z | 1833.5484 | 136.340000 | 29986.00 | 424.97 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-02T01:00:00Z | 1916.8915 | 136.340000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-02T01:00:00Z | 2000.2347 | 136.340000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/2 | 5499 | 2026-02-02T01:00:00Z | 1091.5438 | 136.340000 | 17851.19 | 252.99 | liquidated | 0.00 | 5365 |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-02-02T01:00:00Z | 1647.1127 | 136.340000 | 26937.01 | 381.76 | liquidated | 0.00 | 5365 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-02-02T01:00:00Z | 2202.6816 | 136.340000 | 36022.83 | 15676.37 | liquidated | 0.00 | 5365 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/2 | 5499 | 2026-02-02T01:00:00Z | 436.6175 | 136.340000 | 7140.47 | 101.19 | liquidated | 0.00 | 5365 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-02T01:00:00Z | 658.8451 | 136.340000 | 10774.80 | 152.70 | liquidated | 0.00 | 5365 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-02T01:00:00Z | 881.0726 | 136.340000 | 14409.13 | 204.21 | liquidated | 0.00 | 5365 |
| A-partial restore-to-target | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-02-02T14:30:00Z | 4674.7934 | 139.765000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-02-02T14:30:00Z | 4878.0452 | 139.765000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-02T14:30:00Z | 1869.9173 | 139.765000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-02T14:30:00Z | 1951.2181 | 139.765000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/2 | 5499 | 2026-02-02T01:00:00Z | 4583.8712 | 136.340000 | 74965.00 | 32623.17 | liquidated | 0.00 | 0 |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | 2026-02-02T01:00:00Z | 4792.2289 | 136.340000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-02-02T01:00:00Z | 5000.5867 | 136.340000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/2 | 5499 | 2026-02-02T01:00:00Z | 1833.5484 | 136.340000 | 29986.00 | 424.97 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-02T01:00:00Z | 1916.8915 | 136.340000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-02T01:00:00Z | 2000.2347 | 136.340000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b2 | 5499 | 2026-02-01T00:00:00Z | 840.3653 | 137.160000 | 5763.22 | 0.00 | liquidated | 0.00 | 5397 |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-01-31T20:00:00Z | 1114.3301 | 139.580000 | 7776.91 | 0.00 | liquidated | 0.00 | 5492 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-01-31T08:00:00Z | 868.5222 | 149.210000 | 6479.61 | 0.00 | liquidated | 0.00 | 5871 |
| D facility | aave-v4-base-equities-hub-MSTR-b2 | 5499 | 2026-02-01T00:00:00Z | 336.1461 | 137.160000 | 2305.29 | 0.00 | liquidated | 0.00 | 5397 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-01-31T20:00:00Z | 445.7320 | 139.580000 | 3110.76 | 0.00 | liquidated | 0.00 | 5492 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-01-31T08:00:00Z | 347.4089 | 149.210000 | 2591.84 | 0.00 | liquidated | 0.00 | 5871 |
| D facility | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/2 | 5499 | 2026-02-01T20:00:00Z | 4557.7960 | 137.120000 | 74965.00 | 32623.17 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-01-31T20:00:00Z | 4673.6230 | 139.800000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-01-31T08:00:00Z | 4569.2647 | 149.210000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/2 | 5499 | 2026-02-01T20:00:00Z | 1823.1184 | 137.120000 | 29986.00 | 424.97 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-01-31T20:00:00Z | 1869.4492 | 139.800000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-01-31T08:00:00Z | 1827.7059 | 149.210000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |

#### NVDA 2026-01-30

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/NVDA/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 188.630000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6125 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-02-02T01:00:00Z | 3614.3773 | 188.630000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/NVDA/4 | 5999 | 2026-02-02T01:00:00Z | 1469.8781 | 188.630000 | 33257.90 | 2550.82 | liquidated | 0.00 | 5542 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-02-02T01:00:00Z | 918.6738 | 188.630000 | 20786.19 | 433.22 | liquidated | 0.00 | 5542 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/NVDA/4 | 5999 | 2026-02-02T14:30:00Z | 5827.1794 | 187.200000 | 130848.00 | 2727.12 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-02-02T14:30:00Z | 3641.9871 | 187.200000 | 81780.00 | 1704.45 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/NVDA/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 188.630000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6125 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-02-02T01:00:00Z | 3614.3773 | 188.630000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-NVDA-b4 | 5999 | 2026-01-31T04:00:00Z | 1107.8062 | 190.200000 | 10535.23 | 0.00 | liquidated | 0.00 | 5588 |
| D facility | aave-v4-base-equities-hub-NVDA-b4 | 5999 | 2026-01-31T04:00:00Z | 692.3789 | 190.200000 | 6584.52 | 0.00 | liquidated | 0.00 | 5588 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/NVDA/4 | 5999 | 2026-01-31T00:00:00Z | 0.0000 | 190.010000 | 0.00 | 0.00 | unresolved | 60000000.00 | 6125 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-01-31T00:00:00Z | 3588.1269 | 190.010000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### TSLA 2026-01-30

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/TSLA/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 426.760000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6129 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-02-02T01:00:00Z | 1597.5724 | 426.760000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/TSLA/4 | 5999 | 2026-02-02T01:00:00Z | 931.4325 | 426.760000 | 47680.18 | 5246.97 | liquidated | 0.00 | 5571 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-02-02T01:00:00Z | 388.0968 | 426.760000 | 19866.74 | 496.87 | liquidated | 0.00 | 5571 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/TSLA/4 | 5999 | 2026-02-02T14:30:00Z | 3883.9564 | 421.290000 | 196272.00 | 4908.81 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-02-02T14:30:00Z | 1618.3151 | 421.290000 | 81780.00 | 2045.34 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/TSLA/4 | 5999 | 2026-02-02T01:00:00Z | 0.0000 | 426.760000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6129 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-02-02T01:00:00Z | 1597.5724 | 426.760000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-TSLA-b4 | 5999 | 2026-01-31T04:00:00Z | 705.7637 | 429.960000 | 15172.50 | 0.00 | liquidated | 0.00 | 5613 |
| D facility | aave-v4-base-equities-hub-TSLA-b4 | 5999 | 2026-01-31T04:00:00Z | 294.0682 | 429.960000 | 6321.87 | 0.00 | liquidated | 0.00 | 5613 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/TSLA/4 | 5999 | 2026-01-31T00:00:00Z | 0.0000 | 429.540000 | 0.00 | 0.00 | unresolved | 90000000.00 | 6129 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-01-31T00:00:00Z | 1587.2328 | 429.540000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### COIN 2026-02-06

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-02-09T12:00:00Z | 0.0000 | 160.820000 | 0.00 | 0.00 | unresolved | 1800000.00 | 6188 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-09T12:00:00Z | 0.0000 | 160.820000 | 0.00 | 0.00 | unresolved | 750000.00 | 6188 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-02-09T12:00:00Z | 1454.2133 | 160.820000 | 28052.46 | 210.47 | liquidated | 0.00 | 5524 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-09T12:00:00Z | 605.9222 | 160.820000 | 11688.52 | 87.69 | liquidated | 0.00 | 5524 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-02-09T14:30:00Z | 5110.3157 | 160.095000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-09T14:30:00Z | 2129.2982 | 160.095000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6188 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6188 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-02-07T08:00:00Z | 1119.7504 | 161.980000 | 9068.85 | 0.00 | liquidated | 0.00 | 5564 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-02-07T08:00:00Z | 466.5626 | 161.980000 | 3778.69 | 0.00 | liquidated | 0.00 | 5564 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-02-07T08:00:00Z | 0.0000 | 161.930000 | 0.00 | 0.00 | unresolved | 39240000.00 | 6188 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-07T08:00:00Z | 0.0000 | 161.930000 | 0.00 | 0.00 | unresolved | 16350000.00 | 6188 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-02-06

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-02-09T12:00:00Z | 5067.6529 | 128.930000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-02-09T08:00:00Z | 5138.5287 | 132.680000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-09T12:00:00Z | 2027.0611 | 128.930000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-09T08:00:00Z | 2055.4115 | 132.680000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-02-09T12:00:00Z | 1162.2407 | 128.930000 | 17974.33 | 254.74 | liquidated | 0.00 | 5567 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-02-09T08:00:00Z | 1351.2252 | 132.680000 | 21504.83 | 304.77 | liquidated | 0.00 | 5729 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-09T12:00:00Z | 464.8963 | 128.930000 | 7189.73 | 101.89 | liquidated | 0.00 | 5567 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-09T08:00:00Z | 540.4900 | 132.680000 | 8601.93 | 121.91 | liquidated | 0.00 | 5729 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-02-09T14:30:00Z | 5129.7204 | 127.370000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-02-09T14:30:00Z | 5352.7518 | 127.370000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-09T14:30:00Z | 2051.8881 | 127.370000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-09T14:30:00Z | 2141.1007 | 127.370000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6091 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6356 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6091 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6356 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-02-09T12:00:00Z | 958.9918 | 128.930000 | 6182.14 | 0.00 | liquidated | 0.00 | 5567 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-02-07T08:00:00Z | 1225.0559 | 131.400000 | 8048.61 | 0.00 | liquidated | 0.00 | 5674 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-02-09T12:00:00Z | 383.5967 | 128.930000 | 2472.85 | 0.00 | liquidated | 0.00 | 5567 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-02-07T08:00:00Z | 490.0223 | 131.400000 | 3219.44 | 0.00 | liquidated | 0.00 | 5674 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-02-09T12:00:00Z | 5067.6529 | 128.930000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-02-07T08:00:00Z | 5188.5844 | 131.400000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-09T12:00:00Z | 2027.0611 | 128.930000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-07T08:00:00Z | 2075.4337 | 131.400000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### COIN 2026-03-06

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5727 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5976 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5727 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5976 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-03-09T00:00:00Z | 952.4313 | 188.480000 | 21532.86 | 161.56 | liquidated | 0.00 | 5235 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5976 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-03-09T00:00:00Z | 396.8464 | 188.480000 | 8972.02 | 67.31 | liquidated | 0.00 | 5235 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-03-09T00:00:00Z | 597.7861 | 188.480000 | 13514.93 | 101.40 | liquidated | 0.00 | 5235 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5727 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5976 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5727 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5976 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-03-09T00:00:00Z | 781.0200 | 188.580000 | 7364.23 | 0.00 | liquidated | 0.00 | 5238 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-03-07T04:00:00Z | 825.8237 | 195.820000 | 8085.64 | 0.00 | liquidated | 0.00 | 5439 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-03-09T00:00:00Z | 325.4250 | 188.580000 | 3068.43 | 0.00 | liquidated | 0.00 | 5238 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-03-07T04:00:00Z | 344.0932 | 195.820000 | 3369.01 | 0.00 | liquidated | 0.00 | 5439 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5727 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-03-07T00:00:00Z | 0.0000 | 196.110000 | 0.00 | 0.00 | healthy | 0.00 | 5976 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-03-09T00:00:00Z | 0.0000 | 188.480000 | 0.00 | 0.00 | healthy | 0.00 | 5727 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-03-07T00:00:00Z | 0.0000 | 196.110000 | 0.00 | 0.00 | healthy | 0.00 | 5976 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-03-06

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-03-09T00:00:00Z | 5114.0615 | 127.760000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-03-09T00:00:00Z | 5336.4120 | 127.760000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-03-09T00:00:00Z | 2045.6246 | 127.760000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-03-09T00:00:00Z | 2134.5648 | 127.760000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-03-09T00:00:00Z | 1156.4987 | 127.760000 | 17723.23 | 251.18 | liquidated | 0.00 | 5166 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-03-09T00:00:00Z | 1749.3780 | 127.760000 | 26809.05 | 379.95 | liquidated | 0.00 | 5166 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-03-09T00:00:00Z | 462.5995 | 127.760000 | 7089.29 | 100.47 | liquidated | 0.00 | 5166 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-03-09T00:00:00Z | 699.7512 | 127.760000 | 10723.62 | 151.98 | liquidated | 0.00 | 5166 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | 2026-03-09T00:00:00Z | 5114.0615 | 127.760000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-03-09T00:00:00Z | 5336.4120 | 127.760000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-03-09T00:00:00Z | 2045.6246 | 127.760000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-03-09T00:00:00Z | 2134.5648 | 127.760000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-03-09T00:00:00Z | 954.2539 | 127.760000 | 6095.77 | 0.00 | liquidated | 0.00 | 5166 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-03-07T04:00:00Z | 1012.3469 | 132.630000 | 6713.37 | 0.00 | liquidated | 0.00 | 5363 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-03-09T00:00:00Z | 381.7015 | 127.760000 | 2438.30 | 0.00 | liquidated | 0.00 | 5166 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-03-07T04:00:00Z | 404.9387 | 132.630000 | 2685.35 | 0.00 | liquidated | 0.00 | 5363 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-03-09T00:00:00Z | 5114.0615 | 127.760000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-03-07T00:00:00Z | 5116.1638 | 133.260000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-03-09T00:00:00Z | 2045.6246 | 127.760000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-03-07T00:00:00Z | 2046.4655 | 133.260000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### COIN 2026-04-17

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | healthy | 0.00 | 5901 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6158 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | healthy | 0.00 | 5901 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6158 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-04-20T00:00:00Z | 897.2912 | 197.430000 | 21249.53 | 159.43 | liquidated | 0.00 | 5401 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6158 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-04-20T00:00:00Z | 373.8713 | 197.430000 | 8853.97 | 66.43 | liquidated | 0.00 | 5401 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-04-20T00:00:00Z | 565.7020 | 197.430000 | 13396.88 | 100.51 | liquidated | 0.00 | 5401 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-04-20T13:30:00Z | 4069.6197 | 201.035000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-04-20T13:30:00Z | 1695.6748 | 201.035000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | healthy | 0.00 | 5901 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6158 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | healthy | 0.00 | 5901 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6158 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-04-20T00:00:00Z | 739.9332 | 197.440000 | 7304.62 | 0.00 | liquidated | 0.00 | 5401 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-04-18T00:00:00Z | 729.1053 | 206.280000 | 7519.99 | 0.00 | liquidated | 0.00 | 5643 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-04-20T00:00:00Z | 308.3055 | 197.440000 | 3043.59 | 0.00 | liquidated | 0.00 | 5401 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-04-18T00:00:00Z | 303.7938 | 206.280000 | 3133.33 | 0.00 | liquidated | 0.00 | 5643 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | healthy | 0.00 | 5901 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-04-18T04:00:00Z | 0.0000 | 205.980000 | 0.00 | 0.00 | unresolved | 41400000.00 | 6158 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-04-20T00:00:00Z | 0.0000 | 197.430000 | 0.00 | 0.00 | healthy | 0.00 | 5901 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-04-18T04:00:00Z | 0.0000 | 205.980000 | 0.00 | 0.00 | unresolved | 17250000.00 | 6158 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-04-17

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-04-20T00:00:00Z | 4139.4608 | 157.840000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-04-20T00:00:00Z | 4319.4374 | 157.840000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-04-20T00:00:00Z | 1655.7843 | 157.840000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-04-20T00:00:00Z | 1727.7749 | 157.840000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-04-20T00:00:00Z | 1030.2188 | 157.840000 | 19505.15 | 276.43 | liquidated | 0.00 | 5349 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-04-20T00:00:00Z | 1510.1115 | 157.840000 | 28590.97 | 405.20 | liquidated | 0.00 | 5349 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-04-20T00:00:00Z | 412.0875 | 157.840000 | 7802.06 | 110.57 | liquidated | 0.00 | 5349 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-04-20T00:00:00Z | 604.0446 | 157.840000 | 11436.38 | 162.08 | liquidated | 0.00 | 5349 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-04-20T13:30:00Z | 4200.8687 | 162.295000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-04-20T13:30:00Z | 1680.3475 | 162.295000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | 2026-04-20T00:00:00Z | 4139.4608 | 157.840000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-04-20T00:00:00Z | 4319.4374 | 157.840000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-04-20T00:00:00Z | 1655.7843 | 157.840000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-04-20T00:00:00Z | 1727.7749 | 157.840000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-04-20T00:00:00Z | 850.0574 | 157.840000 | 6708.65 | 0.00 | liquidated | 0.00 | 5349 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-04-18T00:00:00Z | 765.8327 | 166.240000 | 6365.60 | 0.00 | liquidated | 0.00 | 5633 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-04-20T00:00:00Z | 340.0229 | 157.840000 | 2683.46 | 0.00 | liquidated | 0.00 | 5349 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-04-18T00:00:00Z | 306.3330 | 166.240000 | 2546.24 | 0.00 | liquidated | 0.00 | 5633 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-04-20T00:00:00Z | 4139.4608 | 157.840000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-04-17T20:00:00Z | 4095.7587 | 166.460000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-04-20T00:00:00Z | 1655.7843 | 157.840000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-04-17T20:00:00Z | 1638.3034 | 166.460000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### COIN 2026-05-15

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-05-18T00:00:00Z | 0.0000 | 190.100000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6163 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-18T00:00:00Z | 0.0000 | 190.100000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6163 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-05-18T00:00:00Z | 1243.1839 | 190.100000 | 28347.86 | 212.69 | liquidated | 0.00 | 5495 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-18T00:00:00Z | 517.9933 | 190.100000 | 11811.61 | 88.62 | liquidated | 0.00 | 5495 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-05-18T13:30:00Z | 4300.3206 | 190.250000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-18T13:30:00Z | 1791.8002 | 190.250000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-05-18T00:00:00Z | 0.0000 | 190.100000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6163 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-18T00:00:00Z | 0.0000 | 190.100000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6163 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-05-15T21:00:00Z | 796.8513 | 194.810000 | 7761.73 | 0.00 | liquidated | 0.00 | 5631 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-05-15T21:00:00Z | 332.0213 | 194.810000 | 3234.05 | 0.00 | liquidated | 0.00 | 5631 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-05-15T20:00:00Z | 0.0000 | 195.340000 | 0.00 | 0.00 | unresolved | 47160000.00 | 6163 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-15T20:00:00Z | 0.0000 | 195.340000 | 0.00 | 0.00 | unresolved | 19650000.00 | 6163 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-05-15

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-05-18T01:00:00Z | 3845.6297 | 169.900000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-05-18T00:00:00Z | 3978.8736 | 171.350000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-05-18T01:00:00Z | 1538.2519 | 169.900000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-18T00:00:00Z | 1591.5494 | 171.350000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-05-18T01:00:00Z | 861.5531 | 169.900000 | 17558.13 | 248.84 | liquidated | 0.00 | 5523 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-05-18T00:00:00Z | 1216.8369 | 171.350000 | 25010.32 | 354.45 | liquidated | 0.00 | 5570 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-05-18T01:00:00Z | 344.6212 | 169.900000 | 7023.25 | 99.53 | liquidated | 0.00 | 5523 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-18T00:00:00Z | 486.7347 | 171.350000 | 10004.13 | 141.78 | liquidated | 0.00 | 5570 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-05-18T13:30:00Z | 3862.1102 | 169.175000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-05-18T13:30:00Z | 4030.0280 | 169.175000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-05-18T13:30:00Z | 1544.8440 | 169.175000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-18T13:30:00Z | 1612.0112 | 169.175000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6030 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-05-18T00:00:00Z | 3978.8736 | 171.350000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6030 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-18T00:00:00Z | 1591.5494 | 171.350000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-05-18T01:00:00Z | 719.3618 | 169.730000 | 6104.86 | 0.00 | liquidated | 0.00 | 5518 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-05-15T21:00:00Z | 729.8744 | 176.890000 | 6455.37 | 0.00 | liquidated | 0.00 | 5750 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-05-18T01:00:00Z | 287.7447 | 169.730000 | 2441.94 | 0.00 | liquidated | 0.00 | 5518 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-05-15T21:00:00Z | 291.9497 | 176.890000 | 2582.14 | 0.00 | liquidated | 0.00 | 5750 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-05-18T01:00:00Z | 3845.6297 | 169.900000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-05-15T21:00:00Z | 3854.2597 | 176.890000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-05-18T01:00:00Z | 1538.2519 | 169.900000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-15T21:00:00Z | 1541.7038 | 176.890000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### COIN 2026-05-29

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6065 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-06-01T02:00:00Z | 0.0000 | 188.850000 | 0.00 | 0.00 | unresolved | 8280000.00 | 6328 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6065 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-01T02:00:00Z | 0.0000 | 188.850000 | 0.00 | 0.00 | unresolved | 3450000.00 | 6328 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6065 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-06-01T02:00:00Z | 972.7043 | 188.850000 | 22034.37 | 165.32 | liquidated | 0.00 | 5795 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6065 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-01T02:00:00Z | 405.2934 | 188.850000 | 9180.98 | 68.88 | liquidated | 0.00 | 5795 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/3 | 5749 | 2026-06-01T13:30:00Z | 4375.0181 | 179.210000 | 94047.00 | 705.64 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-06-01T13:30:00Z | 4565.2363 | 179.210000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-06-01T13:30:00Z | 1822.9242 | 179.210000 | 39186.25 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-01T13:30:00Z | 1902.1817 | 179.210000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6065 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6328 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6065 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6328 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6065 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-05-29T21:00:00Z | 820.8050 | 188.490000 | 7735.67 | 0.00 | liquidated | 0.00 | 5784 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6065 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-05-29T21:00:00Z | 342.0020 | 188.490000 | 3223.19 | 0.00 | liquidated | 0.00 | 5784 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6065 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-05-29T21:00:00Z | 0.0000 | 188.460000 | 0.00 | 0.00 | unresolved | 46440000.00 | 6328 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6065 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-29T21:00:00Z | 0.0000 | 188.460000 | 0.00 | 0.00 | unresolved | 19350000.00 | 6328 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-05-29

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-06-01T13:00:00Z | 4308.7081 | 151.640000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-06-01T02:00:00Z | 4287.1156 | 159.030000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-01T13:00:00Z | 1723.4832 | 151.640000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-01T02:00:00Z | 1714.8462 | 159.030000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-06-01T13:00:00Z | 1014.1300 | 151.640000 | 18446.34 | 261.43 | liquidated | 0.00 | 5617 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-06-01T02:00:00Z | 956.5554 | 159.030000 | 18247.02 | 258.60 | liquidated | 0.00 | 5891 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-01T13:00:00Z | 405.6520 | 151.640000 | 7378.53 | 104.57 | liquidated | 0.00 | 5617 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-01T02:00:00Z | 382.6221 | 159.030000 | 7298.80 | 103.44 | liquidated | 0.00 | 5891 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-06-01T13:30:00Z | 4400.8520 | 148.465000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-06-01T13:30:00Z | 4592.1934 | 148.465000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-01T13:30:00Z | 1760.3408 | 148.465000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-01T13:30:00Z | 1836.8773 | 148.465000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6161 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6429 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6161 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6429 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-06-01T13:00:00Z | 836.7822 | 151.640000 | 6344.48 | 0.00 | liquidated | 0.00 | 5617 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-05-29T21:00:00Z | 810.0806 | 158.680000 | 6427.17 | 0.00 | liquidated | 0.00 | 5878 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-06-01T13:00:00Z | 334.7128 | 151.640000 | 2537.79 | 0.00 | liquidated | 0.00 | 5617 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-05-29T21:00:00Z | 324.0322 | 158.680000 | 2570.87 | 0.00 | liquidated | 0.00 | 5878 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-06-01T13:00:00Z | 4308.7081 | 151.640000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-05-29T20:00:00Z | 4286.8460 | 159.040000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-01T13:00:00Z | 1723.4832 | 151.640000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-29T20:00:00Z | 1714.7384 | 159.040000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-07-02

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6090 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-07-06T13:00:00Z | 7031.7044 | 96.958000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6090 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-06T13:00:00Z | 2812.6817 | 96.958000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6090 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-07-06T13:00:00Z | 2212.6176 | 96.958000 | 25733.14 | 364.70 | liquidated | 0.00 | 5605 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6090 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-06T13:00:00Z | 885.0470 | 96.958000 | 10293.25 | 145.88 | liquidated | 0.00 | 5605 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-07-06T13:30:00Z | 6867.8456 | 95.135000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-07-06T13:30:00Z | 7166.4476 | 95.135000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-07-06T13:30:00Z | 2747.1382 | 95.135000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-06T13:30:00Z | 2866.5790 | 95.135000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6090 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6355 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6090 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6355 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6090 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-07-06T13:00:00Z | 0.0000 | 96.958000 | 0.00 | 0.00 | unresolved | 300000.00 | 6355 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6090 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-07-06T13:00:00Z | 0.0000 | 96.958000 | 0.00 | 0.00 | unresolved | 120000.00 | 6355 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6090 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-07-02T20:00:00Z | 6773.7704 | 100.650000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6090 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-02T20:00:00Z | 2709.5081 | 100.650000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### COIN 2026-11-06

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-11-09T01:00:00Z | 0.0000 | 132.250000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6155 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-09T01:00:00Z | 0.0000 | 132.250000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6155 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-11-09T01:00:00Z | 1656.2335 | 132.250000 | 26273.63 | 197.13 | liquidated | 0.00 | 5537 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-09T01:00:00Z | 690.0972 | 132.250000 | 10947.34 | 82.13 | liquidated | 0.00 | 5537 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-11-09T14:30:00Z | 6228.1973 | 131.360000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-09T14:30:00Z | 2595.0822 | 131.360000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-11-09T01:00:00Z | 0.0000 | 132.250000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6155 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-09T01:00:00Z | 0.0000 | 132.250000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6155 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-11-06T21:15:00Z | 1127.9741 | 134.610000 | 7591.82 | 0.00 | liquidated | 0.00 | 5636 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-11-06T21:15:00Z | 469.9892 | 134.610000 | 3163.26 | 0.00 | liquidated | 0.00 | 5636 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-11-06T21:00:00Z | 0.0000 | 134.740000 | 0.00 | 0.00 | unresolved | 47160000.00 | 6155 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-06T21:00:00Z | 0.0000 | 134.740000 | 0.00 | 0.00 | unresolved | 19650000.00 | 6155 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-11-06

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-11-09T06:45:00Z | 5291.7510 | 123.470000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-11-09T01:00:00Z | 5423.0034 | 125.720000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-09T06:45:00Z | 2116.7004 | 123.470000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-09T01:00:00Z | 2169.2013 | 125.720000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-11-09T06:45:00Z | 1185.0381 | 123.470000 | 17550.78 | 248.73 | liquidated | 0.00 | 5456 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-11-09T01:00:00Z | 1535.0120 | 125.720000 | 23148.29 | 328.06 | liquidated | 0.00 | 5556 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-09T06:45:00Z | 474.0152 | 123.470000 | 7020.31 | 99.49 | liquidated | 0.00 | 5456 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-09T01:00:00Z | 614.0048 | 125.720000 | 9259.31 | 131.22 | liquidated | 0.00 | 5556 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-11-09T14:30:00Z | 5478.3447 | 124.450000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-09T14:30:00Z | 2191.3378 | 124.450000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-11-09T01:00:00Z | 5423.0034 | 125.720000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-09T01:00:00Z | 2169.2013 | 125.720000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-11-09T06:45:00Z | 982.5190 | 123.420000 | 6063.12 | 0.00 | liquidated | 0.00 | 5454 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-11-06T21:30:00Z | 974.0319 | 128.880000 | 6276.66 | 0.00 | liquidated | 0.00 | 5695 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-11-09T06:45:00Z | 393.0076 | 123.420000 | 2425.25 | 0.00 | liquidated | 0.00 | 5454 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-11-06T21:30:00Z | 389.6127 | 128.880000 | 2510.66 | 0.00 | liquidated | 0.00 | 5695 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-11-09T06:45:00Z | 5291.7510 | 123.470000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-11-06T21:30:00Z | 5291.2689 | 128.850000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-09T06:45:00Z | 2116.7004 | 123.470000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-06T21:30:00Z | 2116.5075 | 128.850000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### NVDA 2026-11-06

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/NVDA/3 | 5749 | 2026-11-09T01:15:00Z | 0.0000 | 178.800000 | 0.00 | 0.00 | unresolved | 12190000.00 | 6201 |
| A frozen feed | kamino-xstocks/NVDA/4 | 5999 | 2026-11-09T01:00:00Z | 0.0000 | 181.740000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6470 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-09T01:15:00Z | 3654.2086 | 178.800000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-09T01:00:00Z | 3751.4031 | 181.740000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/NVDA/3 | 5749 | 2026-11-09T01:15:00Z | 1304.2130 | 178.800000 | 27971.70 | 582.98 | liquidated | 0.00 | 5682 |
| A-partial restore-to-target | kamino-xstocks/NVDA/4 | 5999 | 2026-11-09T01:00:00Z | 1718.8708 | 181.740000 | 37471.11 | 2873.96 | liquidated | 0.00 | 5775 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-09T01:15:00Z | 815.1331 | 178.800000 | 17482.31 | 364.36 | liquidated | 0.00 | 5682 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-09T01:00:00Z | 1074.2942 | 181.740000 | 23419.44 | 488.10 | liquidated | 0.00 | 5775 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/NVDA/3 | 5749 | 2026-11-09T14:30:00Z | 6040.4818 | 173.065000 | 125396.00 | 2613.49 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/NVDA/4 | 5999 | 2026-11-09T14:30:00Z | 6303.1115 | 173.065000 | 130848.00 | 2727.12 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-09T14:30:00Z | 3775.3011 | 173.065000 | 78372.50 | 1633.43 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-09T14:30:00Z | 3939.4447 | 173.065000 | 81780.00 | 1704.45 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/NVDA/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6201 |
| C static LTV cap | kamino-xstocks/NVDA/4 | 5999 | 2026-11-09T01:00:00Z | 0.0000 | 181.740000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6470 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6201 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-09T01:00:00Z | 3751.4031 | 181.740000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-NVDA-b3 | 5749 | 2026-11-09T01:15:00Z | 1076.1364 | 178.800000 | 9620.66 | 0.00 | liquidated | 0.00 | 5682 |
| D facility | kamino-xstocks-NVDA-b4 | 5999 | 2026-11-08T17:30:00Z | 1075.0274 | 186.590000 | 10029.46 | 0.00 | liquidated | 0.00 | 5929 |
| D facility | aave-v4-base-equities-hub-NVDA-b3 | 5749 | 2026-11-09T01:15:00Z | 672.5852 | 178.800000 | 6012.91 | 0.00 | liquidated | 0.00 | 5682 |
| D facility | aave-v4-base-equities-hub-NVDA-b4 | 5999 | 2026-11-08T17:30:00Z | 671.8921 | 186.590000 | 6268.41 | 0.00 | liquidated | 0.00 | 5929 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/NVDA/3 | 5749 | 2026-11-09T01:15:00Z | 0.0000 | 178.800000 | 0.00 | 0.00 | unresolved | 12190000.00 | 6201 |
| E 24/7 continuous | kamino-xstocks/NVDA/4 | 5999 | 2026-11-08T17:30:00Z | 0.0000 | 186.590000 | 0.00 | 0.00 | unresolved | 20160000.00 | 6470 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-09T01:15:00Z | 3654.2086 | 178.800000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-08T17:30:00Z | 3653.8935 | 186.590000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### COIN 2026-11-13

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-11-16T01:00:00Z | 0.0000 | 120.310000 | 0.00 | 0.00 | unresolved | 9315000.00 | 6151 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-11-16T01:00:00Z | 0.0000 | 120.310000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6419 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-11-16T01:00:00Z | 0.0000 | 120.310000 | 0.00 | 0.00 | unresolved | 3881250.00 | 6151 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-16T01:00:00Z | 0.0000 | 120.310000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6419 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-11-16T01:00:00Z | 1710.6348 | 120.310000 | 24686.63 | 185.22 | liquidated | 0.00 | 5546 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-11-16T01:00:00Z | 0.0000 | 120.310000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6419 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-11-16T01:00:00Z | 712.7645 | 120.310000 | 10286.09 | 77.17 | liquidated | 0.00 | 5546 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-16T01:00:00Z | 1027.5607 | 120.310000 | 14829.00 | 111.26 | liquidated | 0.00 | 5546 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/3 | 5749 | 2026-11-16T14:30:00Z | 6571.5111 | 119.310000 | 94047.00 | 705.64 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-11-16T14:30:00Z | 6857.2290 | 119.310000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-11-16T14:30:00Z | 2738.1296 | 119.310000 | 39186.25 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-16T14:30:00Z | 2857.1787 | 119.310000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | 2026-11-16T01:00:00Z | 0.0000 | 120.310000 | 0.00 | 0.00 | unresolved | 9315000.00 | 6151 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-11-16T01:00:00Z | 0.0000 | 120.310000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6419 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-11-16T01:00:00Z | 0.0000 | 120.310000 | 0.00 | 0.00 | unresolved | 3881250.00 | 6151 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-16T01:00:00Z | 0.0000 | 120.310000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6419 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b2 | 5499 | 2026-11-14T22:15:00Z | 1212.3417 | 116.700000 | 7074.01 | 0.00 | liquidated | 0.00 | 5379 |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-11-14T14:15:00Z | 1205.9181 | 122.060000 | 7359.71 | 0.00 | liquidated | 0.00 | 5626 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-11-13T21:15:00Z | 1223.3552 | 127.210000 | 7781.15 | 0.00 | liquidated | 0.00 | 5864 |
| D facility | aave-v4-base-equities-hub-COIN-b2 | 5499 | 2026-11-14T22:15:00Z | 505.1423 | 116.700000 | 2947.50 | 0.00 | liquidated | 0.00 | 5379 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-11-14T14:15:00Z | 502.4658 | 122.060000 | 3066.54 | 0.00 | liquidated | 0.00 | 5626 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-11-13T21:15:00Z | 509.7313 | 127.210000 | 3242.14 | 0.00 | liquidated | 0.00 | 5864 |
| D facility | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/2 | 5499 | 2026-11-14T22:15:00Z | 0.0000 | 116.710000 | 0.00 | 0.00 | healthy | 0.00 | 5884 |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-11-14T14:15:00Z | 0.0000 | 122.070000 | 0.00 | 0.00 | unresolved | 33292500.00 | 6151 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-11-13T21:15:00Z | 0.0000 | 127.140000 | 0.00 | 0.00 | unresolved | 46980000.00 | 6419 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/2 | 5499 | 2026-11-14T22:15:00Z | 0.0000 | 116.710000 | 0.00 | 0.00 | healthy | 0.00 | 5884 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-11-14T14:15:00Z | 0.0000 | 122.070000 | 0.00 | 0.00 | unresolved | 13871875.00 | 6151 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-13T21:15:00Z | 0.0000 | 127.140000 | 0.00 | 0.00 | unresolved | 19575000.00 | 6419 |
| E 24/7 continuous | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-11-13

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/2 | 5499 | 2026-11-16T01:00:00Z | 6143.3697 | 101.730000 | 74965.00 | 32623.17 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-11-16T01:00:00Z | 6422.6137 | 101.730000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-11-16T01:00:00Z | 6701.8578 | 101.730000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/2 | 5499 | 2026-11-16T01:00:00Z | 2457.3478 | 101.730000 | 29986.00 | 424.97 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-16T01:00:00Z | 2569.0455 | 101.730000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-16T01:00:00Z | 2680.7431 | 101.730000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/2 | 5499 | 2026-11-16T01:00:00Z | 1451.4067 | 101.730000 | 17710.91 | 251.00 | liquidated | 0.00 | 5393 |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-11-16T01:00:00Z | 2195.9880 | 101.730000 | 26796.73 | 379.77 | liquidated | 0.00 | 5393 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-11-16T01:00:00Z | 2940.5694 | 101.730000 | 35882.55 | 15615.32 | liquidated | 0.00 | 5393 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/2 | 5499 | 2026-11-16T01:00:00Z | 580.5626 | 101.730000 | 7084.36 | 100.40 | liquidated | 0.00 | 5393 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-16T01:00:00Z | 878.3952 | 101.730000 | 10718.69 | 151.91 | liquidated | 0.00 | 5393 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-16T01:00:00Z | 1176.2277 | 101.730000 | 14353.02 | 203.41 | liquidated | 0.00 | 5393 |
| A-partial restore-to-target | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-11-16T14:30:00Z | 6298.4768 | 103.735000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-11-16T14:30:00Z | 6572.3237 | 103.735000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-16T14:30:00Z | 2519.3907 | 103.735000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-16T14:30:00Z | 2628.9294 | 103.735000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/2 | 5499 | 2026-11-16T01:00:00Z | 6143.3697 | 101.730000 | 74965.00 | 32623.17 | liquidated | 0.00 | 0 |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | 2026-11-16T01:00:00Z | 6422.6137 | 101.730000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-11-16T01:00:00Z | 6701.8578 | 101.730000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/2 | 5499 | 2026-11-16T01:00:00Z | 2457.3478 | 101.730000 | 29986.00 | 424.97 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-16T01:00:00Z | 2569.0455 | 101.730000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-16T01:00:00Z | 2680.7431 | 101.730000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b1 | 5249 | 2026-11-14T22:15:00Z | 1227.9883 | 96.888000 | 5948.86 | 0.00 | liquidated | 0.00 | 5136 |
| D facility | kamino-xstocks-MSTR-b2 | 5499 | 2026-11-14T16:15:00Z | 1130.1671 | 102.240000 | 5777.41 | 0.00 | liquidated | 0.00 | 5420 |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-11-14T03:45:00Z | 1156.2972 | 106.680000 | 6167.68 | 0.00 | liquidated | 0.00 | 5656 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-11-13T21:15:00Z | 1221.7693 | 110.780000 | 6767.38 | 0.00 | liquidated | 0.00 | 5873 |
| D facility | aave-v4-base-equities-hub-MSTR-b1 | 5249 | 2026-11-14T22:15:00Z | 491.1953 | 96.888000 | 2379.54 | 0.00 | liquidated | 0.00 | 5136 |
| D facility | aave-v4-base-equities-hub-MSTR-b2 | 5499 | 2026-11-14T16:15:00Z | 452.0668 | 102.240000 | 2310.96 | 0.00 | liquidated | 0.00 | 5420 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-11-14T03:45:00Z | 462.5188 | 106.680000 | 2467.07 | 0.00 | liquidated | 0.00 | 5656 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-11-13T21:15:00Z | 488.7077 | 110.780000 | 2706.95 | 0.00 | liquidated | 0.00 | 5873 |
| D facility | 2 untouched (LTV 4999-4999 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/1 | 5249 | 2026-11-14T22:15:00Z | 6157.1866 | 96.888000 | 71557.50 | 31140.30 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/2 | 5499 | 2026-11-14T16:15:00Z | 6109.7370 | 102.290000 | 74965.00 | 32623.17 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-11-14T03:45:00Z | 6124.0275 | 106.690000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-11-13T21:15:00Z | 6164.9335 | 110.590000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/1 | 5249 | 2026-11-14T22:15:00Z | 2462.8746 | 96.888000 | 28623.00 | 405.65 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/2 | 5499 | 2026-11-14T16:15:00Z | 2443.8948 | 102.290000 | 29986.00 | 424.97 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-14T03:45:00Z | 2449.6110 | 106.690000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-13T21:15:00Z | 2465.9734 | 110.590000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 2 untouched (LTV 4999-4999 bp) | - | - | - | - | - | - | healthy | - | - |

#### NVDA 2026-11-13

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/NVDA/3 | 5749 | 2026-11-16T12:30:00Z | 0.0000 | 155.640000 | 0.00 | 0.00 | healthy | 0.00 | 5888 |
| A frozen feed | kamino-xstocks/NVDA/4 | 5999 | 2026-11-16T01:15:00Z | 0.0000 | 162.510000 | 0.00 | 0.00 | unresolved | 12720000.00 | 6144 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-16T12:30:00Z | 4197.9728 | 155.640000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-16T01:15:00Z | 4195.3110 | 162.510000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/NVDA/3 | 5749 | 2026-11-16T12:30:00Z | 1537.1373 | 155.640000 | 28697.01 | 598.10 | liquidated | 0.00 | 5383 |
| A-partial restore-to-target | kamino-xstocks/NVDA/4 | 5999 | 2026-11-16T01:15:00Z | 1525.7812 | 162.510000 | 29742.34 | 619.88 | liquidated | 0.00 | 5620 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-16T12:30:00Z | 960.7108 | 155.640000 | 17935.63 | 373.81 | liquidated | 0.00 | 5383 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-16T01:15:00Z | 953.6132 | 162.510000 | 18588.96 | 387.42 | liquidated | 0.00 | 5620 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/NVDA/4 | 5999 | 2026-11-16T14:30:00Z | 6860.0320 | 159.015000 | 130848.00 | 2727.12 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-16T14:30:00Z | 4287.5200 | 159.015000 | 81780.00 | 1704.45 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/NVDA/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6144 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6144 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-NVDA-b3 | 5749 | 2026-11-16T12:30:00Z | 1271.1766 | 155.610000 | 9890.38 | 0.00 | liquidated | 0.00 | 5382 |
| D facility | kamino-xstocks-NVDA-b4 | 5999 | 2026-11-13T21:15:00Z | 1289.0077 | 162.180000 | 10452.56 | 0.00 | liquidated | 0.00 | 5609 |
| D facility | aave-v4-base-equities-hub-NVDA-b3 | 5749 | 2026-11-16T12:30:00Z | 794.4854 | 155.610000 | 6181.49 | 0.00 | liquidated | 0.00 | 5382 |
| D facility | aave-v4-base-equities-hub-NVDA-b4 | 5999 | 2026-11-13T21:15:00Z | 805.6298 | 162.180000 | 6532.85 | 0.00 | liquidated | 0.00 | 5609 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/NVDA/3 | 5749 | 2026-11-16T12:30:00Z | 0.0000 | 155.640000 | 0.00 | 0.00 | healthy | 0.00 | 5888 |
| E 24/7 continuous | kamino-xstocks/NVDA/4 | 5999 | 2026-11-13T21:00:00Z | 0.0000 | 162.820000 | 0.00 | 0.00 | unresolved | 62880000.00 | 6144 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-16T12:30:00Z | 4197.9728 | 155.640000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-13T21:00:00Z | 4187.3234 | 162.820000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### COIN 2026-11-20

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-11-21T04:15:00Z | 1523.9709 | 97.429000 | 7423.94 | 0.00 | liquidated | 0.00 | 4891 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-11-20T21:15:00Z | 1615.8831 | 101.140000 | 8171.52 | 0.00 | liquidated | 0.00 | 5077 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-11-21T04:15:00Z | 634.9878 | 97.429000 | 3093.31 | 0.00 | liquidated | 0.00 | 4891 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-11-20T21:15:00Z | 673.2846 | 101.140000 | 3404.80 | 0.00 | liquidated | 0.00 | 5077 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-11-21T04:15:00Z | 0.0000 | 97.280000 | 0.00 | 0.00 | healthy | 0.00 | 5351 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-11-20T21:15:00Z | 0.0000 | 101.100000 | 0.00 | 0.00 | healthy | 0.00 | 5584 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-11-21T04:15:00Z | 0.0000 | 97.280000 | 0.00 | 0.00 | healthy | 0.00 | 5351 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-20T21:15:00Z | 0.0000 | 101.100000 | 0.00 | 0.00 | healthy | 0.00 | 5584 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### MSTR 2026-11-20

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-11-21T04:15:00Z | 1722.2738 | 74.114000 | 6382.23 | 0.00 | liquidated | 0.00 | 4474 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-11-21T03:45:00Z | 2254.7364 | 75.270000 | 8485.70 | 0.00 | liquidated | 0.00 | 4543 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-11-21T04:15:00Z | 688.9095 | 74.114000 | 2552.89 | 0.00 | liquidated | 0.00 | 4474 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-11-21T03:45:00Z | 901.8945 | 75.270000 | 3394.28 | 0.00 | liquidated | 0.00 | 4543 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-11-21T04:15:00Z | 8816.3718 | 74.109000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-11-21T03:30:00Z | 8765.4924 | 77.780000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-21T04:15:00Z | 3526.5487 | 74.109000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-21T03:30:00Z | 3506.1969 | 77.780000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight META 2025-10-29

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/META/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6178 |
| A frozen feed | kamino-xstocks/META/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6459 |
| A frozen feed | kamino-xstocks/META/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6739 |
| A frozen feed | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/META/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6178 |
| A-partial restore-to-target | kamino-xstocks/META/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6459 |
| A-partial restore-to-target | kamino-xstocks/META/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6739 |
| A-partial restore-to-target | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/META/2 | 5499 | 2025-10-30T13:30:00Z | 747.1747 | 669.150000 | 59972.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/META/3 | 5749 | 2025-10-30T13:30:00Z | 781.1372 | 669.150000 | 62698.00 | 940.85 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/META/4 | 5999 | 2025-10-30T13:30:00Z | 815.0997 | 669.150000 | 65424.00 | 981.76 | liquidated | 0.00 | 0 |
| B blocked until open | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/META/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6178 |
| C static LTV cap | kamino-xstocks/META/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6459 |
| C static LTV cap | kamino-xstocks/META/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6739 |
| C static LTV cap | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | n/a (no perp-reconstructed reference path to build the facility scenario) | - | - | - | - | - | - | - | - | - |
| E 24/7 continuous | n/a (no perp-reconstructed reference) | - | - | - | - | - | - | - | - | - |

#### Weeknight MSTR 2025-11-06

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6125 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6391 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6125 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6391 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6125 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6391 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6125 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6391 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2025-11-07T14:30:00Z | 2934.3954 | 222.660000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2025-11-07T14:30:00Z | 3061.9779 | 222.660000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2025-11-07T14:30:00Z | 1173.7581 | 222.660000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2025-11-07T14:30:00Z | 1224.7911 | 222.660000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6125 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6391 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6125 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6391 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | n/a (no perp-reconstructed reference path to build the facility scenario) | - | - | - | - | - | - | - | - | - |
| E 24/7 continuous | n/a (no perp-reconstructed reference) | - | - | - | - | - | - | - | - | - |

#### Weeknight COIN 2026-02-04

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6043 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-02-05T01:00:00Z | 0.0000 | 167.550000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6306 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6043 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-05T01:00:00Z | 0.0000 | 167.550000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6306 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6043 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-02-05T01:00:00Z | 1160.7305 | 167.550000 | 23328.06 | 175.03 | liquidated | 0.00 | 5744 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6043 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-05T01:00:00Z | 483.6377 | 167.550000 | 9720.02 | 72.93 | liquidated | 0.00 | 5744 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/3 | 5749 | 2026-02-05T14:30:00Z | 4887.1595 | 160.430000 | 94047.00 | 705.64 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-02-05T14:30:00Z | 5099.6447 | 160.430000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-02-05T14:30:00Z | 2036.3164 | 160.430000 | 39186.25 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-05T14:30:00Z | 2124.8519 | 160.430000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6043 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-02-05T01:00:00Z | 0.0000 | 167.550000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6306 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6043 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-05T01:00:00Z | 0.0000 | 167.550000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6306 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6043 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-02-05T04:00:00Z | 1182.9369 | 164.110000 | 9706.58 | 0.00 | liquidated | 0.00 | 5626 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6043 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-02-05T04:00:00Z | 492.8903 | 164.110000 | 4044.41 | 0.00 | liquidated | 0.00 | 5626 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6043 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-02-05T00:00:00Z | 0.0000 | 167.550000 | 0.00 | 0.00 | unresolved | 10440000.00 | 6306 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6043 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-02-05T00:00:00Z | 0.0000 | 167.550000 | 0.00 | 0.00 | unresolved | 4350000.00 | 6306 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-02-04

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-02-05T04:00:00Z | 5286.6129 | 123.590000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-02-05T01:00:00Z | 5341.4290 | 127.640000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-05T04:00:00Z | 2114.6451 | 123.590000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-05T01:00:00Z | 2136.5716 | 127.640000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-02-05T04:00:00Z | 1187.3577 | 123.590000 | 17602.23 | 249.46 | liquidated | 0.00 | 5652 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-02-05T01:00:00Z | 1333.5202 | 127.640000 | 20416.87 | 289.35 | liquidated | 0.00 | 5838 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-05T04:00:00Z | 474.9431 | 123.590000 | 7040.89 | 99.78 | liquidated | 0.00 | 5652 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-05T01:00:00Z | 533.4080 | 127.640000 | 8166.74 | 115.74 | liquidated | 0.00 | 5838 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-02-05T14:30:00Z | 5433.4511 | 120.250000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-02-05T14:30:00Z | 5669.6881 | 120.250000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-05T14:30:00Z | 2173.3804 | 120.250000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-05T14:30:00Z | 2267.8752 | 120.250000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6172 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-02-05T01:00:00Z | 5341.4290 | 127.640000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6172 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-05T01:00:00Z | 2136.5716 | 127.640000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-02-05T04:00:00Z | 978.7754 | 123.600000 | 6048.83 | 0.00 | liquidated | 0.00 | 5653 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-02-05T04:00:00Z | 1484.4388 | 123.600000 | 9173.83 | 0.00 | liquidated | 0.00 | 5653 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-02-05T04:00:00Z | 391.5101 | 123.600000 | 2419.53 | 0.00 | liquidated | 0.00 | 5653 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-02-05T04:00:00Z | 593.7755 | 123.600000 | 3669.53 | 0.00 | liquidated | 0.00 | 5653 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-02-05T04:00:00Z | 5286.6129 | 123.590000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-02-05T00:00:00Z | 5341.4290 | 127.640000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-02-05T04:00:00Z | 2114.6451 | 123.590000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-05T00:00:00Z | 2136.5716 | 127.640000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight META 2026-02-05

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/META/4 | 5999 | 2026-02-06T01:00:00Z | 0.0000 | 650.900000 | 0.00 | 0.00 | unresolved | 6480000.00 | 6042 |
| A frozen feed | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/META/4 | 5999 | 2026-02-06T01:00:00Z | 245.2052 | 650.900000 | 19144.62 | 287.28 | liquidated | 0.00 | 5379 |
| A-partial restore-to-target | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/META/4 | 5999 | 2026-02-06T14:30:00Z | 819.5825 | 665.490000 | 65424.00 | 981.76 | liquidated | 0.00 | 0 |
| B blocked until open | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/META/4 | 5999 | 2026-02-06T01:00:00Z | 0.0000 | 650.900000 | 0.00 | 0.00 | unresolved | 6480000.00 | 6042 |
| C static LTV cap | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-META-b4 | 5999 | 2026-02-06T04:00:00Z | 185.2074 | 657.000000 | 6084.06 | 0.00 | liquidated | 0.00 | 5429 |
| D facility | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/META/4 | 5999 | 2026-02-06T00:00:00Z | 0.0000 | 650.900000 | 0.00 | 0.00 | unresolved | 6960000.00 | 6042 |
| E 24/7 continuous | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-02-05

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-02-06T01:00:00Z | 6488.1994 | 105.080000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-06T01:00:00Z | 2595.2797 | 105.080000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-02-06T01:00:00Z | 1724.7967 | 105.080000 | 21740.06 | 308.11 | liquidated | 0.00 | 5027 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-06T01:00:00Z | 689.9187 | 105.080000 | 8696.02 | 123.24 | liquidated | 0.00 | 5027 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-02-06T01:00:00Z | 6488.1994 | 105.080000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-06T01:00:00Z | 2595.2797 | 105.080000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-02-06T00:00:00Z | 6488.1994 | 105.080000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-02-06T00:00:00Z | 2595.2797 | 105.080000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-03-02

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6011 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-03-03T01:00:00Z | 0.0000 | 184.750000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6272 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6011 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-03-03T01:00:00Z | 0.0000 | 184.750000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6272 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6011 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-03-03T01:00:00Z | 1012.6153 | 184.750000 | 22440.46 | 168.37 | liquidated | 0.00 | 5734 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6011 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-03-03T01:00:00Z | 421.9230 | 184.750000 | 9350.19 | 70.15 | liquidated | 0.00 | 5734 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/3 | 5749 | 2026-03-03T14:30:00Z | 4425.1439 | 177.180000 | 94047.00 | 705.64 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-03-03T14:30:00Z | 4617.5414 | 177.180000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-03-03T14:30:00Z | 1843.8099 | 177.180000 | 39186.25 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-03-03T14:30:00Z | 1923.9756 | 177.180000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6011 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-03-03T01:00:00Z | 0.0000 | 184.750000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6272 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6011 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-03-03T01:00:00Z | 0.0000 | 184.750000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6272 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6011 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-03-03T04:00:00Z | 999.0757 | 181.700000 | 9076.60 | 0.00 | liquidated | 0.00 | 5640 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6011 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-03-03T04:00:00Z | 416.2815 | 181.700000 | 3781.91 | 0.00 | liquidated | 0.00 | 5640 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6011 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-03-03T00:00:00Z | 0.0000 | 184.750000 | 0.00 | 0.00 | unresolved | 10440000.00 | 6272 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6011 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-03-03T00:00:00Z | 0.0000 | 184.750000 | 0.00 | 0.00 | unresolved | 4350000.00 | 6272 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-03-02

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-03-03T01:00:00Z | 4964.5379 | 137.330000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-03-03T01:00:00Z | 1985.8151 | 137.330000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-03-03T01:00:00Z | 1131.3369 | 137.330000 | 18636.32 | 264.12 | liquidated | 0.00 | 5664 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-03-03T01:00:00Z | 452.5347 | 137.330000 | 7454.52 | 105.64 | liquidated | 0.00 | 5664 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-03-03T14:30:00Z | 5113.2860 | 133.335000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-03-03T14:30:00Z | 2045.3144 | 133.335000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-03-03T01:00:00Z | 4964.5379 | 137.330000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-03-03T01:00:00Z | 1985.8151 | 137.330000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-03-03T04:00:00Z | 1045.1770 | 135.940000 | 7104.06 | 0.00 | liquidated | 0.00 | 5607 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-03-03T04:00:00Z | 418.0708 | 135.940000 | 2841.62 | 0.00 | liquidated | 0.00 | 5607 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-03-03T00:00:00Z | 4964.5379 | 137.330000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-03-03T00:00:00Z | 1985.8151 | 137.330000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight NVDA 2026-03-02

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/NVDA/4 | 5999 | 2026-03-03T01:00:00Z | 0.0000 | 181.960000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6134 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-03-03T01:00:00Z | 3746.8674 | 181.960000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/NVDA/4 | 5999 | 2026-03-03T01:00:00Z | 1373.8509 | 181.960000 | 29985.98 | 624.96 | liquidated | 0.00 | 5606 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-03-03T01:00:00Z | 858.6568 | 181.960000 | 18741.24 | 390.60 | liquidated | 0.00 | 5606 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/NVDA/4 | 5999 | 2026-03-03T14:30:00Z | 6111.5356 | 178.490000 | 130848.00 | 2727.12 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-03-03T14:30:00Z | 3819.7097 | 178.490000 | 81780.00 | 1704.45 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/NVDA/4 | 5999 | 2026-03-03T01:00:00Z | 0.0000 | 181.960000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6134 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-03-03T01:00:00Z | 3746.8674 | 181.960000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-NVDA-b4 | 5999 | 2026-03-03T04:00:00Z | 1253.5559 | 180.320000 | 11302.06 | 0.00 | liquidated | 0.00 | 5556 |
| D facility | aave-v4-base-equities-hub-NVDA-b4 | 5999 | 2026-03-03T04:00:00Z | 783.4724 | 180.320000 | 7063.78 | 0.00 | liquidated | 0.00 | 5556 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/NVDA/4 | 5999 | 2026-03-03T00:00:00Z | 0.0000 | 181.960000 | 0.00 | 0.00 | unresolved | 13920000.00 | 6134 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-03-03T00:00:00Z | 3746.8674 | 181.960000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight TSLA 2026-03-02

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/TSLA/4 | 5999 | 2026-03-03T01:00:00Z | 0.0000 | 402.940000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6124 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-03-03T01:00:00Z | 1692.0136 | 402.940000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/TSLA/4 | 5999 | 2026-03-03T01:00:00Z | 911.6747 | 402.940000 | 44063.92 | 4849.02 | liquidated | 0.00 | 5609 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-03-03T01:00:00Z | 379.8644 | 402.940000 | 18359.96 | 459.18 | liquidated | 0.00 | 5609 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/TSLA/4 | 5999 | 2026-03-03T14:30:00Z | 4141.5171 | 395.090000 | 196272.00 | 4908.81 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-03-03T14:30:00Z | 1725.6321 | 395.090000 | 81780.00 | 2045.34 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/TSLA/4 | 5999 | 2026-03-03T01:00:00Z | 0.0000 | 402.940000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6124 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-03-03T01:00:00Z | 1692.0136 | 402.940000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-TSLA-b4 | 5999 | 2026-03-03T04:00:00Z | 818.5863 | 399.970000 | 16370.49 | 0.00 | liquidated | 0.00 | 5567 |
| D facility | aave-v4-base-equities-hub-TSLA-b4 | 5999 | 2026-03-03T04:00:00Z | 341.0776 | 399.970000 | 6821.04 | 0.00 | liquidated | 0.00 | 5567 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/TSLA/4 | 5999 | 2026-03-03T00:00:00Z | 0.0000 | 402.940000 | 0.00 | 0.00 | unresolved | 20880000.00 | 6124 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-03-03T00:00:00Z | 1692.0136 | 402.940000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight META 2026-04-29

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/META/2 | 5499 | 2026-04-30T12:00:00Z | 0.0000 | 606.940000 | 0.00 | 0.00 | healthy | 0.00 | 5942 |
| A frozen feed | kamino-xstocks/META/3 | 5749 | 2026-04-30T00:00:00Z | 0.0000 | 623.040000 | 0.00 | 0.00 | unresolved | 6210000.00 | 6212 |
| A frozen feed | kamino-xstocks/META/4 | 5999 | 2026-04-30T00:00:00Z | 0.0000 | 623.040000 | 0.00 | 0.00 | unresolved | 6480000.00 | 6482 |
| A frozen feed | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/META/2 | 5499 | 2026-04-30T12:00:00Z | 204.1149 | 606.940000 | 14860.15 | 222.99 | liquidated | 0.00 | 5390 |
| A-partial restore-to-target | kamino-xstocks/META/3 | 5749 | 2026-04-30T00:00:00Z | 244.6157 | 623.040000 | 18281.13 | 274.32 | liquidated | 0.00 | 5533 |
| A-partial restore-to-target | kamino-xstocks/META/4 | 5999 | 2026-04-30T00:00:00Z | 341.8759 | 623.040000 | 25549.79 | 383.40 | liquidated | 0.00 | 5533 |
| A-partial restore-to-target | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/META/3 | 5749 | 2026-04-30T13:30:00Z | 843.9869 | 619.320000 | 62698.00 | 940.85 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/META/4 | 5999 | 2026-04-30T13:30:00Z | 880.6820 | 619.320000 | 65424.00 | 981.76 | liquidated | 0.00 | 0 |
| B blocked until open | 3 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/META/3 | 5749 | 2026-04-30T00:00:00Z | 0.0000 | 623.040000 | 0.00 | 0.00 | unresolved | 6210000.00 | 6212 |
| C static LTV cap | kamino-xstocks/META/4 | 5999 | 2026-04-30T00:00:00Z | 0.0000 | 623.040000 | 0.00 | 0.00 | unresolved | 6480000.00 | 6482 |
| C static LTV cap | 3 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-META-b2 | 5499 | 2026-04-30T12:00:00Z | 336.8399 | 606.940000 | 10222.08 | 0.00 | liquidated | 0.00 | 4621 |
| D facility | kamino-xstocks-META-b3 | 5749 | 2026-04-30T00:00:00Z | 203.9439 | 622.330000 | 6346.02 | 0.00 | liquidated | 0.00 | 5526 |
| D facility | kamino-xstocks-META-b4 | 5999 | 2026-04-30T00:00:00Z | 284.2871 | 622.330000 | 8846.02 | 0.00 | liquidated | 0.00 | 5526 |
| D facility | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/META/2 | 5499 | 2026-04-30T12:00:00Z | 0.0000 | 606.940000 | 0.00 | 0.00 | healthy | 0.00 | 5942 |
| E 24/7 continuous | kamino-xstocks/META/3 | 5749 | 2026-04-30T00:00:00Z | 0.0000 | 623.040000 | 0.00 | 0.00 | unresolved | 6210000.00 | 6212 |
| E 24/7 continuous | kamino-xstocks/META/4 | 5999 | 2026-04-30T00:00:00Z | 0.0000 | 623.040000 | 0.00 | 0.00 | unresolved | 6480000.00 | 6482 |
| E 24/7 continuous | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-05-05

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-05-06T00:00:00Z | 3656.6627 | 178.680000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-05-06T00:00:00Z | 3815.6480 | 178.680000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-05-06T00:00:00Z | 1462.6650 | 178.680000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-06T00:00:00Z | 1526.2592 | 178.680000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-05-06T00:00:00Z | 834.0975 | 178.680000 | 17877.04 | 253.36 | liquidated | 0.00 | 5324 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-05-06T00:00:00Z | 1258.0188 | 178.680000 | 26962.85 | 382.13 | liquidated | 0.00 | 5324 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-05-06T00:00:00Z | 333.6390 | 178.680000 | 7150.81 | 101.34 | liquidated | 0.00 | 5324 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-06T00:00:00Z | 503.2075 | 178.680000 | 10785.14 | 152.85 | liquidated | 0.00 | 5324 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-05-06T13:30:00Z | 3693.9831 | 184.565000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-06T13:30:00Z | 1477.5932 | 184.565000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | 2026-05-06T00:00:00Z | 3656.6627 | 178.680000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-05-06T00:00:00Z | 3815.6480 | 178.680000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-05-06T00:00:00Z | 1462.6650 | 178.680000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-06T00:00:00Z | 1526.2592 | 178.680000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-05-06T00:00:00Z | 680.5862 | 178.850000 | 6086.14 | 0.00 | liquidated | 0.00 | 5329 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-05-05T21:00:00Z | 764.4024 | 184.700000 | 7059.25 | 0.00 | liquidated | 0.00 | 5504 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-05-06T00:00:00Z | 272.2344 | 178.850000 | 2434.45 | 0.00 | liquidated | 0.00 | 5329 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-05-05T21:00:00Z | 305.7609 | 184.700000 | 2823.70 | 0.00 | liquidated | 0.00 | 5504 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-05-06T00:00:00Z | 3656.6627 | 178.680000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-05-05T21:00:00Z | 3689.6850 | 184.780000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-05-06T00:00:00Z | 1462.6650 | 178.680000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-05-05T21:00:00Z | 1475.8740 | 184.780000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-05-07

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-05-08T00:00:00Z | 0.0000 | 184.100000 | 0.00 | 0.00 | healthy | 0.00 | 5963 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-05-08T00:00:00Z | 0.0000 | 184.100000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6223 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-05-08T00:00:00Z | 0.0000 | 184.100000 | 0.00 | 0.00 | healthy | 0.00 | 5963 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-08T00:00:00Z | 0.0000 | 184.100000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6223 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-05-08T00:00:00Z | 992.4731 | 184.100000 | 21916.71 | 164.44 | liquidated | 0.00 | 5442 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-05-08T00:00:00Z | 0.0000 | 184.100000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6223 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-05-08T00:00:00Z | 413.5304 | 184.100000 | 9131.96 | 68.51 | liquidated | 0.00 | 5442 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-08T00:00:00Z | 619.2509 | 184.100000 | 13674.87 | 102.60 | liquidated | 0.00 | 5442 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-05-08T13:30:00Z | 4397.5167 | 186.045000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-08T13:30:00Z | 1832.2986 | 186.045000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | 2026-05-08T00:00:00Z | 0.0000 | 184.100000 | 0.00 | 0.00 | healthy | 0.00 | 5963 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-05-08T00:00:00Z | 0.0000 | 184.100000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6223 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-05-08T00:00:00Z | 0.0000 | 184.100000 | 0.00 | 0.00 | healthy | 0.00 | 5963 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-08T00:00:00Z | 0.0000 | 184.100000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6223 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-05-07T22:00:00Z | 887.0965 | 182.770000 | 8106.73 | 0.00 | liquidated | 0.00 | 5403 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-05-07T21:00:00Z | 1155.1252 | 185.450000 | 10710.89 | 0.00 | liquidated | 0.00 | 5482 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-05-07T22:00:00Z | 369.6235 | 182.770000 | 3377.80 | 0.00 | liquidated | 0.00 | 5403 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-05-07T21:00:00Z | 481.3021 | 185.450000 | 4462.87 | 0.00 | liquidated | 0.00 | 5482 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-05-07T22:00:00Z | 0.0000 | 182.870000 | 0.00 | 0.00 | healthy | 0.00 | 5963 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-05-07T20:00:00Z | 0.0000 | 192.900000 | 0.00 | 0.00 | unresolved | 12600000.00 | 6223 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-05-07T22:00:00Z | 0.0000 | 182.870000 | 0.00 | 0.00 | healthy | 0.00 | 5963 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-05-07T20:00:00Z | 0.0000 | 192.900000 | 0.00 | 0.00 | unresolved | 5250000.00 | 6223 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-06-03

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-06-04T00:00:00Z | 0.0000 | 161.470000 | 0.00 | 0.00 | healthy | 0.00 | 5964 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-04T00:00:00Z | 0.0000 | 161.470000 | 0.00 | 0.00 | healthy | 0.00 | 5964 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-06-04T00:00:00Z | 1258.6318 | 161.470000 | 24377.73 | 182.90 | liquidated | 0.00 | 5408 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-04T00:00:00Z | 524.4299 | 161.470000 | 10157.39 | 76.21 | liquidated | 0.00 | 5408 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-06-04T00:00:00Z | 0.0000 | 161.470000 | 0.00 | 0.00 | healthy | 0.00 | 5964 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-04T00:00:00Z | 0.0000 | 161.470000 | 0.00 | 0.00 | healthy | 0.00 | 5964 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-06-03T21:00:00Z | 976.7364 | 162.370000 | 7929.63 | 0.00 | liquidated | 0.00 | 5439 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-06-03T21:00:00Z | 406.9735 | 162.370000 | 3304.01 | 0.00 | liquidated | 0.00 | 5439 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-06-03T21:00:00Z | 0.0000 | 162.460000 | 0.00 | 0.00 | healthy | 0.00 | 5964 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-03T21:00:00Z | 0.0000 | 162.460000 | 0.00 | 0.00 | healthy | 0.00 | 5964 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-06-03

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-06-04T02:00:00Z | 5388.6391 | 121.250000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-06-04T00:00:00Z | 5493.7953 | 124.100000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-04T02:00:00Z | 2155.4556 | 121.250000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-04T00:00:00Z | 2197.5181 | 124.100000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-06-04T02:00:00Z | 1199.7846 | 121.250000 | 17449.69 | 247.30 | liquidated | 0.00 | 5261 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-06-04T00:00:00Z | 1480.1748 | 124.100000 | 22033.71 | 312.27 | liquidated | 0.00 | 5385 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-04T02:00:00Z | 479.9138 | 121.250000 | 6979.87 | 98.92 | liquidated | 0.00 | 5261 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-04T00:00:00Z | 592.0699 | 124.100000 | 8813.48 | 124.90 | liquidated | 0.00 | 5385 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-06-04T00:00:00Z | 5493.7953 | 124.100000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-04T00:00:00Z | 2197.5181 | 124.100000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-06-04T02:00:00Z | 1010.5393 | 121.040000 | 6115.78 | 0.00 | liquidated | 0.00 | 5252 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-06-03T21:00:00Z | 1083.6348 | 125.530000 | 6801.43 | 0.00 | liquidated | 0.00 | 5447 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-06-04T02:00:00Z | 404.2157 | 121.040000 | 2446.31 | 0.00 | liquidated | 0.00 | 5252 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-06-03T21:00:00Z | 433.4539 | 125.530000 | 2720.57 | 0.00 | liquidated | 0.00 | 5447 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-06-04T02:00:00Z | 5388.6391 | 121.250000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-06-03T21:00:00Z | 5431.2116 | 125.530000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-04T02:00:00Z | 2155.4556 | 121.250000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-03T21:00:00Z | 2172.4846 | 125.530000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-06-22

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-06-23T09:00:00Z | 0.0000 | 157.780000 | 0.00 | 0.00 | unresolved | 3105000.00 | 6037 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-06-23T00:00:00Z | 0.0000 | 164.030000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6300 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-06-23T09:00:00Z | 0.0000 | 157.780000 | 0.00 | 0.00 | unresolved | 1293750.00 | 6037 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-23T00:00:00Z | 0.0000 | 164.030000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6300 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-06-23T09:00:00Z | 1118.9095 | 157.780000 | 21176.28 | 158.88 | liquidated | 0.00 | 5528 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-06-23T00:00:00Z | 1168.1843 | 164.030000 | 22984.62 | 172.45 | liquidated | 0.00 | 5747 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-06-23T09:00:00Z | 466.2123 | 157.780000 | 8823.45 | 66.20 | liquidated | 0.00 | 5528 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-23T00:00:00Z | 486.7434 | 164.030000 | 9576.92 | 71.85 | liquidated | 0.00 | 5747 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/3 | 5749 | 2026-06-23T13:30:00Z | 4994.5661 | 156.980000 | 94047.00 | 705.64 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-06-23T13:30:00Z | 5211.7212 | 156.980000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-06-23T13:30:00Z | 2081.0692 | 156.980000 | 39186.25 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-23T13:30:00Z | 2171.5505 | 156.980000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6037 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-06-23T00:00:00Z | 0.0000 | 164.030000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6300 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6037 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-23T00:00:00Z | 0.0000 | 164.030000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6300 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-06-23T09:00:00Z | 926.7039 | 157.730000 | 7308.45 | 0.00 | liquidated | 0.00 | 5526 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-06-22T21:00:00Z | 916.6017 | 164.740000 | 7550.04 | 0.00 | liquidated | 0.00 | 5771 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-06-23T09:00:00Z | 386.1266 | 157.730000 | 3045.18 | 0.00 | liquidated | 0.00 | 5526 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-06-22T21:00:00Z | 381.9173 | 164.740000 | 3145.85 | 0.00 | liquidated | 0.00 | 5771 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-06-23T09:00:00Z | 0.0000 | 157.780000 | 0.00 | 0.00 | unresolved | 3105000.00 | 6037 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-06-22T21:00:00Z | 0.0000 | 164.760000 | 0.00 | 0.00 | unresolved | 11880000.00 | 6300 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-06-23T09:00:00Z | 0.0000 | 157.780000 | 0.00 | 0.00 | unresolved | 1293750.00 | 6037 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-22T21:00:00Z | 0.0000 | 164.760000 | 0.00 | 0.00 | unresolved | 4950000.00 | 6300 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-06-22

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-06-23T04:00:00Z | 6250.2750 | 109.080000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-23T04:00:00Z | 2500.1100 | 109.080000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-06-23T04:00:00Z | 1441.8559 | 109.080000 | 18865.56 | 267.37 | liquidated | 0.00 | 5631 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-23T04:00:00Z | 576.7423 | 109.080000 | 7546.22 | 106.94 | liquidated | 0.00 | 5631 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-06-23T13:30:00Z | 6399.5869 | 106.535000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-23T13:30:00Z | 2559.8347 | 106.535000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6164 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6164 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-06-23T04:00:00Z | 1190.9695 | 109.070000 | 6494.95 | 0.00 | liquidated | 0.00 | 5630 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-06-23T04:00:00Z | 476.3878 | 109.070000 | 2597.98 | 0.00 | liquidated | 0.00 | 5630 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-06-22T20:00:00Z | 6229.7149 | 109.440000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-22T20:00:00Z | 2491.8859 | 109.440000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight NVDA 2026-06-22

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/NVDA/4 | 5999 | 2026-06-23T00:00:00Z | 0.0000 | 207.840000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6192 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-06-23T00:00:00Z | 3280.3117 | 207.840000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/NVDA/4 | 5999 | 2026-06-23T00:00:00Z | 1216.0256 | 207.840000 | 30316.19 | 2325.19 | liquidated | 0.00 | 5654 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-06-23T00:00:00Z | 760.0160 | 207.840000 | 18947.62 | 394.90 | liquidated | 0.00 | 5654 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/NVDA/4 | 5999 | 2026-06-23T13:30:00Z | 5395.6966 | 202.170000 | 130848.00 | 2727.12 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-06-23T13:30:00Z | 3372.3104 | 202.170000 | 81780.00 | 1704.45 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/NVDA/4 | 5999 | 2026-06-23T00:00:00Z | 0.0000 | 207.840000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6192 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-06-23T00:00:00Z | 3280.3117 | 207.840000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-NVDA-b4 | 5999 | 2026-06-22T21:00:00Z | 981.7435 | 208.230000 | 10221.42 | 0.00 | liquidated | 0.00 | 5664 |
| D facility | aave-v4-base-equities-hub-NVDA-b4 | 5999 | 2026-06-22T21:00:00Z | 613.5897 | 208.230000 | 6388.38 | 0.00 | liquidated | 0.00 | 5664 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/NVDA/4 | 5999 | 2026-06-22T21:00:00Z | 0.0000 | 208.230000 | 0.00 | 0.00 | unresolved | 15840000.00 | 6192 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-06-22T21:00:00Z | 3274.1679 | 208.230000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight TSLA 2026-06-22

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/TSLA/4 | 5999 | 2026-06-23T00:00:00Z | 0.0000 | 403.620000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6190 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-06-23T00:00:00Z | 1689.1630 | 403.620000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/TSLA/4 | 5999 | 2026-06-23T00:00:00Z | 935.7853 | 403.620000 | 45305.58 | 4985.66 | liquidated | 0.00 | 5654 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-06-23T00:00:00Z | 389.9105 | 403.620000 | 18877.32 | 472.12 | liquidated | 0.00 | 5654 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/TSLA/4 | 5999 | 2026-06-23T13:30:00Z | 4167.6778 | 392.610000 | 196272.00 | 4908.81 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-06-23T13:30:00Z | 1736.5324 | 392.610000 | 81780.00 | 2045.34 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/TSLA/4 | 5999 | 2026-06-23T00:00:00Z | 0.0000 | 403.620000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6190 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-06-23T00:00:00Z | 1689.1630 | 403.620000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-TSLA-b4 | 5999 | 2026-06-22T21:00:00Z | 763.5281 | 404.010000 | 15423.65 | 0.00 | liquidated | 0.00 | 5659 |
| D facility | aave-v4-base-equities-hub-TSLA-b4 | 5999 | 2026-06-22T21:00:00Z | 318.1367 | 404.010000 | 6426.52 | 0.00 | liquidated | 0.00 | 5659 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/TSLA/4 | 5999 | 2026-06-22T20:00:00Z | 0.0000 | 404.640000 | 0.00 | 0.00 | unresolved | 25200000.00 | 6190 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-06-22T20:00:00Z | 1684.9051 | 404.640000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-06-29

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-06-30T00:00:00Z | 0.0000 | 151.060000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6140 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-30T00:00:00Z | 0.0000 | 151.060000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6140 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-06-30T00:00:00Z | 1254.9380 | 151.060000 | 22739.17 | 170.61 | liquidated | 0.00 | 5606 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-30T00:00:00Z | 522.8908 | 151.060000 | 9474.65 | 71.08 | liquidated | 0.00 | 5606 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-06-30T13:30:00Z | 5521.2309 | 148.180000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-30T13:30:00Z | 2300.5128 | 148.180000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-06-30T00:00:00Z | 0.0000 | 151.060000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6140 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-30T00:00:00Z | 0.0000 | 151.060000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6140 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-06-29T21:00:00Z | 1009.5044 | 151.390000 | 7641.44 | 0.00 | liquidated | 0.00 | 5619 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-06-29T21:00:00Z | 420.6268 | 151.390000 | 3183.93 | 0.00 | liquidated | 0.00 | 5619 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-06-29T21:00:00Z | 0.0000 | 151.530000 | 0.00 | 0.00 | unresolved | 11880000.00 | 6140 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-06-29T21:00:00Z | 0.0000 | 151.530000 | 0.00 | 0.00 | unresolved | 4950000.00 | 6140 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-06-29

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-06-30T13:00:00Z | 7521.7003 | 86.865000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-06-30T01:00:00Z | 7410.8938 | 91.997000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-30T13:00:00Z | 3008.6801 | 86.865000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-30T01:00:00Z | 2964.3575 | 91.997000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-06-30T13:00:00Z | 2075.6568 | 86.865000 | 21627.34 | 306.51 | liquidated | 0.00 | 5542 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-06-30T01:00:00Z | 1780.2004 | 91.997000 | 19644.70 | 278.41 | liquidated | 0.00 | 5869 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-30T13:00:00Z | 830.2627 | 86.865000 | 8650.93 | 122.60 | liquidated | 0.00 | 5542 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-30T01:00:00Z | 712.0801 | 91.997000 | 7857.88 | 111.36 | liquidated | 0.00 | 5869 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-06-30T13:30:00Z | 7579.2877 | 86.205000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-06-30T13:30:00Z | 7908.8219 | 86.205000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-30T13:30:00Z | 3031.7150 | 86.205000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-30T13:30:00Z | 3163.5287 | 86.205000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6181 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6450 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6181 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6450 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-06-30T13:00:00Z | 1712.6726 | 86.865000 | 7438.56 | 0.00 | liquidated | 0.00 | 5542 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-06-29T21:00:00Z | 1412.5428 | 92.316000 | 6520.01 | 0.00 | liquidated | 0.00 | 5889 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-06-30T13:00:00Z | 685.0690 | 86.865000 | 2975.42 | 0.00 | liquidated | 0.00 | 5542 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-06-29T21:00:00Z | 565.0171 | 92.316000 | 2608.00 | 0.00 | liquidated | 0.00 | 5889 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-06-30T13:00:00Z | 7521.7003 | 86.865000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-06-29T20:00:00Z | 7357.0734 | 92.670000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-06-30T13:00:00Z | 3008.6801 | 86.865000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-06-29T20:00:00Z | 2942.8293 | 92.670000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-07-07

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-07-08T00:00:00Z | 0.0000 | 162.930000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6159 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-07-08T00:00:00Z | 0.0000 | 162.930000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6159 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-07-08T00:00:00Z | 1159.2974 | 162.930000 | 22656.81 | 169.99 | liquidated | 0.00 | 5625 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-07-08T00:00:00Z | 483.0406 | 162.930000 | 9440.33 | 70.83 | liquidated | 0.00 | 5625 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-07-08T13:30:00Z | 5136.3028 | 159.285000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-07-08T13:30:00Z | 2140.1261 | 159.285000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-07-08T00:00:00Z | 0.0000 | 162.930000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6159 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-07-08T00:00:00Z | 0.0000 | 162.930000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6159 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-07-07T22:00:00Z | 926.1344 | 163.380000 | 7565.59 | 0.00 | liquidated | 0.00 | 5641 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-07-07T22:00:00Z | 385.8893 | 163.380000 | 3152.33 | 0.00 | liquidated | 0.00 | 5641 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-07-07T22:00:00Z | 0.0000 | 163.210000 | 0.00 | 0.00 | unresolved | 11160000.00 | 6159 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-07-07T22:00:00Z | 0.0000 | 163.210000 | 0.00 | 0.00 | unresolved | 4650000.00 | 6159 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-07-07

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-07-08T00:00:00Z | 7150.0634 | 95.353000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-08T00:00:00Z | 2860.0253 | 95.353000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-07-08T00:00:00Z | 1949.0149 | 95.353000 | 22292.17 | 315.93 | liquidated | 0.00 | 5598 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-08T00:00:00Z | 779.6059 | 95.353000 | 8916.86 | 126.37 | liquidated | 0.00 | 5598 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-07-08T13:30:00Z | 7277.6763 | 93.681000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-08T13:30:00Z | 2911.0705 | 93.681000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-07-08T00:00:00Z | 7150.0634 | 95.353000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-08T00:00:00Z | 2860.0253 | 95.353000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-07-07T21:00:00Z | 1314.9734 | 97.164000 | 6388.40 | 0.00 | liquidated | 0.00 | 5704 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-07-07T21:00:00Z | 525.9893 | 97.164000 | 2555.36 | 0.00 | liquidated | 0.00 | 5704 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-07-07T21:00:00Z | 7015.6410 | 97.180000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-07T21:00:00Z | 2806.2564 | 97.180000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-07-22

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-07-23T02:00:00Z | 6845.1119 | 99.601000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-23T02:00:00Z | 2738.0447 | 99.601000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-07-23T02:00:00Z | 1589.4167 | 99.601000 | 18989.09 | 269.12 | liquidated | 0.00 | 5647 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-23T02:00:00Z | 635.7666 | 99.601000 | 7595.63 | 107.64 | liquidated | 0.00 | 5647 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-07-23T13:30:00Z | 7028.6597 | 97.000000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-23T13:30:00Z | 2811.4639 | 97.000000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6186 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6186 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-07-22T21:00:00Z | 1267.4420 | 99.893000 | 6330.42 | 0.00 | liquidated | 0.00 | 5664 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-07-22T21:00:00Z | 506.9768 | 99.893000 | 2532.17 | 0.00 | liquidated | 0.00 | 5664 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-07-22T21:00:00Z | 6823.2586 | 99.920000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-07-22T21:00:00Z | 2729.3034 | 99.920000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight TSLA 2026-07-22

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/TSLA/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6032 |
| A frozen feed | kamino-xstocks/TSLA/3 | 5749 | 2026-07-23T04:00:00Z | 0.0000 | 357.680000 | 0.00 | 0.00 | unresolved | 13110000.00 | 6306 |
| A frozen feed | kamino-xstocks/TSLA/4 | 5999 | 2026-07-23T00:00:00Z | 0.0000 | 358.780000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6580 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6032 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-07-23T04:00:00Z | 1826.6956 | 357.680000 | 78372.50 | 8624.51 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-07-23T00:00:00Z | 1900.2731 | 358.780000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| A frozen feed | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/TSLA/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6032 |
| A-partial restore-to-target | kamino-xstocks/TSLA/3 | 5749 | 2026-07-23T04:00:00Z | 996.4568 | 357.680000 | 42751.95 | 4704.64 | liquidated | 0.00 | 5769 |
| A-partial restore-to-target | kamino-xstocks/TSLA/4 | 5999 | 2026-07-23T00:00:00Z | 1467.3089 | 358.780000 | 63146.98 | 6949.02 | liquidated | 0.00 | 5786 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6032 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-07-23T04:00:00Z | 415.1903 | 357.680000 | 17813.31 | 445.51 | liquidated | 0.00 | 5769 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-07-23T00:00:00Z | 611.3787 | 358.780000 | 26311.24 | 658.05 | liquidated | 0.00 | 5786 |
| A-partial restore-to-target | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/TSLA/2 | 5499 | 2026-07-23T13:30:00Z | 4398.5806 | 341.000000 | 179916.00 | 4499.74 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/TSLA/3 | 5749 | 2026-07-23T13:30:00Z | 4598.5161 | 341.000000 | 188094.00 | 4704.28 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/TSLA/4 | 5999 | 2026-07-23T13:30:00Z | 4798.4516 | 341.000000 | 196272.00 | 4908.81 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/2 | 5499 | 2026-07-23T13:30:00Z | 1832.7419 | 341.000000 | 74965.00 | 1874.89 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-07-23T13:30:00Z | 1916.0483 | 341.000000 | 78372.50 | 1960.11 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-07-23T13:30:00Z | 1999.3548 | 341.000000 | 81780.00 | 2045.34 | liquidated | 0.00 | 0 |
| B blocked until open | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/TSLA/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6032 |
| C static LTV cap | kamino-xstocks/TSLA/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6306 |
| C static LTV cap | kamino-xstocks/TSLA/4 | 5999 | 2026-07-23T00:00:00Z | 0.0000 | 358.780000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6580 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6032 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6306 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-07-23T00:00:00Z | 1900.2731 | 358.780000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| C static LTV cap | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-TSLA-b2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6032 |
| D facility | kamino-xstocks-TSLA-b3 | 5749 | 2026-07-23T04:00:00Z | 820.5819 | 357.740000 | 14677.74 | 0.00 | liquidated | 0.00 | 5770 |
| D facility | kamino-xstocks-TSLA-b4 | 5999 | 2026-07-22T21:00:00Z | 1042.4231 | 364.900000 | 19019.01 | 0.00 | liquidated | 0.00 | 5885 |
| D facility | aave-v4-base-equities-hub-TSLA-b2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6032 |
| D facility | aave-v4-base-equities-hub-TSLA-b3 | 5749 | 2026-07-23T04:00:00Z | 341.9091 | 357.740000 | 6115.72 | 0.00 | liquidated | 0.00 | 5770 |
| D facility | aave-v4-base-equities-hub-TSLA-b4 | 5999 | 2026-07-22T21:00:00Z | 434.3429 | 364.900000 | 7924.58 | 0.00 | liquidated | 0.00 | 5885 |
| D facility | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/TSLA/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6032 |
| E 24/7 continuous | kamino-xstocks/TSLA/3 | 5749 | 2026-07-23T04:00:00Z | 0.0000 | 357.680000 | 0.00 | 0.00 | unresolved | 13110000.00 | 6306 |
| E 24/7 continuous | kamino-xstocks/TSLA/4 | 5999 | 2026-07-22T21:00:00Z | 0.0000 | 364.960000 | 0.00 | 0.00 | unresolved | 23760000.00 | 6580 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6032 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-07-23T04:00:00Z | 1826.6956 | 357.680000 | 78372.50 | 8624.51 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-07-22T21:00:00Z | 1868.0951 | 364.960000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 4 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight META 2026-07-29

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/META/2 | 5499 | 2026-07-30T09:00:00Z | 0.0000 | 533.660000 | 0.00 | 0.00 | unresolved | 1980000.00 | 6123 |
| A frozen feed | kamino-xstocks/META/3 | 5749 | 2026-07-30T00:00:00Z | 0.0000 | 542.510000 | 0.00 | 0.00 | unresolved | 6210000.00 | 6401 |
| A frozen feed | kamino-xstocks/META/4 | 5999 | 2026-07-30T00:00:00Z | 0.0000 | 542.510000 | 0.00 | 0.00 | unresolved | 6480000.00 | 6679 |
| A frozen feed | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/META/2 | 5499 | 2026-07-30T09:00:00Z | 221.6084 | 533.660000 | 14185.79 | 212.87 | liquidated | 0.00 | 5580 |
| A-partial restore-to-target | kamino-xstocks/META/3 | 5749 | 2026-07-30T00:00:00Z | 292.5543 | 542.510000 | 19037.81 | 285.68 | liquidated | 0.00 | 5672 |
| A-partial restore-to-target | kamino-xstocks/META/4 | 5999 | 2026-07-30T00:00:00Z | 404.2518 | 542.510000 | 26306.47 | 394.75 | liquidated | 0.00 | 5672 |
| A-partial restore-to-target | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/META/2 | 5499 | 2026-07-30T13:30:00Z | 950.5171 | 526.000000 | 59972.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/META/3 | 5749 | 2026-07-30T13:30:00Z | 993.7224 | 526.000000 | 62698.00 | 940.85 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/META/4 | 5999 | 2026-07-30T13:30:00Z | 1036.9277 | 526.000000 | 65424.00 | 981.76 | liquidated | 0.00 | 0 |
| B blocked until open | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/META/2 | 5499 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6123 |
| C static LTV cap | kamino-xstocks/META/3 | 5749 | 2026-07-30T00:00:00Z | 0.0000 | 542.510000 | 0.00 | 0.00 | unresolved | 6210000.00 | 6401 |
| C static LTV cap | kamino-xstocks/META/4 | 5999 | 2026-07-30T00:00:00Z | 0.0000 | 542.510000 | 0.00 | 0.00 | unresolved | 6480000.00 | 6679 |
| C static LTV cap | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-META-b2 | 5499 | 2026-07-29T22:00:00Z | 411.0053 | 527.860000 | 10847.66 | 0.00 | liquidated | 0.00 | 4655 |
| D facility | kamino-xstocks-META-b3 | 5749 | 2026-07-29T21:00:00Z | 263.3431 | 536.950000 | 7070.10 | 0.00 | liquidated | 0.00 | 5614 |
| D facility | kamino-xstocks-META-b4 | 5999 | 2026-07-29T21:00:00Z | 356.4617 | 536.950000 | 9570.10 | 0.00 | liquidated | 0.00 | 5614 |
| D facility | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/META/2 | 5499 | 2026-07-29T22:00:00Z | 0.0000 | 528.010000 | 0.00 | 0.00 | unresolved | 6820000.00 | 6123 |
| E 24/7 continuous | kamino-xstocks/META/3 | 5749 | 2026-07-29T21:00:00Z | 0.0000 | 537.350000 | 0.00 | 0.00 | unresolved | 7590000.00 | 6401 |
| E 24/7 continuous | kamino-xstocks/META/4 | 5999 | 2026-07-29T21:00:00Z | 0.0000 | 537.350000 | 0.00 | 0.00 | unresolved | 7920000.00 | 6679 |
| E 24/7 continuous | 2 untouched (LTV 4999-5249 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-07-30

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-07-31T00:00:00Z | 0.0000 | 155.430000 | 0.00 | 0.00 | unresolved | 9315000.00 | 6143 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-07-31T00:00:00Z | 0.0000 | 155.430000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6410 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-07-31T00:00:00Z | 0.0000 | 155.430000 | 0.00 | 0.00 | unresolved | 3881250.00 | 6143 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-07-31T00:00:00Z | 0.0000 | 155.430000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6410 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-07-31T00:00:00Z | 1225.7998 | 155.430000 | 22853.73 | 171.47 | liquidated | 0.00 | 5583 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-07-31T00:00:00Z | 0.0000 | 155.430000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6410 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-07-31T00:00:00Z | 510.7499 | 155.430000 | 9522.39 | 71.44 | liquidated | 0.00 | 5583 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-07-31T00:00:00Z | 754.4167 | 155.430000 | 14065.30 | 105.53 | liquidated | 0.00 | 5583 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/3 | 5749 | 2026-07-31T13:30:00Z | 5121.1430 | 153.100000 | 94047.00 | 705.64 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-07-31T13:30:00Z | 5343.8014 | 153.100000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-07-31T13:30:00Z | 2133.8096 | 153.100000 | 39186.25 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-07-31T13:30:00Z | 2226.5839 | 153.100000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | 2026-07-31T00:00:00Z | 0.0000 | 155.430000 | 0.00 | 0.00 | unresolved | 9315000.00 | 6143 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-07-31T00:00:00Z | 0.0000 | 155.430000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6410 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-07-31T00:00:00Z | 0.0000 | 155.430000 | 0.00 | 0.00 | unresolved | 3881250.00 | 6143 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-07-31T00:00:00Z | 0.0000 | 155.430000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6410 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-07-30T21:00:00Z | 1111.5823 | 154.040000 | 8561.40 | 0.00 | liquidated | 0.00 | 5533 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-07-30T21:00:00Z | 1598.4688 | 154.040000 | 12311.40 | 0.00 | liquidated | 0.00 | 5533 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-07-30T21:00:00Z | 463.1593 | 154.040000 | 3567.25 | 0.00 | liquidated | 0.00 | 5533 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-07-30T21:00:00Z | 666.0286 | 154.040000 | 5129.75 | 0.00 | liquidated | 0.00 | 5533 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-07-30T21:00:00Z | 0.0000 | 153.990000 | 0.00 | 0.00 | unresolved | 11385000.00 | 6143 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-07-30T21:00:00Z | 0.0000 | 153.990000 | 0.00 | 0.00 | unresolved | 11880000.00 | 6410 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-07-30T21:00:00Z | 0.0000 | 153.990000 | 0.00 | 0.00 | unresolved | 4743750.00 | 6143 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-07-30T21:00:00Z | 0.0000 | 153.990000 | 0.00 | 0.00 | unresolved | 4950000.00 | 6410 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-09-03

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-09-04T00:00:00Z | 0.0000 | 191.860000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6250 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-09-04T00:00:00Z | 0.0000 | 191.860000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6250 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-09-04T00:00:00Z | 992.9529 | 191.860000 | 22851.56 | 171.45 | liquidated | 0.00 | 5704 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-09-04T00:00:00Z | 413.7303 | 191.860000 | 9521.48 | 71.44 | liquidated | 0.00 | 5704 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-09-04T13:30:00Z | 4423.0740 | 184.970000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-09-04T13:30:00Z | 1842.9475 | 184.970000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-09-04T00:00:00Z | 0.0000 | 191.860000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6250 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-09-04T00:00:00Z | 0.0000 | 191.860000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6250 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-09-03T21:00:00Z | 824.2009 | 191.760000 | 7902.43 | 0.00 | liquidated | 0.00 | 5701 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-09-03T21:00:00Z | 343.4170 | 191.760000 | 3292.68 | 0.00 | liquidated | 0.00 | 5701 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-09-03T21:00:00Z | 0.0000 | 191.730000 | 0.00 | 0.00 | unresolved | 11880000.00 | 6250 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-09-03T21:00:00Z | 0.0000 | 191.730000 | 0.00 | 0.00 | unresolved | 4950000.00 | 6250 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-09-03

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-09-04T13:00:00Z | 4769.8386 | 136.980000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-09-04T00:00:00Z | 4751.7424 | 143.480000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-09-04T13:00:00Z | 1907.9354 | 136.980000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-09-04T00:00:00Z | 1900.6969 | 143.480000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-09-04T13:00:00Z | 1211.5618 | 136.980000 | 19906.98 | 282.13 | liquidated | 0.00 | 5485 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-09-04T00:00:00Z | 1163.3096 | 143.480000 | 20021.17 | 283.74 | liquidated | 0.00 | 5745 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-09-04T13:00:00Z | 484.6247 | 136.980000 | 7962.79 | 112.85 | liquidated | 0.00 | 5485 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-09-04T00:00:00Z | 465.3238 | 143.480000 | 8008.46 | 113.49 | liquidated | 0.00 | 5745 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-09-04T13:30:00Z | 4756.9894 | 137.350000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-09-04T13:30:00Z | 4963.8150 | 137.350000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-09-04T13:30:00Z | 1902.7957 | 137.350000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-09-04T13:30:00Z | 1985.5260 | 137.350000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6062 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-09-04T00:00:00Z | 4751.7424 | 143.480000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6062 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-09-04T00:00:00Z | 1900.6969 | 143.480000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-09-04T13:00:00Z | 999.6877 | 136.980000 | 6846.86 | 0.00 | liquidated | 0.00 | 5485 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-09-03T21:00:00Z | 940.2376 | 143.750000 | 6757.95 | 0.00 | liquidated | 0.00 | 5756 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-09-04T13:00:00Z | 399.8751 | 136.980000 | 2738.74 | 0.00 | liquidated | 0.00 | 5485 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-09-03T21:00:00Z | 376.0950 | 143.750000 | 2703.18 | 0.00 | liquidated | 0.00 | 5756 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-09-04T13:00:00Z | 4769.8386 | 136.980000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-09-03T20:00:00Z | 4708.7506 | 144.790000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-09-04T13:00:00Z | 1907.9354 | 136.980000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-09-03T20:00:00Z | 1883.5002 | 144.790000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight TSLA 2026-09-03

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/TSLA/4 | 5999 | 2026-09-04T00:00:00Z | 0.0000 | 374.540000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6236 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-09-04T00:00:00Z | 1820.3129 | 374.540000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/TSLA/4 | 5999 | 2026-09-04T00:00:00Z | 1022.5215 | 374.540000 | 45938.15 | 5055.27 | liquidated | 0.00 | 5689 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-09-04T00:00:00Z | 426.0506 | 374.540000 | 19140.89 | 478.71 | liquidated | 0.00 | 5689 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/TSLA/4 | 5999 | 2026-09-04T13:30:00Z | 4519.2145 | 362.070000 | 196272.00 | 4908.81 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-09-04T13:30:00Z | 1883.0060 | 362.070000 | 81780.00 | 2045.34 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/TSLA/4 | 5999 | 2026-09-04T00:00:00Z | 0.0000 | 374.540000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6236 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-09-04T00:00:00Z | 1820.3129 | 374.540000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-TSLA-b4 | 5999 | 2026-09-03T22:00:00Z | 838.5764 | 374.740000 | 15712.40 | 0.00 | liquidated | 0.00 | 5692 |
| D facility | aave-v4-base-equities-hub-TSLA-b4 | 5999 | 2026-09-03T22:00:00Z | 349.4068 | 374.740000 | 6546.83 | 0.00 | liquidated | 0.00 | 5692 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/TSLA/4 | 5999 | 2026-09-03T20:00:00Z | 0.0000 | 376.320000 | 0.00 | 0.00 | unresolved | 25200000.00 | 6236 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-09-03T20:00:00Z | 1811.7028 | 376.320000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-09-14

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-09-15T08:00:00Z | 0.0000 | 183.340000 | 0.00 | 0.00 | healthy | 0.00 | 5995 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-09-15T00:00:00Z | 0.0000 | 187.940000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6255 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-09-15T08:00:00Z | 0.0000 | 183.340000 | 0.00 | 0.00 | healthy | 0.00 | 5995 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-09-15T00:00:00Z | 0.0000 | 187.940000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6255 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-09-15T08:00:00Z | 957.8091 | 183.340000 | 21063.91 | 158.04 | liquidated | 0.00 | 5491 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-09-15T00:00:00Z | 1162.3555 | 187.940000 | 26203.60 | 196.60 | liquidated | 0.00 | 5629 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-09-15T08:00:00Z | 399.0871 | 183.340000 | 8776.63 | 65.85 | liquidated | 0.00 | 5491 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-09-15T00:00:00Z | 484.3147 | 187.940000 | 10918.16 | 81.91 | liquidated | 0.00 | 5629 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-09-15T13:30:00Z | 4455.5688 | 183.621000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-09-15T13:30:00Z | 1856.4870 | 183.621000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-09-15T00:00:00Z | 0.0000 | 187.940000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6255 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-09-15T00:00:00Z | 0.0000 | 187.940000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6255 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-09-15T08:00:00Z | 797.5006 | 183.200000 | 7305.10 | 0.00 | liquidated | 0.00 | 5487 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-09-14T21:00:00Z | 816.5130 | 190.780000 | 7788.71 | 0.00 | liquidated | 0.00 | 5714 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-09-15T08:00:00Z | 332.2919 | 183.200000 | 3043.79 | 0.00 | liquidated | 0.00 | 5487 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-09-14T21:00:00Z | 340.2137 | 190.780000 | 3245.29 | 0.00 | liquidated | 0.00 | 5714 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-09-15T08:00:00Z | 0.0000 | 183.340000 | 0.00 | 0.00 | healthy | 0.00 | 5995 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-09-14T20:00:00Z | 0.0000 | 191.290000 | 0.00 | 0.00 | unresolved | 12600000.00 | 6255 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-09-15T08:00:00Z | 0.0000 | 183.340000 | 0.00 | 0.00 | healthy | 0.00 | 5995 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-09-14T20:00:00Z | 0.0000 | 191.290000 | 0.00 | 0.00 | unresolved | 5250000.00 | 6255 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-09-14

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-09-15T08:00:00Z | 4979.5937 | 131.210000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-09-15T00:00:00Z | 5070.5042 | 134.460000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-09-15T08:00:00Z | 1991.8375 | 131.210000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-09-15T00:00:00Z | 2028.2016 | 134.460000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-09-15T08:00:00Z | 1108.7144 | 131.210000 | 17449.76 | 247.30 | liquidated | 0.00 | 5480 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-09-15T00:00:00Z | 1351.1197 | 134.460000 | 21791.63 | 308.84 | liquidated | 0.00 | 5616 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-09-15T08:00:00Z | 443.4857 | 131.210000 | 6979.90 | 98.92 | liquidated | 0.00 | 5480 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-09-15T00:00:00Z | 540.4478 | 134.460000 | 8716.65 | 123.53 | liquidated | 0.00 | 5616 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-09-15T13:30:00Z | 5177.5516 | 131.680000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-09-15T13:30:00Z | 2071.0206 | 131.680000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-09-15T00:00:00Z | 5070.5042 | 134.460000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-09-15T00:00:00Z | 2028.2016 | 134.460000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-09-15T08:00:00Z | 917.3315 | 131.180000 | 6016.77 | 0.00 | liquidated | 0.00 | 5479 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-09-14T21:00:00Z | 920.8132 | 136.840000 | 6300.20 | 0.00 | liquidated | 0.00 | 5715 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-09-15T08:00:00Z | 366.9326 | 131.180000 | 2406.71 | 0.00 | liquidated | 0.00 | 5479 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-09-14T21:00:00Z | 368.3253 | 136.840000 | 2520.08 | 0.00 | liquidated | 0.00 | 5715 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-09-15T08:00:00Z | 4979.5937 | 131.210000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-09-14T21:00:00Z | 4984.1362 | 136.790000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-09-15T08:00:00Z | 1991.8375 | 131.210000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-09-14T21:00:00Z | 1993.6545 | 136.790000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-10-21

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-10-22T08:30:00Z | 0.0000 | 169.550000 | 0.00 | 0.00 | healthy | 0.00 | 5980 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-10-22T00:00:00Z | 0.0000 | 175.370000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6240 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-10-22T08:30:00Z | 0.0000 | 169.550000 | 0.00 | 0.00 | healthy | 0.00 | 5980 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-10-22T00:00:00Z | 0.0000 | 175.370000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6240 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-10-22T08:30:00Z | 1037.6238 | 169.550000 | 21102.82 | 158.33 | liquidated | 0.00 | 5477 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-10-22T00:00:00Z | 1146.7266 | 175.370000 | 24122.26 | 180.99 | liquidated | 0.00 | 5665 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-10-22T08:30:00Z | 432.3432 | 169.550000 | 8792.84 | 65.97 | liquidated | 0.00 | 5477 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-10-22T00:00:00Z | 477.8027 | 175.370000 | 10050.94 | 75.41 | liquidated | 0.00 | 5665 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-10-22T13:30:00Z | 4805.4977 | 170.250000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-10-22T13:30:00Z | 2002.2907 | 170.250000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-10-22T00:00:00Z | 0.0000 | 175.370000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6240 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-10-22T00:00:00Z | 0.0000 | 175.370000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6240 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-10-22T08:30:00Z | 856.1675 | 169.550000 | 7258.16 | 0.00 | liquidated | 0.00 | 5477 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-10-21T22:30:00Z | 871.8180 | 176.650000 | 7700.33 | 0.00 | liquidated | 0.00 | 5706 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-10-22T08:30:00Z | 356.7364 | 169.550000 | 3024.23 | 0.00 | liquidated | 0.00 | 5477 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-10-21T22:30:00Z | 363.2575 | 176.650000 | 3208.47 | 0.00 | liquidated | 0.00 | 5706 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-10-22T08:30:00Z | 0.0000 | 169.550000 | 0.00 | 0.00 | healthy | 0.00 | 5980 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-10-21T22:30:00Z | 0.0000 | 176.630000 | 0.00 | 0.00 | unresolved | 10800000.00 | 6240 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-10-22T08:30:00Z | 0.0000 | 169.550000 | 0.00 | 0.00 | healthy | 0.00 | 5980 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-10-21T22:30:00Z | 0.0000 | 176.630000 | 0.00 | 0.00 | unresolved | 4500000.00 | 6240 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight META 2026-10-21

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/META/4 | 5999 | 2026-10-22T08:15:00Z | 0.0000 | 693.460000 | 0.00 | 0.00 | unresolved | 2520000.00 | 6187 |
| A frozen feed | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/META/4 | 5999 | 2026-10-22T08:15:00Z | 185.9569 | 693.460000 | 15468.08 | 232.11 | liquidated | 0.00 | 5639 |
| A-partial restore-to-target | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/META/4 | 5999 | 2026-10-22T13:30:00Z | 806.4227 | 676.350000 | 65424.00 | 981.76 | liquidated | 0.00 | 0 |
| B blocked until open | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/META/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6187 |
| C static LTV cap | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-META-b4 | 5999 | 2026-10-22T08:15:00Z | 153.4872 | 693.440000 | 5321.71 | 0.00 | liquidated | 0.00 | 5638 |
| D facility | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/META/4 | 5999 | 2026-10-22T08:15:00Z | 0.0000 | 693.460000 | 0.00 | 0.00 | unresolved | 2520000.00 | 6187 |
| E 24/7 continuous | 4 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-10-21

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-10-22T06:30:00Z | 4455.3187 | 146.650000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-10-22T00:00:00Z | 4494.8575 | 151.680000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-10-22T06:30:00Z | 1782.1275 | 146.650000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-10-22T00:00:00Z | 1797.9430 | 151.680000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-10-22T06:30:00Z | 1022.1846 | 146.650000 | 17981.01 | 254.83 | liquidated | 0.00 | 5561 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-10-22T00:00:00Z | 1127.6116 | 151.680000 | 20515.90 | 290.76 | liquidated | 0.00 | 5752 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-10-22T06:30:00Z | 408.8738 | 146.650000 | 7192.40 | 101.93 | liquidated | 0.00 | 5561 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-10-22T00:00:00Z | 451.0446 | 151.680000 | 8206.36 | 116.30 | liquidated | 0.00 | 5752 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-10-22T13:30:00Z | 4505.0851 | 145.030000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-10-22T13:30:00Z | 4700.9584 | 145.030000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-10-22T13:30:00Z | 1802.0340 | 145.030000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-10-22T13:30:00Z | 1880.3833 | 145.030000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6085 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-10-22T00:00:00Z | 4494.8575 | 151.680000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6085 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-10-22T00:00:00Z | 1797.9430 | 151.680000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-10-22T06:30:00Z | 840.0873 | 146.700000 | 6162.04 | 0.00 | liquidated | 0.00 | 5563 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-10-21T22:30:00Z | 834.2184 | 153.170000 | 6388.86 | 0.00 | liquidated | 0.00 | 5808 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-10-22T06:30:00Z | 336.0349 | 146.700000 | 2464.81 | 0.00 | liquidated | 0.00 | 5563 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-10-21T22:30:00Z | 333.6873 | 153.170000 | 2555.54 | 0.00 | liquidated | 0.00 | 5808 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-10-22T06:30:00Z | 4455.3187 | 146.650000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-10-21T20:00:00Z | 4444.7486 | 153.390000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-10-22T06:30:00Z | 1782.1275 | 146.650000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-10-21T20:00:00Z | 1777.8994 | 153.390000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight TSLA 2026-10-21

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/TSLA/3 | 5749 | 2026-10-22T02:45:00Z | 0.0000 | 369.520000 | 0.00 | 0.00 | healthy | 0.00 | 5937 |
| A frozen feed | kamino-xstocks/TSLA/4 | 5999 | 2026-10-22T00:00:00Z | 0.0000 | 373.750000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6195 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-10-22T02:45:00Z | 1768.1654 | 369.520000 | 78372.50 | 8624.51 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-10-22T00:00:00Z | 1824.1605 | 373.750000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/TSLA/3 | 5749 | 2026-10-22T02:45:00Z | 966.6564 | 369.520000 | 42846.26 | 4715.02 | liquidated | 0.00 | 5429 |
| A-partial restore-to-target | kamino-xstocks/TSLA/4 | 5999 | 2026-10-22T00:00:00Z | 1324.9915 | 373.750000 | 59401.46 | 6536.84 | liquidated | 0.00 | 5492 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-10-22T02:45:00Z | 402.7735 | 369.520000 | 17852.60 | 446.49 | liquidated | 0.00 | 5429 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-10-22T00:00:00Z | 552.0797 | 373.750000 | 24750.60 | 619.01 | liquidated | 0.00 | 5492 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/TSLA/4 | 5999 | 2026-10-22T13:30:00Z | 4371.7274 | 374.285000 | 196272.00 | 4908.81 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-10-22T13:30:00Z | 1821.5530 | 374.285000 | 81780.00 | 2045.34 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/TSLA/4 | 5999 | 2026-10-22T00:00:00Z | 0.0000 | 373.750000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6195 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-10-22T00:00:00Z | 1824.1605 | 373.750000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-TSLA-b3 | 5749 | 2026-10-22T02:45:00Z | 798.6214 | 369.480000 | 14753.73 | 0.00 | liquidated | 0.00 | 5429 |
| D facility | kamino-xstocks-TSLA-b4 | 5999 | 2026-10-21T21:15:00Z | 822.5222 | 384.560000 | 15815.45 | 0.00 | liquidated | 0.00 | 5650 |
| D facility | aave-v4-base-equities-hub-TSLA-b3 | 5749 | 2026-10-22T02:45:00Z | 332.7589 | 369.480000 | 6147.38 | 0.00 | liquidated | 0.00 | 5429 |
| D facility | aave-v4-base-equities-hub-TSLA-b4 | 5999 | 2026-10-21T21:15:00Z | 342.7176 | 384.560000 | 6589.77 | 0.00 | liquidated | 0.00 | 5650 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/TSLA/3 | 5749 | 2026-10-22T02:45:00Z | 0.0000 | 369.520000 | 0.00 | 0.00 | healthy | 0.00 | 5937 |
| E 24/7 continuous | kamino-xstocks/TSLA/4 | 5999 | 2026-10-21T21:15:00Z | 0.0000 | 384.530000 | 0.00 | 0.00 | unresolved | 23400000.00 | 6195 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-10-22T02:45:00Z | 1768.1654 | 369.520000 | 78372.50 | 8624.51 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-10-21T21:15:00Z | 1773.0216 | 384.530000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-10-29

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-10-30T00:00:00Z | 0.0000 | 152.850000 | 0.00 | 0.00 | unresolved | 9315000.00 | 6229 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-10-30T00:00:00Z | 0.0000 | 152.850000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6500 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-10-30T00:00:00Z | 0.0000 | 152.850000 | 0.00 | 0.00 | unresolved | 3881250.00 | 6229 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-10-30T00:00:00Z | 0.0000 | 152.850000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6500 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-10-30T00:00:00Z | 1225.2251 | 152.850000 | 22463.85 | 168.54 | liquidated | 0.00 | 5671 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-10-30T00:00:00Z | 0.0000 | 152.850000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6500 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-10-30T00:00:00Z | 510.5104 | 152.850000 | 9359.93 | 70.22 | liquidated | 0.00 | 5671 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-10-30T00:00:00Z | 758.2902 | 152.850000 | 13902.84 | 104.31 | liquidated | 0.00 | 5671 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/3 | 5749 | 2026-10-30T13:30:00Z | 5289.3948 | 148.230000 | 94047.00 | 705.64 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-10-30T13:30:00Z | 5519.3685 | 148.230000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-10-30T13:30:00Z | 2203.9145 | 148.230000 | 39186.25 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-10-30T13:30:00Z | 2299.7368 | 148.230000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | 2026-10-30T00:00:00Z | 0.0000 | 152.850000 | 0.00 | 0.00 | unresolved | 9315000.00 | 6229 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-10-30T00:00:00Z | 0.0000 | 152.850000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6500 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-10-30T00:00:00Z | 0.0000 | 152.850000 | 0.00 | 0.00 | unresolved | 3881250.00 | 6229 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-10-30T00:00:00Z | 0.0000 | 152.850000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6500 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-10-29T23:45:00Z | 981.5050 | 153.250000 | 7520.78 | 0.00 | liquidated | 0.00 | 5686 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-10-29T20:45:00Z | 1199.8569 | 156.870000 | 9411.07 | 0.00 | liquidated | 0.00 | 5820 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-10-29T23:45:00Z | 408.9604 | 153.250000 | 3133.65 | 0.00 | liquidated | 0.00 | 5686 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-10-29T20:45:00Z | 499.9403 | 156.870000 | 3921.28 | 0.00 | liquidated | 0.00 | 5820 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-10-29T23:45:00Z | 0.0000 | 153.260000 | 0.00 | 0.00 | unresolved | 9487500.00 | 6229 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-10-29T20:45:00Z | 0.0000 | 157.060000 | 0.00 | 0.00 | unresolved | 12060000.00 | 6500 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-10-29T23:45:00Z | 0.0000 | 153.260000 | 0.00 | 0.00 | unresolved | 3953125.00 | 6229 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-10-29T20:45:00Z | 0.0000 | 157.060000 | 0.00 | 0.00 | unresolved | 5025000.00 | 6500 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-10-29

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-10-30T00:00:00Z | 4889.4148 | 133.630000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-10-30T00:00:00Z | 5101.9980 | 133.630000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-10-30T00:00:00Z | 1955.7659 | 133.630000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-10-30T00:00:00Z | 2040.7992 | 133.630000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-10-30T00:00:00Z | 1270.3973 | 133.630000 | 20363.21 | 288.59 | liquidated | 0.00 | 5580 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-10-30T00:00:00Z | 1837.2331 | 133.630000 | 29449.03 | 417.36 | liquidated | 0.00 | 5580 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-10-30T00:00:00Z | 508.1589 | 133.630000 | 8145.28 | 115.43 | liquidated | 0.00 | 5580 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-10-30T00:00:00Z | 734.8932 | 133.630000 | 11779.61 | 166.94 | liquidated | 0.00 | 5580 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-10-30T13:30:00Z | 4961.0668 | 131.700000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-10-30T13:30:00Z | 5176.7653 | 131.700000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-10-30T13:30:00Z | 1984.4267 | 131.700000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-10-30T13:30:00Z | 2070.7061 | 131.700000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | 2026-10-30T00:00:00Z | 4889.4148 | 133.630000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-10-30T00:00:00Z | 5101.9980 | 133.630000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-10-30T00:00:00Z | 1955.7659 | 133.630000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-10-30T00:00:00Z | 2040.7992 | 133.630000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-10-29T22:15:00Z | 892.7336 | 135.590000 | 6052.28 | 0.00 | liquidated | 0.00 | 5662 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-10-29T20:15:00Z | 942.0590 | 140.830000 | 6633.50 | 0.00 | liquidated | 0.00 | 5881 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-10-29T22:15:00Z | 357.0934 | 135.590000 | 2420.91 | 0.00 | liquidated | 0.00 | 5662 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-10-29T20:15:00Z | 376.8236 | 140.830000 | 2653.40 | 0.00 | liquidated | 0.00 | 5881 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-10-29T22:15:00Z | 4818.3812 | 135.600000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-10-29T20:00:00Z | 4817.2118 | 141.530000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-10-29T22:15:00Z | 1927.3525 | 135.600000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-10-29T20:00:00Z | 1926.8847 | 141.530000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight NVDA 2026-10-29

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/NVDA/4 | 5999 | 2026-10-30T00:00:00Z | 0.0000 | 210.050000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6135 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-10-30T00:00:00Z | 3245.7986 | 210.050000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/NVDA/4 | 5999 | 2026-10-30T00:00:00Z | 1368.4233 | 210.050000 | 34478.31 | 2644.42 | liquidated | 0.00 | 5529 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-10-30T00:00:00Z | 855.2645 | 210.050000 | 21548.94 | 449.12 | liquidated | 0.00 | 5529 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/NVDA/4 | 5999 | 2026-10-30T13:30:00Z | 5220.8672 | 208.940000 | 130848.00 | 2727.12 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-10-30T13:30:00Z | 3263.0420 | 208.940000 | 81780.00 | 1704.45 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/NVDA/4 | 5999 | 2026-10-30T00:00:00Z | 0.0000 | 210.050000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6135 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-10-30T00:00:00Z | 3245.7986 | 210.050000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-NVDA-b4 | 5999 | 2026-10-29T20:15:00Z | 1082.5281 | 210.910000 | 11415.80 | 0.00 | liquidated | 0.00 | 5551 |
| D facility | aave-v4-base-equities-hub-NVDA-b4 | 5999 | 2026-10-29T20:15:00Z | 676.5801 | 210.910000 | 7134.87 | 0.00 | liquidated | 0.00 | 5551 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/NVDA/4 | 5999 | 2026-10-29T20:00:00Z | 0.0000 | 213.640000 | 0.00 | 0.00 | unresolved | 16800000.00 | 6135 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-10-29T20:00:00Z | 3191.2563 | 213.640000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-11-03

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-11-04T01:00:00Z | 0.0000 | 143.530000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6145 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-04T01:00:00Z | 0.0000 | 143.530000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6145 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-11-04T01:00:00Z | 1450.4836 | 143.530000 | 24972.28 | 187.36 | liquidated | 0.00 | 5559 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-04T01:00:00Z | 604.3681 | 143.530000 | 10405.12 | 78.07 | liquidated | 0.00 | 5559 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-11-04T14:30:00Z | 5761.5211 | 142.000000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-04T14:30:00Z | 2400.6338 | 142.000000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-11-04T01:00:00Z | 0.0000 | 143.530000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6145 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-04T01:00:00Z | 0.0000 | 143.530000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6145 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-11-04T00:00:00Z | 1067.1207 | 145.030000 | 7738.22 | 0.00 | liquidated | 0.00 | 5617 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-11-04T00:00:00Z | 444.6336 | 145.030000 | 3224.26 | 0.00 | liquidated | 0.00 | 5617 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-11-04T00:00:00Z | 0.0000 | 145.180000 | 0.00 | 0.00 | unresolved | 10440000.00 | 6145 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-04T00:00:00Z | 0.0000 | 145.180000 | 0.00 | 0.00 | unresolved | 4350000.00 | 6145 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-11-03

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-11-04T01:00:00Z | 5089.0497 | 133.970000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-04T01:00:00Z | 2035.6199 | 133.970000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-11-04T01:00:00Z | 1283.0343 | 133.970000 | 20618.10 | 292.20 | liquidated | 0.00 | 5394 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-04T01:00:00Z | 513.2137 | 133.970000 | 8247.24 | 116.88 | liquidated | 0.00 | 5394 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | 10 untouched (LTV 4999-5999 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-11-04T01:00:00Z | 5089.0497 | 133.970000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-04T01:00:00Z | 2035.6199 | 133.970000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-11-04T00:00:00Z | 988.0706 | 134.820000 | 6660.58 | 0.00 | liquidated | 0.00 | 5428 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-11-04T00:00:00Z | 395.2282 | 134.820000 | 2664.23 | 0.00 | liquidated | 0.00 | 5428 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-11-04T00:00:00Z | 5050.9705 | 134.980000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-04T00:00:00Z | 2020.3882 | 134.980000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight TSLA 2026-11-03

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/TSLA/3 | 5749 | 2026-11-04T02:45:00Z | 0.0000 | 381.340000 | 0.00 | 0.00 | unresolved | 16215000.00 | 6033 |
| A frozen feed | kamino-xstocks/TSLA/4 | 5999 | 2026-11-04T01:00:00Z | 0.0000 | 391.120000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6295 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-11-04T02:45:00Z | 1713.3594 | 381.340000 | 78372.50 | 8624.51 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-11-04T01:00:00Z | 1743.1478 | 391.120000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/TSLA/3 | 5749 | 2026-11-04T02:45:00Z | 928.3349 | 381.340000 | 42463.90 | 4672.94 | liquidated | 0.00 | 5522 |
| A-partial restore-to-target | kamino-xstocks/TSLA/4 | 5999 | 2026-11-04T01:00:00Z | 1118.9629 | 391.120000 | 52496.28 | 5776.96 | liquidated | 0.00 | 5663 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-11-04T02:45:00Z | 386.8062 | 381.340000 | 17693.29 | 442.51 | liquidated | 0.00 | 5522 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-11-04T01:00:00Z | 466.2345 | 391.120000 | 21873.45 | 547.06 | liquidated | 0.00 | 5663 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/TSLA/3 | 5749 | 2026-11-04T14:30:00Z | 4128.7361 | 379.800000 | 188094.00 | 4704.28 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/TSLA/4 | 5999 | 2026-11-04T14:30:00Z | 4308.2464 | 379.800000 | 196272.00 | 4908.81 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-11-04T14:30:00Z | 1720.3067 | 379.800000 | 78372.50 | 1960.11 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-11-04T14:30:00Z | 1795.1026 | 379.800000 | 81780.00 | 2045.34 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/TSLA/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6033 |
| C static LTV cap | kamino-xstocks/TSLA/4 | 5999 | 2026-11-04T01:00:00Z | 0.0000 | 391.120000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6295 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6033 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-11-04T01:00:00Z | 1743.1478 | 391.120000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-TSLA-b3 | 5749 | 2026-11-04T02:45:00Z | 765.9906 | 381.340000 | 14605.14 | 0.00 | liquidated | 0.00 | 5522 |
| D facility | kamino-xstocks-TSLA-b4 | 5999 | 2026-11-03T21:15:00Z | 769.1748 | 397.780000 | 15298.11 | 0.00 | liquidated | 0.00 | 5760 |
| D facility | aave-v4-base-equities-hub-TSLA-b3 | 5749 | 2026-11-04T02:45:00Z | 319.1627 | 381.340000 | 6085.47 | 0.00 | liquidated | 0.00 | 5522 |
| D facility | aave-v4-base-equities-hub-TSLA-b4 | 5999 | 2026-11-03T21:15:00Z | 320.4895 | 397.780000 | 6374.21 | 0.00 | liquidated | 0.00 | 5760 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/TSLA/3 | 5749 | 2026-11-04T02:45:00Z | 0.0000 | 381.340000 | 0.00 | 0.00 | unresolved | 16215000.00 | 6033 |
| E 24/7 continuous | kamino-xstocks/TSLA/4 | 5999 | 2026-11-03T21:00:00Z | 0.0000 | 398.190000 | 0.00 | 0.00 | unresolved | 25200000.00 | 6295 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/3 | 5749 | 2026-11-04T02:45:00Z | 1713.3594 | 381.340000 | 78372.50 | 8624.51 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-11-03T21:00:00Z | 1712.1976 | 398.190000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-11-11

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/3 | 5749 | 2026-11-12T13:15:00Z | 0.0000 | 129.850000 | 0.00 | 0.00 | unresolved | 862500.00 | 6030 |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-11-12T01:00:00Z | 0.0000 | 134.320000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6292 |
| A frozen feed | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-11-12T13:15:00Z | 0.0000 | 129.850000 | 0.00 | 0.00 | unresolved | 359375.00 | 6030 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-12T01:00:00Z | 0.0000 | 134.320000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6292 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/3 | 5749 | 2026-11-12T13:15:00Z | 1425.5382 | 129.850000 | 22203.61 | 166.59 | liquidated | 0.00 | 5496 |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-11-12T01:00:00Z | 1566.4563 | 134.320000 | 25238.39 | 189.36 | liquidated | 0.00 | 5685 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-11-12T13:15:00Z | 593.9742 | 129.850000 | 9251.50 | 69.41 | liquidated | 0.00 | 5496 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-12T01:00:00Z | 652.6901 | 134.320000 | 10515.99 | 78.90 | liquidated | 0.00 | 5685 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/3 | 5749 | 2026-11-12T14:30:00Z | 6034.3800 | 129.930000 | 94047.00 | 705.64 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-11-12T14:30:00Z | 6296.7444 | 129.930000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-11-12T14:30:00Z | 2514.3250 | 129.930000 | 39186.25 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-12T14:30:00Z | 2623.6435 | 129.930000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6030 |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-11-12T01:00:00Z | 0.0000 | 134.320000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6292 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6030 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-12T01:00:00Z | 0.0000 | 134.320000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6292 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b3 | 5749 | 2026-11-12T13:15:00Z | 1160.9163 | 130.000000 | 7545.95 | 0.00 | liquidated | 0.00 | 5502 |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-11-11T22:00:00Z | 1120.1709 | 136.070000 | 7621.08 | 0.00 | liquidated | 0.00 | 5759 |
| D facility | aave-v4-base-equities-hub-COIN-b3 | 5749 | 2026-11-12T13:15:00Z | 483.7151 | 130.000000 | 3144.14 | 0.00 | liquidated | 0.00 | 5502 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-11-11T22:00:00Z | 466.7379 | 136.070000 | 3175.45 | 0.00 | liquidated | 0.00 | 5759 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/3 | 5749 | 2026-11-12T13:15:00Z | 0.0000 | 129.850000 | 0.00 | 0.00 | unresolved | 862500.00 | 6030 |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-11-11T21:00:00Z | 0.0000 | 136.250000 | 0.00 | 0.00 | unresolved | 12600000.00 | 6292 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/3 | 5749 | 2026-11-12T13:15:00Z | 0.0000 | 129.850000 | 0.00 | 0.00 | unresolved | 359375.00 | 6030 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-11T21:00:00Z | 0.0000 | 136.250000 | 0.00 | 0.00 | unresolved | 5250000.00 | 6292 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-11-11

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-11-12T05:45:00Z | 5575.3263 | 117.190000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-11-12T01:00:00Z | 5665.9187 | 120.330000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-12T05:45:00Z | 2230.1305 | 117.190000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-12T01:00:00Z | 2266.3674 | 120.330000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-11-12T05:45:00Z | 1246.0612 | 117.190000 | 17515.91 | 248.24 | liquidated | 0.00 | 5647 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-11-12T01:00:00Z | 1487.6182 | 120.330000 | 21471.79 | 304.30 | liquidated | 0.00 | 5799 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-12T05:45:00Z | 498.4245 | 117.190000 | 7006.36 | 99.29 | liquidated | 0.00 | 5647 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-12T01:00:00Z | 595.0473 | 120.330000 | 8588.71 | 121.72 | liquidated | 0.00 | 5799 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-11-12T14:30:00Z | 5725.3110 | 114.120000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-11-12T14:30:00Z | 5974.2376 | 114.120000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-12T14:30:00Z | 2290.1244 | 114.120000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-12T14:30:00Z | 2389.6950 | 114.120000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6164 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-11-12T01:00:00Z | 5665.9187 | 120.330000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6164 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-12T01:00:00Z | 2266.3674 | 120.330000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-11-12T05:45:00Z | 1034.4375 | 117.130000 | 6058.18 | 0.00 | liquidated | 0.00 | 5645 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-11-11T21:45:00Z | 1026.6714 | 122.300000 | 6278.09 | 0.00 | liquidated | 0.00 | 5894 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-11-12T05:45:00Z | 413.7750 | 117.130000 | 2423.27 | 0.00 | liquidated | 0.00 | 5645 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-11-11T21:45:00Z | 410.6685 | 122.300000 | 2511.23 | 0.00 | liquidated | 0.00 | 5894 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-11-12T05:45:00Z | 5575.3263 | 117.190000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-11-11T21:45:00Z | 5576.9325 | 122.250000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-12T05:45:00Z | 2230.1305 | 117.190000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-11T21:45:00Z | 2230.7730 | 122.250000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight NVDA 2026-11-11

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/NVDA/1 | 5249 | 2026-11-12T14:30:00Z | 6307.3547 | 151.330000 | 114492.00 | 8781.32 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/NVDA/2 | 5499 | 2026-11-12T01:00:00Z | 6287.7696 | 159.030000 | 119944.00 | 9199.48 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/NVDA/3 | 5749 | 2026-11-12T01:00:00Z | 0.0000 | 159.030000 | 0.00 | 0.00 | unresolved | 12420000.00 | 6615 |
| A frozen feed | kamino-xstocks/NVDA/4 | 5999 | 2026-11-12T01:00:00Z | 0.0000 | 159.030000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6902 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/1 | 5249 | 2026-11-12T14:30:00Z | 3942.0967 | 151.330000 | 71557.50 | 5488.32 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/2 | 5499 | 2026-11-12T01:00:00Z | 3929.8560 | 159.030000 | 74965.00 | 5749.67 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-12T01:00:00Z | 4108.4858 | 159.030000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-12T01:00:00Z | 4287.1156 | 159.030000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| A frozen feed | 2 untouched (LTV 4999-4999 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/NVDA/1 | 5249 | 2026-11-12T14:30:00Z | 1470.8463 | 151.330000 | 26699.01 | 556.45 | liquidated | 0.00 | 5511 |
| A-partial restore-to-target | kamino-xstocks/NVDA/2 | 5499 | 2026-11-12T01:00:00Z | 1418.6241 | 159.030000 | 27061.33 | 564.00 | liquidated | 0.00 | 5792 |
| A-partial restore-to-target | kamino-xstocks/NVDA/3 | 5749 | 2026-11-12T01:00:00Z | 2180.7068 | 159.030000 | 41598.64 | 3190.53 | liquidated | 0.00 | 5792 |
| A-partial restore-to-target | kamino-xstocks/NVDA/4 | 5999 | 2026-11-12T01:00:00Z | 2942.7896 | 159.030000 | 56135.95 | 4305.52 | liquidated | 0.00 | 5792 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/1 | 5249 | 2026-11-12T14:30:00Z | 919.2789 | 151.330000 | 16686.88 | 347.78 | liquidated | 0.00 | 5511 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/2 | 5499 | 2026-11-12T01:00:00Z | 886.6400 | 159.030000 | 16913.33 | 352.50 | liquidated | 0.00 | 5792 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-12T01:00:00Z | 1362.9417 | 159.030000 | 25999.15 | 541.87 | liquidated | 0.00 | 5792 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-12T01:00:00Z | 1839.2435 | 159.030000 | 35084.97 | 2690.95 | liquidated | 0.00 | 5792 |
| A-partial restore-to-target | 2 untouched (LTV 4999-4999 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/NVDA/1 | 5249 | 2026-11-12T14:30:00Z | 6320.9297 | 151.005000 | 114492.00 | 2386.23 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/NVDA/2 | 5499 | 2026-11-12T14:30:00Z | 6621.9264 | 151.005000 | 119944.00 | 2499.86 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/NVDA/3 | 5749 | 2026-11-12T14:30:00Z | 6922.9230 | 151.005000 | 125396.00 | 2613.49 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/NVDA/4 | 5999 | 2026-11-12T14:30:00Z | 7223.9197 | 151.005000 | 130848.00 | 2727.12 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/1 | 5249 | 2026-11-12T14:30:00Z | 3950.5811 | 151.005000 | 71557.50 | 1491.39 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/2 | 5499 | 2026-11-12T14:30:00Z | 4138.7040 | 151.005000 | 74965.00 | 1562.41 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-12T14:30:00Z | 4326.8269 | 151.005000 | 78372.50 | 1633.43 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-12T14:30:00Z | 4514.9498 | 151.005000 | 81780.00 | 1704.45 | liquidated | 0.00 | 0 |
| B blocked until open | 2 untouched (LTV 4999-4999 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/NVDA/1 | 5249 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6040 |
| C static LTV cap | kamino-xstocks/NVDA/2 | 5499 | 2026-11-12T01:00:00Z | 6287.7696 | 159.030000 | 119944.00 | 9199.48 | liquidated | 0.00 | 0 |
| C static LTV cap | kamino-xstocks/NVDA/3 | 5749 | 2026-11-12T01:00:00Z | 0.0000 | 159.030000 | 0.00 | 0.00 | unresolved | 12420000.00 | 6615 |
| C static LTV cap | kamino-xstocks/NVDA/4 | 5999 | 2026-11-12T01:00:00Z | 0.0000 | 159.030000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6902 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/1 | 5249 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6040 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/2 | 5499 | 2026-11-12T01:00:00Z | 3929.8560 | 159.030000 | 74965.00 | 5749.67 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-12T01:00:00Z | 4108.4858 | 159.030000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-12T01:00:00Z | 4287.1156 | 159.030000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| C static LTV cap | 2 untouched (LTV 4999-4999 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-NVDA-b1 | 5249 | 2026-11-12T14:30:00Z | 0.0000 | 151.005000 | 0.00 | 0.00 | unresolved | 0.00 | 6040 |
| D facility | kamino-xstocks-NVDA-b2 | 5499 | 2026-11-11T23:15:00Z | 1241.3615 | 158.220000 | 9820.41 | 0.00 | liquidated | 0.00 | 5762 |
| D facility | kamino-xstocks-NVDA-b3 | 5749 | 2026-11-11T22:30:00Z | 1756.7345 | 159.500000 | 14009.95 | 0.00 | liquidated | 0.00 | 5809 |
| D facility | kamino-xstocks-NVDA-b4 | 5999 | 2026-11-11T22:00:00Z | 1577.4598 | 168.530000 | 13292.46 | 0.00 | unresolved | 11672812.12 | 6138 |
| D facility | aave-v4-base-equities-hub-NVDA-b1 | 5249 | 2026-11-12T14:30:00Z | 0.0000 | 151.005000 | 0.00 | 0.00 | unresolved | 0.00 | 6040 |
| D facility | aave-v4-base-equities-hub-NVDA-b2 | 5499 | 2026-11-11T23:15:00Z | 775.8509 | 158.220000 | 6137.75 | 0.00 | liquidated | 0.00 | 5762 |
| D facility | aave-v4-base-equities-hub-NVDA-b3 | 5749 | 2026-11-11T22:30:00Z | 1097.9590 | 159.500000 | 8756.22 | 0.00 | liquidated | 0.00 | 5809 |
| D facility | aave-v4-base-equities-hub-NVDA-b4 | 5999 | 2026-11-11T22:00:00Z | 985.9123 | 168.530000 | 8307.79 | 0.00 | unresolved | 7295507.57 | 6138 |
| D facility | 2 untouched (LTV 4999-4999 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/NVDA/1 | 5249 | 2026-11-12T14:30:00Z | 6307.3547 | 151.330000 | 114492.00 | 8781.32 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/NVDA/2 | 5499 | 2026-11-11T23:15:00Z | 6319.5601 | 158.230000 | 119944.00 | 9199.48 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/NVDA/3 | 5749 | 2026-11-11T22:30:00Z | 0.0000 | 159.630000 | 0.00 | 0.00 | unresolved | 14720000.00 | 6615 |
| E 24/7 continuous | kamino-xstocks/NVDA/4 | 5999 | 2026-11-11T22:00:00Z | 0.0000 | 168.520000 | 0.00 | 0.00 | unresolved | 15840000.00 | 6902 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/1 | 5249 | 2026-11-12T14:30:00Z | 3942.0967 | 151.330000 | 71557.50 | 5488.32 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/2 | 5499 | 2026-11-11T23:15:00Z | 3949.7250 | 158.230000 | 74965.00 | 5749.67 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-11T22:30:00Z | 4093.0432 | 159.630000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-11T22:00:00Z | 4045.6919 | 168.520000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 2 untouched (LTV 4999-4999 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-11-23

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-11-24T02:00:00Z | 0.0000 | 108.590000 | 0.00 | 0.00 | unresolved | 9000000.00 | 6088 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-24T02:00:00Z | 0.0000 | 108.590000 | 0.00 | 0.00 | unresolved | 3750000.00 | 6088 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-11-24T02:00:00Z | 1706.2694 | 108.590000 | 22224.92 | 166.75 | liquidated | 0.00 | 5571 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-24T02:00:00Z | 710.9456 | 108.590000 | 9260.38 | 69.48 | liquidated | 0.00 | 5571 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-11-24T14:30:00Z | 7631.8656 | 107.200000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-24T14:30:00Z | 3179.9440 | 107.200000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6088 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6088 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-11-23T23:45:00Z | 1397.2040 | 108.660000 | 7591.00 | 0.00 | liquidated | 0.00 | 5574 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-11-23T23:45:00Z | 582.1683 | 108.660000 | 3162.92 | 0.00 | liquidated | 0.00 | 5574 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-11-23T23:45:00Z | 0.0000 | 108.680000 | 0.00 | 0.00 | unresolved | 10620000.00 | 6088 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-23T23:45:00Z | 0.0000 | 108.680000 | 0.00 | 0.00 | unresolved | 4425000.00 | 6088 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-11-23

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-11-24T10:30:00Z | 8079.2939 | 80.870000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-11-24T02:00:00Z | 8088.0242 | 84.295000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-24T10:30:00Z | 3231.7175 | 80.870000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-24T02:00:00Z | 3235.2096 | 84.295000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-11-24T10:30:00Z | 1798.4864 | 80.870000 | 17446.06 | 247.25 | liquidated | 0.00 | 5408 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-11-24T02:00:00Z | 1821.7649 | 84.295000 | 18420.31 | 261.06 | liquidated | 0.00 | 5637 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-24T10:30:00Z | 719.3945 | 80.870000 | 6978.42 | 98.90 | liquidated | 0.00 | 5408 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-24T02:00:00Z | 728.7059 | 84.295000 | 7368.12 | 104.42 | liquidated | 0.00 | 5637 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-11-24T14:30:00Z | 8290.1264 | 82.240000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-24T14:30:00Z | 3316.0505 | 82.240000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6157 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6157 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-11-24T10:45:00Z | 1566.3391 | 80.497000 | 6304.28 | 0.00 | liquidated | 0.00 | 5383 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-11-23T23:45:00Z | 1490.9451 | 84.353000 | 6288.28 | 0.00 | liquidated | 0.00 | 5641 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-11-24T10:45:00Z | 626.5356 | 80.497000 | 2521.71 | 0.00 | liquidated | 0.00 | 5383 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-11-23T23:45:00Z | 596.3780 | 84.353000 | 2515.31 | 0.00 | liquidated | 0.00 | 5641 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-11-24T10:30:00Z | 8079.2939 | 80.870000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-11-24T02:00:00Z | 8088.0242 | 84.295000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-24T10:30:00Z | 3231.7175 | 80.870000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-24T02:00:00Z | 3235.2096 | 84.295000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight NVDA 2026-11-23

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/NVDA/3 | 5749 | 2026-11-24T10:00:00Z | 0.0000 | 157.810000 | 0.00 | 0.00 | healthy | 0.00 | 5965 |
| A frozen feed | kamino-xstocks/NVDA/4 | 5999 | 2026-11-24T02:15:00Z | 0.0000 | 164.950000 | 0.00 | 0.00 | unresolved | 11760000.00 | 6224 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-24T10:00:00Z | 4140.2477 | 157.810000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-24T02:15:00Z | 4133.2525 | 164.950000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/NVDA/3 | 5749 | 2026-11-24T10:00:00Z | 1509.1008 | 157.810000 | 28566.40 | 595.37 | liquidated | 0.00 | 5455 |
| A-partial restore-to-target | kamino-xstocks/NVDA/4 | 5999 | 2026-11-24T02:15:00Z | 1479.2571 | 164.950000 | 29268.39 | 610.00 | liquidated | 0.00 | 5702 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-24T10:00:00Z | 943.1880 | 157.810000 | 17854.00 | 372.11 | liquidated | 0.00 | 5455 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-24T02:15:00Z | 924.5357 | 164.950000 | 18292.74 | 381.25 | liquidated | 0.00 | 5702 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/NVDA/4 | 5999 | 2026-11-24T14:30:00Z | 6856.3670 | 159.100000 | 130848.00 | 2727.12 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-24T14:30:00Z | 4285.2294 | 159.100000 | 81780.00 | 1704.45 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/NVDA/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6224 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/4 | 5999 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6224 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-NVDA-b3 | 5749 | 2026-11-24T10:00:00Z | 1240.5778 | 157.860000 | 9791.88 | 0.00 | liquidated | 0.00 | 5457 |
| D facility | kamino-xstocks-NVDA-b4 | 5999 | 2026-11-23T21:15:00Z | 1245.3095 | 164.670000 | 10253.25 | 0.00 | liquidated | 0.00 | 5692 |
| D facility | aave-v4-base-equities-hub-NVDA-b3 | 5749 | 2026-11-24T10:00:00Z | 775.3611 | 157.860000 | 6119.92 | 0.00 | liquidated | 0.00 | 5457 |
| D facility | aave-v4-base-equities-hub-NVDA-b4 | 5999 | 2026-11-23T21:15:00Z | 778.3184 | 164.670000 | 6408.28 | 0.00 | liquidated | 0.00 | 5692 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/NVDA/3 | 5749 | 2026-11-24T10:00:00Z | 0.0000 | 157.810000 | 0.00 | 0.00 | healthy | 0.00 | 5965 |
| E 24/7 continuous | kamino-xstocks/NVDA/4 | 5999 | 2026-11-23T21:15:00Z | 0.0000 | 164.640000 | 0.00 | 0.00 | unresolved | 16560000.00 | 6224 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-24T10:00:00Z | 4140.2477 | 157.810000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-23T21:15:00Z | 4141.0349 | 164.640000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight COIN 2026-11-24

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/COIN/4 | 5999 | 2026-11-25T01:00:00Z | 0.0000 | 102.180000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6258 |
| A frozen feed | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-25T01:00:00Z | 0.0000 | 102.180000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6258 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/COIN/4 | 5999 | 2026-11-25T01:00:00Z | 1810.6766 | 102.180000 | 22192.67 | 166.51 | liquidated | 0.00 | 5727 |
| A-partial restore-to-target | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-25T01:00:00Z | 754.4486 | 102.180000 | 9246.94 | 69.38 | liquidated | 0.00 | 5727 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/COIN/4 | 5999 | 2026-11-25T14:30:00Z | 8338.1165 | 98.120000 | 98136.00 | 736.32 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-25T14:30:00Z | 3474.2152 | 98.120000 | 40890.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/COIN/4 | 5999 | 2026-11-25T01:00:00Z | 0.0000 | 102.180000 | 0.00 | 0.00 | unresolved | 9720000.00 | 6258 |
| C static LTV cap | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-25T01:00:00Z | 0.0000 | 102.180000 | 0.00 | 0.00 | unresolved | 4050000.00 | 6258 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-COIN-b4 | 5999 | 2026-11-24T21:15:00Z | 1488.8607 | 102.210000 | 7608.82 | 0.00 | liquidated | 0.00 | 5729 |
| D facility | aave-v4-base-equities-hub-COIN-b4 | 5999 | 2026-11-24T21:15:00Z | 620.3586 | 102.210000 | 3170.34 | 0.00 | liquidated | 0.00 | 5729 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/COIN/4 | 5999 | 2026-11-25T00:00:00Z | 0.0000 | 102.340000 | 0.00 | 0.00 | unresolved | 10440000.00 | 6258 |
| E 24/7 continuous | aave-v4-base-equities-hub/COIN/4 | 5999 | 2026-11-25T00:00:00Z | 0.0000 | 102.340000 | 0.00 | 0.00 | unresolved | 4350000.00 | 6258 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight MSTR 2026-11-24

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/MSTR/3 | 5749 | 2026-11-25T14:00:00Z | 8829.8353 | 73.996000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| A frozen feed | kamino-xstocks/MSTR/4 | 5999 | 2026-11-25T01:00:00Z | 8802.1586 | 77.456000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-25T14:00:00Z | 3531.9341 | 73.996000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-25T01:00:00Z | 3520.8634 | 77.456000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/MSTR/3 | 5749 | 2026-11-25T14:00:00Z | 2055.7285 | 73.996000 | 18246.38 | 258.59 | liquidated | 0.00 | 5478 |
| A-partial restore-to-target | kamino-xstocks/MSTR/4 | 5999 | 2026-11-25T01:00:00Z | 1981.9307 | 77.456000 | 18413.92 | 260.97 | liquidated | 0.00 | 5734 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-25T14:00:00Z | 822.2914 | 73.996000 | 7298.55 | 103.43 | liquidated | 0.00 | 5478 |
| A-partial restore-to-target | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-25T01:00:00Z | 792.7722 | 77.456000 | 7365.57 | 104.38 | liquidated | 0.00 | 5734 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/MSTR/3 | 5749 | 2026-11-25T14:30:00Z | 8794.8916 | 74.290000 | 78372.50 | 1110.73 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/MSTR/4 | 5999 | 2026-11-25T14:30:00Z | 9177.2782 | 74.290000 | 81780.00 | 1159.02 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-25T14:30:00Z | 3517.9566 | 74.290000 | 31349.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-25T14:30:00Z | 3670.9112 | 74.290000 | 32712.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6002 |
| C static LTV cap | kamino-xstocks/MSTR/4 | 5999 | 2026-11-25T01:00:00Z | 8802.1586 | 77.456000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6002 |
| C static LTV cap | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-25T01:00:00Z | 3520.8634 | 77.456000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-MSTR-b3 | 5749 | 2026-11-25T14:00:00Z | 1669.4873 | 74.098000 | 6185.28 | 0.00 | liquidated | 0.00 | 5485 |
| D facility | kamino-xstocks-MSTR-b4 | 5999 | 2026-11-24T21:15:00Z | 1702.3242 | 77.189000 | 6570.03 | 0.00 | liquidated | 0.00 | 5714 |
| D facility | aave-v4-base-equities-hub-MSTR-b3 | 5749 | 2026-11-25T14:00:00Z | 667.7949 | 74.098000 | 2474.11 | 0.00 | liquidated | 0.00 | 5485 |
| D facility | aave-v4-base-equities-hub-MSTR-b4 | 5999 | 2026-11-24T21:15:00Z | 680.9297 | 77.189000 | 2628.01 | 0.00 | liquidated | 0.00 | 5714 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/MSTR/3 | 5749 | 2026-11-25T14:00:00Z | 8829.8353 | 73.996000 | 78372.50 | 34106.04 | liquidated | 0.00 | 0 |
| E 24/7 continuous | kamino-xstocks/MSTR/4 | 5999 | 2026-11-24T21:15:00Z | 8816.6147 | 77.329000 | 81780.00 | 35588.91 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/3 | 5749 | 2026-11-25T14:00:00Z | 3531.9341 | 73.996000 | 31349.00 | 13642.41 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/MSTR/4 | 5999 | 2026-11-24T21:15:00Z | 3526.6458 | 77.329000 | 32712.00 | 14235.56 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight NVDA 2026-11-24

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/NVDA/3 | 5749 | 2026-11-25T07:45:00Z | 0.0000 | 148.670000 | 0.00 | 0.00 | unresolved | 6210000.00 | 6201 |
| A frozen feed | kamino-xstocks/NVDA/4 | 5999 | 2026-11-25T01:00:00Z | 0.0000 | 152.020000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6471 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-25T07:45:00Z | 4394.7837 | 148.670000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| A frozen feed | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-25T01:00:00Z | 4484.8046 | 152.020000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| A frozen feed | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/NVDA/3 | 5749 | 2026-11-25T07:45:00Z | 1589.6641 | 148.670000 | 28348.59 | 590.83 | liquidated | 0.00 | 5676 |
| A-partial restore-to-target | kamino-xstocks/NVDA/4 | 5999 | 2026-11-25T01:00:00Z | 1973.7173 | 152.020000 | 35990.55 | 2760.40 | liquidated | 0.00 | 5803 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-25T07:45:00Z | 993.5400 | 148.670000 | 17717.87 | 369.27 | liquidated | 0.00 | 5676 |
| A-partial restore-to-target | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-25T01:00:00Z | 1233.5733 | 152.020000 | 22494.09 | 468.81 | liquidated | 0.00 | 5803 |
| A-partial restore-to-target | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/NVDA/3 | 5749 | 2026-11-25T14:30:00Z | 7256.6708 | 144.060000 | 125396.00 | 2613.49 | liquidated | 0.00 | 0 |
| B blocked until open | kamino-xstocks/NVDA/4 | 5999 | 2026-11-25T14:30:00Z | 7572.1782 | 144.060000 | 130848.00 | 2727.12 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-25T14:30:00Z | 4535.4192 | 144.060000 | 78372.50 | 1633.43 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-25T14:30:00Z | 4732.6114 | 144.060000 | 81780.00 | 1704.45 | liquidated | 0.00 | 0 |
| B blocked until open | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/NVDA/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6201 |
| C static LTV cap | kamino-xstocks/NVDA/4 | 5999 | 2026-11-25T01:00:00Z | 0.0000 | 152.020000 | 0.00 | 0.00 | unresolved | 12960000.00 | 6471 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/3 | 5749 | - | 0.0000 | - | 0.00 | 0.00 | unresolved | 0.00 | 6201 |
| C static LTV cap | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-25T01:00:00Z | 4484.8046 | 152.020000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| C static LTV cap | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-NVDA-b3 | 5749 | 2026-11-25T07:45:00Z | 1314.7911 | 148.640000 | 9771.52 | 0.00 | liquidated | 0.00 | 5674 |
| D facility | kamino-xstocks-NVDA-b4 | 5999 | 2026-11-24T21:15:00Z | 1427.6033 | 153.980000 | 10991.11 | 0.00 | liquidated | 0.00 | 5878 |
| D facility | aave-v4-base-equities-hub-NVDA-b3 | 5749 | 2026-11-25T07:45:00Z | 821.7444 | 148.640000 | 6107.20 | 0.00 | liquidated | 0.00 | 5674 |
| D facility | aave-v4-base-equities-hub-NVDA-b4 | 5999 | 2026-11-24T21:15:00Z | 892.2521 | 153.980000 | 6869.44 | 0.00 | liquidated | 0.00 | 5878 |
| D facility | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/NVDA/3 | 5749 | 2026-11-25T07:45:00Z | 0.0000 | 148.670000 | 0.00 | 0.00 | unresolved | 6210000.00 | 6201 |
| E 24/7 continuous | kamino-xstocks/NVDA/4 | 5999 | 2026-11-24T21:15:00Z | 0.0000 | 154.010000 | 0.00 | 0.00 | unresolved | 16560000.00 | 6471 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/3 | 5749 | 2026-11-25T07:45:00Z | 4394.7837 | 148.670000 | 78372.50 | 6011.02 | liquidated | 0.00 | 0 |
| E 24/7 continuous | aave-v4-base-equities-hub/NVDA/4 | 5999 | 2026-11-24T21:15:00Z | 4426.8553 | 154.010000 | 81780.00 | 6272.37 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 6 untouched (LTV 4999-5499 bp) | - | - | - | - | - | - | healthy | - | - |

#### Weeknight TSLA 2026-11-24

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | kamino-xstocks/TSLA/4 | 5999 | 2026-11-25T01:00:00Z | 0.0000 | 383.500000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6229 |
| A frozen feed | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-11-25T01:00:00Z | 1777.7835 | 383.500000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| A frozen feed | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| A-partial restore-to-target | kamino-xstocks/TSLA/4 | 5999 | 2026-11-25T01:00:00Z | 980.0526 | 383.500000 | 45083.49 | 4961.22 | liquidated | 0.00 | 5692 |
| A-partial restore-to-target | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-11-25T01:00:00Z | 408.3552 | 383.500000 | 18784.79 | 469.81 | liquidated | 0.00 | 5692 |
| A-partial restore-to-target | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| B blocked until open | kamino-xstocks/TSLA/4 | 5999 | 2026-11-25T14:30:00Z | 4416.2098 | 370.515000 | 196272.00 | 4908.81 | liquidated | 0.00 | 0 |
| B blocked until open | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-11-25T14:30:00Z | 1840.0874 | 370.515000 | 81780.00 | 2045.34 | liquidated | 0.00 | 0 |
| B blocked until open | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| C static LTV cap | kamino-xstocks/TSLA/4 | 5999 | 2026-11-25T01:00:00Z | 0.0000 | 383.500000 | 0.00 | 0.00 | unresolved | 19440000.00 | 6229 |
| C static LTV cap | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-11-25T01:00:00Z | 1777.7835 | 383.500000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| C static LTV cap | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | kamino-xstocks-TSLA-b4 | 5999 | 2026-11-24T21:15:00Z | 802.7931 | 383.740000 | 15403.19 | 0.00 | liquidated | 0.00 | 5696 |
| D facility | aave-v4-base-equities-hub-TSLA-b4 | 5999 | 2026-11-24T21:15:00Z | 334.4971 | 383.740000 | 6417.99 | 0.00 | liquidated | 0.00 | 5696 |
| D facility | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |
| E 24/7 continuous | kamino-xstocks/TSLA/4 | 5999 | 2026-11-24T21:00:00Z | 0.0000 | 384.620000 | 0.00 | 0.00 | unresolved | 25200000.00 | 6229 |
| E 24/7 continuous | aave-v4-base-equities-hub/TSLA/4 | 5999 | 2026-11-24T21:00:00Z | 1772.6067 | 384.620000 | 81780.00 | 8999.49 | liquidated | 0.00 | 0 |
| E 24/7 continuous | 8 untouched (LTV 4999-5749 bp) | - | - | - | - | - | - | healthy | - | - |

#### Synthetic shock moderate_shock

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | pos-1 | 7500 | 2026-02-09T01:00:00Z | 34.6891 | 92.000000 | 191.40 | 0.00 | liquidated | 0.00 | 0 |
| A frozen feed | pos-2 | 7500 | 2026-02-09T01:00:00Z | 34.6891 | 92.000000 | 191.40 | 0.00 | liquidated | 0.00 | 0 |
| A frozen feed | pos-3 | 7500 | 2026-02-09T01:00:00Z | 34.6891 | 92.000000 | 191.40 | 0.00 | liquidated | 0.00 | 0 |
| A-partial restore-to-target | pos-1 | 7500 | 2026-02-09T01:00:00Z | 13.7280 | 92.000000 | 75.74 | 0.00 | liquidated | 0.00 | 7499 |
| A-partial restore-to-target | pos-2 | 7500 | 2026-02-09T01:00:00Z | 13.7280 | 92.000000 | 75.74 | 0.00 | liquidated | 0.00 | 7499 |
| A-partial restore-to-target | pos-3 | 7500 | 2026-02-09T01:00:00Z | 13.7280 | 92.000000 | 75.74 | 0.00 | liquidated | 0.00 | 7499 |
| B blocked until open | pos-1 | 7500 | 2026-02-09T15:00:00Z | 34.6891 | 92.000000 | 191.40 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | pos-2 | 7500 | 2026-02-09T15:00:00Z | 34.6891 | 92.000000 | 191.40 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | pos-3 | 7500 | 2026-02-09T15:00:00Z | 34.6891 | 92.000000 | 191.40 | 0.00 | liquidated | 0.00 | 0 |
| C static LTV cap | 3 untouched (LTV 6000-6000 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | pos-1 | 7500 | 2026-02-07T12:05:00Z | 11.8577 | 92.000000 | 32.72 | 0.00 | liquidated | 0.00 | 7500 |
| D facility | pos-2 | 7500 | 2026-02-07T12:05:00Z | 11.8577 | 92.000000 | 32.72 | 0.00 | liquidated | 0.00 | 7500 |
| D facility | pos-3 | 7500 | 2026-02-07T12:05:00Z | 11.8577 | 92.000000 | 32.72 | 0.00 | liquidated | 0.00 | 7500 |
| E 24/7 continuous | pos-1 | 7500 | 2026-02-07T12:00:00Z | 34.6891 | 92.000000 | 191.40 | 0.00 | liquidated | 0.00 | 0 |
| E 24/7 continuous | pos-2 | 7500 | 2026-02-07T12:00:00Z | 34.6891 | 92.000000 | 191.40 | 0.00 | liquidated | 0.00 | 0 |
| E 24/7 continuous | pos-3 | 7500 | 2026-02-07T12:00:00Z | 34.6891 | 92.000000 | 191.40 | 0.00 | liquidated | 0.00 | 0 |

#### Synthetic shock severe_shock

| Strategy | Position | LTV before (bp) | Trigger time | Quantity | Price | Penalty | Slippage | Outcome | Exposure (USD-h) | LTV at Monday open (bp) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A frozen feed | pos-1 | 6250 | 2026-02-09T01:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| A frozen feed | pos-2 | 6250 | 2026-02-09T01:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| A frozen feed | pos-3 | 6250 | 2026-02-09T01:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| A frozen feed | pos-4 | 6250 | 2026-02-09T01:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| A frozen feed | pos-5 | 6250 | 2026-02-09T01:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| A-partial restore-to-target | pos-1 | 6250 | 2026-02-09T01:00:00Z | 28.8799 | 80.000000 | 173.11 | 0.00 | liquidated | 0.00 | 6999 |
| A-partial restore-to-target | pos-2 | 6250 | 2026-02-09T01:00:00Z | 28.8799 | 80.000000 | 173.11 | 0.00 | liquidated | 0.00 | 6999 |
| A-partial restore-to-target | pos-3 | 6250 | 2026-02-09T01:00:00Z | 28.8799 | 80.000000 | 173.11 | 0.00 | liquidated | 0.00 | 6999 |
| A-partial restore-to-target | pos-4 | 6250 | 2026-02-09T01:00:00Z | 28.8799 | 80.000000 | 173.11 | 0.00 | liquidated | 0.00 | 6999 |
| A-partial restore-to-target | pos-5 | 6250 | 2026-02-09T01:00:00Z | 28.8799 | 80.000000 | 173.11 | 0.00 | liquidated | 0.00 | 6999 |
| B blocked until open | pos-1 | 6250 | 2026-02-09T15:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | pos-2 | 6250 | 2026-02-09T15:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | pos-3 | 6250 | 2026-02-09T15:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | pos-4 | 6250 | 2026-02-09T15:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| B blocked until open | pos-5 | 6250 | 2026-02-09T15:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| C static LTV cap | 5 untouched (LTV 6000-6000 bp) | - | - | - | - | - | - | healthy | - | - |
| D facility | pos-1 | 6250 | 2026-02-07T12:05:00Z | 24.0740 | 80.000000 | 57.77 | 0.00 | liquidated | 0.00 | 7000 |
| D facility | pos-2 | 6250 | 2026-02-07T12:05:00Z | 24.0740 | 80.000000 | 57.77 | 0.00 | liquidated | 0.00 | 7000 |
| D facility | pos-3 | 6250 | 2026-02-07T12:05:00Z | 26.0000 | 80.000000 | 62.40 | 0.00 | liquidated | 0.00 | 6903 |
| D facility | pos-4 | 6250 | 2026-02-07T12:05:00Z | 26.0000 | 80.000000 | 62.63 | 0.00 | liquidated | 0.00 | 6904 |
| D facility | pos-5 | 6250 | 2026-02-07T12:05:00Z | 26.0000 | 80.000000 | 104.00 | 0.00 | liquidated | 0.00 | 7000 |
| E 24/7 continuous | pos-1 | 6250 | 2026-02-07T12:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| E 24/7 continuous | pos-2 | 6250 | 2026-02-07T12:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| E 24/7 continuous | pos-3 | 6250 | 2026-02-07T12:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| E 24/7 continuous | pos-4 | 6250 | 2026-02-07T12:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |
| E 24/7 continuous | pos-5 | 6250 | 2026-02-07T12:00:00Z | 67.5625 | 80.000000 | 405.00 | 0.00 | liquidated | 0.00 | 0 |

## Data coverage

What the benchmark reads per asset. A stylized (not measured) collateral total comes from positions.yaml; an asset without an exit-depth curve is reported without the impact-dependent baselines (A, A-partial, B, C, E) and keeps the facility D, which has no impact model.

- TSLA: 66 weekends (54 with a perp-reconstructed reference), 251 weeknight closures (205 with one), 9 stressed names in this report; Kraken book depth curve; stylized (not measured) collateral 17000000.00 USD.
- NVDA: 66 weekends (54 with a perp-reconstructed reference), 251 weeknight closures (206 with one), 10 stressed names in this report; Kraken book depth curve; stylized (not measured) collateral 13000000.00 USD.
- META: 66 weekends (53 with a perp-reconstructed reference), 251 weeknight closures (201 with one), 7 stressed names in this report; Kraken book depth curve; stylized (not measured) collateral 4000000.00 USD.
- COIN: 66 weekends (52 with a perp-reconstructed reference), 251 weeknight closures (199 with one), 27 stressed names in this report; Kraken book depth curve; stylized (not measured) collateral 8500000.00 USD.
- MSTR: 66 weekends (51 with a perp-reconstructed reference), 251 weeknight closures (196 with one), 30 stressed names in this report; Kraken book depth curve; stylized (not measured) collateral 7000000.00 USD.

## Chainlink comparison

No comparison with Chainlink can be made: no Chainlink 24/7 data was collected, and testdata holds no Chainlink series. Every 24/7 price in this report is the perp-reconstructed reference.

## Caveats

- Honest framing: today's position book is replayed on historical weekends. It is not what was borrowed on those dates, and some of the weekends predate the markets (before the perp listings and before the tokenized-equity lending markets existed).
- The position book is stylized (not measured): 10 of 11 positions.yaml entries are UNVERIFIED placeholders (market totals and maximum LTVs written without network access; PROVISIONAL D-L7-04). The COIN and MSTR totals are stylized too, of the same order of magnitude as the others (PROVISIONAL D-100). Replace them with measured totals in positions.yaml before any number here is quoted.
- Stress selection is downside-only (D-99): a closure is stressed when the gap or the perp drawdown is at or below the threshold. The upside moves that the first capture counted (for example TSLA +6.87% on 2025-09-12 and NVDA +33% on 2026-11-20) no longer qualify. The Monday gap of NVDA 2026-11-20 is flagged unverified: it cannot be confirmed as a real market move offline (possible corporate action or bad print; PROVISIONAL D-L7-04a).
- One impact snapshot (the Kraken order-book walk captured when the data was collected) is applied to every closure; the interpolation understates impact, so baselines are favoured (D-33). Depth beyond the largest measured sale is held flat, never extrapolated upward. The cliff in that book is real data (see Liquidity cliff).
- Baseline C treats every borrower of a market whose cap is below the liquidation LTV as sitting at the cap; a cap at or above the liquidation LTV leaves the book unchanged (PROVISIONAL D-L15-03).
- Strategies E and D need a perp-reconstructed reference; closures without one show n/a and are left out of the totals. Weekends before 2026-05-02 use 4h candles that leave the first hours after the Friday close and the last hours before the open uncovered.
- A position's token quantity is rounded up to the token unit by one shared rule for every strategy, so its collateral is worth at least its collateral_usd at the Friday close and the bucket at the maximum LTV is not liquidatable by rounding dust (D-94, PROVISIONAL D-L15-04).
- Weeknight closures (Monday to Thursday, regular close to the next regular open) are additional closures. A's feed resumption on a weeknight is 20:00 New York of the close date, the start of the overnight session, the analogue of Sunday 20:00 (PROVISIONAL D-101). The facility acts overnight because the overnight phase is Closed (D-08).
- The facility sells only what restores a position to LLTV minus 500 bp (D-95), and A-partial does the same at Morpho's LIF (D-96); a full sale happens only when restoring is impossible or the position is underwater. D's unresolved count is the positions still above their LLTV at the Monday open price, including every request returned to the venue at the open.
- The COIN and MSTR order books are thin: the COIN book fills only about 60% of a $250k sale and about 15% of $1M, and the MSTR book fills the whole $1M sale only at about 12% impact, so baselines that sell into them walk away or lose heavily; read COIN and MSTR rows as the worst case of the exit depth.
- The COIN and MSTR books were captured on 2026-11-27 at about 17:56 UTC, a different moment from the TSLA, NVDA and META snapshots (2026-11-26 evening UTC): that Friday is the half-day session after Thanksgiving, so its depth is not that of a normal session, and one snapshot per symbol stands for every closure of the run.
- Weeknight perp paths use 4h candles for the older closures and 1h or 15m candles for recent ones; a 4h path leaves intra-night extremes uncovered, so the weeknight drawdowns, triggers and unresolved exposure are understated for those closures.
- Coverage (FR-BL-13) is computed from the benchmark's own book at the window start at two stress drops, the asset's calibrated drop and the 15% sensitivity (D-130); the capacity is the committed share of the asset's total collateral with nothing reserved, and each position's stress sale uses the benchmark's discount cap, backtest.stress_discount_cap_bp = 1000 bp (D-135), clipped by D-106 to below 10000 - (lltvBoost - buffer); the same coverage at the cap's D-106 maximum, the old assumption, is kept as the sensitivity "worst case (cap at its D-106 maximum)" (PROVISIONAL D-122). D+coverage cuts debts to lltvBase only when coverage is below the minimum; existing boost positions are never forced to de-risk (FR-COV-09), which is the residual risk of section 5. The required capacity of section 6 is the lowest capacity level at which the gate opened in every scenario and the three headline conditions held, with the lowest qualifying discount (PROVISIONAL D-122, D-130).
- Highest LTV with zero bad debt is read at the closing price with the LTV rounded down; a bucket built at exactly its LLTV reads one basis point below it (5999 for a 6000 bp market) because the debt is rounded down and the token quantity is rounded up.
- The book holds long collateral, so a Monday gap up is not adverse to it. USD amounts are shown truncated to cents and token amounts to four decimals.

