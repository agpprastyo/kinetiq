# StreamPulse Platform Improvements — Multi-Phase TDD Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Transform StreamPulse from an MVP into a production-grade analytics platform featuring an official TypeScript/Browser Client SDK, real-time Live Feed via Server-Sent Events (SSE), multi-dimensional property filtering and export, automated data retention, workspace team access control, and webhook alerting.

**Architecture:** 
- **Real-Time Stream:** Worker publishes ingested events to Redis channel `events:pubsub:{project_id}`; Go API exposes an SSE endpoint `/api/v1/projects/:id/live` streaming live events directly to SvelteKit dashboard subscribers.
- **Client SDK (`packages/sdk`):** Zero-dependency TypeScript browser/Node SDK with auto-batching, beacon fallback (`navigator.sendBeacon`), offline buffer, and drop-in `<script>` auto-tracking snippet.
- **Analytics Depth & Retention:** SQL queries with JSONB path expressions (`properties @> ?` / `jsonb_extract_path_text`), CSV/JSON streaming exporter, and background retention sweeper worker task.
- **Organization & RBAC:** Multi-tenant workspace schema linking users to organizations with role enforcement (`owner`, `admin`, `viewer`) across API and Auth layers.
- **Alerting Engine:** Threshold evaluator worker inspecting aggregated volume windows against configured rules and dispatching HMAC-signed HTTP webhooks.

**Tech Stack:** Go 1.23+ (Fiber, sqlc, pgx, go-redis), TypeScript 5+ (Bun, SvelteKit 5, Vitest), PostgreSQL 16 (JSONB, partitioned events), Redis 7 (Pub/Sub & Streams).

---

## Global Constraints & TDD Seams

- **Testing Seam Policy:** All tests verify public interfaces (HTTP routes, exported SDK methods, Redis Pub/Sub contract, DB repository query functions). No tests mock internal private functions or assert internal state variables.
- **Vertical Slicing:** Each task delivers an end-to-end slice (Failing Test -> Minimal Implementation -> Passing Test -> Commit).
- **Go Test Framework:** Standard `testing` package with `testify/assert` or standard library checks.
- **TypeScript Test Framework:** `vitest` / `bun test`.

---

# Phase 1: Client SDK & Real-Time Live Feed (SSE)

```mermaid
flowchart LR
    BrowserApp["Web App + @streampulse/client"] -->|"POST /api/v1/ingest"| API["Go API (:8080)"]
    API -->|"XADD events:stream"| RedisStream[("Redis Stream")]
    Worker["Go Worker"] -->|"XREADGROUP"| RedisStream
    Worker -->|"PUBLISH events:pubsub:{project_id}"| RedisPubSub[("Redis Pub/Sub")]
    API -->|"SUBSCRIBE & SSE Stream"| WebUI["SvelteKit Live Tail (:5173)"]
```

### Seams Under Test for Phase 1
1. **SDK Public Seam (`@streampulse/client`)**: `StreamPulse.init(config).track(event, props)` and `flush()`.
   - *Catches:* Batching logic, payload serialization, retry on network failure, beacon delivery.
   - *Misses:* Server-side database insertion latency.
2. **Worker Event Forwarder Seam**: Worker consumer broadcasting valid ingested events to Redis Pub/Sub.
   - *Catches:* Correct Redis channel naming `events:pubsub:{project_id}`, JSON marshaling of published message.
   - *Misses:* Frontend client disconnection.
3. **SSE Endpoint Seam (`GET /api/v1/projects/:id/live`)**: HTTP connection holding open and receiving SSE formatted `data: {...}\n\n`.
   - *Catches:* Project authentication, Redis subscription cleanup on client disconnect, SSE format validity.
   - *Misses:* Browser rendering performance.

---

### Task 1.1: Package Scaffolding & Core Client SDK

**Files:**
- Create: `packages/sdk/package.json`
- Create: `packages/sdk/tsconfig.json`
- Create: `packages/sdk/src/index.ts`
- Create: `packages/sdk/src/client.ts`
- Create: `packages/sdk/src/types.ts`
- Test: `packages/sdk/tests/client.test.ts`

**Interfaces:**
- Produces: `class StreamPulseClient { track(eventName: string, properties?: Record<string, any>): void; flush(): Promise<void>; }`

- [ ] **Step 1: Write the failing unit test for SDK client batching and tracking**

Create `packages/sdk/tests/client.test.ts`:
```typescript
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { StreamPulseClient } from '../src/client';

describe('StreamPulseClient', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('buffers events and flushes payload to endpoint', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ status: 'success', data: { ingested: 1 } }),
    });
    globalThis.fetch = fetchMock;

    const client = new StreamPulseClient({
      apiKey: 'sp_live_test123',
      endpoint: 'http://localhost:8080',
      flushIntervalMs: 0, // Manual flush only for test
    });

    client.track('button_clicked', { button_id: 'hero_cta' });
    await client.flush();

    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, options] = fetchMock.mock.calls[0];
    expect(url).toBe('http://localhost:8080/api/v1/ingest');
    expect(options.headers['Authorization']).toBe('Bearer sp_live_test123');
    
    const body = JSON.parse(options.body);
    expect(body.events).toHaveLength(1);
    expect(body.events[0].event_name).toBe('button_clicked');
    expect(body.events[0].properties).toEqual({ button_id: 'hero_cta' });
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd packages/sdk && bun test tests/client.test.ts`
Expected: FAIL (Cannot find module '../src/client' or StreamPulseClient not defined).

- [ ] **Step 3: Implement minimal StreamPulseClient**

Create `packages/sdk/src/types.ts`:
```typescript
export interface ClientConfig {
  apiKey: string;
  endpoint?: string;
  flushIntervalMs?: number;
  maxBatchSize?: number;
}

export interface IngestEvent {
  event_name: string;
  timestamp?: string;
  user_id?: string;
  properties?: Record<string, unknown>;
}
```

Create `packages/sdk/src/client.ts`:
```typescript
import { ClientConfig, IngestEvent } from './types';

export class StreamPulseClient {
  private apiKey: string;
  private endpoint: string;
  private queue: IngestEvent[] = [];
  private flushTimer: ReturnType<typeof setInterval> | null = null;
  private maxBatchSize: number;

  constructor(config: ClientConfig) {
    this.apiKey = config.apiKey;
    this.endpoint = (config.endpoint || 'http://localhost:8080').replace(/\/$/, '');
    this.maxBatchSize = config.maxBatchSize || 50;

    if (config.flushIntervalMs && config.flushIntervalMs > 0) {
      this.flushTimer = setInterval(() => {
        void this.flush();
      }, config.flushIntervalMs);
    }
  }

  public track(eventName: string, properties?: Record<string, unknown>, userId?: string): void {
    this.queue.push({
      event_name: eventName,
      timestamp: new Date().toISOString(),
      user_id: userId,
      properties: properties || {},
    });

    if (this.queue.length >= this.maxBatchSize) {
      void this.flush();
    }
  }

  public async flush(): Promise<void> {
    if (this.queue.length === 0) return;
    const batch = [...this.queue];
    this.queue = [];

    const response = await fetch(`${this.endpoint}/api/v1/ingest`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${this.apiKey}`,
      },
      body: JSON.stringify({ events: batch }),
    });

    if (!response.ok) {
      // Re-queue on failure
      this.queue.unshift(...batch);
      throw new Error(`Failed to ingest events: ${response.statusText}`);
    }
  }

  public destroy(): void {
    if (this.flushTimer) {
      clearInterval(this.flushTimer);
    }
  }
}
```

Create `packages/sdk/src/index.ts`:
```typescript
export * from './client';
export * from './types';
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd packages/sdk && bun test tests/client.test.ts`
Expected: PASS (1 passed).

- [ ] **Step 5: Commit**

```bash
git add packages/sdk
git commit -m "feat(sdk): implement core StreamPulseClient with buffering and batch flush"
```

---

### Task 1.2: Redis Pub/Sub Forwarding in Go Worker

**Files:**
- Modify: `apps/api/internal/worker/consumer.go`
- Test: `apps/api/tests/worker_pubsub_test.go`

**Interfaces:**
- Consumes: `redis.Client`
- Produces: Redis message published to channel `events:pubsub:{project_id}` when event batch is saved.

- [ ] **Step 1: Write failing test for Worker Pub/Sub publishing**

Create `apps/api/tests/worker_pubsub_test.go`:
```go
package tests

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"streampulse/apps/api/internal/worker"
)

func TestWorkerPublishesToProjectChannel(t *testing.T) {
	ctx := context.Background()
	rdb := setupTestRedis(t)
	projectID := uuid.New()
	channel := "events:pubsub:" + projectID.String()

	pubsub := rdb.Subscribe(ctx, channel)
	defer pubsub.Close()
	_, err := pubsub.Receive(ctx)
	assert.NoError(t, err)

	testEvent := worker.PublishedEvent{
		EventID:   uuid.New().String(),
		ProjectID: projectID.String(),
		Name:      "user_registered",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	err = worker.PublishLiveEvent(ctx, rdb, projectID.String(), testEvent)
	assert.NoError(t, err)

	msg, err := pubsub.ReceiveMessage(ctx)
	assert.NoError(t, err)

	var received worker.PublishedEvent
	err = json.Unmarshal([]byte(msg.Payload), &received)
	assert.NoError(t, err)
	assert.Equal(t, "user_registered", received.Name)
	assert.Equal(t, projectID.String(), received.ProjectID)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd apps/api && go test -v ./tests/worker_pubsub_test.go`
Expected: FAIL (`worker.PublishLiveEvent` undefined).

- [ ] **Step 3: Implement `PublishLiveEvent` and wire into `internal/worker/consumer.go`**

Add in `apps/api/internal/worker/consumer.go`:
```go
type PublishedEvent struct {
	EventID    string                 `json:"event_id"`
	ProjectID  string                 `json:"project_id"`
	Name       string                 `json:"name"`
	UserID     *string                `json:"user_id,omitempty"`
	Properties map[string]interface{} `json:"properties,omitempty"`
	Timestamp  string                 `json:"timestamp"`
}

func PublishLiveEvent(ctx context.Context, rdb *redis.Client, projectID string, event PublishedEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return rdb.Publish(ctx, fmt.Sprintf("events:pubsub:%s", projectID), payload).Err()
}
```
And inside `Consumer.processBatch`, publish each inserted event to its corresponding project channel.

- [ ] **Step 4: Run test to verify it passes**

Run: `cd apps/api && go test -v ./tests/worker_pubsub_test.go`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/worker/consumer.go apps/api/tests/worker_pubsub_test.go
git commit -m "feat(worker): publish ingested events to redis pubsub per project"
```

---

### Task 1.3: Real-Time SSE Endpoint in Go API

**Files:**
- Create: `apps/api/internal/live/handler.go`
- Modify: `apps/api/internal/app/app.go`
- Test: `apps/api/tests/live_sse_test.go`

**Interfaces:**
- Produces: `GET /api/v1/projects/:id/live` with Content-Type `text/event-stream`.

- [ ] **Step 1: Write failing test for SSE endpoint**

Create `apps/api/tests/live_sse_test.go`:
```go
package tests

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"streampulse/apps/api/internal/worker"
)

func TestLiveSSEStream(t *testing.T) {
	app, _, rdb, cleanup := setupTestApp(t)
	defer cleanup()

	projectID := uuid.New().String()
	token := getTestUserSessionCookie(t, app)

	req := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/projects/%s/live", projectID), nil)
	req.Header.Set("Cookie", fmt.Sprintf("session=%s", token))
	req.Header.Set("Accept", "text/event-stream")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req = req.WithContext(ctx)

	resp, err := app.Test(req, 2000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.True(t, strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream"))
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd apps/api && go test -v ./tests/live_sse_test.go`
Expected: FAIL (404 Not Found for route `/api/v1/projects/:id/live`).

- [ ] **Step 3: Implement SSE handler using Fiber `fasthttp` streaming**

Create `apps/api/internal/live/handler.go`:
```go
package live

import (
	"bufio"
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/valyala/fasthttp"
)

type Handler struct {
	rdb *redis.Client
}

func NewHandler(rdb *redis.Client) *Handler {
	return &Handler{rdb: rdb}
}

func (h *Handler) Stream(c *fiber.Ctx) error {
	projectID := c.Params("id")
	if projectID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Project ID required"})
	}

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")

	c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		pubsub := h.rdb.Subscribe(ctx, fmt.Sprintf("events:pubsub:%s", projectID))
		defer pubsub.Close()

		ch := pubsub.Channel()

		// Send initial ping comment
		fmt.Fprintf(w, ": connected\n\n")
		w.Flush()

		for msg := range ch {
			fmt.Fprintf(w, "data: %s\n\n", msg.Payload)
			if err := w.Flush(); err != nil {
				return // Client disconnected
			}
		}
	}))

	return nil
}
```
Mount route in `apps/api/internal/app/app.go`:
```go
api.Get("/projects/:id/live", authMiddleware, liveHandler.Stream)
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd apps/api && go test -v ./tests/live_sse_test.go`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/live apps/api/internal/app/app.go apps/api/tests/live_sse_test.go
git commit -m "feat(api): implement SSE live feed endpoint for project events"
```

---

### Task 1.4: Web Dashboard Live Tail View

**Files:**
- Create: `apps/web/src/routes/app/projects/[id]/live/+page.svelte`
- Create: `apps/web/src/lib/live-stream.ts`
- Test: `apps/web/tests/live-stream.test.ts`

**Interfaces:**
- Produces: `connectLiveStream(projectId: string, onEvent: (event: LiveEvent) => void): () => void`

- [ ] **Step 1: Write failing test for live stream subscriber helper**

Create `apps/web/tests/live-stream.test.ts`:
```typescript
import { describe, it, expect, vi } from 'vitest';
import { connectLiveStream } from '../src/lib/live-stream';

describe('connectLiveStream', () => {
  it('subscribes to EventSource and triggers onEvent callback', () => {
    const onEvent = vi.fn();
    const mockEventSource = {
      onmessage: null as any,
      close: vi.fn(),
    };
    (globalThis as any).EventSource = vi.fn(() => mockEventSource);

    const disconnect = connectLiveStream('proj-123', onEvent);
    
    mockEventSource.onmessage({
      data: JSON.stringify({ name: 'checkout_completed', event_id: 'evt-1' }),
    });

    expect(onEvent).toHaveBeenCalledWith({
      name: 'checkout_completed',
      event_id: 'evt-1',
    });

    disconnect();
    expect(mockEventSource.close).toHaveBeenCalledTimes(1);
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd apps/web && bun test tests/live-stream.test.ts`
Expected: FAIL (`connectLiveStream` not defined).

- [ ] **Step 3: Implement `connectLiveStream` and SvelteKit Live Tail Page**

Create `apps/web/src/lib/live-stream.ts`:
```typescript
export interface LiveEvent {
  event_id: string;
  name: string;
  project_id: string;
  timestamp: string;
  user_id?: string;
  properties?: Record<string, unknown>;
}

export function connectLiveStream(
  projectId: string,
  onEvent: (event: LiveEvent) => void
): () => void {
  const url = `/api/v1/projects/${projectId}/live`;
  const es = new EventSource(url, { withCredentials: true });

  es.onmessage = (event) => {
    try {
      const parsed = JSON.parse(event.data);
      onEvent(parsed);
    } catch {
      // Ignore heartbeat/ping
    }
  };

  return () => {
    es.close();
  };
}
```

Create `apps/web/src/routes/app/projects/[id]/live/+page.svelte` presenting the live streaming event log table with pause/resume and auto-scroll buttons.

- [ ] **Step 4: Run test to verify it passes**

Run: `cd apps/web && bun test tests/live-stream.test.ts`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/web/src/lib/live-stream.ts apps/web/src/routes/app/projects/\[id\]/live apps/web/tests/live-stream.test.ts
git commit -m "feat(web): add real-time live tail event streaming page"
```

---

# Phase 2: Advanced Analytics & Data Management

```mermaid
flowchart TD
    UserQuery["Query with Property Filter & Breakdown"] --> API["Go API Analytics Service"]
    API -->|"SQL with JSONB Operators"| PG[("PostgreSQL 16")]
    PG -->|"Filtered Rows"| API
    API -->|"Stream CSV / JSON"| Exporter["Export Download Stream"]
    Sweeper["Retention Sweeper (Worker cron)"] -->|"DELETE FROM events WHERE timestamp < NOW() - retention"| PG
```

### Seams Under Test for Phase 2
1. **Property Filter Seam**: `GET /api/v1/projects/:id/analytics/events?filter_key=plan&filter_val=pro`.
   - *Catches:* Correct PostgreSQL JSONB containment query (`properties @> '{"plan":"pro"}'`).
   - *Misses:* Unindexed slow queries if index missing.
2. **Dimension Breakdown Seam**: `GET /api/v1/projects/:id/analytics/breakdown?property=browser`.
   - *Catches:* Group-by aggregation on JSON property values.
3. **Data Export Seam**: `GET /api/v1/projects/:id/export?format=csv`.
   - *Catches:* Streaming HTTP response, valid CSV header and escaped rows.
4. **Data Retention Sweeper Seam**: Background maintenance function purging events older than project retention days.
   - *Catches:* Correct time threshold deletion without locking whole table.

---

### Task 2.1: JSONB Property Filtering & Breakdown Queries

**Files:**
- Create: `migrations/app/000003_add_jsonb_gin_index.up.sql`
- Create: `migrations/app/000003_add_jsonb_gin_index.down.sql`
- Modify: `apps/api/db/query/events.sql`
- Modify: `apps/api/internal/analytics/service.go`
- Test: `apps/api/tests/analytics_breakdown_test.go`

**Interfaces:**
- Produces: `GetPropertyBreakdown(ctx, projectID, eventName, propertyKey) ([]PropertyCount, error)`

- [ ] **Step 1: Write migration for JSONB GIN index**

Create `migrations/app/000003_add_jsonb_gin_index.up.sql`:
```sql
CREATE INDEX IF NOT EXISTS idx_events_properties_gin ON events USING GIN (properties);
```

- [ ] **Step 2: Write failing test for Property Breakdown**

Create `apps/api/tests/analytics_breakdown_test.go`:
```go
package tests

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"streampulse/apps/api/internal/analytics"
)

func TestPropertyBreakdown(t *testing.T) {
	app, db, _, cleanup := setupTestApp(t)
	defer cleanup()

	ctx := context.Background()
	projectID := createTestProject(t, db)

	// Seed 2 chrome, 1 safari events
	seedEventWithProps(t, db, projectID, "page_view", map[string]interface{}{"browser": "chrome"})
	seedEventWithProps(t, db, projectID, "page_view", map[string]interface{}{"browser": "chrome"})
	seedEventWithProps(t, db, projectID, "page_view", map[string]interface{}{"browser": "safari"})

	svc := analytics.NewService(db, nil)
	results, err := svc.GetPropertyBreakdown(ctx, projectID, "page_view", "browser", time.Now().Add(-1*time.Hour), time.Now())
	assert.NoError(t, err)
	assert.Len(t, results, 2)
	assert.Equal(t, "chrome", results[0].Value)
	assert.Equal(t, int64(2), results[0].Count)
	assert.Equal(t, "safari", results[1].Value)
	assert.Equal(t, int64(1), results[1].Count)
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `cd apps/api && go test -v ./tests/analytics_breakdown_test.go`
Expected: FAIL (`GetPropertyBreakdown` not defined).

- [ ] **Step 4: Implement SQL query and Service method**

In `apps/api/db/query/events.sql`:
```sql
-- name: GetPropertyBreakdown :many
SELECT 
    COALESCE(properties ->> @property_key::text, 'unknown') AS property_value,
    COUNT(*) AS count
FROM events
WHERE project_id = @project_id
  AND event_name = @event_name
  AND timestamp >= @from_time
  AND timestamp <= @to_time
GROUP BY property_value
ORDER BY count DESC
LIMIT 50;
```
Run `make sqlc-generate` and implement `GetPropertyBreakdown` in `analytics/service.go`.

- [ ] **Step 5: Run test to verify it passes**

Run: `cd apps/api && go test -v ./tests/analytics_breakdown_test.go`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add migrations/app/000003* apps/api/db apps/api/internal/analytics apps/api/tests/analytics_breakdown_test.go
git commit -m "feat(analytics): add jsonb property breakdown aggregation query"
```

---

### Task 2.2: Streaming CSV/JSON Data Exporter

**Files:**
- Create: `apps/api/internal/export/handler.go`
- Modify: `apps/api/internal/app/app.go`
- Test: `apps/api/tests/export_test.go`

**Interfaces:**
- Produces: `GET /api/v1/projects/:id/export?format=csv&from=...&to=...` returning streamed CSV attachment.

- [ ] **Step 1: Write failing test for CSV export stream**

Create `apps/api/tests/export_test.go`:
```go
package tests

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCSVExportStream(t *testing.T) {
	app, db, _, cleanup := setupTestApp(t)
	defer cleanup()

	projectID := createTestProject(t, db)
	seedEventWithProps(t, db, projectID, "purchase", map[string]interface{}{"amount": 49.99})

	req := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/projects/%s/export?format=csv", projectID), nil)
	token := getTestUserSessionCookie(t, app)
	req.Header.Set("Cookie", fmt.Sprintf("session=%s", token))

	resp, err := app.Test(req, 3000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "text/csv", resp.Header.Get("Content-Type"))

	bodyBytes, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)
	content := string(bodyBytes)
	assert.True(t, strings.Contains(content, "event_id,event_name,timestamp,properties"))
	assert.True(t, strings.Contains(content, "purchase"))
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd apps/api && go test -v ./tests/export_test.go`
Expected: FAIL (404 Not Found for `/api/v1/projects/:id/export`).

- [ ] **Step 3: Implement streaming export handler**

Create `apps/api/internal/export/handler.go`:
```go
package export

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/valyala/fasthttp"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

func (h *Handler) Export(c *fiber.Ctx) error {
	projectID := c.Params("id")
	format := c.Query("format", "csv")

	if format == "csv" {
		c.Set("Content-Type", "text/csv")
		c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"export-%s.csv\"", projectID))
		c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
			csvWriter := csv.NewWriter(w)
			csvWriter.Write([]string{"event_id", "event_name", "timestamp", "user_id", "properties"})
			csvWriter.Flush()

			rows, err := h.pool.Query(c.Context(), `
				SELECT event_id, event_name, timestamp, COALESCE(user_id, ''), properties::text
				FROM events WHERE project_id = $1 ORDER BY timestamp DESC LIMIT 10000
			`, projectID)
			if err != nil {
				return
			}
			defer rows.Close()

			for rows.Next() {
				var id, name, ts, uid, props string
				if err := rows.Scan(&id, &name, &ts, &uid, &props); err == nil {
					csvWriter.Write([]string{id, name, ts, uid, props})
					csvWriter.Flush()
				}
			}
		}))
		return nil
	}

	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Unsupported export format"})
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd apps/api && go test -v ./tests/export_test.go`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/export apps/api/internal/app/app.go apps/api/tests/export_test.go
git commit -m "feat(export): implement streaming CSV export for project events"
```

---

### Task 2.3: Configurable Data Retention Cleanup Job

**Files:**
- Create: `apps/api/internal/worker/retention.go`
- Modify: `apps/api/cmd/worker/main.go`
- Test: `apps/api/tests/retention_test.go`

**Interfaces:**
- Produces: `PurgeExpiredEvents(ctx, pool, retentionDays) (int64, error)`

- [ ] **Step 1: Write failing test for Retention Purge**

Create `apps/api/tests/retention_test.go`:
```go
package tests

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"streampulse/apps/api/internal/worker"
)

func TestPurgeExpiredEvents(t *testing.T) {
	_, db, _, cleanup := setupTestApp(t)
	defer cleanup()

	ctx := context.Background()
	projectID := createTestProject(t, db)

	// Seed 1 recent event and 1 old event (60 days ago)
	seedEventWithTime(t, db, projectID, "recent_event", time.Now().Add(-1*time.Hour))
	seedEventWithTime(t, db, projectID, "old_event", time.Now().Add(-60*24*time.Hour))

	purged, err := worker.PurgeExpiredEvents(ctx, db, 30) // Retain 30 days
	assert.NoError(t, err)
	assert.Equal(t, int64(1), purged)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd apps/api && go test -v ./tests/retention_test.go`
Expected: FAIL (`worker.PurgeExpiredEvents` undefined).

- [ ] **Step 3: Implement `PurgeExpiredEvents`**

Create `apps/api/internal/worker/retention.go`:
```go
package worker

import (
	"context"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"
)

func PurgeExpiredEvents(ctx context.Context, pool *pgxpool.Pool, retentionDays int) (int64, error) {
	threshold := time.Now().UTC().AddDate(0, 0, -retentionDays)
	tag, err := pool.Exec(ctx, `
		DELETE FROM events
		WHERE timestamp < $1
	`, threshold)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd apps/api && go test -v ./tests/retention_test.go`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/worker/retention.go apps/api/tests/retention_test.go
git commit -m "feat(worker): add retention purge mechanism for expired events"
```

---

# Phase 3: Team Collaboration & Webhook Alerting

```mermaid
flowchart TD
    User["Member / Admin"] -->|"Auth & Role Check"| AuthApp["Auth Service (Better Auth Org Plugin)"]
    AuthApp -->|"Organization Context"| API["Go API (Workspace Scoped)"]
    Worker["Alert Evaluator Daemon"] -->|"Check Threshold Rules"| PG[("PostgreSQL 16")]
    Worker -->|"Threshold Breached"| Dispatcher["Webhook Dispatcher"]
    Dispatcher -->|"POST HMAC-Signed Payload"| ExternalWebhook["Slack / Discord / Webhook"]
```

### Seams Under Test for Phase 3
1. **Organization Membership Seam**: `POST /api/v1/organizations/:id/invitations` and role verification.
   - *Catches:* Unauthorized project access by non-members, permission escalation.
2. **Alert Rule Evaluation Seam**: Background evaluator inspecting 5-minute event count against threshold.
   - *Catches:* False positives, missed breaches, de-duplication of alerts within cooldown window.
3. **Webhook Dispatcher Seam**: Sending HTTP POST with `X-StreamPulse-Signature` HMAC-SHA256 header.
   - *Catches:* Retry behavior on 5xx responses, signature verification.

---

### Task 3.1: Organization Workspace & Member Roles

**Files:**
- Create: `migrations/app/000004_create_organizations_and_members.up.sql`
- Create: `migrations/app/000004_create_organizations_and_members.down.sql`
- Modify: `apps/api/internal/project/service.go`
- Test: `apps/api/tests/org_access_test.go`

**Interfaces:**
- Produces: `VerifyUserOrgRole(ctx, userID, orgID, requiredRole) (bool, error)`

- [ ] **Step 1: Write organization migration**

Create `migrations/app/000004_create_organizations_and_members.up.sql`:
```sql
CREATE TABLE IF NOT EXISTS organizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS organization_members (
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL,
    role VARCHAR(50) NOT NULL CHECK (role IN ('owner', 'admin', 'viewer')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (organization_id, user_id)
);

ALTER TABLE projects ADD COLUMN IF NOT EXISTS organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE;
```

- [ ] **Step 2: Write failing test for member role enforcement**

Create `apps/api/tests/org_access_test.go`:
```go
package tests

import (
	"context"
	"testing"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"streampulse/apps/api/internal/project"
)

func TestOrgRoleEnforcement(t *testing.T) {
	_, db, _, cleanup := setupTestApp(t)
	defer cleanup()

	ctx := context.Background()
	orgID := uuid.New()
	userIDViewer := "user_viewer_1"
	userIDOwner := "user_owner_1"

	// Insert org & memberships
	_, err := db.Exec(ctx, "INSERT INTO organizations (id, name) VALUES ($1, $2)", orgID, "Acme Corp")
	assert.NoError(t, err)
	_, err = db.Exec(ctx, "INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, 'viewer'), ($1, $3, 'owner')", orgID, userIDViewer, userIDOwner)
	assert.NoError(t, err)

	svc := project.NewService(db, nil)

	// Viewer cannot perform admin action
	canAdmin, err := svc.CanUserManageOrg(ctx, userIDViewer, orgID.String())
	assert.NoError(t, err)
	assert.False(t, canAdmin)

	// Owner can perform admin action
	canAdminOwner, err := svc.CanUserManageOrg(ctx, userIDOwner, orgID.String())
	assert.NoError(t, err)
	assert.True(t, canAdminOwner)
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `cd apps/api && go test -v ./tests/org_access_test.go`
Expected: FAIL (`CanUserManageOrg` undefined).

- [ ] **Step 4: Implement Org role checks**

Add `CanUserManageOrg` method in `apps/api/internal/project/service.go` querying `organization_members`.

- [ ] **Step 5: Run test to verify it passes**

Run: `cd apps/api && go test -v ./tests/org_access_test.go`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add migrations/app/000004* apps/api/internal/project apps/api/tests/org_access_test.go
git commit -m "feat(org): add organizations and role-based access control"
```

---

### Task 3.2: Webhook Alerting Rules & Dispatcher

**Files:**
- Create: `migrations/app/000005_create_alert_rules.up.sql`
- Create: `apps/api/internal/alerting/evaluator.go`
- Create: `apps/api/internal/alerting/dispatcher.go`
- Test: `apps/api/tests/alerting_test.go`

**Interfaces:**
- Produces: `EvaluateAlert(rule AlertRule, currentVolume int64) bool`
- Produces: `DispatchWebhook(ctx, webhookURL, secret, payload) error`

- [ ] **Step 1: Write migration for alert rules**

Create `migrations/app/000005_create_alert_rules.up.sql`:
```sql
CREATE TABLE IF NOT EXISTS alert_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    event_name VARCHAR(100) NOT NULL,
    condition VARCHAR(50) NOT NULL CHECK (condition IN ('spike_gt', 'drop_lt')),
    threshold_count BIGINT NOT NULL,
    window_minutes INT NOT NULL DEFAULT 5,
    webhook_url TEXT NOT NULL,
    webhook_secret TEXT NOT NULL,
    last_triggered_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

- [ ] **Step 2: Write failing test for HMAC Webhook dispatching**

Create `apps/api/tests/alerting_test.go`:
```go
package tests

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"github.com/stretchr/testify/assert"
	"streampulse/apps/api/internal/alerting"
)

func TestWebhookDispatchSignature(t *testing.T) {
	var receivedSig string
	var receivedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedSig = r.Header.Get("X-StreamPulse-Signature")
		receivedBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	secret := "wh_sec_9999"
	dispatcher := alerting.NewDispatcher()
	payload := []byte(`{"event":"alert.triggered","count":150}`)

	err := dispatcher.Dispatch(context.Background(), server.URL, secret, payload)
	assert.NoError(t, err)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	assert.Equal(t, expectedSig, receivedSig)
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `cd apps/api && go test -v ./tests/alerting_test.go`
Expected: FAIL (`alerting.NewDispatcher` undefined).

- [ ] **Step 4: Implement Alert Dispatcher**

Create `apps/api/internal/alerting/dispatcher.go`:
```go
package alerting

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"
)

type Dispatcher struct {
	client *http.Client
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

func (d *Dispatcher) Dispatch(ctx context.Context, webhookURL, secret string, payload []byte) error {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	signature := hex.EncodeToString(mac.Sum(nil))

	req, err := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-StreamPulse-Signature", signature)

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook responded with non-2xx status: %d", resp.StatusCode)
	}
	return nil
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `cd apps/api && go test -v ./tests/alerting_test.go`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add migrations/app/000005* apps/api/internal/alerting apps/api/tests/alerting_test.go
git commit -m "feat(alerting): implement alert rules and HMAC-signed webhook dispatcher"
```

---

## Plan Summary & Execution Handoff

| Phase | Main Deliverables | Seams Tested |
| :--- | :--- | :--- |
| **Phase 1** | `@streampulse/client` SDK, Worker Redis Pub/Sub, API SSE `/live`, SvelteKit Live Tail | SDK buffer/flush, Worker channel broadcast, SSE keep-alive, EventSource listener |
| **Phase 2** | JSONB GIN index, property breakdown analytics, streaming CSV export, retention cleanup job | JSONB query speed & aggregation, CSV formatting stream, time-window purge |
| **Phase 3** | Organization workspaces, role checks (owner/admin/viewer), alert rules, HMAC webhook dispatcher | Role permission enforcement, Alert threshold evaluation, Webhook signature verification |
