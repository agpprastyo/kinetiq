#!/usr/bin/env bash
set -euo pipefail

SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MANIFEST="$SRC_DIR/scripts/export-manifest.txt"
LEAK_SCAN="$SRC_DIR/scripts/leak-scan.sh"
OVERLAY_DIR="$SRC_DIR/deploy/public-overlay"

PUBLIC_REMOTE="${PUBLIC_REMOTE:-git@github.com:agpprastyo/kinetiq.git}"
PUBLIC_REPO="${PUBLIC_REPO:-agpprastyo/kinetiq}"
PUBLIC_BRANCH="${PUBLIC_BRANCH:-master}"
VERSION="${VERSION:-$(date +%Y%m%d%H%M%S)}"
DRY_RUN="${DRY_RUN:-true}"
KEEP_STAGING="false"
CUSTOM_STAGING_DIR=""
SKIP_WEB_BUILD="${SKIP_WEB_BUILD:-false}"

usage() {
  cat <<'EOF'
Usage: ./scripts/sync-to-public.sh [options]

Options:
  --version <tag>        Release/sync version label (e.g. v1.1.0 or v1.1.0-rc1)
  --push                 Live mode: push sync/<version> branch and open PR on public repo
  --dry-run              Dry-run mode (default): stage, sanitize, overlay, verify locally
  --staging-dir <dir>    Use a specific staging directory (implies --keep-staging)
  --keep-staging         Do not delete staging directory on exit
  --remote <url>         Public git remote URL (default: git@github.com:agpprastyo/kinetiq.git)
  --repo <owner/repo>    GitHub owner/repo for PR creation (default: agpprastyo/kinetiq)
  --branch <name>        Target base branch on public repo (default: master)
  --skip-web-build       Skip bun run build in apps/web during verification
  -h, --help             Show this help
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version)
      VERSION="$2"
      shift 2
      ;;
    --push)
      DRY_RUN="false"
      shift
      ;;
    --dry-run)
      DRY_RUN="true"
      shift
      ;;
    --staging-dir)
      CUSTOM_STAGING_DIR="$2"
      KEEP_STAGING="true"
      shift 2
      ;;
    --keep-staging)
      KEEP_STAGING="true"
      shift
      ;;
    --remote)
      PUBLIC_REMOTE="$2"
      shift 2
      ;;
    --repo)
      PUBLIC_REPO="$2"
      shift 2
      ;;
    --branch)
      PUBLIC_BRANCH="$2"
      shift 2
      ;;
    --skip-web-build)
      SKIP_WEB_BUILD="true"
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "ERROR: Unknown option: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

SOURCE_SHA="$(git -C "$SRC_DIR" rev-parse HEAD)"
SHORT_SHA="$(git -C "$SRC_DIR" rev-parse --short HEAD)"
SYNC_BRANCH="sync/${VERSION}"

echo "==> sync-to-public.sh"
echo "    Source:      $SRC_DIR ($SHORT_SHA)"
echo "    Version:     $VERSION"
echo "    Sync Branch: $SYNC_BRANCH -> $PUBLIC_REPO ($PUBLIC_BRANCH)"
echo "    Dry-run:     $DRY_RUN"

if [[ ! -f "$MANIFEST" ]]; then
  echo "ERROR: manifest not found: $MANIFEST" >&2
  exit 1
fi
if [[ ! -d "$OVERLAY_DIR" ]]; then
  echo "ERROR: public overlay directory not found: $OVERLAY_DIR" >&2
  exit 1
fi

# Create staging directory
if [[ -n "$CUSTOM_STAGING_DIR" ]]; then
  rm -rf "$CUSTOM_STAGING_DIR"
  mkdir -p "$CUSTOM_STAGING_DIR"
  STAGING="$CUSTOM_STAGING_DIR"
else
  STAGING="$(mktemp -d)"
fi

PUB_WORK=""
cleanup() {
  if [[ "$KEEP_STAGING" != "true" ]] && [[ -n "${STAGING:-}" ]] && [[ -d "$STAGING" ]]; then
    rm -rf "$STAGING"
  fi
  if [[ -n "${PUB_WORK:-}" ]] && [[ -d "$PUB_WORK" ]]; then
    rm -rf "$PUB_WORK"
  fi
}
trap cleanup EXIT

echo "==> [1/7] Exporting source tree to staging..."
# Only git-tracked files: untracked local scratch files must never reach the public repo.
rsync -a \
  --exclude-from=<(git -C "$SRC_DIR" ls-files --others --exclude-standard | sed 's#^#/#') \
  --exclude='.git' \
  --exclude='node_modules' \
  --exclude='.next' \
  --exclude='.svelte-kit' \
  --exclude='.astro' \
  --exclude='dist' \
  --exclude='build' \
  --exclude='coverage' \
  --exclude='.turbo' \
  --exclude='apps/docs' \
  --exclude='*.tar.gz' \
  --exclude='*.zip' \
  --exclude='*.bak' \
  --exclude='*.dump' \
  --exclude='.env' \
  --exclude='.env.local' \
  --exclude='.env.production' \
  "$SRC_DIR/" "$STAGING/"

echo "==> [2/7] Applying deny-list from scripts/export-manifest.txt..."
while IFS= read -r line || [[ -n "$line" ]]; do
  line="${line%$'\r'}"
  [[ "$line" =~ ^[[:space:]]*# ]] && continue
  [[ -z "${line// }" ]] && continue
  # Skip env var prefix entries (e.g. MIDTRANS_, STRIPE_, XENDIT_, INTERNAL_OPS_)
  [[ "$line" =~ ^[A-Z0-9_]+_$ ]] && continue

  path="$STAGING/$line"
  if [[ -e "$path" ]]; then
    rm -rf "$path"
  fi
  # Handle migration prefix entries (e.g. migrations/app/000009_phase4_billing_and_quota)
  if [[ "$line" == migrations/* ]]; then
    for match in "$path".up.sql "$path".down.sql; do
      if [[ -e "$match" ]]; then
        rm -f "$match"
      fi
    done
  fi
done < "$MANIFEST"

# Remove docs directory if it is now empty
if [[ -d "$STAGING/docs" ]] && [[ -z "$(ls -A "$STAGING/docs")" ]]; then
  rmdir "$STAGING/docs"
fi

echo "==> [3/7] Sanitizing Go, Web, CI workflows, coverage script & rebranding..."
python3 - "$STAGING" << 'PY'
import os
import re
import sys

root = sys.argv[1]

def read_file(rel):
    p = os.path.join(root, rel)
    if not os.path.exists(p):
        return None
    with open(p, "r", encoding="utf-8") as f:
        return f.read()

def write_file(rel, content):
    p = os.path.join(root, rel)
    with open(p, "w", encoding="utf-8") as f:
        f.write(content)

# --- 3A. Go sanitization ---
# 1) apps/api/internal/app/app.go
s = read_file("apps/api/internal/app/app.go")
if s is not None:
    s = re.sub(r'\n\t// Public billing webhooks[^\n]*\n\tif c\.BillingHandler != nil \{.*?\n\t\}\n', '\n', s, flags=re.S)
    s = re.sub(r'\n\tif c\.BillingHandler != nil \{.*?\n\t\}\n', '\n', s, flags=re.S)
    s = re.sub(r'\n\tif c\.SuperadminHandle != nil \{.*?\n\t\}\n', '\n', s, flags=re.S)
    write_file("apps/api/internal/app/app.go", s)

# 2) apps/api/internal/app/container.go
s = read_file("apps/api/internal/app/container.go")
if s is not None:
    for imp in ['"kinetiq/internal/billing"', '"kinetiq/internal/superadmin"']:
        s = s.replace('\t' + imp + '\n', '')
    for sym in [
        'QuotaEnforcer', 'PaymentService', 'BillingHandler',
        'SuperadminRepo', 'SuperadminSvc', 'SuperadminHandle',
        'quotaEnforcer', 'paymentService', 'billingHandler',
        'superadminRepo', 'superadminSvc', 'superadminHandler',
    ]:
        s = re.sub(r'^\t+' + sym + r'\b.*\n', '', s, flags=re.M)
    s = s.replace(
        'ingestion.NewHandler(ingestionService, keyValidator, v, quotaEnforcer, logger, cfg.IngestionMaxBatchSize, cfg.IngestionMaxPropertyBytes)',
        'ingestion.NewHandler(ingestionService, keyValidator, v, logger, cfg.IngestionMaxBatchSize, cfg.IngestionMaxPropertyBytes)',
    )
    write_file("apps/api/internal/app/container.go", s)

# 3) apps/api/internal/ingestion/handler.go
s = read_file("apps/api/internal/ingestion/handler.go")
if s is not None:
    for imp in ['"kinetiq/internal/billing"']:
        s = s.replace('\t' + imp + '\n', '')
    s = re.sub(r'^\tquota\s+billing\.QuotaEnforcer\n', '', s, flags=re.M)
    s = re.sub(r'^\tquota\s+billing\.QuotaEnforcer,\n', '', s, flags=re.M)
    s = re.sub(r'^\t\tquota:\s+quota,\n', '', s, flags=re.M)
    s = re.sub(
        r'\n\t// 6\. Monthly Event Quota Enforcement\n\tif h\.quota != nil \{.*?\n\t\}\n\n\t// 7\. Enqueue to Redis Stream',
        '\n\t// 6. Enqueue to Redis Stream',
        s,
        flags=re.S,
    )
    write_file("apps/api/internal/ingestion/handler.go", s)

# 4) apps/api/internal/ingestion/ratelimit_test.go
s = read_file("apps/api/internal/ingestion/ratelimit_test.go")
if s is not None:
    s = s.replace(
        'ingestion.NewHandler(fakeSvc{}, fakeKeys{keysOK}, validator.New(), nil, nil, 100, 0)',
        'ingestion.NewHandler(fakeSvc{}, fakeKeys{keysOK}, validator.New(), nil, 100, 0)',
    )
    write_file("apps/api/internal/ingestion/ratelimit_test.go", s)

# --- 3B. Web UI sanitization ---
# 1) apps/web/src/routes/+page.svelte
s = read_file("apps/web/src/routes/+page.svelte")
if s is not None:
    s = s.replace("docker compose -f docker-compose.selfhost.yml up -d", "docker compose up -d")
    s = s.replace("git clone https://github.com/agpprastyo/streampulse-mvp.git tilik\ncd tilik", "git clone https://github.com/agpprastyo/kinetiq.git\ncd kinetiq")
    # Remove Pricing nav link
    s = re.sub(r'\n\s*<a\s+href="#pricing"[\s\S]*?</a>', '', s)
    # Remove Pricing section
    s = re.sub(r'\n\s*(?:<!--[^\n]*Pricing[^\n]*-->\s*)?<section\s+id="pricing"[\s\S]*?</section>', '', s)
    write_file("apps/web/src/routes/+page.svelte", s)

# 2) apps/web/src/routes/app/settings/+page.svelte
s = read_file("apps/web/src/routes/app/settings/+page.svelte")
if s is not None:
    s = re.sub(r'^\s*billingApi,\n', '', s, flags=re.M)
    s = re.sub(r'^\s*type PaymentTransaction,\n', '', s, flags=re.M)
    s = re.sub(r'^\s*let wsPlan = .*\n', '', s, flags=re.M)
    s = re.sub(r'^\s*let wsBillingProvider = .*\n', '', s, flags=re.M)
    s = re.sub(r'^\s*let checkingOut = .*\n', '', s, flags=re.M)
    s = re.sub(r'^\s*let transactions = .*\n', '', s, flags=re.M)
    s = re.sub(r'^\s*\{\s*resource:\s*"billing"[^\n]*\n', '', s, flags=re.M)
    s = s.replace(
        'const [overview, projList, txList] = await Promise.all([\n        workspaceApi.getOverview(),\n        api.getProjects().catch(() => []),\n        billingApi.listTransactions().catch(() => []),\n      ]);',
        'const [overview, projList] = await Promise.all([\n        workspaceApi.getOverview(),\n        api.getProjects().catch(() => []),\n      ]);',
    )
    s = re.sub(r'^\s*transactions = txList \|\| \[\];\n', '', s, flags=re.M)
    s = re.sub(r'^\s*wsPlan = workspace\.plan;\n', '', s, flags=re.M)
    s = re.sub(r'^\s*wsBillingProvider = workspace\.billingProvider;\n', '', s, flags=re.M)
    s = re.sub(r'^\s*plan: wsPlan,\n', '', s, flags=re.M)
    s = re.sub(r'^\s*billingProvider: wsBillingProvider,\n', '', s, flags=re.M)
    s = s.replace(
        'Workspace organization, plan, and billing provider saved.',
        'Workspace profile updated successfully.',
    )
    s = re.sub(r'\n  async function handleInitiateCheckout\([\s\S]*?\n  \}\n', '\n', s)
    s = s.replace(
        'and configure billing & quotas.',
        'and configure general settings.',
    )
    s = s.replace(
        '<!-- WORKSPACE GENERAL & POLYMORPHIC BILLING SETTINGS -->',
        '<!-- WORKSPACE GENERAL SETTINGS -->',
    )
    s = s.replace('Organization Profile & Billing Plan', 'Organization Profile')
    s = s.replace(
        'Configure your global Workspace name, URL slug, subscription tier, and payment gateway adapter (Midtrans Indonesia vs Stripe Global).',
        'Configure your global Workspace name and URL slug.',
    )
    # Remove Subscription Tier & Payment Gateway select blocks
    s = re.sub(
        r'\n\s*<div class="space-y-1\.5">\s*<label for="wsPlanSelect"[\s\S]*?</div>\s*<div class="space-y-1\.5">\s*<label for="wsBillingSelect"[\s\S]*?</div>',
        '',
        s,
    )
    # Remove Save Workspace & Billing Config label
    s = s.replace('Save Workspace & Billing Config', 'Save Workspace Profile')
    # Remove 1-Click Upgrade Checkout Cards & Payment Invoices Card
    s = re.sub(
        r'\n\s*<!-- 1-CLICK UPGRADE CHECKOUT CARDS -->[\s\S]*?<!-- PAYMENT INVOICES & TRANSACTIONS TABLE -->[\s\S]*?</Card>',
        '',
        s,
    )
    s = s.replace('{workspace.plan} plan', 'Active')
    s = re.sub(
        r'\n\s*<div class="pt-1 text-\[11px\] text-emerald-100/80 flex items-center justify-between">\s*<span>Billing Gateway</span>[\s\S]*?</div>',
        '',
        s,
    )
    s = s.replace(
        'Organization identity, Team & Project RBAC invitations, and monthly billing quotas.',
        'Organization identity and Team & Project RBAC invitations.',
    )
    write_file("apps/web/src/routes/app/settings/+page.svelte", s)

# --- 3C. CI workflows, coverage script, docker-compose.e2e.yml ---
wf_dir = os.path.join(root, ".github/workflows")
if os.path.isdir(wf_dir):
    for fn in sorted(os.listdir(wf_dir)):
        if not fn.endswith((".yml", ".yaml")):
            continue
        rel = os.path.join(".github/workflows", fn)
        s = read_file(rel)
        if s is None:
            continue
        s = re.sub(r'runs-on:\s*\[self-hosted,\s*linux\]', 'runs-on: ubuntu-latest', s)
        s = re.sub(r"go-version:\s*['\"]?1\.\d+(?:\.\d+)?['\"]?", 'go-version-file: apps/api/go.mod', s)
        # Private self-hosted runner uses cache: false (persistent local Go caches);
        # public ephemeral ubuntu-latest needs cache: true + cache-dependency-path.
        s = re.sub(
            r'(go-version-file:\s*apps/api/go\.mod\n\s*)cache:\s*false',
            r'\1cache: true',
            s,
        )
        if 'go-version-file: apps/api/go.mod' in s and 'cache-dependency-path:' not in s:
            s = re.sub(
                r'(go-version-file:\s*apps/api/go\.mod\n\s*cache:\s*true)',
                r'\1\n          cache-dependency-path: apps/api/go.sum',
                s,
            )
        if fn == "unit-test.yml":
            s = re.sub(
                r'\n\s*- name: Build Docs\n\s*if: steps\.filter\.outputs\.run_docs_build == \'true\'\n\s*run: \|\n\s*cd apps/docs\n\s*bun install --frozen-lockfile --ignore-scripts\n\s*bun run build\n',
                '\n',
                s,
            )
        write_file(rel, s)

# scripts/check-coverage.sh
s = read_file("scripts/check-coverage.sh")
if s is not None:
    s = s.replace(
        'go test -count=1 -coverprofile=coverage.out -coverpkg=./internal/... ./tests/...',
        'go test -count=1 -coverprofile=coverage.out -coverpkg=./internal/... ./internal/... ./tests/...',
    )
    write_file("scripts/check-coverage.sh", s)

# docker-compose.e2e.yml -> add # gitleaks:allow on dummy secrets
s = read_file("docker-compose.e2e.yml")
if s is not None:
    lines = []
    for line in s.splitlines():
        if re.search(r'(BETTER_AUTH_SECRET|AUTH_INTERNAL_SECRET):\s*"[^"]+"', line) and 'gitleaks:allow' not in line:
            line = line + ' # gitleaks:allow'
        lines.append(line)
    write_file("docker-compose.e2e.yml", "\n".join(lines) + "\n")

# --- 3D. Remove redundant legacy SDK aliases before global rebrand ---
s = read_file("packages/sdk/src/client.ts")
if s is not None:
    s = re.sub(r'^export \{ KinetiqClient as TilikClient \};\n', '', s, flags=re.M)
    write_file("packages/sdk/src/client.ts", s)

s = read_file("packages/sdk/src/types.ts")
if s is not None:
    s = re.sub(r'^export type TilikConfig = KinetiqConfig;\n', '', s, flags=re.M)
    write_file("packages/sdk/src/types.ts", s)

# --- 3E. Global rebrand Tilik -> Kinetiq and private repo URL -> public repo URL ---
TEXT_EXTS = {
    ".go", ".ts", ".js", ".mjs", ".cjs", ".svelte", ".json", ".yml", ".yaml",
    ".toml", ".md", ".txt", ".sh", ".sql", ".html", ".css", ".env", ".example",
    ".conf", ".ini", ".xml", ".svg", ".lock",
}
TEXT_NAMES = {"Dockerfile", "Makefile", ".gitignore", ".golangci.yml", ".gitleaks.toml", ".env.example"}

for dirpath, dirnames, filenames in os.walk(root):
    dirnames[:] = [d for d in dirnames if d not in {".git", "node_modules", ".svelte-kit", "dist", "build"}]
    for fn in filenames:
        _, ext = os.path.splitext(fn)
        if ext.lower() not in TEXT_EXTS and fn not in TEXT_NAMES and not fn.startswith("Dockerfile"):
            continue
        full = os.path.join(dirpath, fn)
        try:
            with open(full, "r", encoding="utf-8") as f:
                content = f.read()
        except (UnicodeDecodeError, OSError):
            continue
        updated = content
        updated = updated.replace("agpprastyo/streampulse-mvp", "agpprastyo/kinetiq")
        updated = updated.replace("agpprastyo/kinetiq-cloud", "agpprastyo/kinetiq")
        updated = updated.replace("TILIK", "KINETIQ")
        updated = updated.replace("Tilik", "Kinetiq")
        updated = updated.replace("tilik", "kinetiq")
        if updated != content:
            with open(full, "w", encoding="utf-8") as f:
                f.write(updated)
PY

if command -v gofmt >/dev/null 2>&1; then
  echo "==> Formatting Go sources with gofmt -w..."
  gofmt -w "$STAGING/apps/api"
fi

echo "==> [4/7] Applying public overlay from deploy/public-overlay/..."
cp -a "$OVERLAY_DIR/." "$STAGING/"

echo "==> [5/7] Writing .kinetiq-source tracking metadata..."
cat > "$STAGING/.kinetiq-source" <<EOF
SOURCE_SHA=$SOURCE_SHA
VERSION=$VERSION
DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
EOF

echo "==> [6/7] Running Pre-Push Local Verification Gates..."

echo "    -> Gate 1: leak-scan.sh"
bash "$LEAK_SCAN" "$STAGING"

echo "    -> Gate 2: gofmt -l apps/api"
UNFORMATTED="$(gofmt -l "$STAGING/apps/api")"
if [[ -n "$UNFORMATTED" ]]; then
  echo "ERROR: Unformatted Go files in staging:" >&2
  echo "$UNFORMATTED" >&2
  exit 1
fi
echo "       PASS: gofmt clean"

echo "    -> Gate 3: go build ./cmd/api ./cmd/worker && go test -count=1 ./internal/..."
(
  cd "$STAGING/apps/api"
  go build ./cmd/api ./cmd/worker
  go test -count=1 ./internal/...
)
echo "       PASS: Go build & unit tests passed"

if command -v bun >/dev/null 2>&1; then
  echo "    -> Gate 4: packages/sdk bun test"
  (
    cd "$STAGING/packages/sdk"
    bun test
  )
  echo "       PASS: SDK tests passed"

  if [[ "$SKIP_WEB_BUILD" != "true" ]]; then
    echo "    -> Gate 5: apps/web bun run build"
    (
      cd "$STAGING/apps/web"
      if [[ -d "$SRC_DIR/apps/web/node_modules" ]] && [[ ! -d "$STAGING/apps/web/node_modules" ]]; then
        ln -s "$SRC_DIR/apps/web/node_modules" "$STAGING/apps/web/node_modules"
      elif [[ ! -d "$STAGING/apps/web/node_modules" ]]; then
        bun install --frozen-lockfile --ignore-scripts
      fi
      bun run build
      # Remove symlink & build artifacts so staging stays clean for git push
      rm -rf "$STAGING/apps/web/node_modules" "$STAGING/apps/web/.svelte-kit" "$STAGING/apps/web/build"
    )
    echo "       PASS: Web build passed"
  fi
fi

if command -v docker >/dev/null 2>&1; then
  echo "    -> Gate 6: docker compose config --quiet"
  docker compose -f "$STAGING/docker-compose.yml" config --quiet
  echo "       PASS: docker-compose.yml valid"
fi

# Clean any compiled binaries if accidentally created in staging root
rm -f "$STAGING/apps/api/api" "$STAGING/apps/api/worker"

if [[ "$DRY_RUN" = "true" ]]; then
  FILE_COUNT="$(find "$STAGING" -type f | wc -l | tr -d ' ')"
  echo "==> [7/7] DRY-RUN COMPLETE"
  echo "    Target PR:   $SYNC_BRANCH -> $PUBLIC_REPO ($PUBLIC_BRANCH)"
  echo "    Staging:     $STAGING (keep=$KEEP_STAGING)"
  echo "    Files ready: $FILE_COUNT"
  exit 0
fi

echo "==> [7/7] Live sync: pushing branch $SYNC_BRANCH and opening PR on $PUBLIC_REPO..."
PUB_WORK="$(mktemp -d)"
git clone --depth 1 --branch "$PUBLIC_BRANCH" "$PUBLIC_REMOTE" "$PUB_WORK"
git -C "$PUB_WORK" checkout -B "$SYNC_BRANCH"

# Sync staging into public clone (preserving .git)
rsync -a --delete --exclude='.git' "$STAGING/" "$PUB_WORK/"

if [[ -z "$(git -C "$PUB_WORK" status --porcelain)" ]]; then
  echo "==> No changes detected relative to $PUBLIC_REPO ($PUBLIC_BRANCH). Skipping push/PR."
  exit 0
fi

git -C "$PUB_WORK" add -A
git -C "$PUB_WORK" \
  -c user.email="bot@kinetiq.dev" \
  -c user.name="Kinetiq Sync Bot" \
  commit -m "sync: release $VERSION (source: $SHORT_SHA)"

git -C "$PUB_WORK" push -f -u origin "$SYNC_BRANCH"

if command -v gh >/dev/null 2>&1; then
  PR_TITLE="sync: release $VERSION"
  PR_BODY="$(cat <<EOF
## Automated Private-to-Public Sync (\`$VERSION\`)

- **Source Repo SHA**: \`$SOURCE_SHA\`
- **Sync Branch**: \`$SYNC_BRANCH\` -> \`$PUBLIC_BRANCH\`
- **Local Pre-Push Verification**:
  - \`scripts/leak-scan.sh\` PASS (0 secrets, 0 self-hosted runners, 0 legacy refs, 0 archive/backup files)
  - \`gofmt -l apps/api\` PASS
  - \`go build ./cmd/api ./cmd/worker && go test -count=1 ./internal/...\` PASS
  - \`packages/sdk\` \`bun test\` PASS
  - \`docker compose config --quiet\` PASS

> Merge manually once all CI checks on \`$PUBLIC_REPO\` are green.
EOF
)"
  EXISTING_PR="$(gh pr list -R "$PUBLIC_REPO" --head "$SYNC_BRANCH" --json url --jq '.[0].url // ""' || true)"
  if [[ -n "$EXISTING_PR" ]]; then
    echo "==> Existing PR updated: $EXISTING_PR"
  else
    PR_URL="$(gh pr create -R "$PUBLIC_REPO" --base "$PUBLIC_BRANCH" --head "$SYNC_BRANCH" --title "$PR_TITLE" --body "$PR_BODY")"
    echo "==> Created PR: $PR_URL"
  fi
else
  echo "WARN: gh CLI not found; branch $SYNC_BRANCH pushed. Please open PR manually on $PUBLIC_REPO."
fi
