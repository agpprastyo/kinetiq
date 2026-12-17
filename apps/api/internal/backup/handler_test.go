package backup

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestDownloadFileHandler(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(dir, "postgres://localhost/test")
	h := NewHandler(svc)

	app := fiber.New()
	app.Get("/api/v1/admin/backup/files/:filename", h.DownloadFile)

	backupName := "kinetiq-pg-20261217-120000.sql.gz"
	payload := []byte("fake-gzip-bytes")
	if err := os.WriteFile(filepath.Join(dir, backupName), payload, 0o600); err != nil {
		t.Fatal(err)
	}

	// 1. Valid backup file downloads with attachment header and gzip content type
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/backup/files/"+backupName, nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("download request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/gzip") {
		t.Errorf("expected application/gzip Content-Type, got %q", ct)
	}
	if cd := resp.Header.Get("Content-Disposition"); !strings.Contains(cd, backupName) {
		t.Errorf("expected Content-Disposition to include %q, got %q", backupName, cd)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != string(payload) {
		t.Errorf("unexpected body %q, want %q", string(body), string(payload))
	}

	// 2. Missing .sql.gz returns 404
	reqMissing := httptest.NewRequest(http.MethodGet, "/api/v1/admin/backup/files/missing.sql.gz", nil)
	respMissing, err := app.Test(reqMissing)
	if err != nil {
		t.Fatal(err)
	}
	if respMissing.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 Not Found, got %d", respMissing.StatusCode)
	}

	// 3. Invalid extension / traversal attempt returns 400
	reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/admin/backup/files/backup-policy.json", nil)
	respBad, err := app.Test(reqBad)
	if err != nil {
		t.Fatal(err)
	}
	if respBad.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request, got %d", respBad.StatusCode)
	}
}
