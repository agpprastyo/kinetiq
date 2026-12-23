package ingestion

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/validator"
)

type stubKeyAuth struct {
	expectedKey string
	projectID   uuid.UUID
}

func (s *stubKeyAuth) ValidateKey(_ context.Context, apiKey string) (uuid.UUID, error) {
	if apiKey != s.expectedKey {
		return uuid.Nil, errors.New("invalid key")
	}
	return s.projectID, nil
}

type stubIngestService struct {
	lastProjectID uuid.UUID
	lastEvents    []EventPayload
}

func (s *stubIngestService) EnqueueEvents(_ context.Context, projectID uuid.UUID, events []EventPayload) (int, error) {
	s.lastProjectID = projectID
	s.lastEvents = append([]EventPayload(nil), events...)
	return len(events), nil
}

func newAdapterTestApp(key string, pid uuid.UUID) (*fiber.App, *stubIngestService) {
	svc := &stubIngestService{}
	h := NewHandler(
		svc,
		&stubKeyAuth{expectedKey: key, projectID: pid},
		validator.New(),
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		100,
		16384,
	)
	app := fiber.New()
	app.Post("/capture", h.IngestPostHogCapture)
	app.Post("/batch", h.IngestPostHogBatch)
	app.Post("/v1/t", h.IngestSegmentTrack)
	app.Post("/v1/i", h.IngestSegmentIdentify)
	app.Post("/v1/batch", h.IngestSegmentBatch)
	return app, svc
}

func TestPostHogCaptureAndBatchAdapters(t *testing.T) {
	pid := uuid.New()
	app, svc := newAdapterTestApp("tlk_live_ph", pid)

	// 1. /capture with api_key in body
	req := httptest.NewRequest("POST", "/capture", strings.NewReader(`{
		"api_key": "tlk_live_ph",
		"event": "checkout_started",
		"distinct_id": "usr_1",
		"uuid": "ph_evt_1",
		"timestamp": "2026-06-01T12:00:00Z",
		"properties": {"plan": "pro"}
	}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusAccepted {
		t.Fatalf("expected 202 for /capture, got %d", resp.StatusCode)
	}
	if svc.lastProjectID != pid || len(svc.lastEvents) != 1 {
		t.Fatalf("unexpected enqueue result: pid=%s len=%d", svc.lastProjectID, len(svc.lastEvents))
	}
	if svc.lastEvents[0].EventName != "checkout_started" || svc.lastEvents[0].DistinctID != "usr_1" || svc.lastEvents[0].EventID != "ph_evt_1" {
		t.Fatalf("unexpected mapped event: %+v", svc.lastEvents[0])
	}

	// 2. /batch with Bearer auth
	req2 := httptest.NewRequest("POST", "/batch", strings.NewReader(`{
		"batch": [
			{"event": "a", "distinct_id": "u1"},
			{"event": "b", "properties": {"distinct_id": "u2"}}
		]
	}`))
	req2.Header.Set("Authorization", "Bearer tlk_live_ph")
	resp2, err := app.Test(req2)
	if err != nil {
		t.Fatal(err)
	}
	if resp2.StatusCode != fiber.StatusAccepted || len(svc.lastEvents) != 2 || svc.lastEvents[1].DistinctID != "u2" {
		t.Fatalf("unexpected /batch result: status=%d events=%+v", resp2.StatusCode, svc.lastEvents)
	}
}

func TestSegmentAdaptersAndAuth(t *testing.T) {
	pid := uuid.New()
	app, svc := newAdapterTestApp("tlk_live_seg", pid)
	basic := base64.StdEncoding.EncodeToString([]byte("tlk_live_seg:"))

	// 1. /v1/t with Basic auth
	req := httptest.NewRequest("POST", "/v1/t", strings.NewReader(`{
		"messageId": "seg_1",
		"event": "Order Completed",
		"userId": "usr_9",
		"properties": {"total": 49.99},
		"timestamp": "2026-06-01T12:00:00Z"
	}`))
	req.Header.Set("Authorization", "Basic "+basic)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusAccepted || len(svc.lastEvents) != 1 || svc.lastEvents[0].EventName != "Order Completed" {
		t.Fatalf("unexpected /v1/t result: status=%d events=%+v", resp.StatusCode, svc.lastEvents)
	}

	// 2. /v1/i with writeKey
	reqI := httptest.NewRequest("POST", "/v1/i", strings.NewReader(`{
		"writeKey": "tlk_live_seg",
		"userId": "usr_9",
		"anonymousId": "anon_9",
		"traits": {"email": "a@example.com"}
	}`))
	respI, err := app.Test(reqI)
	if err != nil {
		t.Fatal(err)
	}
	if respI.StatusCode != fiber.StatusAccepted || svc.lastEvents[0].EventName != "$identify" || svc.lastEvents[0].DistinctID != "usr_9" {
		t.Fatalf("unexpected /v1/i result: status=%d events=%+v", respI.StatusCode, svc.lastEvents)
	}

	// 3. /v1/batch mixed track + identify
	reqB := httptest.NewRequest("POST", "/v1/batch", strings.NewReader(`{
		"writeKey": "tlk_live_seg",
		"batch": [
			{"type": "identify", "userId": "usr_9", "traits": {"plan": "team"}},
			{"type": "track", "event": "Page Viewed", "anonymousId": "anon_9"}
		]
	}`))
	respB, err := app.Test(reqB)
	if err != nil {
		t.Fatal(err)
	}
	if respB.StatusCode != fiber.StatusAccepted || len(svc.lastEvents) != 2 || svc.lastEvents[1].DistinctID != "anon_9" {
		t.Fatalf("unexpected /v1/batch result: status=%d events=%+v", respB.StatusCode, svc.lastEvents)
	}

	// 4. Invalid key -> 401, Invalid JSON -> 400
	badKeyReq := httptest.NewRequest("POST", "/v1/t", strings.NewReader(`{"writeKey":"wrong","event":"x"}`))
	badKeyResp, _ := app.Test(badKeyReq)
	if badKeyResp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401 for bad key, got %d", badKeyResp.StatusCode)
	}
	var errBody map[string]any
	_ = json.NewDecoder(badKeyResp.Body).Decode(&errBody)
	if errBody["success"] != false {
		t.Fatalf("expected standard error envelope, got %v", errBody)
	}

	badBodyReq := httptest.NewRequest("POST", "/capture", strings.NewReader(`{"api_key":"tlk_live_ph"}`))
	badBodyResp, _ := app.Test(badBodyReq)
	if badBodyResp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for missing event, got %d", badBodyResp.StatusCode)
	}
}
