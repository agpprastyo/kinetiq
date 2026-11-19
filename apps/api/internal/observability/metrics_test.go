package observability

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

func TestMetricsRegistry_FormatPrometheus_CoreAndDay2OpsMetrics(t *testing.T) {
	reg := NewMetricsRegistry()

	reg.RecordHTTPRequest("POST", "/api/v1/ingest", 202, 25*time.Millisecond)
	reg.IngestEventsReceived(50)
	reg.IngestEventsAccepted(48)
	reg.IngestRequestRejected("rate_limited")
	reg.WorkerEventPersisted(48)
	reg.WorkerRetry(2)
	reg.WorkerDeadLetter(1)
	reg.CacheHit()
	reg.CacheMiss()

	// Fase 31 Day-2 Ops metrics
	reg.SetWorkerQueueLag(12500)
	reg.SetDBPoolStats(18, 7, 25)
	reg.SetDegradedMode("ingest_buffering", true)
	reg.SetDegradedMode("read_only_dashboard", false)

	out := reg.FormatPrometheus()

	expectedSnippets := []string{
		`http_requests_total{method="POST",route="/api/v1/ingest",status="202"} 1`,
		`http_request_duration_seconds_count{method="POST",route="/api/v1/ingest",status="202"} 1`,
		`ingest_events_received_total 50`,
		`ingest_events_accepted_total 48`,
		`ingest_requests_rejected_total{reason="rate_limited"} 1`,
		`worker_events_persisted_total 48`,
		`worker_retries_total 2`,
		`worker_dead_letter_total 1`,
		`analytics_cache_hits_total 1`,
		`analytics_cache_misses_total 1`,
		`# TYPE worker_queue_lag gauge`,
		`worker_queue_lag 12500`,
		`# TYPE db_pool_acquired_conns gauge`,
		`db_pool_acquired_conns 18`,
		`# TYPE db_pool_idle_conns gauge`,
		`db_pool_idle_conns 7`,
		`# TYPE db_pool_max_conns gauge`,
		`db_pool_max_conns 25`,
		`# TYPE kinetiq_degraded_mode gauge`,
		`kinetiq_degraded_mode{mode="ingest_buffering"} 1`,
		`kinetiq_degraded_mode{mode="read_only_dashboard"} 0`,
	}

	for _, snippet := range expectedSnippets {
		if !strings.Contains(out, snippet) {
			t.Errorf("expected Prometheus output to contain %q, got:\n%s", snippet, out)
		}
	}

	if !reg.IsDegraded() {
		t.Error("expected IsDegraded() to return true when ingest_buffering is active")
	}

	reg.SetDegradedMode("ingest_buffering", false)
	if reg.IsDegraded() {
		t.Error("expected IsDegraded() to return false after clearing all degraded modes")
	}
}

func TestMetricsHandler_AuthTokenEnforcement(t *testing.T) {
	app := fiber.New()
	app.Get("/metrics", MetricsHandler("secret-scrape-token"))

	reqNoAuth := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	respNoAuth, err := app.Test(reqNoAuth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if respNoAuth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth token, got %d", respNoAuth.StatusCode)
	}

	reqAuth := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	reqAuth.Header.Set("Authorization", "Bearer secret-scrape-token")
	respAuth, err := app.Test(reqAuth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if respAuth.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 with valid auth token, got %d", respAuth.StatusCode)
	}
	body, _ := io.ReadAll(respAuth.Body)
	if !strings.Contains(string(body), "worker_queue_lag") {
		t.Errorf("expected /metrics body to include worker_queue_lag, got: %s", string(body))
	}
}
