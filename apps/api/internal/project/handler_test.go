package project

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/response"
	"kinetiq/internal/validator"
)

type mockBulkService struct {
	listCursorFn       func(ctx context.Context, ownerUserID string, limit int, cursor *response.Cursor, query string) ([]Project, bool, error)
	bulkUpdateStatusFn func(ctx context.Context, ownerUserID string, projectIDs []uuid.UUID, status string) (int64, error)
	bulkDeleteFn       func(ctx context.Context, ownerUserID string, projectIDs []uuid.UUID) (int64, error)
}

func (m *mockBulkService) Create(ctx context.Context, ownerUserID, name string) (*Project, error) {
	return nil, nil
}
func (m *mockBulkService) List(ctx context.Context, ownerUserID string) ([]Project, error) {
	return nil, nil
}
func (m *mockBulkService) ListCursor(ctx context.Context, ownerUserID string, limit int, cursor *response.Cursor, query string) ([]Project, bool, error) {
	if m.listCursorFn != nil {
		return m.listCursorFn(ctx, ownerUserID, limit, cursor, query)
	}
	return nil, false, nil
}
func (m *mockBulkService) Get(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*Project, error) {
	return nil, nil
}
func (m *mockBulkService) Update(ctx context.Context, ownerUserID string, projectID uuid.UUID, input UpdateProjectInput) (*Project, error) {
	return nil, nil
}
func (m *mockBulkService) Delete(ctx context.Context, ownerUserID string, projectID uuid.UUID) error {
	return nil
}
func (m *mockBulkService) BulkUpdateStatus(ctx context.Context, ownerUserID string, projectIDs []uuid.UUID, status string) (int64, error) {
	if m.bulkUpdateStatusFn != nil {
		return m.bulkUpdateStatusFn(ctx, ownerUserID, projectIDs, status)
	}
	return int64(len(projectIDs)), nil
}
func (m *mockBulkService) BulkDelete(ctx context.Context, ownerUserID string, projectIDs []uuid.UUID) (int64, error) {
	if m.bulkDeleteFn != nil {
		return m.bulkDeleteFn(ctx, ownerUserID, projectIDs)
	}
	return int64(len(projectIDs)), nil
}
func (m *mockBulkService) PurgeEvents(ctx context.Context, ownerUserID string, projectID uuid.UUID) (int64, error) {
	return 0, nil
}
func (m *mockBulkService) RotateKey(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*Project, string, error) {
	return nil, "", nil
}
func (m *mockBulkService) ListKeys(ctx context.Context, ownerUserID string, projectID uuid.UUID) ([]APIKeyInfo, error) {
	return nil, nil
}
func (m *mockBulkService) CreateKey(ctx context.Context, ownerUserID string, projectID uuid.UUID, name, env string) (*APIKeyInfo, error) {
	return nil, nil
}
func (m *mockBulkService) RevokeKey(ctx context.Context, ownerUserID string, projectID, keyID uuid.UUID) error {
	return nil
}
func (m *mockBulkService) CanUserManageOrg(ctx context.Context, userID, orgID string) (bool, error) {
	return false, nil
}

func setupTestApp(svc Service, userID string) *fiber.App {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		if userID != "" {
			c.Locals("userID", userID)
		}
		return c.Next()
	})
	h := NewHandler(svc, validator.New(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	app.Get("/projects", h.ListProjects)
	app.Post("/projects/bulk-archive", h.BulkArchiveProjects)
	app.Post("/projects/bulk-delete", h.BulkDeleteProjects)
	return app
}

func TestBulkArchiveProjects(t *testing.T) {
	id1 := uuid.New()
	id2 := uuid.New()

	t.Run("archives multiple projects", func(t *testing.T) {
		var gotStatus string
		var gotIDs []uuid.UUID
		app := setupTestApp(&mockBulkService{
			bulkUpdateStatusFn: func(_ context.Context, _ string, projectIDs []uuid.UUID, status string) (int64, error) {
				gotIDs = projectIDs
				gotStatus = status
				return int64(len(projectIDs)), nil
			},
		}, "user-1")

		body, _ := json.Marshal(map[string]any{
			"project_ids": []string{id1.String(), id2.String()},
			"status":      "archived",
		})
		req := httptest.NewRequest("POST", "/projects/bulk-archive", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		if resp.StatusCode != 200 {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		if gotStatus != "archived" || len(gotIDs) != 2 {
			t.Fatalf("unexpected service call: status=%s ids=%v", gotStatus, gotIDs)
		}
	})

	t.Run("rejects invalid status", func(t *testing.T) {
		app := setupTestApp(&mockBulkService{}, "user-1")
		body, _ := json.Marshal(map[string]any{
			"project_ids": []string{id1.String()},
			"status":      "paused",
		})
		req := httptest.NewRequest("POST", "/projects/bulk-archive", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		if resp.StatusCode != 400 {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 403 when forbidden", func(t *testing.T) {
		app := setupTestApp(&mockBulkService{
			bulkUpdateStatusFn: func(_ context.Context, _ string, _ []uuid.UUID, _ string) (int64, error) {
				return 0, ErrForbidden
			},
		}, "user-1")
		body, _ := json.Marshal(map[string]any{
			"project_ids": []string{id1.String()},
		})
		req := httptest.NewRequest("POST", "/projects/bulk-archive", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		if resp.StatusCode != 403 {
			t.Fatalf("expected 403, got %d", resp.StatusCode)
		}
	})
}

func TestBulkDeleteProjects(t *testing.T) {
	id1 := uuid.New()

	t.Run("deletes multiple projects", func(t *testing.T) {
		app := setupTestApp(&mockBulkService{}, "user-1")
		body, _ := json.Marshal(map[string]any{
			"project_ids": []string{id1.String()},
		})
		req := httptest.NewRequest("POST", "/projects/bulk-delete", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		if resp.StatusCode != 200 {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
	})

	t.Run("rejects empty project_ids", func(t *testing.T) {
		app := setupTestApp(&mockBulkService{}, "user-1")
		body, _ := json.Marshal(map[string]any{
			"project_ids": []string{},
		})
		req := httptest.NewRequest("POST", "/projects/bulk-delete", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		if resp.StatusCode != 400 {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
	})
}

func TestListProjects_CursorPagination(t *testing.T) {
	sharedTime := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	olderTime := sharedTime.Add(-time.Hour)

	idA := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	idB := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	idC := uuid.MustParse("00000000-0000-0000-0000-000000000003")

	all := []Project{
		{ID: idC, OwnerUserID: "user-1", Name: "Gamma", CreatedAt: sharedTime},
		{ID: idB, OwnerUserID: "user-1", Name: "Beta", CreatedAt: sharedTime},
		{ID: idA, OwnerUserID: "user-1", Name: "Alpha", CreatedAt: olderTime},
	}

	svc := &mockBulkService{
		listCursorFn: func(_ context.Context, ownerUserID string, limit int, cursor *response.Cursor, query string) ([]Project, bool, error) {
			sorted := append([]Project(nil), all...)
			sort.Slice(sorted, func(i, j int) bool {
				if !sorted[i].CreatedAt.Equal(sorted[j].CreatedAt) {
					return sorted[i].CreatedAt.After(sorted[j].CreatedAt)
				}
				return sorted[i].ID.String() > sorted[j].ID.String()
			})

			var filtered []Project
			for _, p := range sorted {
				if p.OwnerUserID != ownerUserID {
					continue
				}
				if query != "" && !strings.Contains(strings.ToLower(p.Name), strings.ToLower(query)) {
					continue
				}
				if cursor != nil {
					if p.CreatedAt.After(cursor.T) {
						continue
					}
					if p.CreatedAt.Equal(cursor.T) && p.ID.String() >= cursor.ID {
						continue
					}
				}
				filtered = append(filtered, p)
			}

			hasMore := len(filtered) > limit
			if hasMore {
				filtered = filtered[:limit]
			}
			return filtered, hasMore, nil
		},
	}

	app := setupTestApp(svc, "user-1")

	// 1. First page (limit=2) -> returns idC, idB (deterministic ordering on identical timestamp) and has_more=true
	req1 := httptest.NewRequest("GET", "/projects?limit=2", nil)
	resp1, err := app.Test(req1)
	if err != nil {
		t.Fatalf("app.Test page 1: %v", err)
	}
	if resp1.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp1.StatusCode)
	}
	var body1 struct {
		Data response.CursorPage[Project] `json:"data"`
	}
	if err := json.NewDecoder(resp1.Body).Decode(&body1); err != nil {
		t.Fatalf("decode page 1: %v", err)
	}
	if len(body1.Data.Items) != 2 || body1.Data.Items[0].ID != idC || body1.Data.Items[1].ID != idB {
		t.Fatalf("unexpected page 1 items: %+v", body1.Data.Items)
	}
	if !body1.Data.Pagination.HasMore || body1.Data.Pagination.NextCursor == nil {
		t.Fatalf("expected has_more=true and non-nil next_cursor, got %+v", body1.Data.Pagination)
	}

	// 2. Next page -> returns idA and has_more=false
	req2 := httptest.NewRequest("GET", "/projects?limit=2&cursor="+*body1.Data.Pagination.NextCursor, nil)
	resp2, err := app.Test(req2)
	if err != nil {
		t.Fatalf("app.Test page 2: %v", err)
	}
	if resp2.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp2.StatusCode)
	}
	var body2 struct {
		Data response.CursorPage[Project] `json:"data"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&body2); err != nil {
		t.Fatalf("decode page 2: %v", err)
	}
	if len(body2.Data.Items) != 1 || body2.Data.Items[0].ID != idA {
		t.Fatalf("unexpected page 2 items: %+v", body2.Data.Items)
	}
	if body2.Data.Pagination.HasMore || body2.Data.Pagination.NextCursor != nil {
		t.Fatalf("expected has_more=false and nil next_cursor, got %+v", body2.Data.Pagination)
	}

	// 3. Invalid cursor -> 400
	reqBad := httptest.NewRequest("GET", "/projects?cursor=not-valid-base64!!!", nil)
	respBad, err := app.Test(reqBad)
	if err != nil {
		t.Fatalf("app.Test invalid cursor: %v", err)
	}
	if respBad.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for invalid cursor, got %d", respBad.StatusCode)
	}
}
