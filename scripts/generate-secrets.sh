#!/usr/bin/env bash
# Generates docker/secrets/env — the env_file the compose stack injects into
# kinetiq-auth, kinetiq-api and kinetiq-worker.
#
# Idempotent: strong values already present (in the secrets file, or in .env)
# are kept; unset or "changeme_*" placeholders are replaced with 32 random bytes.
# Run it before `docker compose up` (scripts/install.sh does this for you).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SECRETS_DIR="${SECRETS_DIR:-$ROOT/docker/secrets}"
SECRETS_FILE="$SECRETS_DIR/env"
ENV_FILE="${ENV_FILE:-$ROOT/.env}"

gen_secret() {
  head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n'
}

is_weak() {
  case "${1:-}" in
    ""|changeme_*) return 0 ;;
    *) return 1 ;;
  esac
}

# read_value KEY FILE — prints the last KEY=value from FILE, or nothing.
read_value() {
  local key="$1" file="$2"
  [[ -f "$file" ]] || return 0
  sed -n "s/^[[:space:]]*${key}=//p" "$file" | tail -n 1 | tr -d '\r'
}

# resolve KEY — prefers the current secrets file, then .env, then a fresh secret.
resolve() {
  local key="$1" value
  value="$(read_value "$key" "$SECRETS_FILE")"
  if is_weak "$value"; then
    value="$(read_value "$key" "$ENV_FILE")"
  fi
  if is_weak "$value"; then
    value="$(gen_secret)"
  fi
  printf '%s' "$value"
}

umask 077
mkdir -p "$SECRETS_DIR"

BETTER_AUTH_SECRET="$(resolve BETTER_AUTH_SECRET)"
INTERNAL_AUTH_SECRET="$(resolve INTERNAL_AUTH_SECRET)"
ALERT_ENCRYPTION_KEY="$(resolve ALERT_ENCRYPTION_KEY)"

tmp_file="$(mktemp "$SECRETS_DIR/.env.XXXXXX")"
trap 'rm -f "$tmp_file"' EXIT

cat >"$tmp_file" <<EOF
BETTER_AUTH_SECRET=$BETTER_AUTH_SECRET
INTERNAL_AUTH_SECRET=$INTERNAL_AUTH_SECRET
AUTH_INTERNAL_SECRET=$INTERNAL_AUTH_SECRET
ALERT_ENCRYPTION_KEY=$ALERT_ENCRYPTION_KEY
EOF

mv "$tmp_file" "$SECRETS_FILE"
trap - EXIT
chmod 600 "$SECRETS_FILE"

echo "Secrets ready in $SECRETS_FILE (mode 600)."
