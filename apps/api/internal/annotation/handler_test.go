package annotation_test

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

	"kinetiq/internal/annotation"
	"kinetiq/internal/auth"
)

type stubRepo struct {
	items     []annotation.Annotation
	createErr error
	listErr   error
}

func (s *stubRepo) List(_ context.Context, projectID uuid.UUID, from, to time.Time) ([]annotation.Annotation, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	out := make([]annotation.Annotation, 0)
	for _, it := range s.items {
		if it.ProjectID == projectID && !it.OccurredAt.Before(from) && it.OccurredAt.Before(to) {
			out = append(out, it)
		}
	}
	return out, nil
}

func (s *stubRepo) Create(_ context.Context, projectID uuid.UUID, label, category string, occurredAt time.Time, metadata json.RawMessage) (*annotation.Annotation, error) {
	if s.createErr != nil {
		return nil, s.createErr
	}
	it := annotation.Annotation{
		ID:         uuid.New(),
		ProjectID:  projectID,
		Label:      label,
		Category:   category,
		OccurredAt: occurredAt,
		Metadata:   metadata,
		CreatedAt:  time.Now().UTC(),
	}
	s.items = append(s.items, it)
	return &it, nil
}

func (s *stubRepo) Delete(_ context.Context, projectID, annotationID uuid.UUID) (bool, error) {
	for i, it := range s.items {
		if it.ProjectID == projectID && it.ID == annotationID {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

type stubKeyValidator struct {
	keys map[string]uuid.UUID
}

func (s *stubKeyValidator) ValidateKey(_ context.Context, rawKey string) (uuid.UUID, error) {
	if pid, ok := s.keys[rawKey]; ok {
		return pid, nil
	}
	return uuid.Nil, errors.New("invalid key")
}

type stubAuthClient struct {
	userID string
	err    error
}

func (s *stubAuthClient) ValidateSession(_ string) (*auth.IntrospectResponse, error) {
	if s.err != nil {
		return nil, s.err
	}
	res := &auth.IntrospectResponse{Authenticated: s.userID != ""}
	res.User.ID = s.userID
	return res, nil
}

func newTestApp(repo *stubRepo, ownedProject uuid.UUID, keys map[string]uuid.UUID, sessionUser string) *fiber.App {
	app := fiber.New()
	access := func(_ context.Context, userID string, projectID uuid.UUID) (string, error) {
		if userID == "user-1" && projectID == ownedProject {
			return "owner", nil
		}
		return "", errors.New("not found")
	}
	h := annotation.NewHandler(
		repo,
		access,
		&stubAuthClient{userID: sessionUser},
		&stubKeyValidator{keys: keys},
		nil,
	)

	app.Post("/api/v1/projects/:projectID/annotations", h.CreateAnnotation)
	app.Get("/api/v1/projects/:projectID/annotations", func(c *fiber.Ctx) error {
		if sessionUser != "" {
			c.Locals("userID", sessionUser)
		}
		return c.Next()
	}, h.ListAnnotations)
	app.Delete("/api/v1/projects/:projectID/annotations/:annId", func(c *fiber.Ctx) error {
		if sessionUser != "" {
			c.Locals("userID", sessionUser)
		}
		return c.Next()
	}, h.DeleteAnnotation)
	return app
}

func TestAnnotationHandler_CreateWithAPIKeyAndSession(t *testing.T) {
	projectID := uuid.New()
	otherProjectID := uuid.New()
	repo := &stubRepo{}
	keys := map[string]uuid.UUID{
		"tlk_live_abc_123": projectID,
		"tlk_live_oth_999": otherProjectID,
	}

	app := newTestApp(repo, projectID, keys, "user-1")

	t.Run("API key for matching project creates annotation", func(t *testing.T) {
		body := `{"label":"v1.4.0 deployed","category":"deploy","occurred_at":"2026-12-22T10:00:00Z","metadata":{"sha":"abc123"}}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID.String()+"/annotations", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer tlk_live_abc_123")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}
		if len(repo.items) != 1 || repo.items[0].Label != "v1.4.0 deployed" || repo.items[0].Category != "deploy" {
			t.Fatalf("unexpected created items: %+v", repo.items)
		}
	})

	t.Run("API key for different project is rejected with 403", func(t *testing.T) {
		body := `{"label":"cross-tenant attempt","category":"deploy"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID.String()+"/annotations", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer tlk_live_oth_999")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", resp.StatusCode)
		}
	})

	t.Run("Invalid API key is rejected with 401", func(t *testing.T) {
		body := `{"label":"bad key"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID.String()+"/annotations", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer tlk_live_invalid")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("Session cookie creates campaign annotation", func(t *testing.T) {
		body := `{"label":"Holiday Launch","category":"campaign","occurred_at":"2026-12-22T12:00:00Z"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID.String()+"/annotations", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", "session=valid")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}
	})

	t.Run("Invalid category or empty label returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID.String()+"/annotations", bytes.NewBufferString(`{"label":"   "}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer tlk_live_abc_123")
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for empty label, got %v %v", resp.StatusCode, err)
		}

		req2 := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID.String()+"/annotations", bytes.NewBufferString(`{"label":"ok","category":"unknown"}`))
		req2.Header.Set("Content-Type", "application/json")
		req2.Header.Set("Authorization", "Bearer tlk_live_abc_123")
		resp2, err := app.Test(req2)
		if err != nil || resp2.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for bad category, got %v %v", resp2.StatusCode, err)
		}
	})

	t.Run("List annotations filters by date range", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+projectID.String()+"/annotations?from=2026-12-22T09:00:00Z&to=2026-12-22T13:00:00Z", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var out struct {
			Success bool                    `json:"success"`
			Data    []annotation.Annotation `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !out.Success || len(out.Data) != 2 {
			t.Fatalf("expected 2 annotations, got %+v", out)
		}
	})
}

func TestAnnotationHandler_UnauthenticatedRejected(t *testing.T) {
	projectID := uuid.New()
	app := newTestApp(&stubRepo{}, projectID, nil, "")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID.String()+"/annotations", bytes.NewBufferString(`{"label":"v1"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %v %v", resp.StatusCode, err)
	}

	reqList := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+projectID.String()+"/annotations", nil)
	respList, err := app.Test(reqList)
	if err != nil || respList.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on list, got %v %v", respList.StatusCode, err)
	}
}

func TestDeleteAnnotation(t *testing.T) {
	projectID := uuid.New()
	annID := uuid.New()
	repo := &stubRepo{
		items: []annotation.Annotation{
			{
				ID:         annID,
				ProjectID:  projectID,
				Label:      "deploy v1.3.0",
				Category:   "deploy",
				OccurredAt: time.Now().UTC(),
			},
		},
	}
	app := newTestApp(repo, projectID, nil, "user-1")

	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/projects/"+projectID.String()+"/annotations/"+annID.String(), nil)
	delResp, err := app.Test(delReq)
	if err != nil {
		t.Fatalf("delete annotation request failed: %v", err)
	}
	if delResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on delete, got %d", delResp.StatusCode)
	}

	delMissing := httptest.NewRequest(http.MethodDelete, "/api/v1/projects/"+projectID.String()+"/annotations/"+annID.String(), nil)
	delMissingResp, err := app.Test(delMissing)
	if err != nil {
		t.Fatalf("delete missing annotation request failed: %v", err)
	}
	if delMissingResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 on missing annotation delete, got %d", delMissingResp.StatusCode)
	}
}
