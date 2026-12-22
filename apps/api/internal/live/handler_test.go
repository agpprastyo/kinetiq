package live

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/project"
)

type stubProjectSvc struct {
	project.Service
	proj *project.Project
	err  error
}

func (s *stubProjectSvc) Get(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*project.Project, error) {
	return s.proj, s.err
}

func setupLiveApp(projSvc project.Service, userID string) (*fiber.App, *Handler) {
	app := fiber.New()
	if userID != "" {
		app.Use(func(c *fiber.Ctx) error {
			c.Locals("userID", userID)
			return c.Next()
		})
	}
	h := NewHandler(nil, projSvc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	app.Get("/projects/:projectID/live", h.StreamLiveEvents)
	return app, h
}

func TestStreamLiveEvents_AuthAndProjectValidation(t *testing.T) {
	pid := uuid.New()

	t.Run("returns 401 when unauthenticated", func(t *testing.T) {
		app, _ := setupLiveApp(&stubProjectSvc{}, "")
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/projects/"+pid.String()+"/live", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 404 on invalid project UUID", func(t *testing.T) {
		app, _ := setupLiveApp(&stubProjectSvc{}, "user-1")
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/projects/invalid-uuid/live", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 404 when project is missing or inaccessible", func(t *testing.T) {
		app, _ := setupLiveApp(&stubProjectSvc{err: errors.New("not found")}, "user-1")
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/projects/"+pid.String()+"/live", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", resp.StatusCode)
		}
	})

	t.Run("SetShutdown stores shutdown channel", func(t *testing.T) {
		_, h := setupLiveApp(&stubProjectSvc{}, "user-1")
		ch := make(chan struct{})
		h.SetShutdown(ch)
		if h.shutdown == nil {
			t.Fatal("expected shutdown channel to be set")
		}
		close(ch)
	})
}
