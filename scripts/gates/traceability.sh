#!/usr/bin/env bash
# Traceability gate: every requirement ID in docs/srs.md (FR-*-NN, NFR-NN and the
# invariants I1..I9) must have at least one test whose name starts with the
# underscore form of the ID, for example TestFR_COM_06_..., BenchmarkNFR_09_...,
# TestI5_... in Go, or test_FR_VEN_01_... / testFuzz_FR_VEN_07_... in Forge.
#
# Environment:
#   STAGE      when set, enforce only the IDs listed in stage_ids/<STAGE>.txt
#   ROOT       repository root (default: derived from this script's location)
#   SRS        spec file (default: $ROOT/docs/srs.md)
#   ALLOWLIST  allowlist file (default: scripts/gates/traceability_allow.txt)
#   STAGE_DIR  stage ID lists (default: scripts/gates/stage_ids)
#
# Allowlist lines are `ID | reason` (reason mandatory); '#' starts a comment.
set -euo pipefail

ROOT="${ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
SRS="${SRS:-$ROOT/docs/srs.md}"
ALLOWLIST="${ALLOWLIST:-$ROOT/scripts/gates/traceability_allow.txt}"
STAGE_DIR="${STAGE_DIR:-$ROOT/scripts/gates/stage_ids}"

[ -f "$SRS" ] || { echo "traceability: spec not found: $SRS" >&2; exit 2; }

all_ids="$(grep -oE '\b(FR-[A-Z]+-[0-9]+|NFR-[0-9]+|I[1-9])\b' "$SRS" | sort -u)"
[ -n "$all_ids" ] || { echo "traceability: no requirement IDs found in $SRS" >&2; exit 2; }

if [ -n "${STAGE:-}" ]; then
  stage_file="$STAGE_DIR/$STAGE.txt"
  [ -f "$stage_file" ] || { echo "traceability: unknown stage '$STAGE' ($stage_file missing)" >&2; exit 2; }
  ids="$(sed -e 's/#.*//' -e 's/[[:space:]]//g' "$stage_file" | grep -v '^$' | sort -u || true)"
  unknown="$(comm -13 <(printf '%s\n' "$all_ids") <(printf '%s\n' "$ids"))"
  if [ -n "$unknown" ]; then
    echo "traceability: stage '$STAGE' lists IDs not present in the spec:" >&2
    printf '  %s\n' $unknown >&2
    exit 2
  fi
  scope="stage '$STAGE'"
else
  ids="$all_ids"
  scope="all spec IDs"
fi

# Allowlist.
allowed=""
if [ -f "$ALLOWLIST" ]; then
  while IFS= read -r line; do
    line="${line%%#*}"
    [ -n "${line//[[:space:]]/}" ] || continue
    id="$(printf '%s' "${line%%|*}" | tr -d '[:space:]')"
    reason="$(printf '%s' "${line#*|}" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')"
    if [[ "$line" != *"|"* || -z "$reason" ]]; then
      echo "traceability: allowlist entry '$id' needs a reason ('ID | reason')" >&2
      exit 2
    fi
    if ! grep -qx "$id" <<<"$all_ids"; then
      echo "traceability: allowlist ID '$id' is not in the spec" >&2
      exit 2
    fi
    allowed="$allowed $id"
  done <"$ALLOWLIST"
fi

# Test names: Go test, benchmark and fuzz funcs; Forge test functions.
go_names="$(grep -rhoE --include='*_test.go' --exclude-dir=.git --exclude-dir=.tools --exclude-dir=lib --exclude-dir=.worktrees \
  'func (Test|Benchmark|Fuzz)[A-Za-z0-9_]*' "$ROOT" 2>/dev/null | sed 's/^func //' || true)"
forge_names=""
if [ -d "$ROOT/contracts/test" ]; then
  forge_names="$(grep -rhoE --include='*.sol' \
    'function (test|testFuzz|testFail|invariant|statefulFuzz)_[A-Za-z0-9_]*' "$ROOT/contracts/test" 2>/dev/null | sed 's/^function //' || true)"
fi

missing=""
covered=0
for id in $ids; do
  u="${id//-/_}"
  if grep -qE "^(Test|Benchmark|Fuzz)${u}(_|\$)" <<<"$go_names" ||
     grep -qE "^(test|testFuzz|testFail|invariant|statefulFuzz)_${u}(_|\$)" <<<"$forge_names"; then
    covered=$((covered + 1))
  elif [[ " $allowed " == *" $id "* ]]; then
    covered=$((covered + 1))
  else
    missing="$missing $id"
  fi
done

total="$(printf '%s\n' $ids | wc -l | tr -d ' ')"
if [ -n "$missing" ]; then
  echo "traceability: FAIL ($scope): $((total - covered)) of $total IDs have no test:" >&2
  printf '  %s\n' $missing >&2
  exit 1
fi
echo "traceability: OK ($scope): $covered of $total IDs covered"
