# Kinetiq Go SDK

Official Go SDK (`github.com/agpprastyo/kinetiq/sdk/go`) for backend event ingestion with automatic batching, exponential backoff retries, and graceful shutdown.

Zero external dependencies — built purely on the Go standard library.

## Installation

```bash
go get github.com/agpprastyo/kinetiq/sdk/go
```

## Quick Start

```go
package main

import (
	"context"
	"log"
	"time"

	kinetiq "github.com/agpprastyo/kinetiq/sdk/go"
)

func main() {
	client, err := kinetiq.NewClient(kinetiq.Config{
		APIKey:        "kq_live_your_api_key",
		Endpoint:      "https://ingest.kinetiq.dev",
		BatchSize:     100,
		FlushInterval: 5 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Close(ctx); err != nil {
			log.Printf("kinetiq close error: %v", err)
		}
	}()

	err = client.Track(context.Background(), kinetiq.Event{
		EventName:  "subscription_created",
		DistinctID: "user_123",
		Properties: map[string]any{
			"plan":     "pro",
			"currency": "USD",
			"amount":   2900,
		},
	})
	if err != nil {
		log.Printf("track error: %v", err)
	}
}
```

## Configuration

| Field | Default | Description |
| --- | --- | --- |
| `APIKey` | *(required)* | Project ingestion API key |
| `Endpoint` | `https://ingest.kinetiq.dev` | Base URL of the Kinetiq ingestion API |
| `BatchSize` | `100` | Maximum events per batch request |
| `FlushInterval` | `5s` | Maximum wait before flushing a partial batch |
| `MaxQueueSize` | `10000` | Maximum buffered events before dropping (`ErrQueueFull`) |
| `MaxRetries` | `3` | Retry attempts for `429`, `5xx`, and network errors |
| `BaseBackoff` | `100ms` | Initial exponential backoff duration |
| `MaxBackoff` | `5s` | Maximum exponential backoff duration |
| `HTTPClient` | `10s timeout` | Optional custom `*http.Client` |
| `OnDrop` | `nil` | Optional callback when an event is dropped |
| `OnError` | `nil` | Optional callback when a batch fails after retries |

## Testing

```bash
cd sdk/go
go test -race ./...
gofmt -l .
```
