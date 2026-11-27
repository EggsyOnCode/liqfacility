#!/usr/bin/env bash
# Test-integrity gate: between a red commit (written by the test author) and a
# green commit (written by the implementer) no EXISTING test file may be
# modified or deleted. New test files are allowed (implementers may add tests
# for gaps a verifier found) and are listed for the record.
# Usage: test_integrity.sh <red-commit> <green-commit>
# Test files: *_test.go, anything under contracts/test/ or internal/ports/porttest/ (shared port contract suites, D-L8-08), and *.t.sol.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: $0 <red-commit> <green-commit>" >&2
  exit 2
fi
red="$1"
green="$2"
git rev-parse --verify --quiet "$red^{commit}" >/dev/null || { echo "test_integrity: unknown commit '$red'" >&2; exit 2; }
git rev-parse --verify --quiet "$green^{commit}" >/dev/null || { echo "test_integrity: unknown commit '$green'" >&2; exit 2; }

added="$(git diff --name-only --no-renames --diff-filter=A "$red" "$green" |
  grep -E '(_test\.go$|^contracts/test/|^internal/ports/porttest/|\.t\.sol$)' || true)"
if [ -n "$added" ]; then
  echo "test_integrity: note: test files added after $red (allowed):"
  printf '  %s\n' $added
fi
changed="$(git diff --name-only --no-renames --diff-filter=MDRT "$red" "$green" |
  grep -E '(_test\.go$|^contracts/test/|^internal/ports/porttest/|\.t\.sol$)' || true)"
if [ -n "$changed" ]; then
  echo "test_integrity: FAIL: existing test files modified or deleted between $red and $green:" >&2
  printf '  %s\n' $changed >&2
  exit 1
fi
echo "test_integrity: OK: no test file changed between $red and $green"
