#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="${1:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"
MANIFEST="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/scripts/export-manifest.txt"

echo "[leak-scan] Scanning: $ROOT_DIR"
echo "[leak-scan] Manifest: $MANIFEST"

if [ ! -f "$MANIFEST" ]; then
  echo "[leak-scan] ERROR: export-manifest.txt not found"
  exit 1
fi

# Forbidden patterns (deny list)
FORBIDDEN_PATTERNS=(
  "MIDTRANS_SERVER_KEY"
  "STRIPE_SECRET"
  "STRIPE_WEBHOOK_SECRET"
  "XENDIT_API_KEY"
  "INTERNAL_OPS_SECRET"
)

FOUND=0
for pattern in "${FORBIDDEN_PATTERNS[@]}"; do
  if grep -rniE "$pattern" "$ROOT_DIR" --exclude-dir=".git" --exclude-dir="node_modules" --exclude-dir=".svelte-kit" --exclude-dir="dist" --exclude-dir="build" 2>/dev/null | grep -v ".kinetiq-source" | grep -v "leak-scan" | grep -v "export-manifest" | grep -v "\.md:" | grep -v "\.txt:" | grep -v "\.map:" | grep -v "/tests/"; then
    echo "[leak-scan] FOUND FORBIDDEN: $pattern"
    FOUND=1
  fi
done

# Check for private key files
if find "$ROOT_DIR" -name "*.pem" -o -name "*.key" -o -name "id_rsa" | grep -v ".git" | grep -v "node_modules" | head -5; then
  echo "[leak-scan] FOUND PRIVATE KEY FILE"
  FOUND=1
fi

if [ $FOUND -eq 1 ]; then
  echo "[leak-scan] FAILED - leaks detected"
  exit 1
fi

echo "[leak-scan] PASSED - no leaks detected"
exit 0
