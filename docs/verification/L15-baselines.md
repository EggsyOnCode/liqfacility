# Verification: L15-baselines (round 1) - PASS

HEAD at verification: e445ebe (red commit e6c6a7a).

- git status --porcelain: clean before the report.
- make ci: exit 0 (fmt-check, vet, lint, staticcheck, race tests, cover >= 90% on domain, arch incl. TestNFR_01/TestNFR_13, trace, nofloat, gates-selftest, forge-fmt, forge-test 153 passed).
- STAGE=L15-baselines make trace: OK, 11 of 11 IDs covered.
- STAGE= make trace-full: fails only on FR-MOR-01..06 (owned by L14); no other gap.
- test_integrity e6c6a7a..HEAD: OK, no test file changed (main..HEAD lists cmd/liqctl/liqctl_test.go only because the red commit itself edited it).
- make mutation: skipped; the lane adds no internal/domain code (git diff main shows no change under internal/domain).
- Frozen packages (domain/shared, domain/events, ports, app interfaces, contracts/src/interfaces): unchanged vs main.
- Determinism: `make bench` run twice, byte-identical, and equal to committed docs/benchmark/report.md.
- Report content: 6 real weekends (5 with perp reference) and both synthetic shocks, impact sweep 0.5x/1x/2x, LTV sensitivity, stress label per weekend, "perp-reconstructed reference" wording, Chainlink section states no data, caveats (book replay, UNVERIFIED placeholders, NVDA 2026-11-20 unverified). No float in baselines/report code. Charts: tables plus ASCII sparklines (PROVISIONAL D-L15-01).

## Non-blocking observations
1. Impact sweep is non-monotonic for A, C, E borrower loss (0.5x: 295,922 > 1x: 90,651). It follows from the "liquidator acts only if bonus > impact + gas" rule (cheaper impact makes more positions worth liquidating) but the report does not explain it; add a sentence.
2. TestFR_BL_03_CapAboveTheLTVLeavesPositionsUnchanged has a title that contradicts its first assertion (noted in D-L15-03). Test-author wording defect only.
3. Highest LTV with zero bad debt shows 5999 for baselines vs 6000 for D; semantics (strictly below LLTV) are not explained in the report.
