# Multi-stage Dockerfile for Kinetiq Better-Auth Sidecar
FROM oven/bun:1 AS builder

WORKDIR /app

COPY package.json bun.lock* ./
RUN bun install --frozen-lockfile --ignore-scripts

COPY . .
RUN bun build --compile --minify --sourcemap=none src/index.ts --outfile /out/kinetiq-auth

FROM gcr.io/distroless/cc-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/kinetiq-auth /app/kinetiq-auth

EXPOSE 3001
CMD ["/app/kinetiq-auth"]
