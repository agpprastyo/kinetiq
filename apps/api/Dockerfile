# Multi-stage Dockerfile for Kinetiq Go API & Worker
FROM golang:alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/kinetiq-api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/kinetiq-worker ./cmd/worker

FROM gcr.io/distroless/static-debian12:nonroot AS worker
WORKDIR /app
COPY --from=builder /out/kinetiq-worker /app/kinetiq-worker
CMD ["/app/kinetiq-worker"]

FROM gcr.io/distroless/static-debian12:nonroot AS api
WORKDIR /app
COPY --from=builder /out/kinetiq-api /app/kinetiq-api
EXPOSE 8080
CMD ["/app/kinetiq-api"]
