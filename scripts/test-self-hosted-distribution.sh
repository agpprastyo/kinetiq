#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
STAGING_DIR="${KINETIQ_STAGING_DIR:-/tmp/kinetiq-self-hosted-test}"

echo "[test-self-hosted] Exporting to $STAGING_DIR"
"$REPO_ROOT/scripts/export-self-hosted.sh" KINETIQ_STAGING_DIR="$STAGING_DIR" || KINETIQ_STAGING_DIR="$STAGING_DIR" "$REPO_ROOT/scripts/export-self-hosted.sh"

echo "[test-self-hosted] Checking removed paths..."
for p in apps/api/internal/billing apps/api/internal/superadmin apps/web/src/routes/ops; do
  if [ -e "$STAGING_DIR/$p" ]; then
    echo "ERROR: $p still exists"
    exit 1
  fi
done

echo "[test-self-hosted] Running basic checks..."
if [ ! -f "$STAGING_DIR/deploy/docker-compose.self-hosted.yml" ]; then
  echo "ERROR: compose missing"
  exit 1
fi

echo "[test-self-hosted] All checks passed"
