package export

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/project"
)

type stubProjectService struct {
	project.Service
	proj *project.Project
}

func (s *stubProjectService) Get(_ context.Context, _ string, _ uuid.UUID) (*project.Project, error) {
	return s.proj, nil
}

func newTestExportApp(h *Handler) *fiber.App {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("userID", "user-1")
		return c.Next()
	})
	app.Put("/api/v1/projects/:projectID/storage-sync", h.PutStorageSync)
	app.Post("/api/v1/projects/:projectID/storage-sync/test", h.TestStorageSync)
	return app
}

func TestExportHandler_TestStorageSyncSanitization(t *testing.T) {
	projectID := uuid.New()
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	mockDriver := new(mockStorageDriver)
	mockDriver.On("TestConnection", context.Background(), StorageConfig{
		Provider:        "s3",
		BucketName:      "prod-bucket",
		Region:          "us-east-1",
		AccessKeyID:     "AKIA123",
		SecretAccessKey: "sec123",
	}).Return(errors.New(`failed to verify bucket access: Head "https://internal-s3.local:9000/prod-bucket": dial tcp 10.10.1.9:9000: connect: connection refused`))

	h := NewHandler(nil, &stubProjectService{proj: &project.Project{ID: projectID}}, logger)
	h.SetStorageDriver(mockDriver)
	app := newTestExportApp(h)

	payload := `{"provider":"s3","bucket_name":"prod-bucket","region":"us-east-1","access_key_id":"AKIA123","secret_access_key":"sec123"}`
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/projects/%s/storage-sync/test", projectID), strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("TestStorageSync request failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	bodyStr := string(body)
	if !strings.Contains(bodyStr, "STORAGE_CONNECTION_FAILED") {
		t.Fatalf("expected STORAGE_CONNECTION_FAILED code, got %s", bodyStr)
	}
	for _, leak := range []string{"10.10.1.9", "9000", "internal-s3.local", "connection refused"} {
		if strings.Contains(bodyStr, leak) {
			t.Fatalf("TestStorageSync leaked %q in response: %s", leak, bodyStr)
		}
	}
	if !strings.Contains(logBuf.String(), "10.10.1.9:9000") {
		t.Fatalf("expected server-side log to record connection error, got %s", logBuf.String())
	}
}

func TestExportHandler_PutStorageSyncProviderValidation(t *testing.T) {
	projectID := uuid.New()
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	h := NewHandler(nil, &stubProjectService{proj: &project.Project{ID: projectID}}, logger)
	app := newTestExportApp(h)

	// Invalid provider rejected with 400 VALIDATION_ERROR
	req := httptest.NewRequest(
		http.MethodPut,
		fmt.Sprintf("/api/v1/projects/%s/storage-sync", projectID),
		strings.NewReader(`{"provider":"dropbox","frequency":"daily","is_enabled":false}`),
	)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("PutStorageSync invalid provider request failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported provider, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "unsupported storage provider") {
		t.Fatalf("expected unsupported storage provider message, got %s", string(body))
	}

	// Valid providers pass provider validation (reaching WORKSPACE_STORAGE_NOT_CONFIGURED when enabled without workspace storage)
	for _, provider := range []string{"s3", "R2", "gcs", "minio"} {
		req = httptest.NewRequest(
			http.MethodPut,
			fmt.Sprintf("/api/v1/projects/%s/storage-sync", projectID),
			strings.NewReader(fmt.Sprintf(`{"provider":%q,"frequency":"daily","is_enabled":true}`, provider)),
		)
		req.Header.Set("Content-Type", "application/json")
		resp, err = app.Test(req)
		if err != nil {
			t.Fatalf("PutStorageSync valid provider %q failed: %v", provider, err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 WORKSPACE_STORAGE_NOT_CONFIGURED for %q, got %d", provider, resp.StatusCode)
		}
		body, _ := io.ReadAll(resp.Body)
		if !strings.Contains(string(body), "WORKSPACE_STORAGE_NOT_CONFIGURED") {
			t.Fatalf("expected provider %q to pass validation and hit WORKSPACE_STORAGE_NOT_CONFIGURED, got %s", provider, string(body))
		}
	}
}

func TestExportHandler_EndpointURLSanitization(t *testing.T) {
	projectID := uuid.New()
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	h := NewHandler(nil, &stubProjectService{proj: &project.Project{ID: projectID}}, logger)
	app := newTestExportApp(h)

	req := httptest.NewRequest(
		http.MethodPut,
		fmt.Sprintf("/api/v1/projects/%s/storage-sync", projectID),
		strings.NewReader(`{"provider":"minio","endpoint_url":"http://169.254.169.254/","is_enabled":false}`),
	)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("PutStorageSync SSRF request failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on SSRF URL, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "UNSAFE_ENDPOINT_URL") || strings.Contains(string(body), "169.254.169.254") {
		t.Fatalf("expected sanitized UNSAFE_ENDPOINT_URL response, got %s", string(body))
	}
	if !strings.Contains(logBuf.String(), "169.254.169.254") {
		t.Fatalf("expected server-side log to capture blocked SSRF URL error, got %s", logBuf.String())
	}
}
