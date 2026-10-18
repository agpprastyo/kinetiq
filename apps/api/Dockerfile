# Multi-stage Dockerfile for Tilik Go API & Worker
FROM golang:1.25-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/tilik-api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/tilik-worker ./cmd/worker

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /out/tilik-api /app/tilik-api
COPY --from=builder /out/tilik-worker /app/tilik-worker
COPY migrations /app/migrations

EXPOSE 8080
CMD ["/app/tilik-api"]
