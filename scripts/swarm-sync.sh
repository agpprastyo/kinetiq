#!/usr/bin/env bash
set -euo pipefail

# swarm-sync.sh: Synchronizes the current Orca worktree with origin/master
# Safe for all agents: project-manager, Core Dev, qa-test, pentest, docs

CURRENT_BRANCH=$(git rev-parse --abbrev-ref HEAD)
WORKTREE_DIR=$(pwd)
REBASE_FEATURE=false

if [ "${1:-}" = "--rebase-feature" ]; then
  REBASE_FEATURE=true
fi

echo "🔄 [Swarm Sync] Starting synchronization in: ${WORKTREE_DIR}"
echo "🌿 [Swarm Sync] Current branch: ${CURRENT_BRANCH}"

if [ "${CURRENT_BRANCH}" != "master" ] && [ "${REBASE_FEATURE}" != true ]; then
  echo "❌ [Swarm Sync] Refusing to run on non-master branch '${CURRENT_BRANCH}'."
  echo "   Use 'git fetch origin master && git rebase origin/master' or pass --rebase-feature."
  exit 1
fi

# 1. Fetch latest changes from origin
echo "📥 [Swarm Sync] Fetching origin/master..."
git fetch origin master

# 2. Check uncommitted or untracked changes
if [ -n "$(git status --porcelain)" ]; then
  echo "⚠️ [Swarm Sync] Working tree has uncommitted or untracked changes. Stashing before rebase..."
  git stash push --include-untracked -m "swarm-sync-autostash-$(date +%s)"
  STASHED=true
else
  STASHED=false
fi

# 3. Rebase onto origin/master
echo "🔀 [Swarm Sync] Rebasing on origin/master..."
if ! git rebase origin/master; then
  echo "❌ [Swarm Sync] Rebase conflict detected!"
  echo "   Resolve conflicts, then run 'git rebase --continue' (or 'git rebase --abort')."
  if [ "${STASHED}" = true ]; then
    echo "   Afterward, restore your stashed changes with 'git stash pop'."
  fi
  exit 1
fi

# 4. Pop stash if we stashed
if [ "${STASHED}" = true ]; then
  echo "📤 [Swarm Sync] Restoring stashed changes..."
  if ! git stash pop; then
    echo "⚠️ [Swarm Sync] Conflict while restoring stashed changes. Resolve manually and run 'git stash drop'."
    exit 1
  fi
fi

echo "✅ [Swarm Sync] Synchronized successfully with origin/master at $(git rev-parse --short HEAD)"
