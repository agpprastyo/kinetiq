package observability

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
)

type MetricsRegistry struct {
	mu sync.RWMutex

	// HTTP metrics
	httpRequestsTotal      map[string]*int64 // key: method:route:status
	httpRequestDurationSum map[string]*float64
	httpRequestDurationCnt map[string]*int64

	// Ingestion metrics
	ingestEventsReceivedTotal   int64
	ingestEventsAcceptedTotal   int64
	ingestRequestsRejectedTotal map[string]*int64 // key: reason

	// Worker metrics
	workerEventsPersistedTotal int64
	workerRetriesTotal         int64
	workerDeadLetterTotal      int64

	// Analytics cache metrics
	analyticsCacheHitsTotal   int64
	analyticsCacheMissesTotal int64
}

var DefaultMetrics = NewMetricsRegistry()

func NewMetricsRegistry() *MetricsRegistry {
	return &MetricsRegistry{
		httpRequestsTotal:           make(map[string]*int64),
		httpRequestDurationSum:      make(map[string]*float64),
		httpRequestDurationCnt:      make(map[string]*int64),
		ingestRequestsRejectedTotal: make(map[string]*int64),
	}
}

func (m *MetricsRegistry) RecordHTTPRequest(method, route string, status int, duration time.Duration) {
	if route == "" {
		route = "unknown"
	}
	key := fmt.Sprintf("%s:%s:%d", method, route, status)

	m.mu.Lock()
	ptr, exists := m.httpRequestsTotal[key]
	if !exists {
		var n int64
		ptr = &n
		m.httpRequestsTotal[key] = ptr
	}
	durPtr, existsDur := m.httpRequestDurationSum[key]
	cntPtr, _ := m.httpRequestDurationCnt[key]
	if !existsDur {
		var sum float64
		durPtr = &sum
		m.httpRequestDurationSum[key] = durPtr
		var cnt int64
		cntPtr = &cnt
		m.httpRequestDurationCnt[key] = cntPtr
	}
	*durPtr += duration.Seconds()
	*cntPtr++
	m.mu.Unlock()

	atomic.AddInt64(ptr, 1)
}

func (m *MetricsRegistry) IngestEventsReceived(n int) {
	atomic.AddInt64(&m.ingestEventsReceivedTotal, int64(n))
}

func (m *MetricsRegistry) IngestEventsAccepted(n int) {
	atomic.AddInt64(&m.ingestEventsAcceptedTotal, int64(n))
}

func (m *MetricsRegistry) IngestRequestRejected(reason string) {
	m.mu.Lock()
	ptr, exists := m.ingestRequestsRejectedTotal[reason]
	if !exists {
		var n int64
		ptr = &n
		m.ingestRequestsRejectedTotal[reason] = ptr
	}
	m.mu.Unlock()

	atomic.AddInt64(ptr, 1)
}

func (m *MetricsRegistry) WorkerEventPersisted(n int) {
	atomic.AddInt64(&m.workerEventsPersistedTotal, int64(n))
}

func (m *MetricsRegistry) WorkerRetry(n int) {
	atomic.AddInt64(&m.workerRetriesTotal, int64(n))
}

func (m *MetricsRegistry) WorkerDeadLetter(n int) {
	atomic.AddInt64(&m.workerDeadLetterTotal, int64(n))
}

func (m *MetricsRegistry) CacheHit() {
	atomic.AddInt64(&m.analyticsCacheHitsTotal, 1)
}

func (m *MetricsRegistry) CacheMiss() {
	atomic.AddInt64(&m.analyticsCacheMissesTotal, 1)
}

// FormatPrometheus generates standard Prometheus exposition text
func (m *MetricsRegistry) FormatPrometheus() string {
	var sb strings.Builder

	// Type headers and descriptions
	sb.WriteString("# HELP http_requests_total Total number of HTTP requests processed\n")
	sb.WriteString("# TYPE http_requests_total counter\n")
	m.mu.RLock()
	for k, v := range m.httpRequestsTotal {
		parts := strings.Split(k, ":")
		if len(parts) == 3 {
			sb.WriteString(fmt.Sprintf("http_requests_total{method=\"%s\",route=\"%s\",status=\"%s\"} %d\n", parts[0], parts[1], parts[2], atomic.LoadInt64(v)))
		}
	}

	sb.WriteString("# HELP http_request_duration_seconds Total duration of HTTP requests in seconds\n")
	sb.WriteString("# TYPE http_request_duration_seconds summary\n")
	for k, sumPtr := range m.httpRequestDurationSum {
		cntPtr := m.httpRequestDurationCnt[k]
		parts := strings.Split(k, ":")
		if len(parts) == 3 {
			sb.WriteString(fmt.Sprintf("http_request_duration_seconds_sum{method=\"%s\",route=\"%s\",status=\"%s\"} %.6f\n", parts[0], parts[1], parts[2], *sumPtr))
			sb.WriteString(fmt.Sprintf("http_request_duration_seconds_count{method=\"%s\",route=\"%s\",status=\"%s\"} %d\n", parts[0], parts[1], parts[2], atomic.LoadInt64(cntPtr)))
		}
	}

	sb.WriteString("# HELP ingest_events_received_total Total event objects received by ingestion endpoint\n")
	sb.WriteString("# TYPE ingest_events_received_total counter\n")
	sb.WriteString(fmt.Sprintf("ingest_events_received_total %d\n", atomic.LoadInt64(&m.ingestEventsReceivedTotal)))

	sb.WriteString("# HELP ingest_events_accepted_total Total event objects accepted and enqueued\n")
	sb.WriteString("# TYPE ingest_events_accepted_total counter\n")
	sb.WriteString(fmt.Sprintf("ingest_events_accepted_total %d\n", atomic.LoadInt64(&m.ingestEventsAcceptedTotal)))

	sb.WriteString("# HELP ingest_requests_rejected_total Total ingestion requests rejected by reason\n")
	sb.WriteString("# TYPE ingest_requests_rejected_total counter\n")
	for reason, v := range m.ingestRequestsRejectedTotal {
		sb.WriteString(fmt.Sprintf("ingest_requests_rejected_total{reason=\"%s\"} %d\n", reason, atomic.LoadInt64(v)))
	}
	m.mu.RUnlock()

	sb.WriteString("# HELP worker_events_persisted_total Total events successfully persisted to PostgreSQL\n")
	sb.WriteString("# TYPE worker_events_persisted_total counter\n")
	sb.WriteString(fmt.Sprintf("worker_events_persisted_total %d\n", atomic.LoadInt64(&m.workerEventsPersistedTotal)))

	sb.WriteString("# HELP worker_retries_total Total retry attempts executed by consumer worker\n")
	sb.WriteString("# TYPE worker_retries_total counter\n")
	sb.WriteString(fmt.Sprintf("worker_retries_total %d\n", atomic.LoadInt64(&m.workerRetriesTotal)))

	sb.WriteString("# HELP worker_dead_letter_total Total messages routed to dead_letter_events table\n")
	sb.WriteString("# TYPE worker_dead_letter_total counter\n")
	sb.WriteString(fmt.Sprintf("worker_dead_letter_total %d\n", atomic.LoadInt64(&m.workerDeadLetterTotal)))

	sb.WriteString("# HELP analytics_cache_hits_total Total analytics query cache hits from Redis\n")
	sb.WriteString("# TYPE analytics_cache_hits_total counter\n")
	sb.WriteString(fmt.Sprintf("analytics_cache_hits_total %d\n", atomic.LoadInt64(&m.analyticsCacheHitsTotal)))

	sb.WriteString("# HELP analytics_cache_misses_total Total analytics query cache misses requiring DB queries\n")
	sb.WriteString("# TYPE analytics_cache_misses_total counter\n")
	sb.WriteString(fmt.Sprintf("analytics_cache_misses_total %d\n", atomic.LoadInt64(&m.analyticsCacheMissesTotal)))

	return sb.String()
}

// MetricsHandler returns a Fiber handler exposing Prometheus formatted metrics
func MetricsHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		return c.SendString(DefaultMetrics.FormatPrometheus())
	}
}
