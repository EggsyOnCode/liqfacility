#!/usr/bin/env python3
"""Build the real-weekend benchmark dataset (SRS section 10.6).

Stdlib only. Reads Alpaca credentials from .env (ALPACA_KEY, ALPACA_SECRET_KEY).
Bars and snapshots only: no tick data, no order-by-order data, no paid datasets.

Usage:
  python3 -I scripts/fetch_benchmark.py [--end YYYY-MM-DD] [repo_root]
      D-99 follow-ups only (default). Purely additive except the `tag` column of
      weekends/weekends.csv: downside-only stress re-tag, weeknight closures
      (testdata/weeknights/), COIN/MSTR data (testdata/coin_mstr/ + impact_curves.csv).
      The collection window end is pinned (default 2026-11-26, the date of the original
      capture) so the committed TSLA/NVDA/META files are never re-fetched or rewritten.
  python3 -I scripts/fetch_benchmark.py --full [repo_root]
      The original capture (steps 1-6). REWRITES the committed weekend files from fresh
      API data; do not use unless a new baseline capture is intended.
"""
import csv
import datetime as dt
import json
import os
import sys
import time
import urllib.parse
import urllib.request
from zoneinfo import ZoneInfo

ET = ZoneInfo("America/New_York")
UTC = dt.timezone.utc
PIN_END = "2026-11-26"  # date of the original capture (D-99 follow-ups are pinned to it)
_args = sys.argv[1:]
FULL = "--full" in _args
if "--end" in _args:
    _i = _args.index("--end")
    PIN_END = _args[_i + 1]
    del _args[_i:_i + 2]
_args = [a for a in _args if a != "--full"]
ROOT = os.path.abspath(_args[0] if _args else os.path.join(os.path.dirname(__file__), ".."))
TD = os.path.join(ROOT, "testdata")
SYMBOLS = ["TSLA", "NVDA", "META"]
WINDOW_START = dt.date(2025, 8, 24)
TODAY_ET = dt.datetime.now(ET).date() if FULL else dt.date.fromisoformat(PIN_END)
STRESS_PCT = 0.03
SRS_GAP_PCT = 0.05
SALE_SIZES = [50_000, 250_000, 1_000_000]
MAX_BYTES = 50 * 1024 * 1024
HL_INFO = "https://api.hyperliquid.xyz/info"
ALPACA_DATA = "https://data.alpaca.markets/v2"
KRAKEN = "https://api.kraken.com/0/public"
JUP = "https://lite-api.jup.ag"
USDC_MINT = "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"
HL_INTERVALS = [("15m", 15), ("1h", 60), ("4h", 240)]  # finest first

MANIFEST = []  # dicts: file, source, endpoint, params, retrieved_utc, rows


class StepEmpty(Exception):
    pass


def now_utc():
    return dt.datetime.now(UTC).replace(microsecond=0).isoformat()


def load_env():
    env = {}
    with open(os.path.join(ROOT, ".env")) as f:
        for line in f.read().splitlines():
            if "=" in line and not line.lstrip().startswith("#"):
                k, v = line.split("=", 1)
                env[k.strip()] = v.strip().strip('"').strip("'")
    return env


ENV = load_env()


def http(url, data=None, headers=None, retries=4):
    hdrs = {"User-Agent": "liq-capacity-benchmark/0.1", **(headers or {})}
    body = None
    if data is not None:
        body = json.dumps(data).encode()
        hdrs["Content-Type"] = "application/json"
    for attempt in range(retries):
        try:
            req = urllib.request.Request(url, data=body, headers=hdrs)
            with urllib.request.urlopen(req, timeout=30) as r:
                return json.loads(r.read())
        except urllib.error.HTTPError as e:
            if e.code in (429, 500, 502, 503, 504) and attempt < retries - 1:
                time.sleep(2 ** attempt)
                continue
            raise RuntimeError(f"HTTP {e.code} for {url.split('?')[0]}: {e.read()[:200]!r}") from None


def alpaca(path, params):
    hdrs = {"APCA-API-KEY-ID": ENV["ALPACA_KEY"], "APCA-API-SECRET-KEY": ENV["ALPACA_SECRET_KEY"]}
    out, token = None, None
    while True:
        p = dict(params, **({"page_token": token} if token else {}))
        r = http(f"{ALPACA_DATA}{path}?{urllib.parse.urlencode(p)}", headers=hdrs)
        if out is None:
            out = r
        else:
            for s, bars in (r.get("bars") or {}).items():
                out["bars"].setdefault(s, []).extend(bars)
        token = r.get("next_page_token")
        if not token:
            return out


def alpaca_calendar(start, end):
    hdrs = {"APCA-API-KEY-ID": ENV["ALPACA_KEY"], "APCA-API-SECRET-KEY": ENV["ALPACA_SECRET_KEY"]}
    base = ENV["ALPACA_ENDPOINT"].rstrip("/")
    return http(f"{base}/calendar?start={start}&end={end}", headers=hdrs)


def hl(body):
    for attempt in range(6):
        time.sleep(1.1)  # candleSnapshot is weight-heavy; stay well under 1200 weight/min
        try:
            return http(HL_INFO, data=body, retries=1)
        except RuntimeError as e:
            if "HTTP 429" not in str(e) or attempt == 5:
                raise
            time.sleep(15 * (attempt + 1))


def ms(t):
    return int(t.timestamp() * 1000)


def from_ms(x):
    return dt.datetime.fromtimestamp(x / 1000, UTC)


def write_csv(rel, header, rows, source, endpoint, params, manifest=True):
    path = os.path.join(TD, rel)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(header)
        w.writerows(rows)
    if manifest:
        MANIFEST.append(dict(file=rel, source=source, endpoint=endpoint, params=params,
                             retrieved_utc=now_utc(), rows=len(rows)))
        check_size()


def check_size():
    total = sum(os.path.getsize(os.path.join(d, f)) for d, _, fs in os.walk(TD) for f in fs)
    if total > MAX_BYTES:
        raise SystemExit(f"STOP: testdata exceeds 50 MB ({total} bytes)")


def pct(a, b):
    return None if a is None or b in (None, 0) else a / b - 1


def fmt(x, nd=6):
    return "" if x is None else (f"{x:.{nd}f}" if isinstance(x, float) else x)


# ---------------------------------------------------------------- step 1
def step1_daily():
    start = WINDOW_START - dt.timedelta(days=5)  # include the Friday before the first weekend
    params = dict(symbols=",".join(SYMBOLS), timeframe="1Day", start=start.isoformat(),
                  end=(dt.datetime.now(UTC) - dt.timedelta(minutes=20)).isoformat().replace("+00:00", "Z"),
                  feed="sip", adjustment="raw", limit=10000)
    feed = "sip"
    try:
        r = alpaca("/stocks/bars", params)
    except RuntimeError as e:
        print(f"sip refused ({e}); falling back to iex")
        feed = params["feed"] = "iex"
        r = alpaca("/stocks/bars", params)
    rows, daily = [], {}
    for s in SYMBOLS:
        bars = (r.get("bars") or {}).get(s) or []
        if not bars:
            raise StepEmpty(f"step 1: no daily bars for {s}")
        for b in bars:
            d = dt.datetime.fromisoformat(b["t"].replace("Z", "+00:00")).astimezone(ET).date()
            daily[(s, d)] = b
            rows.append([d.isoformat(), s, b["o"], b["c"]])
    rows.sort()
    write_csv("weekends/official_prices.csv", ["date", "symbol", "open", "close"], rows,
              f"Alpaca Market Data ({feed})", f"GET {ALPACA_DATA}/stocks/bars", params)
    return daily, feed


def sessions():
    cal = alpaca_calendar((WINDOW_START - dt.timedelta(days=7)).isoformat(), TODAY_ET.isoformat())
    out = []
    for c in cal:
        d = dt.date.fromisoformat(c["date"])
        o = dt.datetime.combine(d, dt.time.fromisoformat(c["open"]), ET)
        cl = dt.datetime.combine(d, dt.time.fromisoformat(c["close"]), ET)
        out.append((d, o, cl))
    return out


def weekends(sess):
    """Pairs of consecutive sessions that straddle a weekend (handles Fri/Mon holidays)."""
    out = []
    for (d1, _, c1), (d2, o2, _) in zip(sess, sess[1:]):
        if d1.isocalendar()[1] != d2.isocalendar()[1] and d2 >= WINDOW_START and d2 <= TODAY_ET:
            out.append(dict(fri=d1, mon=d2, start=c1, end=o2))
    return out


# ---------------------------------------------------------------- step 3/4
def hl_markets():
    meta = hl({"type": "meta", "dex": "xyz"})
    names = {u["name"] for u in meta["universe"]}
    info = {}
    for s in SYMBOLS + ["COIN", "MSTR"]:
        name = f"xyz:{s}"
        if name not in names:
            info[s] = dict(name=None)
            continue
        first = {}
        for iv, _ in HL_INTERVALS + [("1d", 1440)]:
            c = hl({"type": "candleSnapshot", "req": {"coin": name, "interval": iv,
                                                     "startTime": ms(dt.datetime(2024, 1, 1, tzinfo=UTC)),
                                                     "endTime": ms(dt.datetime.now(UTC))}})
            first[iv] = from_ms(c[0]["t"]) if c else None
        info[s] = dict(name=name, first=first)
    return info


def perp_path(sym, name, wk, first):
    # finest interval whose retained history reaches back to the window start
    for iv, mins in HL_INTERVALS:
        if first.get(iv) and first[iv] <= wk["start"]:
            break
    else:
        return None
    req = {"coin": name, "interval": iv, "startTime": ms(wk["start"] - dt.timedelta(minutes=mins)),
           "endTime": ms(wk["end"])}
    c = hl({"type": "candleSnapshot", "req": req})
    s_ms, e_ms = ms(wk["start"]), ms(wk["end"])
    strict = [x for x in c if x["t"] >= s_ms and x["T"] + 1 <= e_ms]
    step = mins * 60_000
    first_open = -(-s_ms // step) * step
    expected = max(0, (e_ms - first_open) // step)
    pre = [x for x in c if x["T"] + 1 <= s_ms]  # candle closing at/before Fri close
    return dict(interval=iv, candles=strict, expected=expected, req=req,
                pre_close=float(pre[-1]["c"]) if pre else None)


# ---------------------------------------------------------------- step 5
def overnight(wks, feed_used):
    rows, by = [], {}
    for wk in wks:
        sun = wk["mon"] - dt.timedelta(days=(wk["mon"].weekday() + 1) % 7)
        s = dt.datetime.combine(sun, dt.time(20, 0), ET)
        e = dt.datetime.combine(sun, dt.time(20, 59), ET)  # Alpaca end is inclusive
        p = dict(symbols=",".join(SYMBOLS), timeframe="1Min", start=s.astimezone(UTC).isoformat().replace("+00:00", "Z"),
                 end=e.astimezone(UTC).isoformat().replace("+00:00", "Z"), feed="boats", limit=10000)
        r = alpaca("/stocks/bars", p)
        for sym in SYMBOLS:
            bars = (r.get("bars") or {}).get(sym) or []
            by[(sym, wk["fri"])] = bars
            for b in bars:
                t = dt.datetime.fromisoformat(b["t"].replace("Z", "+00:00"))
                rows.append([sym, wk["fri"].isoformat(), sun.isoformat(), b["t"], t.astimezone(ET).isoformat(),
                             b["o"], b["h"], b["l"], b["c"], b["v"], b["n"], b["vw"]])
    if not rows:
        raise StepEmpty("step 5: boats returned no bars for any weekend")
    write_csv("weekends/overnight_boats.csv",
              ["symbol", "weekend_fri", "sunday", "t_utc", "t_et", "open", "high", "low", "close", "volume",
               "trades", "vwap"], rows, "Alpaca Market Data (boats)", f"GET {ALPACA_DATA}/stocks/bars",
              "symbols=TSLA,NVDA,META timeframe=1Min feed=boats start=Sun 20:00 ET end=Sun 20:59 ET (inclusive), per weekend")
    return by


# ---------------------------------------------------------------- step 6
def kraken_book(sym):
    pair = f"{sym}xUSD"
    r = http(f"{KRAKEN}/Depth?pair={pair}&count=500&asset_class=tokenized_asset")
    if r.get("error"):
        raise RuntimeError(f"kraken {pair}: {r['error']}")
    (k, book), = r["result"].items()
    return k, book, now_utc()


def kraken_impact(sym, k, book, snap):
    bids = [(float(p), float(v)) for p, v, *_ in book["bids"]]
    asks = [(float(p), float(v)) for p, v, *_ in book["asks"]]
    mid = (bids[0][0] + asks[0][0]) / 2
    out = []
    for usd in SALE_SIZES:
        qty = usd / mid
        left, proceeds = qty, 0.0
        for p, v in bids:
            take = min(left, v)
            proceeds += take * p
            left -= take
            if left <= 1e-12:
                break
        filled = qty - left
        avg = proceeds / filled if filled else None
        out.append([snap, "kraken", sym, k, usd, f"{qty:.6f}", f"{filled / qty:.6f}", f"{proceeds:.2f}",
                    fmt(avg, 4), f"{mid:.4f}", fmt(pct(avg, mid)), "", f"book levels={len(bids)}"])
    return out, mid


def jup_mint(sym):
    r = http(f"{JUP}/tokens/v2/search?query={sym}x")
    hits = [t for t in r if t.get("symbol") == f"{sym}x" and t.get("isVerified")]
    if not hits:
        return None
    return max(hits, key=lambda t: t.get("liquidity") or 0)


def jup_impact(sym, ref_mid):
    tok = jup_mint(sym)
    if not tok:
        return [], None
    mint, dec = tok["id"], tok["decimals"]

    def q(usd):
        amt = int(usd / ref_mid * 10 ** dec)
        r = http(f"{JUP}/swap/v1/quote?inputMint={mint}&outputMint={USDC_MINT}&amount={amt}&slippageBps=10000")
        return amt / 10 ** dec, int(r["outAmount"]) / 1e6, r
    # reference price from a small ($1k) quote so the curve is self-consistent on-chain
    q_small, out_small, _ = q(1_000)
    ref = out_small / q_small
    snap, rows = now_utc(), []
    for usd in SALE_SIZES:
        qty, proceeds, r = q(usd)
        avg = proceeds / qty
        route = ">".join(x["swapInfo"].get("label", "?") for x in r.get("routePlan", []))
        rows.append([snap, "jupiter-solana", sym, mint, usd, f"{qty:.6f}", "1.000000", f"{proceeds:.2f}",
                     f"{avg:.4f}", f"{ref:.4f}", fmt(pct(avg, ref)), r.get("priceImpactPct", ""), route])
        time.sleep(0.5)
    return rows, tok


# ---------------------------------------------------------------- main
def main():
    os.makedirs(TD, exist_ok=True)
    print("step 1: daily bars")
    daily, feed = step1_daily()
    sess = sessions()
    wks = weekends(sess)
    if not wks:
        raise StepEmpty("no weekends in window")
    print(f"  {len(wks)} weekends, {wks[0]['fri']} -> {wks[-1]['mon']}")

    print("step 3: hyperliquid markets")
    mk = hl_markets()

    print("step 4: perp paths")
    paths = {}
    for sym in SYMBOLS:
        m = mk[sym]
        for wk in wks:
            if not m.get("name"):
                continue
            p = perp_path(sym, m["name"], wk, m["first"])
            if p is None:
                continue
            if not p["candles"]:
                raise StepEmpty(f"step 4: empty candle set for {sym} {wk['fri']}")
            rows = [[from_ms(x["t"]).isoformat(), from_ms(x["t"]).astimezone(ET).isoformat(),
                     x["o"], x["h"], x["l"], x["c"], x["v"], x["n"], p["interval"]] for x in p["candles"]]
            rel = f"weekends/paths/{sym}_{wk['fri'].isoformat()}.csv"
            write_csv(rel, ["t_utc", "t_et", "open", "high", "low", "close", "volume", "trades", "interval"], rows,
                      "Hyperliquid (perp dex xyz)", f"POST {HL_INFO} candleSnapshot",
                      json.dumps(p["req"]))
            paths[(sym, wk["fri"])] = p

    print("step 5: overnight boats")
    boats = overnight(wks, feed)

    print("step 2: weekend metrics")
    summary, counts = [], {}
    for sym in SYMBOLS:
        c = counts.setdefault(sym, dict(weekends=0, with_perp=0, stress=0, gap3=0, dd3=0, gap5=0))
        for wk in wks:
            fb, mb = daily.get((sym, wk["fri"])), daily.get((sym, wk["mon"]))
            flags = []
            if not fb or not mb:
                flags.append("missing_daily_bar")
            fc, mo = (fb or {}).get("c"), (mb or {}).get("o")
            gap = pct(mo, fc)
            p = paths.get((sym, wk["fri"]))
            low = dd = basis_fri = basis_mon = None
            iv, n, exp = "", 0, 0
            if p:
                iv, n, exp = p["interval"], len(p["candles"]), p["expected"]
                low = min(float(x["l"]) for x in p["candles"])
                dd = pct(low, fc)
                basis_fri = pct(p["pre_close"], fc)
                basis_mon = pct(float(p["candles"][-1]["c"]), mo)
                if n < exp:
                    flags.append(f"perp_gap_{exp - n}_candles")
                if iv == "4h":
                    flags.append("4h_boundary_coverage")
            else:
                flags.append("no_perp_data")
            b = boats.get((sym, wk["fri"])) or []
            sun_vwap = basis_sun = None
            if b:
                v = sum(x["v"] for x in b)
                sun_vwap = sum(x["vw"] * x["v"] for x in b) / v if v else None
                if p:
                    sun_s = ms(dt.datetime.fromisoformat(b[0]["t"].replace("Z", "+00:00")))
                    near = [x for x in p["candles"] if x["t"] <= sun_s < x["T"]]
                    if near:
                        basis_sun = pct(float(near[0]["c"]), sun_vwap)
                if len(b) < 60:
                    flags.append(f"boats_{60 - len(b)}_missing_min")
            else:
                flags.append("no_boats_data")
            for name, val in (("fri", basis_fri), ("sun", basis_sun), ("mon", basis_mon)):
                if val is not None and abs(val) > 0.02:
                    flags.append(f"basis_{name}>2%")
            stress = (gap is not None and abs(gap) >= STRESS_PCT) or (dd is not None and dd <= -STRESS_PCT)
            c["weekends"] += 1
            c["with_perp"] += bool(p)
            c["stress"] += stress
            c["gap3"] += gap is not None and abs(gap) >= STRESS_PCT
            c["dd3"] += dd is not None and dd <= -STRESS_PCT
            c["gap5"] += gap is not None and abs(gap) >= SRS_GAP_PCT
            summary.append([sym, wk["fri"].isoformat(), wk["mon"].isoformat(),
                            wk["start"].astimezone(UTC).isoformat(), wk["end"].astimezone(UTC).isoformat(),
                            fmt(fc), fmt(mo), fmt(gap), iv, n, exp, fmt(low), fmt(dd), len(b), fmt(sun_vwap, 4),
                            fmt(basis_fri), fmt(basis_sun), fmt(basis_mon), "stress" if stress else "",
                            "gap5" if gap is not None and abs(gap) >= SRS_GAP_PCT else "", ";".join(flags)])
    write_csv("weekends/weekends.csv",
              ["symbol", "fri_date", "mon_date", "window_start_utc", "window_end_utc", "fri_close", "mon_open",
               "gap_pct", "perp_interval", "perp_candles", "perp_expected", "perp_low", "max_drawdown_pct",
               "boats_bars", "sun_boats_vwap", "basis_fri_perp_vs_close", "basis_sun_perp_vs_boats",
               "basis_mon_perp_vs_open", "tag", "srs_gap5", "flags"], summary,
              "derived", "official_prices.csv + paths/ + overnight_boats.csv",
              "gap=Mon open/Fri close-1; dd=min(perp low in [Fri close, Mon 09:30 ET])/Fri close-1; stress if |gap|>=3% or dd<=-3%")

    print("step 6: exit depth")
    impact = []
    books = {}
    for sym in SYMBOLS:
        k, book, snap = kraken_book(sym)
        rows = [[snap, side, p, v, ts] for side in ("bids", "asks") for p, v, ts in book[side]]
        if not rows:
            raise StepEmpty(f"step 6: empty Kraken book for {sym}")
        write_csv(f"pools/kraken_{k}_book.csv", ["snapshot_utc", "side", "price", "volume", "level_ts"], rows,
                  "Kraken spot (xStocks)", f"GET {KRAKEN}/Depth", f"pair={k} count=500 asset_class=tokenized_asset")
        kr, mid = kraken_impact(sym, k, book, snap)
        impact += kr
        jr, tok = jup_impact(sym, mid)
        if not jr:
            print(f"  no verified Jupiter token for {sym}x")
        impact += jr
        books[sym] = dict(pair=k, mint=tok["id"] if tok else None)
    write_csv("pools/impact_curves.csv",
              ["snapshot_utc", "venue", "symbol", "market", "sale_usd", "tokens_sold", "filled_fraction",
               "proceeds_usd", "avg_price", "ref_price", "impact_pct", "venue_reported_impact", "route"],
              impact, "Kraken Depth + Jupiter quote", f"GET {KRAKEN}/Depth; GET {JUP}/swap/v1/quote",
              "sell xStock for USD/USDC; Kraken: walk visible bids, ref=mid; Jupiter: ref=$1k quote price, slippageBps=10000")

    write_manifest(feed, wks, mk, counts, books)
    print(json.dumps(counts, indent=1))


VALIDATION_NOTES = '''
## Validation notes

- Cross-source alignment: no weekend has |basis| > 2% between the perp and the Friday close, the Sunday boats VWAP, or the Monday open (columns `basis_*` in `weekends/weekends.csv`). No perp candle gaps in any path file.
- `no_perp_data`: weekends before the xyz listing (TSLA and NVDA before 2025-11-14, META before 2025-11-21). These have gap_pct only; stress for them is gap-based.
- `no_boats_data`: five are Sunday sessions before a Monday holiday (no Blue Ocean session). 2026-03-06 is the DST Sunday: boats opened at 01:00 UTC (21:00 EDT), after the 20:00-21:00 ET window.
- `boats_N_missing_min`: minutes with no prints. Alpaca omits bars with no trades, so these are thin-liquidity minutes, not outages (most frequent for META).
- `4h_boundary_coverage`: weekends before 2026-05-02 use 4h candles (Hyperliquid 5000-candle retention), so the drawdown misses up to 3h after the close and 2.5h before the open.
- Kraken impact curves walk only the visible book (count=500). `filled_fraction < 1` means the sale exceeds total visible bids; `avg_price` is over the filled part.
- Jupiter `ref_price` is the price of a $1k quote; `venue_reported_impact` is Jupiter's own `priceImpactPct`.
'''


def write_manifest(feed, wks, mk, counts, books):
    lines = ["# testdata MANIFEST", "",
             f"Generated {now_utc()} by `scripts/fetch_benchmark.py`. Session logic in America/New_York.",
             f"Window {WINDOW_START} to {TODAY_ET}; {len(wks)} weekends ({wks[0]['fri']} to {wks[-1]['mon']}).",
             "Weekend = last session of one ISO week to first session of the next, from the Alpaca trading calendar "
             "(handles Monday holidays and early closes). Bars and snapshots only.", "",
             "## Daily feed", f"Daily bars use feed `{feed}` (adjustment=raw). Alpaca daily bars are consolidated aggregates, "
             "not exchange auction prints.", "",
             "## Hyperliquid markets (perp dex `xyz`)", "",
             "| symbol | market | earliest 1d | earliest 4h | earliest 1h | earliest 15m |", "|---|---|---|---|---|---|"]
    for s, m in mk.items():
        f = m.get("first") or {}
        g = lambda k: f[k].date().isoformat() if f.get(k) else "n/a"
        lines.append(f"| {s} | {m.get('name') or 'not listed'} | {g('1d')} | {g('4h')} | {g('1h')} | {g('15m')} |")
    lines += ["", "candleSnapshot serves only the latest 5000 candles per interval; each weekend uses the finest interval "
              "whose history reaches its Friday close (15m, then 1h, then 4h). 4h candles are UTC-aligned, so in EST "
              "they do not cover the first 3h after the Friday close or the last 2.5h before the Monday open "
              "(flag `4h_boundary_coverage`).", "",
              "## Stress counts", "", "| symbol | weekends | with perp | stress (3%) | gap>=3% | dd<=-3% | gap>=5% (SRS) |",
              "|---|---|---|---|---|---|---|"]
    for s, c in counts.items():
        lines.append(f"| {s} | {c['weekends']} | {c['with_perp']} | {c['stress']} | {c['gap3']} | {c['dd3']} | {c['gap5']} |")
    lines += ["", "## Exit-depth markets", ""]
    for s, b in books.items():
        lines.append(f"- {s}: Kraken `{b['pair']}`, Jupiter mint `{b['mint']}`")
    lines += VALIDATION_NOTES.strip("\n").split("\n")
    lines += ["", "## Files", "", "| file | source | endpoint | parameters | retrieved (UTC) | rows |",
              "|---|---|---|---|---|---|"]
    for m in MANIFEST:
        lines.append(f"| `{m['file']}` | {m['source']} | `{m['endpoint']}` | `{m['params']}` | {m['retrieved_utc']} | {m['rows']} |")
    with open(os.path.join(TD, "MANIFEST.md"), "w") as f:
        f.write("\n".join(lines) + "\n")


# ================================================================ D-99 follow-ups
EXT_SYMBOLS = ["COIN", "MSTR"]
ALL_SYMBOLS = SYMBOLS + EXT_SYMBOLS
D99_MARK = "<!-- D-99 follow-ups (generated by scripts/fetch_benchmark.py) -->"
WK_HEADER = ["symbol", "fri_date", "mon_date", "window_start_utc", "window_end_utc", "fri_close", "mon_open",
             "gap_pct", "perp_interval", "perp_candles", "perp_expected", "perp_low", "max_drawdown_pct",
             "boats_bars", "sun_boats_vwap", "basis_fri_perp_vs_close", "basis_sun_perp_vs_boats",
             "basis_mon_perp_vs_open", "tag", "srs_gap5", "flags"]
WN_HEADER = ["symbol", "weekday", "close_date", "open_date", "window_start_utc", "window_end_utc", "close_price",
             "open_price", "gap_pct", "perp_interval", "perp_candles", "perp_expected", "perp_low",
             "max_drawdown_pct", "basis_close_perp_vs_close", "basis_open_perp_vs_open", "tag", "flags"]
EPS = 1e-9


def downside(gap, dd):
    return (gap is not None and gap <= -STRESS_PCT + EPS) or (dd is not None and dd <= -STRESS_PCT + EPS)


def f_or_none(x):
    return float(x) if x not in ("", None) else None


def retag_weekends():
    """Rewrite only the tag column of weekends/weekends.csv (downside-only). No network."""
    path = os.path.join(TD, "weekends", "weekends.csv")
    with open(path, newline="") as f:
        rows = list(csv.reader(f))
    hdr, body = rows[0], rows[1:]
    ti, gi, di, si = hdr.index("tag"), hdr.index("gap_pct"), hdr.index("max_drawdown_pct"), hdr.index("symbol")
    counts = {}
    for r in body:
        gap, dd = f_or_none(r[gi]), f_or_none(r[di])
        old = r[ti] == "stress"
        # transparency check: the old rule is |gap|>=3% or dd<=-3%
        chk = (gap is not None and abs(gap) >= STRESS_PCT - EPS) or (dd is not None and dd <= -STRESS_PCT + EPS)
        if chk != old:
            print(f"  WARNING old tag mismatch {r[si]} {r[1]}: tagged={old} recomputed={chk}")
        new = downside(gap, dd)
        c = counts.setdefault(r[si], dict(weekends=0, old_stress=0, new_stress=0, gap_down=0, gap_up=0, dd3=0,
                                          flipped=0))
        c["weekends"] += 1
        c["old_stress"] += old
        c["new_stress"] += new
        c["gap_down"] += gap is not None and gap <= -STRESS_PCT + EPS
        c["gap_up"] += gap is not None and gap >= STRESS_PCT - EPS
        c["dd3"] += dd is not None and dd <= -STRESS_PCT + EPS
        c["flipped"] += old and not new
        r[ti] = "stress" if new else ""
    with open(path, "w", newline="") as f:
        csv.writer(f).writerows([hdr] + body)
    return counts


def hl_series(name, end_ms):
    """Latest <=5000 candles per interval ending at the pinned end: {iv: (first_dt, candles)}."""
    out = {}
    for iv, mins in HL_INTERVALS:
        c = hl({"type": "candleSnapshot", "req": {"coin": name, "interval": iv,
                                                 "startTime": end_ms - 5200 * mins * 60_000, "endTime": end_ms}})
        c = [x for x in c if x["T"] + 1 <= end_ms]
        out[iv] = (from_ms(c[0]["t"]) if c else None, c, len(c))
    return out


def slice_path(series, start, end):
    for iv, mins in HL_INTERVALS:
        first = series[iv][0]
        if first and first <= start:
            break
    else:
        return None
    s_ms, e_ms = ms(start), ms(end)
    strict = [x for x in series[iv][1] if x["t"] >= s_ms and x["T"] + 1 <= e_ms]
    step = mins * 60_000
    expected = max(0, (e_ms - (-(-s_ms // step) * step)) // step)
    pre = [x for x in series[iv][1] if x["T"] + 1 <= s_ms]
    return dict(interval=iv, candles=strict, expected=expected,
                pre_close=float(pre[-1]["c"]) if pre else None)


def path_rows(p):
    return [[from_ms(x["t"]).isoformat(), from_ms(x["t"]).astimezone(ET).isoformat(),
             x["o"], x["h"], x["l"], x["c"], x["v"], x["n"], p["interval"]] for x in p["candles"]]


PATH_HDR = ["t_utc", "t_et", "open", "high", "low", "close", "volume", "trades", "interval"]


def daily_bars(symbols, end_utc):
    start = WINDOW_START - dt.timedelta(days=5)
    params = dict(symbols=",".join(symbols), timeframe="1Day", start=start.isoformat(), end=end_utc,
                  feed="sip", adjustment="raw", limit=10000)
    feed = "sip"
    try:
        r = alpaca("/stocks/bars", params)
    except RuntimeError as e:
        print(f"sip refused ({e}); falling back to iex")
        feed = params["feed"] = "iex"
        r = alpaca("/stocks/bars", params)
    out, rows = {}, []
    for s in symbols:
        bars = (r.get("bars") or {}).get(s) or []
        if not bars:
            raise StepEmpty(f"no daily bars for {s}")
        for b in bars:
            d = dt.datetime.fromisoformat(b["t"].replace("Z", "+00:00")).astimezone(ET).date()
            out[(s, d)] = dict(o=b["o"], c=b["c"])
            rows.append([d.isoformat(), s, b["o"], b["c"]])
    rows.sort()
    return out, rows, feed, params


def existing_daily():
    out = {}
    with open(os.path.join(TD, "weekends", "official_prices.csv"), newline="") as f:
        for r in csv.DictReader(f):
            out[(r["symbol"], dt.date.fromisoformat(r["date"]))] = dict(o=float(r["open"]), c=float(r["close"]))
    return out


def weeknights(sess):
    """Closures between two sessions of the same ISO week (weekends are the other file)."""
    out = []
    for (d1, _, c1), (d2, o2, _) in zip(sess, sess[1:]):
        if d1.isocalendar()[:2] == d2.isocalendar()[:2] and d2 >= WINDOW_START and d2 <= TODAY_ET:
            out.append(dict(fri=d1, mon=d2, start=c1, end=o2))
    return out


def metrics_row(sym, wk, daily, p, boats, weekend):
    fb, mb = daily.get((sym, wk["fri"])), daily.get((sym, wk["mon"]))
    flags = []
    if not fb or not mb:
        flags.append("missing_daily_bar")
    fc, mo = (fb or {}).get("c"), (mb or {}).get("o")
    gap = pct(mo, fc)
    low = dd = basis_fri = basis_mon = None
    iv, n, exp = "", 0, 0
    if p:
        iv, n, exp = p["interval"], len(p["candles"]), p["expected"]
        if p["candles"]:
            low = min(float(x["l"]) for x in p["candles"])
            dd = pct(low, fc)
            basis_mon = pct(float(p["candles"][-1]["c"]), mo)
        basis_fri = pct(p["pre_close"], fc)
        if n < exp:
            flags.append(f"perp_gap_{exp - n}_candles")
        if iv == "4h":
            flags.append("4h_boundary_coverage")
    else:
        flags.append("no_perp_data")
    sun_vwap = basis_sun = None
    b = boats or []
    if weekend:
        if b:
            v = sum(x["v"] for x in b)
            sun_vwap = sum(x["vw"] * x["v"] for x in b) / v if v else None
            if p:
                sun_s = ms(dt.datetime.fromisoformat(b[0]["t"].replace("Z", "+00:00")))
                near = [x for x in p["candles"] if x["t"] <= sun_s < x["T"]]
                if near:
                    basis_sun = pct(float(near[0]["c"]), sun_vwap)
            if len(b) < 60:
                flags.append(f"boats_{60 - len(b)}_missing_min")
        else:
            flags.append("no_boats_data")
    for name, val in (("fri", basis_fri), ("sun", basis_sun), ("mon", basis_mon)):
        if val is not None and abs(val) > 0.02:
            flags.append(f"basis_{name}>2%")
    stress = downside(gap, dd)
    return dict(fc=fc, mo=mo, gap=gap, iv=iv, n=n, exp=exp, low=low, dd=dd, bf=basis_fri, bs=basis_sun,
                bm=basis_mon, stress=stress, flags=flags, nb=len(b), vw=sun_vwap)


def weekend_csv_row(sym, wk, m):
    return [sym, wk["fri"].isoformat(), wk["mon"].isoformat(), wk["start"].astimezone(UTC).isoformat(),
            wk["end"].astimezone(UTC).isoformat(), fmt(m["fc"]), fmt(m["mo"]), fmt(m["gap"]), m["iv"], m["n"],
            m["exp"], fmt(m["low"]), fmt(m["dd"]), m["nb"], fmt(m["vw"], 4), fmt(m["bf"]), fmt(m["bs"]),
            fmt(m["bm"]), "stress" if m["stress"] else "",
            "gap5" if m["gap"] is not None and abs(m["gap"]) >= SRS_GAP_PCT else "", ";".join(m["flags"])]


def run_followups():
    pin_end = dt.datetime.combine(dt.date.fromisoformat(PIN_END), dt.time(23, 39, 4), UTC)
    end_ms = ms(pin_end)
    end_iso = pin_end.isoformat().replace("+00:00", "Z")
    print(f"window pinned to end {PIN_END}")

    print("followup 1: downside-only re-tag of weekends/weekends.csv")
    retag = retag_weekends()
    for s, c in retag.items():
        print(f"  {s}: old(upside-inclusive)={c['old_stress']} new(downside-only)={c['new_stress']}")

    print("calendar + daily bars")
    sess = sessions()
    wks = weekends(sess)
    wns = weeknights(sess)
    print(f"  {len(wks)} weekends, {len(wns)} weeknights")
    daily = existing_daily()
    ext_daily, ext_rows, feed, dparams = daily_bars(EXT_SYMBOLS, end_iso)
    daily.update(ext_daily)
    write_csv("coin_mstr/official_prices.csv", ["date", "symbol", "open", "close"], ext_rows,
              f"Alpaca Market Data ({feed})", f"GET {ALPACA_DATA}/stocks/bars", dparams)

    print("hyperliquid series (5 symbols x 3 intervals)")
    meta = hl({"type": "meta", "dex": "xyz"})
    names = {u["name"] for u in meta["universe"]}
    series, listed = {}, {}
    for s in ALL_SYMBOLS:
        listed[s] = f"xyz:{s}" if f"xyz:{s}" in names else None
        if listed[s]:
            series[s] = hl_series(listed[s], end_ms)
            print(f"  {s}: " + ", ".join(f"{iv} first={series[s][iv][0]} n={series[s][iv][2]}" for iv, _ in HL_INTERVALS))
        else:
            print(f"  {s}: not listed on xyz")

    print("COIN/MSTR weekends: paths, boats, rows")
    ext_wk_rows, ext_wk_cnt = [], {}
    boats = {}
    sym_save = SYMBOLS[:]
    SYMBOLS[:] = EXT_SYMBOLS  # overnight() iterates the module list
    try:
        boats = overnight_ext(wks)
    finally:
        SYMBOLS[:] = sym_save
    for sym in EXT_SYMBOLS:
        c = ext_wk_cnt.setdefault(sym, dict(weekends=0, with_perp=0, stress=0, old_stress=0))
        for wk in wks:
            p = slice_path(series[sym], wk["start"], wk["end"]) if sym in series else None
            if p is not None and not p["candles"]:
                p = None
            if p:
                rel = f"coin_mstr/paths/{sym}_{wk['fri'].isoformat()}.csv"
                write_csv(rel, PATH_HDR, path_rows(p), "Hyperliquid (perp dex xyz)",
                          f"POST {HL_INFO} candleSnapshot", f"coin={listed[sym]} interval={p['interval']} pinned end {PIN_END}")
            m = metrics_row(sym, wk, daily, p, boats.get((sym, wk["fri"])), True)
            ext_wk_rows.append(weekend_csv_row(sym, wk, m))
            c["weekends"] += 1
            c["with_perp"] += bool(p)
            c["stress"] += m["stress"]
            gap, dd = m["gap"], m["dd"]
            c["old_stress"] += (gap is not None and abs(gap) >= STRESS_PCT - EPS) or (dd is not None and dd <= -STRESS_PCT + EPS)
    write_csv("coin_mstr/weekends.csv", WK_HEADER, ext_wk_rows, "derived",
              "coin_mstr/official_prices.csv + paths/ + overnight_boats.csv",
              "COIN, MSTR; same rules as weekends/weekends.csv; stress (D-99) if gap<=-3% or dd<=-3%")

    print("weeknights")
    wn_rows, wn_cnt, wn_files = [], {}, {}
    for sym in ALL_SYMBOLS:
        c = wn_cnt.setdefault(sym, dict(weeknights=0, with_perp=0, stress=0))
        for wk in wns:
            p = slice_path(series[sym], wk["start"], wk["end"]) if sym in series else None
            if p is not None and not p["candles"]:
                p = None
            if p:
                write_csv(f"weeknights/paths/{sym}_{wk['fri'].isoformat()}.csv", PATH_HDR, path_rows(p), "", "", "",
                          manifest=False)
                wn_files[sym] = wn_files.get(sym, 0) + 1
            m = metrics_row(sym, wk, daily, p, None, False)
            extra = []
            if (wk["mon"] - wk["fri"]).days > 1:
                extra.append("multi_day_closure")
            if wk["start"].astimezone(ET).time() < dt.time(16, 0):
                extra.append("early_close")
            wn_rows.append([sym, wk["fri"].strftime("%a"), wk["fri"].isoformat(), wk["mon"].isoformat(),
                            wk["start"].astimezone(UTC).isoformat(), wk["end"].astimezone(UTC).isoformat(),
                            fmt(m["fc"]), fmt(m["mo"]), fmt(m["gap"]), m["iv"], m["n"], m["exp"], fmt(m["low"]),
                            fmt(m["dd"]), fmt(m["bf"]), fmt(m["bm"]), "stress" if m["stress"] else "",
                            ";".join(m["flags"] + extra)])
            c["weeknights"] += 1
            c["with_perp"] += bool(p)
            c["stress"] += m["stress"]
    write_csv("weeknights/weeknights.csv", WN_HEADER, wn_rows, "derived",
              "official_prices.csv + coin_mstr/official_prices.csv + Hyperliquid candleSnapshot",
              "closure = regular close to next regular open within one ISO week (Alpaca calendar, early closes handled); "
              "stress if gap<=-3% or dd<=-3%")
    for s, n in wn_files.items():
        MANIFEST.append(dict(file=f"weeknights/paths/{s}_<close_date>.csv ({n} files)", source="Hyperliquid (perp dex xyz)",
                             endpoint=f"POST {HL_INFO} candleSnapshot",
                             params=f"coin={listed[s]} finest interval reaching the close; pinned end {PIN_END}",
                             retrieved_utc=now_utc(), rows=0))
    check_size()

    print("COIN/MSTR exit depth")
    impact, books = [], {}
    last_close = {}
    for (s, d), b in sorted(ext_daily.items()):
        last_close[s] = b["c"]
    for sym in EXT_SYMBOLS:
        book = None
        try:
            k, bk, snap = kraken_book(sym)
            rows = [[snap, side, p, v, ts] for side in ("bids", "asks") for p, v, ts in bk[side]]
            if rows:
                write_csv(f"pools/kraken_{k}_book.csv", ["snapshot_utc", "side", "price", "volume", "level_ts"], rows,
                          "Kraken spot (xStocks)", f"GET {KRAKEN}/Depth", f"pair={k} count=500 asset_class=tokenized_asset")
                kr, mid = kraken_impact(sym, k, bk, snap)
                impact += kr
                book = dict(pair=k, mid=mid)
        except Exception as e:  # not listed, or empty book
            print(f"  Kraken {sym}xUSD: {str(e)[:160]}")
        ref = book["mid"] if book else last_close[sym]
        try:
            jr, tok = jup_impact(sym, ref)
        except Exception as e:
            print(f"  Jupiter {sym}x: {str(e)[:160]}")
            jr, tok = [], None
        if not jr:
            print(f"  no verified Jupiter token for {sym}x")
        impact += jr
        books[sym] = dict(pair=book["pair"] if book else None, mint=tok["id"] if tok else None)
    if impact:
        # additive: append to the committed impact_curves.csv, existing rows untouched
        path = os.path.join(TD, "pools", "impact_curves.csv")
        with open(path, newline="") as f:
            have = [r for r in csv.reader(f)]
        have = [r for r in have if len(r) < 3 or r[2] not in EXT_SYMBOLS]  # idempotent re-run
        with open(path, "w", newline="") as f:
            csv.writer(f).writerows(have + impact)
    MANIFEST.append(dict(file="pools/impact_curves.csv (COIN/MSTR rows appended)", source="Kraken Depth + Jupiter quote",
                         endpoint=f"GET {KRAKEN}/Depth; GET {JUP}/swap/v1/quote",
                         params="as the original rows; Jupiter ref for COIN/MSTR = $1k quote price",
                         retrieved_utc=now_utc(), rows=len(impact)))

    write_followup_manifest(retag, ext_wk_cnt, wn_cnt, listed, series, books, len(wks), len(wns), feed)
    print(json.dumps(dict(retag=retag, coin_mstr_weekends=ext_wk_cnt, weeknights=wn_cnt), indent=1))


def overnight_ext(wks):
    """Boats for COIN/MSTR only (SYMBOLS is temporarily swapped by the caller); own CSV."""
    rows, by = [], {}
    for wk in wks:
        sun = wk["mon"] - dt.timedelta(days=(wk["mon"].weekday() + 1) % 7)
        s = dt.datetime.combine(sun, dt.time(20, 0), ET)
        e = dt.datetime.combine(sun, dt.time(20, 59), ET)
        p = dict(symbols=",".join(EXT_SYMBOLS), timeframe="1Min", start=s.astimezone(UTC).isoformat().replace("+00:00", "Z"),
                 end=e.astimezone(UTC).isoformat().replace("+00:00", "Z"), feed="boats", limit=10000)
        r = alpaca("/stocks/bars", p)
        for sym in EXT_SYMBOLS:
            bars = (r.get("bars") or {}).get(sym) or []
            by[(sym, wk["fri"])] = bars
            for b in bars:
                t = dt.datetime.fromisoformat(b["t"].replace("Z", "+00:00"))
                rows.append([sym, wk["fri"].isoformat(), sun.isoformat(), b["t"], t.astimezone(ET).isoformat(),
                             b["o"], b["h"], b["l"], b["c"], b["v"], b["n"], b["vw"]])
    write_csv("coin_mstr/overnight_boats.csv",
              ["symbol", "weekend_fri", "sunday", "t_utc", "t_et", "open", "high", "low", "close", "volume",
               "trades", "vwap"], rows, "Alpaca Market Data (boats)", f"GET {ALPACA_DATA}/stocks/bars",
              "symbols=COIN,MSTR timeframe=1Min feed=boats start=Sun 20:00 ET end=Sun 20:59 ET (inclusive), per weekend")
    return by


def write_followup_manifest(retag, ext_cnt, wn_cnt, listed, series, books, n_wk, n_wn, feed):
    path = os.path.join(TD, "MANIFEST.md")
    with open(path) as f:
        text = f.read()
    if D99_MARK in text:
        text = text[:text.index(D99_MARK)].rstrip("\n") + "\n"
    # annotate the original (upside-inclusive) table and the weekends.csv params
    text = text.replace("## Stress counts\n", "## Stress counts (original capture, upside-inclusive; superseded by D-99 below)\n", 1) \
        if "superseded by D-99" not in text else text
    text = text.replace("stress if |gap|>=3% or dd<=-3%", "stress (D-99) if gap<=-3% or dd<=-3%; originally |gap|>=3% or dd<=-3%")
    L = [D99_MARK, "", "## D-99 follow-ups", "",
         f"Generated {now_utc()} by `scripts/fetch_benchmark.py` (default follow-up mode). Collection window end pinned to "
         f"{PIN_END} (the original capture date); the TSLA/NVDA/META weekend files, paths, boats, daily prices and "
         "Kraken/Jupiter rows were NOT re-fetched. The only change to a committed file is the `tag` column of "
         "`weekends/weekends.csv` (plus COIN/MSTR rows appended to `pools/impact_curves.csv`).", "",
         "### Downside-only stress tag (weekends)", "",
         "`tag=stress` iff Monday gap <= -3% or perp max drawdown <= -3% (upside gaps no longer count). "
         "`old` is the original upside-inclusive count (|gap| >= 3% or dd <= -3%).", "",
         "| symbol | weekends | stress (downside-only) | old (upside-inclusive) | gap<=-3% | gap>=+3% | dd<=-3% | flipped to untagged |",
         "|---|---|---|---|---|---|---|---|"]
    for s, c in retag.items():
        L.append(f"| {s} | {c['weekends']} | {c['new_stress']} | {c['old_stress']} | {c['gap_down']} | {c['gap_up']} | {c['dd3']} | {c['flipped']} |")
    L += ["", "### COIN and MSTR (`coin_mstr/`)", "",
          f"Daily bars feed `{feed}`; same weekend definition, rules and flags as the main weekend set. Files: "
          "`official_prices.csv`, `weekends.csv`, `overnight_boats.csv`, `paths/<SYM>_<fri>.csv`.", "",
          "| symbol | HL market | earliest 4h | earliest 1h | earliest 15m | weekends | with perp | stress (downside-only) | old (upside-inclusive) |",
          "|---|---|---|---|---|---|---|---|---|"]
    for s in ALL_SYMBOLS:
        if s in SYMBOLS:
            continue
        sr = series.get(s)
        g = lambda iv: sr[iv][0].date().isoformat() if sr and sr[iv][0] else "n/a"
        c = ext_cnt[s]
        L.append(f"| {s} | {listed[s] or 'not listed'} | {g('4h')} | {g('1h')} | {g('15m')} | {c['weekends']} | {c['with_perp']} | {c['stress']} | {c['old_stress']} |")
    L += ["", "### Weeknight closures (`weeknights/`)", "",
          "Each closure from the regular close to the next regular open when both sessions fall in the same ISO week "
          "(Alpaca trading calendar, early closes handled; a midweek holiday is one multi-day closure, flag "
          "`multi_day_closure`). Columns as `weekends/weekends.csv` where they apply (`close_date`/`open_date` replace "
          "`fri_date`/`mon_date`; no Sunday boats columns). `weeknights.csv` plus `paths/<SYM>_<close_date>.csv` perp "
          "paths at the finest interval reaching the close (4h coverage caveat as for weekends). Stress rule is downside-only.", "",
          f"{n_wn} closures per symbol ({n_wk} weekends in the weekend set).", "",
          "| symbol | weeknights | with perp path | stress (downside-only) |", "|---|---|---|---|"]
    for s, c in wn_cnt.items():
        L.append(f"| {s} | {c['weeknights']} | {c['with_perp']} | {c['stress']} |")
    L += ["", "### COIN/MSTR exit depth", ""]
    for s, b in books.items():
        L.append(f"- {s}: Kraken {'`' + b['pair'] + '`' if b['pair'] else 'not listed'}, "
                 f"Jupiter {'mint `' + b['mint'] + '`' if b['mint'] else 'no verified token'}")
    L += ["", "### Files added or touched by the follow-ups", "", "| file | source | endpoint | parameters | retrieved (UTC) | rows |",
          "|---|---|---|---|---|---|"]
    for m in MANIFEST:
        L.append(f"| `{m['file']}` | {m['source']} | `{m['endpoint']}` | `{m['params']}` | {m['retrieved_utc']} | {m['rows']} |")
    with open(path, "w") as f:
        f.write(text.rstrip("\n") + "\n\n" + "\n".join(L) + "\n")


if __name__ == "__main__":
    if not FULL:
        try:
            run_followups()
        except StepEmpty as e:
            raise SystemExit(f"STOP: {e}")
        raise SystemExit(0)
    try:
        main()
    except StepEmpty as e:
        raise SystemExit(f"STOP: {e}")
