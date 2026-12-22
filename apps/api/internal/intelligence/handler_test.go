package intelligence

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/project"
)

type stubIntelligenceService struct {
	digestReport  *WeeklyDigestReport
	digestErr     error
	dispatchCount int
	dispatchErr   error
	anomalyResult *AnomalyResult
	anomalyErr    error
}

func (s *stubIntelligenceService) GenerateProjectWeeklyDigest(ctx context.Context, projectID uuid.UUID) (*WeeklyDigestReport, error) {
	return s.digestReport, s.digestErr
}

func (s *stubIntelligenceService) DispatchWeeklyDigests(ctx context.Context) (int, error) {
	return s.dispatchCount, s.dispatchErr
}

func (s *stubIntelligenceService) CheckTrafficAnomaly(ctx context.Context, projectID uuid.UUID, eventName string) (*AnomalyResult, error) {
	return s.anomalyResult, s.anomalyErr
}

func (s *stubIntelligenceService) RunAnomalySweep(ctx context.Context) ([]AnomalyResult, error) {
	return nil, nil
}

type stubProjectSvc struct {
	project.Service
	proj *project.Project
	err  error
}

func (s *stubProjectSvc) Get(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*project.Project, error) {
	return s.proj, s.err
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func setupHandlerApp(svc Service, projSvc project.Service, userID string) *fiber.App {
	app := fiber.New()
	if userID != "" {
		app.Use(func(c *fiber.Ctx) error {
			c.Locals("userID", userID)
			return c.Next()
		})
	}
	h := NewHandler(svc, projSvc, newTestLogger())
	app.Get("/projects/:projectID/intelligence/digest", h.GetWeeklyDigest)
	app.Get("/projects/:projectID/intelligence/anomaly", h.CheckAnomaly)
	app.Post("/ops/intelligence/dispatch-digests", h.TriggerDigestDispatch)
	return app
}

func TestGetWeeklyDigest(t *testing.T) {
	pid := uuid.New()

	t.Run("returns 401 when unauthenticated", func(t *testing.T) {
		app := setupHandlerApp(&stubIntelligenceService{}, &stubProjectSvc{}, "")
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/projects/"+pid.String()+"/intelligence/digest", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 404 on invalid project UUID or missing project", func(t *testing.T) {
		app := setupHandlerApp(&stubIntelligenceService{}, &stubProjectSvc{err: errors.New("not found")}, "user-1")
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/projects/not-a-uuid/intelligence/digest", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404 for invalid uuid, got %d", resp.StatusCode)
		}

		resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/projects/"+pid.String()+"/intelligence/digest", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404 for missing project, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 200 with digest report", func(t *testing.T) {
		report := &WeeklyDigestReport{
			ProjectID:   pid,
			ProjectName: "Demo",
			PeriodStart: time.Now().AddDate(0, 0, -7),
			PeriodEnd:   time.Now(),
			TotalEvents: 42,
			UniqueUsers: 7,
		}
		app := setupHandlerApp(
			&stubIntelligenceService{digestReport: report},
			&stubProjectSvc{proj: &project.Project{ID: pid, Name: "Demo"}},
			"user-1",
		)
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/projects/"+pid.String()+"/intelligence/digest", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var body struct {
			Success bool               `json:"success"`
			Data    WeeklyDigestReport `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if !body.Success || body.Data.TotalEvents != 42 {
			t.Fatalf("unexpected response body: %+v", body)
		}
	})
}

func TestTriggerDigestDispatch(t *testing.T) {
	app := setupHandlerApp(&stubIntelligenceService{dispatchCount: 3}, &stubProjectSvc{}, "user-1")
	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/ops/intelligence/dispatch-digests", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	errApp := setupHandlerApp(&stubIntelligenceService{dispatchErr: errors.New("db down")}, &stubProjectSvc{}, "user-1")
	resp, err = errApp.Test(httptest.NewRequest(http.MethodPost, "/ops/intelligence/dispatch-digests", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
}

func TestCheckAnomaly(t *testing.T) {
	pid := uuid.New()

	t.Run("returns 400 when event_name is missing", func(t *testing.T) {
		app := setupHandlerApp(
			&stubIntelligenceService{},
			&stubProjectSvc{proj: &project.Project{ID: pid}},
			"user-1",
		)
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/projects/"+pid.String()+"/intelligence/anomaly", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 200 with anomaly result", func(t *testing.T) {
		app := setupHandlerApp(
			&stubIntelligenceService{anomalyResult: &AnomalyResult{ProjectID: pid, EventName: "signup", IsAnomaly: true}},
			&stubProjectSvc{proj: &project.Project{ID: pid}},
			"user-1",
		)
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/projects/"+pid.String()+"/intelligence/anomaly?event_name=signup", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
	})
}
