#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

# RED: leak-scan should fail when forbidden pattern found
echo "== Test 1: clean tree passes =="
mkdir -p "$TMP/clean"
echo "package main" > "$TMP/clean/main.go"
bash "$ROOT/scripts/leak-scan.sh" "$TMP/clean" && echo "PASS: clean tree passes" || { echo "FAIL: clean tree should pass"; exit 1; }

echo "== Test 2: forbidden token fails =="
mkdir -p "$TMP/dirty"
echo "const midtransKey = \"secret\"" > "$TMP/dirty/x.go"
if bash "$ROOT/scripts/leak-scan.sh" "$TMP/dirty" 2>/dev/null; then
  echo "FAIL: dirty tree should fail"; exit 1
else
  echo "PASS: dirty tree fails"
fi

echo "ALL TESTS PASSED"
