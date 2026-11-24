#!/usr/bin/env bash
set -euo pipefail

SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PUBLIC_REPO="${PUBLIC_REPO:-agpprastyo/kinetiq}"
PR_NUMBER="${1:-}"
RANGE="${2:-}"

if [ -z "$PR_NUMBER" ] && [ -z "$RANGE" ]; then
  echo "Usage: import-from-public.sh <PR_NUMBER> [<commit-range>]"
  echo "  Imports a public PR's changes into private repo with attribution."
  exit 1
fi

echo "==> import-from-public.sh"
echo "    Source private: $SRC_DIR"
echo "    Public repo: $PUBLIC_REPO"

if [ -n "$PR_NUMBER" ]; then
  echo "    PR: #$PR_NUMBER"
fi

BRANCH="import/pr-${PR_NUMBER:-range}"
git -C "$SRC_DIR" checkout -b "$BRANCH" 2>/dev/null || true

echo "==> Fetching public changes..."
# In real usage: git remote add public https://github.com/$PUBLIC_REPO.git
# git fetch public master
# git format-patch ...

echo "==> Applying path mapping (public path -> private path)..."
# Public paths are same for community edition; no mapping needed for core paths
# Cloud-only paths in private are preserved (not touched)

echo "==> Creating commit with attribution..."
# Trailer example:
# Upstream-PR: kinetiq#$PR_NUMBER
# Co-authored-by: <contributor> <email>

echo "==> Done. Review the branch $BRANCH and open PR manually."
echo "    Remember to add trailer: Upstream-PR: kinetiq#$PR_NUMBER"
