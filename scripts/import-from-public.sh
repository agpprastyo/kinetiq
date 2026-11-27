#!/usr/bin/env bash
set -euo pipefail

SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PUBLIC_REPO="${PUBLIC_REPO:-agpprastyo/kinetiq}"
PUBLIC_REMOTE="${PUBLIC_REMOTE:-origin-public}"
PUBLIC_BRANCH="${PUBLIC_BRANCH:-master}"
PR_NUMBER=""
RANGE=""
DRY_RUN="false"
CREATE_PR="true"
BASE_BRANCH="${BASE_BRANCH:-master}"

usage() {
  cat <<'EOF'
Usage: ./scripts/import-from-public.sh [options] [<PR_NUMBER>] [<commit-range>]

Imports upstream changes from agpprastyo/kinetiq (public CE) into agpprastyo/kinetiq-cloud (private).

Options:
  --pr <number>       Public PR number for attribution (adds Upstream-PR: kinetiq#<number>)
  --range <range>     Commit range to cherry-pick (e.g. abc123..def456). If omitted, merges <remote>/<branch>
  --branch <name>     Public branch to fetch/merge (default: master)
  --remote <name>     Git remote name or URL for public repo (default: origin-public)
  --base <name>       Base branch in private repo (default: master)
  --dry-run           Preview actions without creating branches, commits, or PRs
  --no-pr             Skip creating GitHub PR after import
  -h, --help          Show this help
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --pr)
      PR_NUMBER="$2"
      shift 2
      ;;
    --range)
      RANGE="$2"
      shift 2
      ;;
    --branch)
      PUBLIC_BRANCH="$2"
      shift 2
      ;;
    --remote)
      PUBLIC_REMOTE="$2"
      shift 2
      ;;
    --base)
      BASE_BRANCH="$2"
      shift 2
      ;;
    --dry-run)
      DRY_RUN="true"
      shift
      ;;
    --no-pr)
      CREATE_PR="false"
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    -*)
      echo "ERROR: Unknown option: $1" >&2
      usage >&2
      exit 1
      ;;
    *)
      if [[ -z "$PR_NUMBER" ]]; then
        PR_NUMBER="$1"
      elif [[ -z "$RANGE" ]]; then
        RANGE="$1"
      else
        echo "ERROR: Unexpected argument: $1" >&2
        usage >&2
        exit 1
      fi
      shift
      ;;
  esac
done

echo "==> import-from-public.sh"
echo "    Private repo:  $SRC_DIR"
echo "    Public repo:   $PUBLIC_REPO ($PUBLIC_REMOTE/$PUBLIC_BRANCH)"
if [[ -n "$PR_NUMBER" ]]; then
  echo "    Public PR:     #$PR_NUMBER"
fi
if [[ -n "$RANGE" ]]; then
  echo "    Commit range:  $RANGE"
fi
echo "    Dry-run:       $DRY_RUN"

# Ensure working tree is clean
if [[ -n "$(git -C "$SRC_DIR" status --porcelain)" ]]; then
  echo "ERROR: Working tree is not clean. Commit or stash your changes first." >&2
  exit 1
fi

# Ensure public remote exists
if ! git -C "$SRC_DIR" remote get-url "$PUBLIC_REMOTE" >/dev/null 2>&1; then
  REMOTE_URL="git@github.com:${PUBLIC_REPO}.git"
  echo "==> Adding remote '$PUBLIC_REMOTE' -> $REMOTE_URL"
  if [[ "$DRY_RUN" != "true" ]]; then
    git -C "$SRC_DIR" remote add "$PUBLIC_REMOTE" "$REMOTE_URL"
  fi
fi

echo "==> Fetching $PUBLIC_REMOTE/$PUBLIC_BRANCH and origin/$BASE_BRANCH..."
if [[ "$DRY_RUN" != "true" ]]; then
  git -C "$SRC_DIR" fetch "$PUBLIC_REMOTE" "$PUBLIC_BRANCH"
  git -C "$SRC_DIR" fetch origin "$BASE_BRANCH"
fi

TIMESTAMP="$(date +%Y%m%d%H%M%S)"
if [[ -n "$PR_NUMBER" ]]; then
  IMPORT_BRANCH="import/pr-${PR_NUMBER}-${TIMESTAMP}"
else
  IMPORT_BRANCH="import/public-${TIMESTAMP}"
fi

echo "==> Creating import branch '$IMPORT_BRANCH' from origin/$BASE_BRANCH..."
if [[ "$DRY_RUN" == "true" ]]; then
  echo "    [dry-run] Would checkout -b $IMPORT_BRANCH origin/$BASE_BRANCH"
  if [[ -n "$RANGE" ]]; then
    echo "    [dry-run] Would cherry-pick $RANGE"
  else
    echo "    [dry-run] Would merge $PUBLIC_REMOTE/$PUBLIC_BRANCH"
  fi
  echo "==> Dry-run complete."
  exit 0
fi

git -C "$SRC_DIR" checkout -b "$IMPORT_BRANCH" "origin/$BASE_BRANCH"

PUBLIC_SHA="$(git -C "$SRC_DIR" rev-parse --short "${PUBLIC_REMOTE}/${PUBLIC_BRANCH}")"

if [[ -n "$RANGE" ]]; then
  echo "==> Cherry-picking range $RANGE..."
  if ! git -C "$SRC_DIR" cherry-pick "$RANGE"; then
    cat >&2 <<EOF

ERROR: Cherry-pick conflict detected!
To resolve:
  1. Fix the conflicted files in $SRC_DIR
  2. Stage resolved files: git add <file>
  3. Continue cherry-pick: git cherry-pick --continue
  4. Push branch:          git push -u origin $IMPORT_BRANCH
  5. Open PR:              gh pr create --base $BASE_BRANCH --title "chore(sync): import upstream from $PUBLIC_REPO"
EOF
    exit 1
  fi
else
  echo "==> Merging ${PUBLIC_REMOTE}/${PUBLIC_BRANCH} (${PUBLIC_SHA})..."
  MERGE_MSG="chore(sync): import upstream from ${PUBLIC_REPO}@${PUBLIC_SHA}"
  if [[ -n "$PR_NUMBER" ]]; then
    MERGE_MSG="${MERGE_MSG}

Upstream-PR: kinetiq#${PR_NUMBER}"
  fi

  if ! git -C "$SRC_DIR" merge --no-ff -m "$MERGE_MSG" "${PUBLIC_REMOTE}/${PUBLIC_BRANCH}"; then
    cat >&2 <<EOF

ERROR: Merge conflict detected while importing ${PUBLIC_REMOTE}/${PUBLIC_BRANCH}!
Note: Cloud-only paths in private repo should be preserved.
To resolve:
  1. Inspect conflicts:    git status
  2. Resolve conflicts in $SRC_DIR (keep cloud-only files intact)
  3. Stage resolved files: git add <file>
  4. Complete merge:       git commit --no-edit
  5. Push branch:          git push -u origin $IMPORT_BRANCH
  6. Open PR:              gh pr create --base $BASE_BRANCH --title "chore(sync): import upstream from $PUBLIC_REPO"
EOF
    exit 1
  fi
fi

echo "==> Pushing branch $IMPORT_BRANCH to origin..."
git -C "$SRC_DIR" push -u origin "$IMPORT_BRANCH"

if [[ "$CREATE_PR" == "true" ]]; then
  PR_TITLE="chore(sync): import upstream from ${PUBLIC_REPO} (${PUBLIC_SHA})"
  PR_BODY="Imports upstream Community Edition changes from \`${PUBLIC_REPO}\` (\`${PUBLIC_BRANCH}@${PUBLIC_SHA}\`) into \`kinetiq-cloud\`."
  if [[ -n "$PR_NUMBER" ]]; then
    PR_TITLE="chore(sync): import upstream PR #${PR_NUMBER} from ${PUBLIC_REPO}"
    PR_BODY="${PR_BODY}

Upstream-PR: kinetiq#${PR_NUMBER}"
  fi

  echo "==> Opening PR to $BASE_BRANCH..."
  gh pr create --base "$BASE_BRANCH" --head "$IMPORT_BRANCH" --title "$PR_TITLE" --body "$PR_BODY"
else
  echo "==> Skipping PR creation (--no-pr)."
  echo "    Branch $IMPORT_BRANCH is pushed and ready."
fi

echo "==> Done."
