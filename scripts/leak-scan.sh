#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="${1:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"
MANIFEST="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/scripts/export-manifest.txt"

echo "[leak-scan] Scanning: $ROOT_DIR"
echo "[leak-scan] Manifest: $MANIFEST"

if [[ ! -f "$MANIFEST" ]]; then
  echo "[leak-scan] ERROR: export-manifest.txt not found"
  exit 1
fi

FOUND=0

# 1. Forbidden secret patterns (deny list)
FORBIDDEN_PATTERNS=(
  "MIDTRANS_SERVER_KEY"
  "MIDTRANS_"
  "midtransKey"
  "STRIPE_SECRET"
  "STRIPE_WEBHOOK_SECRET"
  "XENDIT_API_KEY"
  "INTERNAL_OPS_SECRET"
)

for pattern in "${FORBIDDEN_PATTERNS[@]}"; do
  if grep -rniE "$pattern" "$ROOT_DIR" \
    --exclude-dir=".git" \
    --exclude-dir="node_modules" \
    --exclude-dir=".svelte-kit" \
    --exclude-dir="dist" \
    --exclude-dir="build" \
    --exclude=".kinetiq-source" \
    --exclude="leak-scan.sh" \
    --exclude="test-leak-scan.sh" \
    --exclude="export-manifest.txt" \
    --exclude="*.map" \
    2>/dev/null | grep -v "\.md:" | grep -v "\.txt:" | grep -v "/tests/" | head -10 | grep -q .; then
    echo "[leak-scan] FOUND FORBIDDEN SECRET PATTERN: $pattern"
    grep -rniE "$pattern" "$ROOT_DIR" \
      --exclude-dir=".git" \
      --exclude-dir="node_modules" \
      --exclude-dir=".svelte-kit" \
      --exclude-dir="dist" \
      --exclude-dir="build" \
      --exclude=".kinetiq-source" \
      --exclude="leak-scan.sh" \
      --exclude="test-leak-scan.sh" \
      --exclude="export-manifest.txt" \
      --exclude="*.map" \
      2>/dev/null | grep -v "\.md:" | grep -v "\.txt:" | grep -v "/tests/" | head -10
    FOUND=1
  fi
done

# 2. Private keys, archives, backups, and raw .env files
FORBIDDEN_FILES=$(find "$ROOT_DIR" \
  \( -path "*/.git" -o -path "*/node_modules" -o -path "*/.svelte-kit" -o -path "*/dist" -o -path "*/build" \) -prune -o \
  \( -name "*.pem" -o -name "*.key" -o -name "id_rsa" \
     -o -name "*.tar.gz" -o -name "*.zip" -o -name "*.bak" -o -name "*.dump" \
     -o -name ".env" -o -name ".env.local" -o -name ".env.production" \) -print 2>/dev/null | head -10)
if [[ -n "$FORBIDDEN_FILES" ]]; then
  echo "[leak-scan] FOUND FORBIDDEN FILE(S) (key/archive/backup/.env):"
  echo "$FORBIDDEN_FILES"
  FOUND=1
fi

# 3. Self-hosted runner guard in GitHub Actions workflows
if [[ -d "$ROOT_DIR/.github/workflows" ]]; then
  SELF_HOSTED_HITS=$(grep -rni "self-hosted" "$ROOT_DIR/.github/workflows" --include="*.yml" --include="*.yaml" 2>/dev/null | head -10 || true)
  if [[ -n "$SELF_HOSTED_HITS" ]]; then
    echo "[leak-scan] FOUND SELF-HOSTED RUNNER IN WORKFLOWS:"
    echo "$SELF_HOSTED_HITS"
    FOUND=1
  fi
fi

# 4. Internal docs, configs, and cloud-only modules guard
INTERNAL_PATHS=(
  "AGENTS.md"
  "HANDOFF_CONTEXT.md"
  "sonar-project.properties"
  "docs/MULTI_AGENT_STANDARDS.md"
  "apps/api/internal/billing"
  "apps/api/internal/superadmin"
  "apps/api/internal/platform"
  "apps/web/src/routes/ops"
  "migrations/app/000009_phase4_billing_and_quota.up.sql"
  "migrations/app/000009_phase4_billing_and_quota.down.sql"
)
for rel in "${INTERNAL_PATHS[@]}"; do
  if [[ -e "$ROOT_DIR/$rel" ]]; then
    echo "[leak-scan] FOUND INTERNAL PATH: $rel"
    FOUND=1
  fi
done

# 5. Legacy brand & private repo URL guard
LEGACY_HITS=$(grep -rniI -E "tilik|streampulse|agpprastyo/kinetiq-cloud" "$ROOT_DIR" \
  --exclude-dir=".git" \
  --exclude-dir="node_modules" \
  --exclude-dir=".svelte-kit" \
  --exclude-dir="dist" \
  --exclude-dir="build" \
  --exclude=".kinetiq-source" \
  --exclude="leak-scan.sh" \
  --exclude="test-leak-scan.sh" \
  --exclude="sync-to-public.sh" \
  --exclude="test-sync-to-public.sh" \
  --exclude="export-manifest.txt" \
  2>/dev/null | head -10 || true)
if [[ -n "$LEGACY_HITS" ]]; then
  echo "[leak-scan] FOUND LEGACY BRAND OR PRIVATE REPO REF:"
  echo "$LEGACY_HITS"
  FOUND=1
fi

if [[ $FOUND -eq 1 ]]; then
  echo "[leak-scan] FAILED - leaks detected"
  exit 1
fi

echo "[leak-scan] PASSED - no leaks detected"
exit 0
