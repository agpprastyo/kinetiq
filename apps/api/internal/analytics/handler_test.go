package analytics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/project"
)

type stubAnalyticsSvc struct {
	Service
	summaries []SummaryResponse
	calls     int
}

func (s *stubAnalyticsSvc) GetSummary(ctx context.Context, projectID uuid.UUID, from, to time.Time, opts QueryOptions) (*SummaryResponse, error) {
	idx := s.calls
	s.calls++
	res := s.summaries[idx]
	res.From = from.Format(time.RFC3339)
	res.To = to.Format(time.RFC3339)
	return &res, nil
}

type stubProjSvc struct {
	project.Service
	proj *project.Project
}

func (s *stubProjSvc) Get(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*project.Project, error) {
	return s.proj, nil
}

func TestCalcDeltaPct(t *testing.T) {
	if got := calcDeltaPct(0, 0); got != 0 {
		t.Fatalf("expected 0, got %v", got)
	}
	if got := calcDeltaPct(50, 0); got != 100 {
		t.Fatalf("expected 100, got %v", got)
	}
	if got := calcDeltaPct(150, 100); got != 50 {
		t.Fatalf("expected 50, got %v", got)
	}
	if got := calcDeltaPct(75, 100); got != -25 {
		t.Fatalf("expected -25, got %v", got)
	}
}

func TestGetSummary_ComparePreviousPeriod(t *testing.T) {
	pid := uuid.New()
	svc := &stubAnalyticsSvc{
		summaries: []SummaryResponse{
			{TotalEvents: 150, UniqueDistinctIds: 30},
			{TotalEvents: 100, UniqueDistinctIds: 40},
		},
	}
	h := NewHandler(svc, &stubProjSvc{proj: &project.Project{ID: pid}}, nil)
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("userID", "user-1")
		return c.Next()
	})
	app.Get("/projects/:projectID/analytics/summary", h.GetSummary)

	req := httptest.NewRequest(
		http.MethodGet,
		"/projects/"+pid.String()+"/analytics/summary?from=2026-12-20T00:00:00Z&to=2026-12-21T00:00:00Z&compare=previous_period",
		nil,
	)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var body struct {
		Success bool            `json:"success"`
		Data    SummaryResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Data.PreviousTotalEvents == nil || *body.Data.PreviousTotalEvents != 100 {
		t.Fatalf("unexpected previous_total_events: %+v", body.Data.PreviousTotalEvents)
	}
	if body.Data.EventsDeltaPct == nil || *body.Data.EventsDeltaPct != 50 {
		t.Fatalf("unexpected events_delta_pct: %+v", body.Data.EventsDeltaPct)
	}
	if body.Data.UsersDeltaPct == nil || *body.Data.UsersDeltaPct != -25 {
		t.Fatalf("unexpected users_delta_pct: %+v", body.Data.UsersDeltaPct)
	}
}
