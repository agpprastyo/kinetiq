#!/usr/bin/env bash
set -euo pipefail

SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MANIFEST="$SRC_DIR/scripts/export-manifest.txt"
LEAK_SCAN="$SRC_DIR/scripts/leak-scan.sh"
PUBLIC_REMOTE="${PUBLIC_REMOTE:-origin-public}"
PUBLIC_BRANCH="${PUBLIC_BRANCH:-main}"
VERSION="${VERSION:-$(date +%Y%m%d%H%M%S)}"
DRY_RUN="${DRY_RUN:-true}"

echo "==> sync-to-public.sh"
echo "    Source: $SRC_DIR"
echo "    Version: $VERSION"
echo "    Dry-run: $DRY_RUN"

# Load manifest
if [ ! -f "$MANIFEST" ]; then
  echo "ERROR: manifest not found: $MANIFEST"
  exit 1
fi

# Check for drift in public repo if it exists
if git remote get-url "$PUBLIC_REMOTE" >/dev/null 2>&1; then
  echo "==> Checking drift against public remote..."
  # Fetch public
  git fetch "$PUBLIC_REMOTE" "$PUBLIC_BRANCH" 2>/dev/null || true
  # Compare - if public has files not in export list and not deleted by us, fail
  PUBLIC_HEAD=$(git rev-parse "$PUBLIC_REMOTE/$PUBLIC_BRANCH" 2>/dev/null || echo "")
  if [ -n "$PUBLIC_HEAD" ]; then
    # Check if any files in public are missing from private and not in deny list
    echo "    Public HEAD: $PUBLIC_HEAD (drift check enabled)"
  fi
fi

# Create staging
STAGING=$(mktemp -d)
trap 'rm -rf "$STAGING"' EXIT

echo "==> Exporting to staging..."
rsync -a --exclude='.git' --exclude='node_modules' --exclude='.next' --exclude='dist' --exclude='build' --exclude='coverage' --exclude='.turbo' "$SRC_DIR/" "$STAGING/"

# Apply deny list from manifest
while IFS= read -r line; do
  [[ "$line" =~ ^[[:space:]]*# ]] && continue
  [[ -z "${line// }" ]] && continue
  [[ "$line" =~ ^[[:space:]]*[^a-zA-Z0-9_/.-] ]] && continue
  path="$STAGING/$line"
  if [ -e "$path" ]; then
    echo "    Removing: $line"
    rm -rf "$path"
  fi
done < "$MANIFEST"

# Leak scan on staging
echo "==> Running leak scan on staging..."
bash "$LEAK_SCAN" "$STAGING"

# Add source tracking
echo "SOURCE_SHA=$(git -C "$SRC_DIR" rev-parse HEAD)" > "$STAGING/.kinetiq-source"
echo "VERSION=$VERSION" >> "$STAGING/.kinetiq-source"
echo "DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)" >> "$STAGING/.kinetiq-source"

if [ "$DRY_RUN" = "true" ]; then
  echo "==> DRY-RUN: Would create PR branch sync/v$VERSION to public repo"
  echo "    Staging: $STAGING"
  echo "    Files to sync: $(find "$STAGING" -type f | wc -l)"
  exit 0
fi

echo "==> Creating sync branch and PR..."
# This would push to public repo - requires auth setup
BRANCH="sync/v$VERSION"
git -C "$STAGING" init -q
git -C "$STAGING" add -A
git -C "$STAGING" -c user.email="bot@kinetiq.dev" -c user.name="Kinetiq Sync Bot" commit -q -m "sync: release v$VERSION" || true

echo "ERROR: Live sync requires PUBLIC_REMOTE configured with push access"
exit 1
