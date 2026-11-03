#!/usr/bin/env bash
set -euo pipefail

# swarm-sync.sh: Synchronizes the current Orca worktree with origin/master
# Safe for all agents: project-manager, Core Dev, qa-test, pentest, docs

CURRENT_BRANCH=$(git rev-parse --abbrev-ref HEAD)
WORKTREE_DIR=$(pwd)

echo "🔄 [Swarm Sync] Starting synchronization in: ${WORKTREE_DIR}"
echo "🌿 [Swarm Sync] Current branch: ${CURRENT_BRANCH}"

# 1. Fetch latest changes from origin
echo "📥 [Swarm Sync] Fetching origin/master..."
git fetch origin master

# 2. Check uncommitted changes
if ! git diff-index --quiet HEAD --; then
  echo "⚠️ [Swarm Sync] Working tree has uncommitted changes. Stashing before rebase..."
  git stash push -m "swarm-sync-autostash-$(date +%s)"
  STASHED=true
else
  STASHED=false
fi

# 3. Pull rebase origin master
echo "🔀 [Swarm Sync] Rebasing on origin/master..."
git pull --rebase origin master

# 4. Pop stash if we stashed
if [ "${STASHED}" = true ]; then
  echo "📤 [Swarm Sync] Restoring stashed changes..."
  git stash pop
fi

echo "✅ [Swarm Sync] Synchronized successfully with origin/master at $(git rev-parse --short HEAD)"
