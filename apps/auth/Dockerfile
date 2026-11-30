# Multi-stage Dockerfile for Kinetiq Better-Auth Sidecar
FROM oven/bun:1-alpine AS builder

WORKDIR /app

COPY package.json bun.lock* ./
RUN bun install --frozen-lockfile --ignore-scripts

COPY . .
RUN apk add --no-cache xz \
    && bun build --compile --minify --sourcemap=none src/index.ts --outfile /out/kinetiq-auth \
    && xz -9 /out/kinetiq-auth

FROM alpine:3.21
RUN apk add --no-cache libstdc++ \
    && adduser -D -u 65532 nonroot
USER nonroot
WORKDIR /app
COPY --from=builder /out/kinetiq-auth.xz /app/kinetiq-auth.xz
RUN printf '#!/bin/sh\nif [ ! -x /tmp/kinetiq-auth ]; then\n  unxz -c /app/kinetiq-auth.xz > /tmp/kinetiq-auth && chmod +x /tmp/kinetiq-auth\nfi\nexec /tmp/kinetiq-auth "$@"\n' > /app/kinetiq-auth \
    && chmod +x /app/kinetiq-auth

EXPOSE 3001
CMD ["/app/kinetiq-auth"]
