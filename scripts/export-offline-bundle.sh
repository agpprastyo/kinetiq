#!/usr/bin/env bash
set -euo pipefail
TAG="${1:-latest}"
OUT="kinetiq-offline-bundle-${TAG}.tar"
IMAGES=(ghcr.io/agpprastyo/streampulse-mvp/api:${TAG} ghcr.io/agpprastyo/streampulse-mvp/auth:${TAG} ghcr.io/agpprastyo/streampulse-mvp/web:${TAG} ghcr.io/agpprastyo/streampulse-mvp/worker:${TAG})
docker save "${IMAGES[@]}" -o "$OUT"
sha256sum "$OUT" > "${OUT}.sha256"
echo "Created $OUT"
