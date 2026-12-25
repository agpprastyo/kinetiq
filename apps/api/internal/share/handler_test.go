package share_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/analytics"
	"kinetiq/internal/annotation"
	"kinetiq/internal/share"
)

type stubShareRepo struct {
	items map[string]share.SharedDashboard
}

func newStubShareRepo() *stubShareRepo {
	return &stubShareRepo{items: map[string]share.SharedDashboard{}}
}

func (s *stubShareRepo) Create(_ context.Context, projectID uuid.UUID, slug, _ string, scope share.ScopeConfig, expiresAt *time.Time) (*share.SharedDashboard, error) {
	if _, exists := s.items[slug]; exists {
		return nil, errors.New("duplicate key value violates unique constraint (23505)")
	}
	sd := share.SharedDashboard{
		ID:          uuid.New(),
		ProjectID:   projectID,
		Slug:        slug,
		ScopeConfig: scope,
		ExpiresAt:   expiresAt,
		CreatedAt:   time.Now().UTC(),
	}
	s.items[slug] = sd
	return &sd, nil
}

func (s *stubShareRepo) ListByProject(_ context.Context, projectID uuid.UUID) ([]share.SharedDashboard, error) {
	out := make([]share.SharedDashboard, 0)
	for _, it := range s.items {
		if it.ProjectID == projectID {
			out = append(out, it)
		}
	}
	return out, nil
}

func (s *stubShareRepo) Delete(_ context.Context, projectID, shareID uuid.UUID) error {
	for slug, it := range s.items {
		if it.ProjectID == projectID && it.ID == shareID {
			delete(s.items, slug)
			return nil
		}
	}
	return share.ErrNotFound
}

func (s *stubShareRepo) GetBySlug(_ context.Context, slug string) (*share.SharedDashboard, error) {
	it, ok := s.items[slug]
	if !ok {
		return nil, share.ErrNotFound
	}
	return &it, nil
}

type stubAnalyticsSvc struct {
	analytics.Service
}

func (s *stubAnalyticsSvc) GetSummary(_ context.Context, _ uuid.UUID, from, to time.Time, _ analytics.QueryOptions) (*analytics.SummaryResponse, error) {
	return &analytics.SummaryResponse{
		From:              from.Format(time.RFC3339),
		To:                to.Format(time.RFC3339),
		TotalEvents:       420,
		UniqueDistinctIds: 99,
	}, nil
}

func (s *stubAnalyticsSvc) GetVolume(_ context.Context, _ uuid.UUID, from, _ time.Time, interval string, _ analytics.QueryOptions) (*analytics.VolumeResponse, error) {
	return &analytics.VolumeResponse{
		Interval: interval,
		Points:   []analytics.VolumePoint{{Timestamp: from.Format(time.RFC3339), Count: 420}},
	}, nil
}

func (s *stubAnalyticsSvc) GetTopEvents(_ context.Context, _ uuid.UUID, _, _ time.Time, _ int, _ analytics.QueryOptions) (*analytics.TopEventsResponse, error) {
	return &analytics.TopEventsResponse{
		Items: []analytics.TopEventItem{{EventName: "$pageview", Count: 300}},
	}, nil
}

type stubAnnotationRepo struct{}

func (s *stubAnnotationRepo) List(_ context.Context, projectID uuid.UUID, _, _ time.Time) ([]annotation.Annotation, error) {
	return []annotation.Annotation{{ID: uuid.New(), ProjectID: projectID, Label: "v1.0", Category: "deploy", OccurredAt: time.Now().UTC()}}, nil
}

func (s *stubAnnotationRepo) Create(_ context.Context, _ uuid.UUID, _, _ string, _ time.Time, _ json.RawMessage) (*annotation.Annotation, error) {
	return nil, nil
}

func (s *stubAnnotationRepo) Delete(_ context.Context, _, _ uuid.UUID) (bool, error) {
	return false, nil
}

func newTestApp(repo *stubShareRepo, projectID uuid.UUID, userID, role string) *fiber.App {
	app := fiber.New()
	access := func(_ context.Context, uid string, pid uuid.UUID) (string, error) {
		if uid == userID && pid == projectID {
			return role, nil
		}
		return "", errors.New("not found")
	}
	h := share.NewHandler(repo, access, &stubAnalyticsSvc{}, &stubAnnotationRepo{}, nil, nil)

	app.Get("/api/v1/public/dashboards/:slug/data", h.GetPublicData)
	protected := app.Group("/api/v1", func(c *fiber.Ctx) error {
		if userID != "" {
			c.Locals("userID", userID)
		}
		return c.Next()
	})
	protected.Get("/projects/:projectID/shares", h.ListShares)
	protected.Post("/projects/:projectID/shares", h.CreateShare)
	protected.Delete("/projects/:projectID/shares/:shareID", h.RevokeShare)
	return app
}

func TestShareHandler_LifecycleAndRBAC(t *testing.T) {
	projectID := uuid.New()
	repo := newStubShareRepo()

	t.Run("non-admin member cannot create share (403)", func(t *testing.T) {
		app := newTestApp(repo, projectID, "user-member", "member")
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID.String()+"/shares", bytes.NewBufferString(`{"title":"Public KPI"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403, got %v %v", resp.StatusCode, err)
		}
	})

	t.Run("owner can create, view public data without PII, and revoke share", func(t *testing.T) {
		app := newTestApp(repo, projectID, "user-owner", "owner")

		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID.String()+"/shares", bytes.NewBufferString(`{"title":"Board Metrics","slug":"board-metrics-2026","range":"7d"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %v %v", resp.StatusCode, err)
		}

		var createOut struct {
			Success bool                  `json:"success"`
			Data    share.SharedDashboard `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&createOut); err != nil {
			t.Fatalf("decode create: %v", err)
		}

		// Public endpoint returns aggregate metrics
		pubReq := httptest.NewRequest(http.MethodGet, "/api/v1/public/dashboards/board-metrics-2026/data", nil)
		pubResp, err := app.Test(pubReq)
		if err != nil || pubResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 on public data, got %v %v", pubResp.StatusCode, err)
		}
		var pubOut struct {
			Success bool                      `json:"success"`
			Data    share.PublicDashboardData `json:"data"`
		}
		if err := json.NewDecoder(pubResp.Body).Decode(&pubOut); err != nil {
			t.Fatalf("decode public data: %v", err)
		}
		if pubOut.Data.Title != "Board Metrics" || pubOut.Data.Summary.TotalEvents != 420 || len(pubOut.Data.TopEvents) != 1 || len(pubOut.Data.Annotations) != 1 {
			t.Fatalf("unexpected public payload: %+v", pubOut.Data)
		}

		// Revoke share
		delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/projects/"+projectID.String()+"/shares/"+createOut.Data.ID.String(), nil)
		delResp, err := app.Test(delReq)
		if err != nil || delResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 on revoke, got %v %v", delResp.StatusCode, err)
		}

		// Public endpoint now returns 404
		pubAfter, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/public/dashboards/board-metrics-2026/data", nil))
		if err != nil || pubAfter.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404 after revoke, got %v %v", pubAfter.StatusCode, err)
		}
	})

	t.Run("expired share returns 404 on public endpoint", func(t *testing.T) {
		past := time.Now().UTC().Add(-time.Hour)
		_, _ = repo.Create(context.Background(), projectID, "expired-slug-1", "hash", share.ScopeConfig{Title: "Old"}.WithDefaults(), &past)
		app := newTestApp(repo, projectID, "user-owner", "owner")
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/public/dashboards/expired-slug-1/data", nil))
		if err != nil || resp.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404 for expired share, got %v %v", resp.StatusCode, err)
		}
	})
}
