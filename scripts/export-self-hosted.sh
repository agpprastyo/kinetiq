#!/usr/bin/env bash
set -euo pipefail

<<<<<<< HEAD
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
STAGING_DIR="${KINETIQ_STAGING_DIR:-/tmp/kinetiq-self-hosted}"
RELEASE_VERSION="${RELEASE_VERSION:-$(date +%Y%m%d%H%M%S)}"

echo "[export-self-hosted] Repo root: $REPO_ROOT"
echo "[export-self-hosted] Staging dir: $STAGING_DIR"

rm -rf "$STAGING_DIR"
mkdir -p "$STAGING_DIR"

rsync -a --exclude='.git' "$REPO_ROOT/" "$STAGING_DIR/"

echo "[export-self-hosted] Sanitizing..."

# Remove cloud/billing/superadmin
rm -rf "$STAGING_DIR/apps/api/internal/billing"
rm -rf "$STAGING_DIR/apps/api/internal/superadmin"
rm -rf "$STAGING_DIR/apps/web/src/routes/ops"
rm -rf "$STAGING_DIR/apps/api/internal/platform" 2>/dev/null || true

# Remove cloud migrations
rm -f "$STAGING_DIR/migrations/app/000009_phase4_billing_and_quota".*
rm -f "$STAGING_DIR/migrations/app/000012_create_platform_audit_logs".*
rm -f "$STAGING_DIR/migrations/app/000013_add_platform_staff_roles".*

# Sanitize .env.example
if [ -f "$STAGING_DIR/.env.example" ]; then
  grep -v -E '^(MIDTRANS_|STRIPE_|XENDIT_|INTERNAL_OPS_)' "$STAGING_DIR/.env.example" > "$STAGING_DIR/.env.example.tmp" || true
  mv "$STAGING_DIR/.env.example.tmp" "$STAGING_DIR/.env.example"
fi

mkdir -p "$STAGING_DIR/deploy"
cat > "$STAGING_DIR/deploy/docker-compose.self-hosted.yml" << 'COMPOSE'
version: '3.8'
services:
  postgres:
    image: postgres:16
    environment:
      POSTGRES_DB: tilik
      POSTGRES_USER: tilik
      POSTGRES_PASSWORD: tilik
    volumes:
      - pg_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"
  redis:
    image: redis:7
    ports:
      - "6379:6379"
  auth:
    build: { context: ../apps/auth, dockerfile: Dockerfile }
    environment:
      DATABASE_URL: postgresql://tilik:tilik@postgres:5432/tilik
      BETTER_AUTH_SECRET: changeme
      BETTER_AUTH_URL: http://localhost:3001
    ports: ["3001:3001"]
    depends_on: [postgres]
  api:
    build: { context: ../apps/api, dockerfile: Dockerfile }
    environment:
      DATABASE_URL: postgresql://tilik:tilik@postgres:5432/tilik
      REDIS_URL: redis://redis:6379
      AUTH_SERVICE_URL: http://auth:3001
    ports: ["8080:8080"]
    depends_on: [postgres, redis, auth]
  worker:
    build: { context: ../apps/api, dockerfile: Dockerfile.worker }
    environment:
      DATABASE_URL: postgresql://tilik:tilik@postgres:5432/tilik
      REDIS_URL: redis://redis:6379
    depends_on: [postgres, redis, api]
  web:
    build: { context: ../apps/web, dockerfile: Dockerfile }
    environment:
      PUBLIC_API_URL: http://localhost:8080
      PUBLIC_AUTH_URL: http://localhost:3001
    ports: ["5173:5173"]
    depends_on: [api, auth]
volumes:
  pg_data:
COMPOSE

cat > "$STAGING_DIR/README_SELFHOSTED.md" << 'EOF'
# Kinetiq Community Edition (Self-Hosted)
Sanitized build from monorepo. Cloud/billing/superadmin modules removed.
=======
SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="${1:-$SRC_DIR/dist/kinetiq-self-hosted}"

echo "==> Exporting Kinetiq Community Edition (self-hosted)"
echo "    Source: $SRC_DIR"
echo "    Target: $OUT_DIR"

rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"

echo "==> Copying source files (excluding .git, node_modules, dist, build, coverage)"
rsync -a --exclude='.git' --exclude='node_modules' --exclude='.next' --exclude='dist' --exclude='build' --exclude='coverage' --exclude='.turbo' --exclude='apps/docs' "$SRC_DIR/" "$OUT_DIR/"

echo "==> Sanitizing: removing cloud/billing/superadmin/ops components"
rm -rf "$OUT_DIR/apps/api/internal/billing" || true
rm -rf "$OUT_DIR/apps/api/internal/superadmin" || true
rm -rf "$OUT_DIR/apps/web/src/routes/ops" || true

echo "==> Sanitizing: removing cloud migrations"
rm -f "$OUT_DIR/migrations/app/000009_phase4_billing_and_quota".* || true
rm -f "$OUT_DIR/migrations/app/000012_create_platform_audit_logs".* || true
rm -f "$OUT_DIR/migrations/app/000013_add_platform_staff_roles".* || true

echo "==> Cleaning API wiring (remove billing/superadmin references)"
python3 - "$OUT_DIR" << 'PY'
import re, sys, os
d = sys.argv[1]

# app.go
p = os.path.join(d, 'apps/api/internal/app/app.go')
if os.path.exists(p):
    s = open(p).read()
    s = re.sub(r'\n\tif c\.BillingHandler != nil \{.*?\n\t\}\n', '\n', s, flags=re.S)
    s = re.sub(r'\n\tif c\.SuperadminHandle != nil \{.*?\n\t\}\n', '\n', s, flags=re.S)
    s = re.sub(r'\n\tif c\.SuperadminHandle != nil \{.*?\n\t\}\n', '\n', s, flags=re.S)
    open(p, 'w').write(s)

# container.go
p = os.path.join(d, 'apps/api/internal/app/container.go')
if os.path.exists(p):
    s = open(p).read()
    for imp in ['"streampulse/internal/billing"', '"streampulse/internal/superadmin"']:
        s = s.replace('\t' + imp + '\n', '')
    for line in ['BillingHandler', 'SuperadminRepo', 'SuperadminSvc', 'SuperadminHandle',
                 'QuotaEnforcer', 'PaymentService', 'quotaEnforcer', 'paymentService',
                 'billingHandler', 'superadminRepo', 'superadminSvc', 'superadminHandler']:
        s = re.sub(r'\n\t' + line + r'.*\n', '\n', s)
        s = re.sub(r'\n\t\t' + line + r'.*\n', '\n', s)
    open(p, 'w').write(s)
PY

echo "==> Adding self-hosted docker-compose and env template"
mkdir -p "$OUT_DIR/scripts"
cat > "$OUT_DIR/docker-compose.self-hosted.yml" << 'YML'
version: '3.8'

services:
  kinetiq-db:
    image: timescale/timescaledb:latest-pg16
    environment:
      POSTGRES_DB: kinetiq
      POSTGRES_USER: kinetiq
      POSTGRES_PASSWORD: kinetiq_secure_password
    volumes:
      - kinetiq_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U kinetiq"]
      interval: 5s
      timeout: 5s
      retries: 5

  kinetiq-redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 5

  kinetiq-auth:
    build:
      context: ./apps/auth
      dockerfile: Dockerfile
    environment:
      DATABASE_URL: postgres://kinetiq:kinetiq_secure_password@kinetiq-db:5432/kinetiq
      BETTER_AUTH_SECRET: ${BETTER_AUTH_SECRET:-changeme_better_auth_secret}
      INTERNAL_AUTH_SECRET: ${INTERNAL_AUTH_SECRET:-changeme_internal_secret}
      AUTH_BASE_URL: http://localhost:3001
      WEB_ORIGIN: http://localhost:3000
    ports:
      - "3001:3001"
    depends_on:
      kinetiq-db:
        condition: service_healthy

  kinetiq-api:
    build:
      context: ./apps/api
      dockerfile: Dockerfile
    environment:
      PORT: 8080
      DATABASE_URL: postgres://kinetiq:kinetiq_secure_password@kinetiq-db:5432/kinetiq
      REDIS_URL: redis://kinetiq-redis:6379
      AUTH_BASE_URL: http://kinetiq-auth:3001
      AUTH_INTERNAL_SECRET: ${INTERNAL_AUTH_SECRET:-changeme_internal_secret}
    ports:
      - "8080:8080"
    depends_on:
      kinetiq-db:
        condition: service_healthy
      kinetiq-redis:
        condition: service_healthy

  kinetiq-worker:
    build:
      context: ./apps/api
      dockerfile: Dockerfile.worker
    environment:
      DATABASE_URL: postgres://kinetiq:kinetiq_secure_password@kinetiq-db:5432/kinetiq
      REDIS_URL: redis://kinetiq-redis:6379
      AUTH_BASE_URL: http://kinetiq-auth:3001
      AUTH_INTERNAL_SECRET: ${INTERNAL_AUTH_SECRET:-changeme_internal_secret}
    depends_on:
      kinetiq-db:
        condition: service_healthy
      kinetiq-redis:
        condition: service_healthy

  kinetiq-web:
    build:
      context: ./apps/web
      dockerfile: Dockerfile
    ports:
      - "3000:3000"
    environment:
      PUBLIC_API_URL: http://localhost:8080
      PUBLIC_AUTH_URL: http://localhost:3001
    depends_on:
      - kinetiq-api
      - kinetiq-auth

volumes:
  kinetiq_data:
YML

cat > "$OUT_DIR/.env.example.selfhosted" << 'ENV'
BETTER_AUTH_SECRET=changeme_better_auth_secret_change_me
INTERNAL_AUTH_SECRET=changeme_internal_secret_change_me
ENV

echo "==> Creating verification script"
cat > "$OUT_DIR/scripts/test-self-hosted-distribution.sh" << 'EOF'
#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
echo "==> Verifying self-hosted distribution"
echo "==> Checking blacklisted components removed"
for p in apps/api/internal/billing apps/api/internal/superadmin apps/web/src/routes/ops; do
  if [ -e "$ROOT/$p" ]; then echo "FAIL: $p still exists"; exit 1; fi
done
for m in migrations/app/000009_phase4_billing_and_quota migrations/app/000012_create_platform_audit_logs migrations/app/000013_add_platform_staff_roles; do
  if [ -e "$ROOT/$m".up.sql ] || [ -e "$ROOT/$m".down.sql ]; then echo "FAIL: $m migration still exists"; exit 1; fi
done
echo "==> Checking no cloud payment refs"
if grep -rni "midtrans\|stripe" "$ROOT/apps" "$ROOT/migrations" 2>/dev/null | grep -v node_modules | head -5; then echo "WARN: payment refs found"; fi
echo "==> Checking docker-compose config"
if command -v docker >/dev/null 2>&1; then docker compose -f "$ROOT/docker-compose.self-hosted.yml" config >/dev/null && echo "OK: docker-compose config valid"; fi
echo "==> Done"
EOF
chmod +x "$OUT_DIR/scripts/test-self-hosted-distribution.sh"

echo "==> Done: $OUT_DIR"
ls -la "$OUT_DIR" | head -10
>>>>>>> origin/master
