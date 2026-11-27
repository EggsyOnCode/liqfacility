# L8-adapters verification

Verified HEAD 104b4a6 (red 6fa03c0). Result: PASS.

- git status --porcelain: clean before the report.
- make ci: exit 0 (fmt, vet, lint, staticcheck, race tests, coverage gate, arch, trace, nofloat, gates selftest, forge).
- STAGE=L8-adapters make trace: 4 of 4 IDs covered (NFR-02, 04, 05, 06).
- test_integrity.sh 6fa03c0 HEAD: OK, no test file (including porttest/*) changed after red.
- make mutation: skipped, lane has no internal/domain code (adapters and port suites only).
- Frozen packages: only additions under internal/ports/porttest (new subpackage, D-L8-08, archtest exemption in rules.go specified by red TestArch_PorttestMayImportPortsAndDomain). internal/domain/*, internal/app, contracts/src/interfaces, ports package files unchanged.
- go test -race -count=3 on adapters and archtest: pass.
- Code review: tx atomicity, optimistic versions, deterministic list order (sorted), no time.Now/rand/float in adapters, simvenue lapse at validUntil, per (venue, position) marks, I7 settlement hook, simledger contract suite passes without change.

Non-blocking notes
- memstore publishes after releasing the store lock, so concurrent Do calls may deliver events in an order different from commit order (the log keeps commit order). Documented in D-L8-01(c).
- table.save increments the creation counter before commit, so a rolled-back create leaves a gap; ordering is unaffected.
- Adapter coverage is not gated (coverage.sh covers domain only).
