#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_BASE="$(mktemp -d)"
STAGING="$TMP_BASE/staging"
trap 'rm -rf "$TMP_BASE"' EXIT

pass() { echo "  PASS: $1"; }
fail() { echo "  FAIL: $1" >&2; exit 1; }

echo "=== Test Suite: sync-to-public.sh & leak-scan.sh ==="

echo "[1/5] Running sync-to-public.sh dry-run into $STAGING..."
UNTRACKED="$ROOT/untracked-sync-probe.tmp"
echo probe > "$UNTRACKED"
trap 'rm -rf "$TMP_BASE" "$UNTRACKED"' EXIT
bash "$ROOT/scripts/sync-to-public.sh" --version v0.0.0-test --staging-dir "$STAGING"
[[ ! -e "$STAGING/untracked-sync-probe.tmp" ]] || fail "untracked file leaked into export"
pass "sync-to-public.sh dry-run exited 0 and passed all local gates"

echo "[2/5] Verifying public overlay assets..."
for f in README.md LICENSE CODE_OF_CONDUCT.md SECURITY.md GOVERNANCE.md docker-compose.yml .env.example .gitleaks.toml .kinetiq-source; do
  [[ -f "$STAGING/$f" ]] || fail "missing public overlay/metadata file: $f"
done
grep -q "Apache License" "$STAGING/LICENSE" || fail "LICENSE missing Apache License header"
grep -q "Version 2.0, January 2004" "$STAGING/LICENSE" || fail "LICENSE missing canonical SPDX Version 2.0 header"
if grep -qE '^version:' "$STAGING/docker-compose.yml"; then
  fail "docker-compose.yml contains obsolete version: attribute"
fi
grep -q 'docker-compose' "$STAGING/.gitleaks.toml" || fail ".gitleaks.toml missing docker-compose.e2e.yml allowlist"
grep -q '^VERSION=v0.0.0-test$' "$STAGING/.kinetiq-source" || fail ".kinetiq-source missing expected VERSION"
grep -q '^SOURCE_SHA=[0-9a-f]\{40\}$' "$STAGING/.kinetiq-source" || fail ".kinetiq-source missing valid SOURCE_SHA"
pass "all public overlay assets and metadata verified"

echo "[3/5] Verifying deny-list removals & required migration preservation..."
for denied in \
  apps/api/internal/billing \
  apps/api/internal/superadmin \
  apps/api/internal/platform \
  apps/api/tests/billing_test.go \
  apps/api/tests/superadmin_test.go \
  apps/web/src/routes/ops \
  migrations/app/000009_phase4_billing_and_quota.up.sql \
  migrations/app/000009_phase4_billing_and_quota.down.sql \
  AGENTS.md \
  HANDOFF_CONTEXT.md \
  sonar-project.properties \
  .github/workflows/sync-to-public.yml \
  .github/workflows/project-automation.yml \
  deploy/public-overlay \
  scripts/sync-to-public.sh; do
  [[ ! -e "$STAGING/$denied" ]] || fail "denied path still exists in staging: $denied"
done

for preserved in \
  migrations/app/000012_create_platform_audit_logs.up.sql \
  migrations/app/000013_add_platform_staff_roles.up.sql; do
  [[ -f "$STAGING/$preserved" ]] || fail "required auth/RBAC migration missing: $preserved"
done
pass "deny-list removed and migrations 000012/000013 preserved"

echo "[4/5] Verifying CI workflows, coverage script, and e2e compose sanitization..."
if grep -rni "self-hosted" "$STAGING/.github/workflows" 2>/dev/null; then
  fail "found self-hosted runner in staged workflows"
fi
grep -q "go-version-file: apps/api/go.mod" "$STAGING/.github/workflows/unit-test.yml" || fail "unit-test.yml missing go-version-file"
grep -q "cache-dependency-path: apps/api/go.sum" "$STAGING/.github/workflows/unit-test.yml" || fail "unit-test.yml missing cache-dependency-path"
grep -qE "cache: true" "$STAGING/.github/workflows/unit-test.yml" || fail "unit-test.yml cache not true in public"
grep -q "./internal/... ./tests/..." "$STAGING/scripts/check-coverage.sh" || fail "check-coverage.sh missing ./internal/... ./tests/..."
grep -q "# gitleaks:allow" "$STAGING/docker-compose.e2e.yml" || fail "docker-compose.e2e.yml missing # gitleaks:allow"
if grep -qi 'id="pricing"' "$STAGING/apps/web/src/routes/+page.svelte"; then
  fail "pricing section still exists in web landing page"
fi
if grep -q 'billingApi' "$STAGING/apps/web/src/routes/app/settings/+page.svelte"; then
  fail "billingApi still referenced in web settings page"
fi
pass "CI workflows, coverage script, e2e compose, and Web UI sanitized"

echo "[5/5] Verifying enhanced leak-scan.sh negative guards..."
expect_leak_fail() {
  local name="$1"
  local dir="$TMP_BASE/neg-$name"
  mkdir -p "$dir"
  shift
  "$@" "$dir"
  if bash "$ROOT/scripts/leak-scan.sh" "$dir" >/dev/null 2>&1; then
    fail "leak-scan should have failed for case: $name"
  fi
  pass "leak-scan blocked: $name"
}

expect_leak_fail "archive-targz" bash -c 'touch "$1/backup.tar.gz"' _
expect_leak_fail "backup-bak" bash -c 'touch "$1/db.bak"' _
expect_leak_fail "raw-env" bash -c 'echo "FOO=bar" > "$1/.env"' _
expect_leak_fail "self-hosted-wf" bash -c 'mkdir -p "$1/.github/workflows" && echo "runs-on: [self-hosted, linux]" > "$1/.github/workflows/ci.yml"' _
expect_leak_fail "legacy-tilik" bash -c 'echo "const brand = \"Tilik\";" > "$1/brand.ts"' _
expect_leak_fail "internal-doc" bash -c 'echo "internal" > "$1/AGENTS.md"' _
expect_leak_fail "billing-module" bash -c 'mkdir -p "$1/apps/api/internal/billing" && touch "$1/apps/api/internal/billing/x.go"' _

echo "=== ALL SYNC PIPELINE TESTS PASSED ==="
