#!/usr/bin/env bash
# Self-test of the gate scripts against throwaway fixtures: proves each gate
# fails when it should and passes when it should.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
failures=0

expect() { # expect <0|nonzero> <description> <command...>
  local want="$1" desc="$2"
  shift 2
  if "$@" >"$TMP/out" 2>&1; then got=0; else got=1; fi
  if { [ "$want" = 0 ] && [ "$got" = 0 ]; } || { [ "$want" != 0 ] && [ "$got" != 0 ]; }; then
    echo "  ok: $desc"
  else
    echo "  FAIL: $desc (wanted exit $want, got $got)"
    sed 's/^/    | /' "$TMP/out"
    failures=$((failures + 1))
  fi
}

echo "traceability.sh"
R="$TMP/trace"
mkdir -p "$R/docs" "$R/pkg" "$R/contracts/test" "$R/stages"
cat >"$R/docs/srs.md" <<'SRS'
| FR-COM-06 | something |
| FR-VEN-01 | something |
| NFR-09 | perf |
Invariant I5 holds. NFR-X and FR-COM are not IDs.
SRS
export ROOT="$R" ALLOWLIST="$R/allow.txt" STAGE_DIR="$R/stages"
: >"$ALLOWLIST"
expect 1 "fails when no tests exist" "$HERE/traceability.sh"
echo 'package pkg
func TestFR_COM_06_Something(t *testing.T) {}
func TestI5_Order(t *testing.T) {}' >"$R/pkg/a_test.go"
expect 1 "still fails with FR-VEN-01 and NFR-09 missing" "$HERE/traceability.sh"
echo 'contract T { function test_FR_VEN_01_Thing() public {} }' >"$R/contracts/test/T.t.sol"
echo 'package pkg
func BenchmarkNFR_09_Reserve(b *testing.B) {}' >"$R/pkg/b_test.go"
expect 0 "passes when Go tests, benchmark and forge test cover every ID" "$HERE/traceability.sh"
echo 'package pkg
func TestFR_COM_061_Wrong(t *testing.T) {}' >"$R/pkg/b_test.go"
expect 1 "a longer ID (FR_COM_061) does not satisfy NFR-09 or FR-COM-06" "$HERE/traceability.sh"
echo 'NFR-09 | enforced by CI benchmark job' >"$ALLOWLIST"
expect 0 "allowlist with reason covers NFR-09" "$HERE/traceability.sh"
echo 'NFR-09' >"$ALLOWLIST"
expect 1 "allowlist entry without reason is rejected" "$HERE/traceability.sh"
echo 'NFR-77 | nonexistent' >"$ALLOWLIST"
expect 1 "allowlist ID absent from spec is rejected" "$HERE/traceability.sh"
: >"$ALLOWLIST"
printf 'FR-COM-06\nI5\n' >"$R/stages/s1.txt"
STAGE=s1 expect 0 "STAGE enforces only its IDs" "$HERE/traceability.sh"
printf 'FR-COM-06\nNFR-09\n' >"$R/stages/s2.txt"
STAGE=s2 expect 1 "STAGE fails when one of its IDs lacks a test" "$HERE/traceability.sh"
STAGE=nope expect 1 "unknown STAGE fails" "$HERE/traceability.sh"
printf 'FR-ZZZ-99\n' >"$R/stages/s3.txt"
STAGE=s3 expect 1 "stage file with unknown ID fails" "$HERE/traceability.sh"
unset ROOT ALLOWLIST STAGE_DIR

echo "test_integrity.sh"
G="$TMP/repo"
mkdir -p "$G" && cd "$G" || exit 1
git init -q . && git config user.email t@example.com && git config user.name t
echo 'package x' >x.go
echo 'package x' >x_test.go
mkdir -p contracts/test && echo 't' >contracts/test/A.t.sol
mkdir -p internal/ports/porttest && echo 'package porttest' >internal/ports/porttest/suite.go
git add -A && git commit -q -m red && RED="$(git rev-parse HEAD)"
echo 'package x // impl' >x.go
git commit -q -am impl && GREEN="$(git rev-parse HEAD)"
expect 0 "passes when only non-test files change" "$HERE/test_integrity.sh" "$RED" "$GREEN"
echo 'package x // edited' >x_test.go
git commit -q -am edit-go-test && T1="$(git rev-parse HEAD)"
expect 1 "fails when a *_test.go changes" "$HERE/test_integrity.sh" "$RED" "$T1"
git checkout -q "$GREEN" -- . && git commit -q -m back
echo 'edited' >contracts/test/A.t.sol
git commit -q -am edit-sol && T2="$(git rev-parse HEAD)"
expect 1 "fails when a contracts/test file changes" "$HERE/test_integrity.sh" "$RED" "$T2"
echo 'package porttest // edited' >internal/ports/porttest/suite.go
git commit -q -am edit-porttest && T4="$(git rev-parse HEAD)"
expect 1 "fails when a porttest suite file changes" "$HERE/test_integrity.sh" "$RED" "$T4"
git checkout -q "$GREEN" -- . && git commit -q -m back2
git rm -q x_test.go && git commit -q -m rm-test && T3="$(git rev-parse HEAD)"
expect 1 "fails when a test file is deleted" "$HERE/test_integrity.sh" "$RED" "$T3"
expect 2 "usage error without arguments" "$HERE/test_integrity.sh" || true
expect 1 "unknown commit is rejected" "$HERE/test_integrity.sh" deadbeef "$GREEN"
cd "$HERE" || exit 1

echo "nofloat.sh"
N="$TMP/nofloat"
mkdir -p "$N/internal/domain/a" "$N/internal/app/b"
echo 'package a
// float64 in a comment is fine
var X int' >"$N/internal/domain/a/a.go"
echo 'package a
var f float64' >"$N/internal/domain/a/a_test.go"
ROOT="$N" expect 0 "ignores comments and test files" "$HERE/nofloat.sh"
echo 'package b
var f float32' >"$N/internal/app/b/b.go"
ROOT="$N" expect 1 "fails on float32 in app" "$HERE/nofloat.sh"
echo 'package b
var f int' >"$N/internal/app/b/b.go"
echo 'package a
func f() float64 { return 0 }' >"$N/internal/domain/a/c.go"
ROOT="$N" expect 1 "fails on float64 in domain" "$HERE/nofloat.sh"

echo "coverage.sh"
C="$TMP/cov"
mkdir -p "$C/internal/domain/a" "$C/internal/domain/docs" "$C/internal/app/b"
printf 'module example.com/cov\n\ngo 1.24\n' >"$C/go.mod"
printf 'package docs\n' >"$C/internal/domain/docs/doc.go"
printf 'package a\n\n// F returns 1.\nfunc F() int { return 1 }\n' >"$C/internal/domain/a/a.go"
printf 'package a\n\nimport "testing"\n\nfunc TestF(t *testing.T) { _ = F() }\n' >"$C/internal/domain/a/a_test.go"
printf 'package b\n\n// G returns 2.\nfunc G() int { return 2 }\n' >"$C/internal/app/b/b.go"
ROOT="$C" expect 1 "fails for app code with no tests" "$HERE/coverage.sh"
printf 'package b\n\nimport "testing"\n\nfunc TestG(t *testing.T) { _ = G() }\n' >"$C/internal/app/b/b_test.go"
ROOT="$C" expect 0 "passes at full coverage, skipping doc-only packages" "$HERE/coverage.sh"
printf 'package b\n\n// H branches.\nfunc H(x int) int {\n\tif x > 0 {\n\t\treturn 1\n\t}\n\tif x < -5 {\n\t\treturn 2\n\t}\n\treturn 3\n}\n' >>"$C/internal/app/b/b.go"
sed -i '0,/^package b$/!{/^package b$/d}' "$C/internal/app/b/b.go"
ROOT="$C" expect 1 "fails below the 90% threshold" "$HERE/coverage.sh"
ROOT="$C" THRESHOLD=10 expect 0 "THRESHOLD override is honoured" "$HERE/coverage.sh"

echo "mutation.sh"
M="$TMP/mut"
mkdir -p "$M/internal/domain/a"
echo 'package a' >"$M/internal/domain/a/doc.go"
ROOT="$M" expect 0 "reports no code yet for doc.go-only domain" "$HERE/mutation.sh"
ROOT="$M" expect 0 "accepts a package path argument" "$HERE/mutation.sh" ./internal/domain/a

if [ "$failures" -ne 0 ]; then
  echo "gates selftest: $failures failure(s)" >&2
  exit 1
fi
echo "gates selftest: OK"
