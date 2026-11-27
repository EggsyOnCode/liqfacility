# testdata MANIFEST

Generated 2026-11-26T23:39:16+00:00 by `scripts/fetch_benchmark.py`. Session logic in America/New_York.
Window 2025-08-24 to 2026-11-26; 66 weekends (2025-08-22 to 2026-11-23).
Weekend = last session of one ISO week to first session of the next, from the Alpaca trading calendar (handles Monday holidays and early closes). Bars and snapshots only.

## Daily feed
Daily bars use feed `sip` (adjustment=raw). Alpaca daily bars are consolidated aggregates, not exchange auction prints.

## Hyperliquid markets (perp dex `xyz`)

| symbol | market | earliest 1d | earliest 4h | earliest 1h | earliest 15m |
|---|---|---|---|---|---|
| TSLA | xyz:TSLA | 2025-11-13 | 2025-11-13 | 2026-05-02 | 2026-10-05 |
| NVDA | xyz:NVDA | 2025-11-12 | 2025-11-12 | 2026-05-02 | 2026-10-05 |
| META | xyz:META | 2025-11-20 | 2025-11-20 | 2026-05-02 | 2026-10-05 |
| COIN | xyz:COIN | 2025-11-25 | 2025-11-25 | 2026-05-02 | 2026-10-05 |
| MSTR | xyz:MSTR | 2025-12-02 | 2025-12-02 | 2026-05-02 | 2026-10-05 |

candleSnapshot serves only the latest 5000 candles per interval; each weekend uses the finest interval whose history reaches its Friday close (15m, then 1h, then 4h). 4h candles are UTC-aligned, so in EST they do not cover the first 3h after the Friday close or the last 2.5h before the Monday open (flag `4h_boundary_coverage`).

## Stress counts (original capture, upside-inclusive; superseded by D-99 below)

| symbol | weekends | with perp | stress (3%) | gap>=3% | dd<=-3% | gap>=5% (SRS) |
|---|---|---|---|---|---|---|
| TSLA | 66 | 54 | 7 | 3 | 4 | 2 |
| NVDA | 66 | 54 | 7 | 4 | 5 | 2 |
| META | 66 | 53 | 7 | 2 | 5 | 1 |

## Exit-depth markets

- TSLA: Kraken `TSLAxUSD`, Jupiter mint `XsDoVfqeBukxuZHWhdvWHBhgEHjGNst4MLodqsJHzoB`
- NVDA: Kraken `NVDAxUSD`, Jupiter mint `Xsc9qvGR1efVDFGLrVsmkzv3qi45LTBjeUKSPmx9qEh`
- META: Kraken `METAxUSD`, Jupiter mint `Xsa62P5mvPszXL1krVUnU5ar38bBSVcWAB6fmPCo5Zu`

## Validation notes

- Cross-source alignment: no weekend has |basis| > 2% between the perp and the Friday close, the Sunday boats VWAP, or the Monday open (columns `basis_*` in `weekends/weekends.csv`). No perp candle gaps in any path file.
- `no_perp_data`: weekends before the xyz listing (TSLA and NVDA before 2025-11-14, META before 2025-11-21). These have gap_pct only; stress for them is gap-based.
- `no_boats_data`: five are Sunday sessions before a Monday holiday (no Blue Ocean session). 2026-03-06 is the DST Sunday: boats opened at 01:00 UTC (21:00 EDT), after the 20:00-21:00 ET window.
- `boats_N_missing_min`: minutes with no prints. Alpaca omits bars with no trades, so these are thin-liquidity minutes, not outages (most frequent for META).
- `4h_boundary_coverage`: weekends before 2026-05-02 use 4h candles (Hyperliquid 5000-candle retention), so the drawdown misses up to 3h after the close and 2.5h before the open.
- Kraken impact curves walk only the visible book (count=500). `filled_fraction < 1` means the sale exceeds total visible bids; `avg_price` is over the filled part.
- Jupiter `ref_price` is the price of a $1k quote; `venue_reported_impact` is Jupiter's own `priceImpactPct`.

## Files

| file | source | endpoint | parameters | retrieved (UTC) | rows |
|---|---|---|---|---|---|
| `weekends/official_prices.csv` | Alpaca Market Data (sip) | `GET https://data.alpaca.markets/v2/stocks/bars` | `{'symbols': 'TSLA,NVDA,META', 'timeframe': '1Day', 'start': '2025-08-19', 'end': '2026-11-26T23:13:06.404785Z', 'feed': 'sip', 'adjustment': 'raw', 'limit': 10000}` | 2026-11-26T23:33:07+00:00 | 963 |
| `weekends/paths/TSLA_2025-11-14.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1763139600000, "endTime": 1763389800000}` | 2026-11-26T23:33:53+00:00 | 15 |
| `weekends/paths/TSLA_2025-11-21.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1763744400000, "endTime": 1763994600000}` | 2026-11-26T23:33:54+00:00 | 15 |
| `weekends/paths/TSLA_2025-11-28.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1764338400000, "endTime": 1764599400000}` | 2026-11-26T23:33:56+00:00 | 16 |
| `weekends/paths/TSLA_2025-12-05.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1764954000000, "endTime": 1765204200000}` | 2026-11-26T23:33:58+00:00 | 15 |
| `weekends/paths/TSLA_2025-12-12.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1765558800000, "endTime": 1765809000000}` | 2026-11-26T23:33:59+00:00 | 15 |
| `weekends/paths/TSLA_2025-12-19.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1766163600000, "endTime": 1766413800000}` | 2026-11-26T23:34:01+00:00 | 15 |
| `weekends/paths/TSLA_2025-12-26.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1766768400000, "endTime": 1767018600000}` | 2026-11-26T23:34:02+00:00 | 15 |
| `weekends/paths/TSLA_2026-01-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1767373200000, "endTime": 1767623400000}` | 2026-11-26T23:34:04+00:00 | 15 |
| `weekends/paths/TSLA_2026-01-09.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1767978000000, "endTime": 1768228200000}` | 2026-11-26T23:34:05+00:00 | 15 |
| `weekends/paths/TSLA_2026-01-16.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1768582800000, "endTime": 1768919400000}` | 2026-11-26T23:34:07+00:00 | 21 |
| `weekends/paths/TSLA_2026-01-23.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1769187600000, "endTime": 1769437800000}` | 2026-11-26T23:34:08+00:00 | 15 |
| `weekends/paths/TSLA_2026-01-30.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1769792400000, "endTime": 1770042600000}` | 2026-11-26T23:34:10+00:00 | 15 |
| `weekends/paths/TSLA_2026-02-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1770397200000, "endTime": 1770647400000}` | 2026-11-26T23:34:11+00:00 | 15 |
| `weekends/paths/TSLA_2026-02-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1771002000000, "endTime": 1771338600000}` | 2026-11-26T23:34:13+00:00 | 21 |
| `weekends/paths/TSLA_2026-02-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1771606800000, "endTime": 1771857000000}` | 2026-11-26T23:34:15+00:00 | 15 |
| `weekends/paths/TSLA_2026-02-27.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1772211600000, "endTime": 1772461800000}` | 2026-11-26T23:34:16+00:00 | 15 |
| `weekends/paths/TSLA_2026-03-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1772816400000, "endTime": 1773063000000}` | 2026-11-26T23:34:18+00:00 | 15 |
| `weekends/paths/TSLA_2026-03-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1773417600000, "endTime": 1773667800000}` | 2026-11-26T23:34:19+00:00 | 16 |
| `weekends/paths/TSLA_2026-03-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1774022400000, "endTime": 1774272600000}` | 2026-11-26T23:34:21+00:00 | 16 |
| `weekends/paths/TSLA_2026-03-27.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1774627200000, "endTime": 1774877400000}` | 2026-11-26T23:34:22+00:00 | 16 |
| `weekends/paths/TSLA_2026-04-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1775145600000, "endTime": 1775482200000}` | 2026-11-26T23:34:24+00:00 | 22 |
| `weekends/paths/TSLA_2026-04-10.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1775836800000, "endTime": 1776087000000}` | 2026-11-26T23:34:26+00:00 | 16 |
| `weekends/paths/TSLA_2026-04-17.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1776441600000, "endTime": 1776691800000}` | 2026-11-26T23:34:27+00:00 | 16 |
| `weekends/paths/TSLA_2026-04-24.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1777046400000, "endTime": 1777296600000}` | 2026-11-26T23:34:29+00:00 | 16 |
| `weekends/paths/TSLA_2026-05-01.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "4h", "startTime": 1777651200000, "endTime": 1777901400000}` | 2026-11-26T23:34:30+00:00 | 16 |
| `weekends/paths/TSLA_2026-05-08.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1778266800000, "endTime": 1778506200000}` | 2026-11-26T23:34:32+00:00 | 65 |
| `weekends/paths/TSLA_2026-05-15.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1778871600000, "endTime": 1779111000000}` | 2026-11-26T23:34:33+00:00 | 65 |
| `weekends/paths/TSLA_2026-05-22.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1779476400000, "endTime": 1779802200000}` | 2026-11-26T23:34:35+00:00 | 89 |
| `weekends/paths/TSLA_2026-05-29.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1780081200000, "endTime": 1780320600000}` | 2026-11-26T23:34:36+00:00 | 65 |
| `weekends/paths/TSLA_2026-06-05.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1780686000000, "endTime": 1780925400000}` | 2026-11-26T23:34:38+00:00 | 65 |
| `weekends/paths/TSLA_2026-06-12.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1781290800000, "endTime": 1781530200000}` | 2026-11-26T23:34:39+00:00 | 65 |
| `weekends/paths/TSLA_2026-06-18.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1781809200000, "endTime": 1782135000000}` | 2026-11-26T23:34:41+00:00 | 89 |
| `weekends/paths/TSLA_2026-06-26.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1782500400000, "endTime": 1782739800000}` | 2026-11-26T23:34:42+00:00 | 65 |
| `weekends/paths/TSLA_2026-07-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1783018800000, "endTime": 1783344600000}` | 2026-11-26T23:34:44+00:00 | 89 |
| `weekends/paths/TSLA_2026-07-10.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1783710000000, "endTime": 1783949400000}` | 2026-11-26T23:34:45+00:00 | 65 |
| `weekends/paths/TSLA_2026-07-17.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1784314800000, "endTime": 1784554200000}` | 2026-11-26T23:34:47+00:00 | 65 |
| `weekends/paths/TSLA_2026-07-24.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1784919600000, "endTime": 1785159000000}` | 2026-11-26T23:34:48+00:00 | 65 |
| `weekends/paths/TSLA_2026-07-31.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1785524400000, "endTime": 1785763800000}` | 2026-11-26T23:34:50+00:00 | 65 |
| `weekends/paths/TSLA_2026-08-07.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1786129200000, "endTime": 1786368600000}` | 2026-11-26T23:34:51+00:00 | 65 |
| `weekends/paths/TSLA_2026-08-14.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1786734000000, "endTime": 1786973400000}` | 2026-11-26T23:34:53+00:00 | 65 |
| `weekends/paths/TSLA_2026-08-21.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1787338800000, "endTime": 1787578200000}` | 2026-11-26T23:34:54+00:00 | 65 |
| `weekends/paths/TSLA_2026-08-28.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1787943600000, "endTime": 1788183000000}` | 2026-11-26T23:34:56+00:00 | 65 |
| `weekends/paths/TSLA_2026-09-04.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1788548400000, "endTime": 1788874200000}` | 2026-11-26T23:34:58+00:00 | 89 |
| `weekends/paths/TSLA_2026-09-11.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1789153200000, "endTime": 1789392600000}` | 2026-11-26T23:34:59+00:00 | 65 |
| `weekends/paths/TSLA_2026-09-18.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1789758000000, "endTime": 1789997400000}` | 2026-11-26T23:35:01+00:00 | 65 |
| `weekends/paths/TSLA_2026-09-25.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1790362800000, "endTime": 1790602200000}` | 2026-11-26T23:35:02+00:00 | 65 |
| `weekends/paths/TSLA_2026-10-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "1h", "startTime": 1790967600000, "endTime": 1791207000000}` | 2026-11-26T23:35:04+00:00 | 65 |
| `weekends/paths/TSLA_2026-10-09.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "15m", "startTime": 1791575100000, "endTime": 1791811800000}` | 2026-11-26T23:35:05+00:00 | 262 |
| `weekends/paths/TSLA_2026-10-16.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "15m", "startTime": 1792179900000, "endTime": 1792416600000}` | 2026-11-26T23:35:07+00:00 | 262 |
| `weekends/paths/TSLA_2026-10-23.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "15m", "startTime": 1792784700000, "endTime": 1793021400000}` | 2026-11-26T23:35:08+00:00 | 262 |
| `weekends/paths/TSLA_2026-10-30.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "15m", "startTime": 1793389500000, "endTime": 1793629800000}` | 2026-11-26T23:35:10+00:00 | 266 |
| `weekends/paths/TSLA_2026-11-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "15m", "startTime": 1793997900000, "endTime": 1794234600000}` | 2026-11-26T23:35:12+00:00 | 262 |
| `weekends/paths/TSLA_2026-11-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "15m", "startTime": 1794602700000, "endTime": 1794839400000}` | 2026-11-26T23:35:13+00:00 | 262 |
| `weekends/paths/TSLA_2026-11-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:TSLA", "interval": "15m", "startTime": 1795207500000, "endTime": 1795444200000}` | 2026-11-26T23:35:15+00:00 | 262 |
| `weekends/paths/NVDA_2025-11-14.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1763139600000, "endTime": 1763389800000}` | 2026-11-26T23:35:16+00:00 | 15 |
| `weekends/paths/NVDA_2025-11-21.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1763744400000, "endTime": 1763994600000}` | 2026-11-26T23:35:18+00:00 | 15 |
| `weekends/paths/NVDA_2025-11-28.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1764338400000, "endTime": 1764599400000}` | 2026-11-26T23:35:20+00:00 | 16 |
| `weekends/paths/NVDA_2025-12-05.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1764954000000, "endTime": 1765204200000}` | 2026-11-26T23:35:21+00:00 | 15 |
| `weekends/paths/NVDA_2025-12-12.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1765558800000, "endTime": 1765809000000}` | 2026-11-26T23:35:23+00:00 | 15 |
| `weekends/paths/NVDA_2025-12-19.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1766163600000, "endTime": 1766413800000}` | 2026-11-26T23:35:24+00:00 | 15 |
| `weekends/paths/NVDA_2025-12-26.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1766768400000, "endTime": 1767018600000}` | 2026-11-26T23:35:26+00:00 | 15 |
| `weekends/paths/NVDA_2026-01-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1767373200000, "endTime": 1767623400000}` | 2026-11-26T23:35:27+00:00 | 15 |
| `weekends/paths/NVDA_2026-01-09.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1767978000000, "endTime": 1768228200000}` | 2026-11-26T23:35:29+00:00 | 15 |
| `weekends/paths/NVDA_2026-01-16.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1768582800000, "endTime": 1768919400000}` | 2026-11-26T23:35:30+00:00 | 21 |
| `weekends/paths/NVDA_2026-01-23.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1769187600000, "endTime": 1769437800000}` | 2026-11-26T23:35:32+00:00 | 15 |
| `weekends/paths/NVDA_2026-01-30.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1769792400000, "endTime": 1770042600000}` | 2026-11-26T23:35:33+00:00 | 15 |
| `weekends/paths/NVDA_2026-02-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1770397200000, "endTime": 1770647400000}` | 2026-11-26T23:35:35+00:00 | 15 |
| `weekends/paths/NVDA_2026-02-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1771002000000, "endTime": 1771338600000}` | 2026-11-26T23:35:36+00:00 | 21 |
| `weekends/paths/NVDA_2026-02-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1771606800000, "endTime": 1771857000000}` | 2026-11-26T23:35:38+00:00 | 15 |
| `weekends/paths/NVDA_2026-02-27.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1772211600000, "endTime": 1772461800000}` | 2026-11-26T23:35:39+00:00 | 15 |
| `weekends/paths/NVDA_2026-03-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1772816400000, "endTime": 1773063000000}` | 2026-11-26T23:35:41+00:00 | 15 |
| `weekends/paths/NVDA_2026-03-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1773417600000, "endTime": 1773667800000}` | 2026-11-26T23:35:42+00:00 | 16 |
| `weekends/paths/NVDA_2026-03-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1774022400000, "endTime": 1774272600000}` | 2026-11-26T23:35:44+00:00 | 16 |
| `weekends/paths/NVDA_2026-03-27.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1774627200000, "endTime": 1774877400000}` | 2026-11-26T23:35:45+00:00 | 16 |
| `weekends/paths/NVDA_2026-04-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1775145600000, "endTime": 1775482200000}` | 2026-11-26T23:35:47+00:00 | 22 |
| `weekends/paths/NVDA_2026-04-10.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1775836800000, "endTime": 1776087000000}` | 2026-11-26T23:35:48+00:00 | 16 |
| `weekends/paths/NVDA_2026-04-17.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1776441600000, "endTime": 1776691800000}` | 2026-11-26T23:35:50+00:00 | 16 |
| `weekends/paths/NVDA_2026-04-24.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1777046400000, "endTime": 1777296600000}` | 2026-11-26T23:35:51+00:00 | 16 |
| `weekends/paths/NVDA_2026-05-01.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "4h", "startTime": 1777651200000, "endTime": 1777901400000}` | 2026-11-26T23:35:53+00:00 | 16 |
| `weekends/paths/NVDA_2026-05-08.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1778266800000, "endTime": 1778506200000}` | 2026-11-26T23:35:54+00:00 | 65 |
| `weekends/paths/NVDA_2026-05-15.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1778871600000, "endTime": 1779111000000}` | 2026-11-26T23:35:56+00:00 | 65 |
| `weekends/paths/NVDA_2026-05-22.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1779476400000, "endTime": 1779802200000}` | 2026-11-26T23:35:57+00:00 | 89 |
| `weekends/paths/NVDA_2026-05-29.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1780081200000, "endTime": 1780320600000}` | 2026-11-26T23:35:59+00:00 | 65 |
| `weekends/paths/NVDA_2026-06-05.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1780686000000, "endTime": 1780925400000}` | 2026-11-26T23:36:01+00:00 | 65 |
| `weekends/paths/NVDA_2026-06-12.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1781290800000, "endTime": 1781530200000}` | 2026-11-26T23:36:02+00:00 | 65 |
| `weekends/paths/NVDA_2026-06-18.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1781809200000, "endTime": 1782135000000}` | 2026-11-26T23:36:04+00:00 | 89 |
| `weekends/paths/NVDA_2026-06-26.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1782500400000, "endTime": 1782739800000}` | 2026-11-26T23:36:05+00:00 | 65 |
| `weekends/paths/NVDA_2026-07-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1783018800000, "endTime": 1783344600000}` | 2026-11-26T23:36:07+00:00 | 89 |
| `weekends/paths/NVDA_2026-07-10.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1783710000000, "endTime": 1783949400000}` | 2026-11-26T23:36:08+00:00 | 65 |
| `weekends/paths/NVDA_2026-07-17.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1784314800000, "endTime": 1784554200000}` | 2026-11-26T23:36:10+00:00 | 65 |
| `weekends/paths/NVDA_2026-07-24.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1784919600000, "endTime": 1785159000000}` | 2026-11-26T23:36:11+00:00 | 65 |
| `weekends/paths/NVDA_2026-07-31.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1785524400000, "endTime": 1785763800000}` | 2026-11-26T23:36:13+00:00 | 65 |
| `weekends/paths/NVDA_2026-08-07.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1786129200000, "endTime": 1786368600000}` | 2026-11-26T23:36:14+00:00 | 65 |
| `weekends/paths/NVDA_2026-08-14.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1786734000000, "endTime": 1786973400000}` | 2026-11-26T23:36:16+00:00 | 65 |
| `weekends/paths/NVDA_2026-08-21.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1787338800000, "endTime": 1787578200000}` | 2026-11-26T23:36:17+00:00 | 65 |
| `weekends/paths/NVDA_2026-08-28.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1787943600000, "endTime": 1788183000000}` | 2026-11-26T23:36:19+00:00 | 65 |
| `weekends/paths/NVDA_2026-09-04.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1788548400000, "endTime": 1788874200000}` | 2026-11-26T23:36:20+00:00 | 89 |
| `weekends/paths/NVDA_2026-09-11.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1789153200000, "endTime": 1789392600000}` | 2026-11-26T23:36:22+00:00 | 65 |
| `weekends/paths/NVDA_2026-09-18.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1789758000000, "endTime": 1789997400000}` | 2026-11-26T23:36:23+00:00 | 65 |
| `weekends/paths/NVDA_2026-09-25.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1790362800000, "endTime": 1790602200000}` | 2026-11-26T23:36:25+00:00 | 65 |
| `weekends/paths/NVDA_2026-10-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "1h", "startTime": 1790967600000, "endTime": 1791207000000}` | 2026-11-26T23:36:27+00:00 | 65 |
| `weekends/paths/NVDA_2026-10-09.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "15m", "startTime": 1791575100000, "endTime": 1791811800000}` | 2026-11-26T23:36:28+00:00 | 262 |
| `weekends/paths/NVDA_2026-10-16.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "15m", "startTime": 1792179900000, "endTime": 1792416600000}` | 2026-11-26T23:36:30+00:00 | 262 |
| `weekends/paths/NVDA_2026-10-23.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "15m", "startTime": 1792784700000, "endTime": 1793021400000}` | 2026-11-26T23:36:31+00:00 | 262 |
| `weekends/paths/NVDA_2026-10-30.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "15m", "startTime": 1793389500000, "endTime": 1793629800000}` | 2026-11-26T23:36:33+00:00 | 266 |
| `weekends/paths/NVDA_2026-11-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "15m", "startTime": 1793997900000, "endTime": 1794234600000}` | 2026-11-26T23:36:35+00:00 | 262 |
| `weekends/paths/NVDA_2026-11-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "15m", "startTime": 1794602700000, "endTime": 1794839400000}` | 2026-11-26T23:36:36+00:00 | 262 |
| `weekends/paths/NVDA_2026-11-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:NVDA", "interval": "15m", "startTime": 1795207500000, "endTime": 1795444200000}` | 2026-11-26T23:36:38+00:00 | 262 |
| `weekends/paths/META_2025-11-21.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1763744400000, "endTime": 1763994600000}` | 2026-11-26T23:36:39+00:00 | 15 |
| `weekends/paths/META_2025-11-28.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1764338400000, "endTime": 1764599400000}` | 2026-11-26T23:36:41+00:00 | 16 |
| `weekends/paths/META_2025-12-05.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1764954000000, "endTime": 1765204200000}` | 2026-11-26T23:36:42+00:00 | 15 |
| `weekends/paths/META_2025-12-12.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1765558800000, "endTime": 1765809000000}` | 2026-11-26T23:36:44+00:00 | 15 |
| `weekends/paths/META_2025-12-19.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1766163600000, "endTime": 1766413800000}` | 2026-11-26T23:36:45+00:00 | 15 |
| `weekends/paths/META_2025-12-26.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1766768400000, "endTime": 1767018600000}` | 2026-11-26T23:36:47+00:00 | 15 |
| `weekends/paths/META_2026-01-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1767373200000, "endTime": 1767623400000}` | 2026-11-26T23:36:48+00:00 | 15 |
| `weekends/paths/META_2026-01-09.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1767978000000, "endTime": 1768228200000}` | 2026-11-26T23:36:50+00:00 | 15 |
| `weekends/paths/META_2026-01-16.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1768582800000, "endTime": 1768919400000}` | 2026-11-26T23:36:51+00:00 | 21 |
| `weekends/paths/META_2026-01-23.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1769187600000, "endTime": 1769437800000}` | 2026-11-26T23:36:53+00:00 | 15 |
| `weekends/paths/META_2026-01-30.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1769792400000, "endTime": 1770042600000}` | 2026-11-26T23:36:55+00:00 | 15 |
| `weekends/paths/META_2026-02-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1770397200000, "endTime": 1770647400000}` | 2026-11-26T23:36:56+00:00 | 15 |
| `weekends/paths/META_2026-02-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1771002000000, "endTime": 1771338600000}` | 2026-11-26T23:36:58+00:00 | 21 |
| `weekends/paths/META_2026-02-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1771606800000, "endTime": 1771857000000}` | 2026-11-26T23:36:59+00:00 | 15 |
| `weekends/paths/META_2026-02-27.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1772211600000, "endTime": 1772461800000}` | 2026-11-26T23:37:01+00:00 | 15 |
| `weekends/paths/META_2026-03-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1772816400000, "endTime": 1773063000000}` | 2026-11-26T23:37:02+00:00 | 15 |
| `weekends/paths/META_2026-03-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1773417600000, "endTime": 1773667800000}` | 2026-11-26T23:37:04+00:00 | 16 |
| `weekends/paths/META_2026-03-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1774022400000, "endTime": 1774272600000}` | 2026-11-26T23:37:05+00:00 | 16 |
| `weekends/paths/META_2026-03-27.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1774627200000, "endTime": 1774877400000}` | 2026-11-26T23:37:07+00:00 | 16 |
| `weekends/paths/META_2026-04-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1775145600000, "endTime": 1775482200000}` | 2026-11-26T23:37:08+00:00 | 22 |
| `weekends/paths/META_2026-04-10.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1775836800000, "endTime": 1776087000000}` | 2026-11-26T23:37:10+00:00 | 16 |
| `weekends/paths/META_2026-04-17.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1776441600000, "endTime": 1776691800000}` | 2026-11-26T23:37:11+00:00 | 16 |
| `weekends/paths/META_2026-04-24.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1777046400000, "endTime": 1777296600000}` | 2026-11-26T23:37:13+00:00 | 16 |
| `weekends/paths/META_2026-05-01.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "4h", "startTime": 1777651200000, "endTime": 1777901400000}` | 2026-11-26T23:37:14+00:00 | 16 |
| `weekends/paths/META_2026-05-08.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1778266800000, "endTime": 1778506200000}` | 2026-11-26T23:37:16+00:00 | 65 |
| `weekends/paths/META_2026-05-15.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1778871600000, "endTime": 1779111000000}` | 2026-11-26T23:37:17+00:00 | 65 |
| `weekends/paths/META_2026-05-22.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1779476400000, "endTime": 1779802200000}` | 2026-11-26T23:37:19+00:00 | 89 |
| `weekends/paths/META_2026-05-29.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1780081200000, "endTime": 1780320600000}` | 2026-11-26T23:37:20+00:00 | 65 |
| `weekends/paths/META_2026-06-05.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1780686000000, "endTime": 1780925400000}` | 2026-11-26T23:37:22+00:00 | 65 |
| `weekends/paths/META_2026-06-12.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1781290800000, "endTime": 1781530200000}` | 2026-11-26T23:37:23+00:00 | 65 |
| `weekends/paths/META_2026-06-18.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1781809200000, "endTime": 1782135000000}` | 2026-11-26T23:37:25+00:00 | 89 |
| `weekends/paths/META_2026-06-26.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1782500400000, "endTime": 1782739800000}` | 2026-11-26T23:37:26+00:00 | 65 |
| `weekends/paths/META_2026-07-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1783018800000, "endTime": 1783344600000}` | 2026-11-26T23:37:28+00:00 | 89 |
| `weekends/paths/META_2026-07-10.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1783710000000, "endTime": 1783949400000}` | 2026-11-26T23:37:29+00:00 | 65 |
| `weekends/paths/META_2026-07-17.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1784314800000, "endTime": 1784554200000}` | 2026-11-26T23:37:31+00:00 | 65 |
| `weekends/paths/META_2026-07-24.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1784919600000, "endTime": 1785159000000}` | 2026-11-26T23:37:32+00:00 | 65 |
| `weekends/paths/META_2026-07-31.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1785524400000, "endTime": 1785763800000}` | 2026-11-26T23:37:34+00:00 | 65 |
| `weekends/paths/META_2026-08-07.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1786129200000, "endTime": 1786368600000}` | 2026-11-26T23:37:35+00:00 | 65 |
| `weekends/paths/META_2026-08-14.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1786734000000, "endTime": 1786973400000}` | 2026-11-26T23:37:37+00:00 | 65 |
| `weekends/paths/META_2026-08-21.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1787338800000, "endTime": 1787578200000}` | 2026-11-26T23:37:38+00:00 | 65 |
| `weekends/paths/META_2026-08-28.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1787943600000, "endTime": 1788183000000}` | 2026-11-26T23:37:40+00:00 | 65 |
| `weekends/paths/META_2026-09-04.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1788548400000, "endTime": 1788874200000}` | 2026-11-26T23:37:42+00:00 | 89 |
| `weekends/paths/META_2026-09-11.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1789153200000, "endTime": 1789392600000}` | 2026-11-26T23:37:43+00:00 | 65 |
| `weekends/paths/META_2026-09-18.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1789758000000, "endTime": 1789997400000}` | 2026-11-26T23:37:45+00:00 | 65 |
| `weekends/paths/META_2026-09-25.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1790362800000, "endTime": 1790602200000}` | 2026-11-26T23:37:46+00:00 | 65 |
| `weekends/paths/META_2026-10-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "1h", "startTime": 1790967600000, "endTime": 1791207000000}` | 2026-11-26T23:37:48+00:00 | 65 |
| `weekends/paths/META_2026-10-09.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "15m", "startTime": 1791575100000, "endTime": 1791811800000}` | 2026-11-26T23:37:49+00:00 | 262 |
| `weekends/paths/META_2026-10-16.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "15m", "startTime": 1792179900000, "endTime": 1792416600000}` | 2026-11-26T23:37:51+00:00 | 262 |
| `weekends/paths/META_2026-10-23.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "15m", "startTime": 1792784700000, "endTime": 1793021400000}` | 2026-11-26T23:37:53+00:00 | 262 |
| `weekends/paths/META_2026-10-30.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "15m", "startTime": 1793389500000, "endTime": 1793629800000}` | 2026-11-26T23:37:54+00:00 | 266 |
| `weekends/paths/META_2026-11-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "15m", "startTime": 1793997900000, "endTime": 1794234600000}` | 2026-11-26T23:37:56+00:00 | 262 |
| `weekends/paths/META_2026-11-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "15m", "startTime": 1794602700000, "endTime": 1794839400000}` | 2026-11-26T23:37:57+00:00 | 262 |
| `weekends/paths/META_2026-11-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `{"coin": "xyz:META", "interval": "15m", "startTime": 1795207500000, "endTime": 1795444200000}` | 2026-11-26T23:37:59+00:00 | 262 |
| `weekends/overnight_boats.csv` | Alpaca Market Data (boats) | `GET https://data.alpaca.markets/v2/stocks/bars` | `symbols=TSLA,NVDA,META timeframe=1Min feed=boats start=Sun 20:00 ET end=Sun 20:59 ET (inclusive), per weekend` | 2026-11-26T23:39:03+00:00 | 9118 |
| `weekends/weekends.csv` | derived | `official_prices.csv + paths/ + overnight_boats.csv` | `gap=Mon open/Fri close-1; dd=min(perp low in [Fri close, Mon 09:30 ET])/Fri close-1; stress (D-99) if gap<=-3% or dd<=-3%; originally |gap|>=3% or dd<=-3%` | 2026-11-26T23:39:03+00:00 | 198 |
| `pools/kraken_TSLAxUSD_book.csv` | Kraken spot (xStocks) | `GET https://api.kraken.com/0/public/Depth` | `pair=TSLAxUSD count=500 asset_class=tokenized_asset` | 2026-11-26T23:39:04+00:00 | 161 |
| `pools/kraken_NVDAxUSD_book.csv` | Kraken spot (xStocks) | `GET https://api.kraken.com/0/public/Depth` | `pair=NVDAxUSD count=500 asset_class=tokenized_asset` | 2026-11-26T23:39:08+00:00 | 216 |
| `pools/kraken_METAxUSD_book.csv` | Kraken spot (xStocks) | `GET https://api.kraken.com/0/public/Depth` | `pair=METAxUSD count=500 asset_class=tokenized_asset` | 2026-11-26T23:39:12+00:00 | 49 |
| `pools/impact_curves.csv` | Kraken Depth + Jupiter quote | `GET https://api.kraken.com/0/public/Depth; GET https://lite-api.jup.ag/swap/v1/quote` | `sell xStock for USD/USDC; Kraken: walk visible bids, ref=mid; Jupiter: ref=$1k quote price, slippageBps=10000` | 2026-11-26T23:39:16+00:00 | 18 |

<!-- D-99 follow-ups (generated by scripts/fetch_benchmark.py) -->

## D-99 follow-ups

Generated 2026-11-27T17:56:46+00:00 by `scripts/fetch_benchmark.py` (default follow-up mode). Collection window end pinned to 2026-11-26 (the original capture date); the TSLA/NVDA/META weekend files, paths, boats, daily prices and Kraken/Jupiter rows were NOT re-fetched. The only change to a committed file is the `tag` column of `weekends/weekends.csv` (plus COIN/MSTR rows appended to `pools/impact_curves.csv`).

### Downside-only stress tag (weekends)

`tag=stress` iff Monday gap <= -3% or perp max drawdown <= -3% (upside gaps no longer count). `old` is the original upside-inclusive count (|gap| >= 3% or dd <= -3%).

| symbol | weekends | stress (downside-only) | old (upside-inclusive) | gap<=-3% | gap>=+3% | dd<=-3% | flipped to untagged |
|---|---|---|---|---|---|---|---|
| TSLA | 66 | 4 | 7 | 0 | 3 | 4 | 3 |
| NVDA | 66 | 5 | 7 | 2 | 2 | 5 | 2 |
| META | 66 | 5 | 7 | 0 | 2 | 5 | 2 |

### COIN and MSTR (`coin_mstr/`)

Daily bars feed `sip`; same weekend definition, rules and flags as the main weekend set. Files: `official_prices.csv`, `weekends.csv`, `overnight_boats.csv`, `paths/<SYM>_<fri>.csv`.

| symbol | HL market | earliest 4h | earliest 1h | earliest 15m | weekends | with perp | stress (downside-only) | old (upside-inclusive) |
|---|---|---|---|---|---|---|---|---|
| COIN | xyz:COIN | 2025-11-25 | 2026-05-03 | 2026-10-06 | 66 | 52 | 19 | 27 |
| MSTR | xyz:MSTR | 2025-12-02 | 2026-05-03 | 2026-10-06 | 66 | 51 | 25 | 36 |

### Weeknight closures (`weeknights/`)

Each closure from the regular close to the next regular open when both sessions fall in the same ISO week (Alpaca trading calendar, early closes handled; a midweek holiday is one multi-day closure, flag `multi_day_closure`). Columns as `weekends/weekends.csv` where they apply (`close_date`/`open_date` replace `fri_date`/`mon_date`; no Sunday boats columns). `weeknights.csv` plus `paths/<SYM>_<close_date>.csv` perp paths at the finest interval reaching the close (4h coverage caveat as for weekends). Stress rule is downside-only.

251 closures per symbol (66 weekends in the weekend set).

| symbol | weeknights | with perp path | stress (downside-only) |
|---|---|---|---|
| TSLA | 251 | 205 | 13 |
| NVDA | 251 | 206 | 14 |
| META | 251 | 201 | 8 |
| COIN | 251 | 199 | 45 |
| MSTR | 251 | 196 | 54 |

### COIN/MSTR exit depth

- COIN: Kraken `COINxUSD`, Jupiter mint `Xs7ZdzSHLU9ftNJsii5fCeJhoRWSC32SQGzGQtePxNu`
- MSTR: Kraken `MSTRxUSD`, Jupiter no verified token

### Files added or touched by the follow-ups

| file | source | endpoint | parameters | retrieved (UTC) | rows |
|---|---|---|---|---|---|
| `coin_mstr/official_prices.csv` | Alpaca Market Data (sip) | `GET https://data.alpaca.markets/v2/stocks/bars` | `{'symbols': 'COIN,MSTR', 'timeframe': '1Day', 'start': '2025-08-19', 'end': '2026-11-26T23:39:04Z', 'feed': 'sip', 'adjustment': 'raw', 'limit': 10000}` | 2026-11-27T17:54:32+00:00 | 642 |
| `coin_mstr/overnight_boats.csv` | Alpaca Market Data (boats) | `GET https://data.alpaca.markets/v2/stocks/bars` | `symbols=COIN,MSTR timeframe=1Min feed=boats start=Sun 20:00 ET end=Sun 20:59 ET (inclusive), per weekend` | 2026-11-27T17:56:36+00:00 | 5308 |
| `coin_mstr/paths/COIN_2025-11-28.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 16 |
| `coin_mstr/paths/COIN_2025-12-05.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2025-12-12.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2025-12-19.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2025-12-26.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2026-01-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2026-01-09.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2026-01-16.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 21 |
| `coin_mstr/paths/COIN_2026-01-23.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2026-01-30.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2026-02-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2026-02-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 21 |
| `coin_mstr/paths/COIN_2026-02-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2026-02-27.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2026-03-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 15 |
| `coin_mstr/paths/COIN_2026-03-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 16 |
| `coin_mstr/paths/COIN_2026-03-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 16 |
| `coin_mstr/paths/COIN_2026-03-27.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 16 |
| `coin_mstr/paths/COIN_2026-04-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 22 |
| `coin_mstr/paths/COIN_2026-04-10.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 16 |
| `coin_mstr/paths/COIN_2026-04-17.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 16 |
| `coin_mstr/paths/COIN_2026-04-24.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 16 |
| `coin_mstr/paths/COIN_2026-05-01.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 16 |
| `coin_mstr/paths/COIN_2026-05-08.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-05-15.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-05-22.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 89 |
| `coin_mstr/paths/COIN_2026-05-29.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-06-05.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-06-12.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-06-18.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 89 |
| `coin_mstr/paths/COIN_2026-06-26.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-07-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 89 |
| `coin_mstr/paths/COIN_2026-07-10.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-07-17.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-07-24.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-07-31.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-08-07.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-08-14.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-08-21.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-08-28.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:36+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-09-04.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 89 |
| `coin_mstr/paths/COIN_2026-09-11.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-09-18.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-09-25.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-10-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/COIN_2026-10-09.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/COIN_2026-10-16.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/COIN_2026-10-23.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/COIN_2026-10-30.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 266 |
| `coin_mstr/paths/COIN_2026-11-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/COIN_2026-11-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/COIN_2026-11-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/MSTR_2025-12-05.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2025-12-12.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2025-12-19.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2025-12-26.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2026-01-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2026-01-09.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2026-01-16.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 21 |
| `coin_mstr/paths/MSTR_2026-01-23.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2026-01-30.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2026-02-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2026-02-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 21 |
| `coin_mstr/paths/MSTR_2026-02-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2026-02-27.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2026-03-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 15 |
| `coin_mstr/paths/MSTR_2026-03-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 16 |
| `coin_mstr/paths/MSTR_2026-03-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 16 |
| `coin_mstr/paths/MSTR_2026-03-27.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 16 |
| `coin_mstr/paths/MSTR_2026-04-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 22 |
| `coin_mstr/paths/MSTR_2026-04-10.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 16 |
| `coin_mstr/paths/MSTR_2026-04-17.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 16 |
| `coin_mstr/paths/MSTR_2026-04-24.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 16 |
| `coin_mstr/paths/MSTR_2026-05-01.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=4h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 16 |
| `coin_mstr/paths/MSTR_2026-05-08.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-05-15.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-05-22.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 89 |
| `coin_mstr/paths/MSTR_2026-05-29.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-06-05.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-06-12.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-06-18.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 89 |
| `coin_mstr/paths/MSTR_2026-06-26.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-07-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 89 |
| `coin_mstr/paths/MSTR_2026-07-10.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-07-17.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-07-24.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-07-31.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-08-07.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-08-14.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-08-21.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-08-28.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-09-04.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 89 |
| `coin_mstr/paths/MSTR_2026-09-11.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-09-18.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-09-25.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-10-02.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=1h pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 65 |
| `coin_mstr/paths/MSTR_2026-10-09.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/MSTR_2026-10-16.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/MSTR_2026-10-23.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/MSTR_2026-10-30.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 266 |
| `coin_mstr/paths/MSTR_2026-11-06.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/MSTR_2026-11-13.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/paths/MSTR_2026-11-20.csv` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR interval=15m pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 262 |
| `coin_mstr/weekends.csv` | derived | `coin_mstr/official_prices.csv + paths/ + overnight_boats.csv` | `COIN, MSTR; same rules as weekends/weekends.csv; stress (D-99) if gap<=-3% or dd<=-3%` | 2026-11-27T17:56:37+00:00 | 132 |
| `weeknights/weeknights.csv` | derived | `official_prices.csv + coin_mstr/official_prices.csv + Hyperliquid candleSnapshot` | `closure = regular close to next regular open within one ISO week (Alpaca calendar, early closes handled); stress if gap<=-3% or dd<=-3%` | 2026-11-27T17:56:37+00:00 | 1255 |
| `weeknights/paths/TSLA_<close_date>.csv (205 files)` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:TSLA finest interval reaching the close; pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 0 |
| `weeknights/paths/NVDA_<close_date>.csv (206 files)` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:NVDA finest interval reaching the close; pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 0 |
| `weeknights/paths/META_<close_date>.csv (201 files)` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:META finest interval reaching the close; pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 0 |
| `weeknights/paths/COIN_<close_date>.csv (199 files)` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:COIN finest interval reaching the close; pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 0 |
| `weeknights/paths/MSTR_<close_date>.csv (196 files)` | Hyperliquid (perp dex xyz) | `POST https://api.hyperliquid.xyz/info candleSnapshot` | `coin=xyz:MSTR finest interval reaching the close; pinned end 2026-11-26` | 2026-11-27T17:56:37+00:00 | 0 |
| `pools/kraken_COINxUSD_book.csv` | Kraken spot (xStocks) | `GET https://api.kraken.com/0/public/Depth` | `pair=COINxUSD count=500 asset_class=tokenized_asset` | 2026-11-27T17:56:38+00:00 | 87 |
| `pools/kraken_MSTRxUSD_book.csv` | Kraken spot (xStocks) | `GET https://api.kraken.com/0/public/Depth` | `pair=MSTRxUSD count=500 asset_class=tokenized_asset` | 2026-11-27T17:56:42+00:00 | 119 |
| `pools/impact_curves.csv (COIN/MSTR rows appended)` | Kraken Depth + Jupiter quote | `GET https://api.kraken.com/0/public/Depth; GET https://lite-api.jup.ag/swap/v1/quote` | `as the original rows; Jupiter ref for COIN/MSTR = $1k quote price` | 2026-11-27T17:56:46+00:00 | 9 |
