package backup

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestStorageConfig_GetAndSave(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(dir, "")

	// Default unconfigured state
	cfg, err := svc.GetStorageConfig()
	if err != nil {
		t.Fatalf("GetStorageConfig failed: %v", err)
	}
	if cfg.Configured {
		t.Fatalf("expected configured=false by default")
	}
	if cfg.Provider != "s3" || cfg.Region != "us-east-1" || cfg.PrefixPath != "kinetiq" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}

	// Save valid S3 config
	saved, err := svc.SaveStorageConfig(StorageConfig{
		Provider:        "S3",
		BucketName:      "kinetiq-backups",
		Region:          "ap-southeast-1",
		AccessKeyID:     "AKIA123456",
		SecretAccessKey: "super-secret-key",
		PrefixPath:      "prod",
	})
	if err != nil {
		t.Fatalf("SaveStorageConfig failed: %v", err)
	}
	if !saved.Configured {
		t.Fatalf("expected configured=true after save")
	}
	if saved.Provider != "s3" {
		t.Fatalf("expected normalized provider 's3', got %q", saved.Provider)
	}
	if saved.SecretAccessKey != "********" {
		t.Fatalf("expected masked secret, got %q", saved.SecretAccessKey)
	}

	// Raw config retains real secret
	raw, err := svc.GetRawStorageConfig()
	if err != nil {
		t.Fatalf("GetRawStorageConfig failed: %v", err)
	}
	if raw.SecretAccessKey != "super-secret-key" {
		t.Fatalf("expected raw secret to persist, got %q", raw.SecretAccessKey)
	}

	// Update with masked secret preserves existing secret
	updated, err := svc.SaveStorageConfig(StorageConfig{
		Provider:        "gcs",
		BucketName:      "kinetiq-gcs-bucket",
		Region:          "asia-southeast2",
		AccessKeyID:     "GOOG123",
		SecretAccessKey: "********",
		PrefixPath:      "prod-v2",
	})
	if err != nil {
		t.Fatalf("SaveStorageConfig update failed: %v", err)
	}
	if updated.SecretAccessKey != "********" {
		t.Fatalf("expected masked secret on update, got %q", updated.SecretAccessKey)
	}
	raw, err = svc.GetRawStorageConfig()
	if err != nil {
		t.Fatalf("GetRawStorageConfig after update failed: %v", err)
	}
	if raw.SecretAccessKey != "super-secret-key" || raw.BucketName != "kinetiq-gcs-bucket" {
		t.Fatalf("unexpected raw config after update: %+v", raw)
	}
}

func TestStorageConfig_Validation(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(dir, "")

	cases := []struct {
		name string
		cfg  StorageConfig
	}{
		{
			name: "missing bucket and access key",
			cfg:  StorageConfig{Provider: "s3", SecretAccessKey: "sec"},
		},
		{
			name: "missing secret on initial save",
			cfg:  StorageConfig{Provider: "s3", BucketName: "b", AccessKeyID: "a"},
		},
		{
			name: "invalid provider",
			cfg:  StorageConfig{Provider: "dropbox", BucketName: "b", AccessKeyID: "a", SecretAccessKey: "s"},
		},
		{
			name: "r2 requires endpoint_url",
			cfg:  StorageConfig{Provider: "r2", BucketName: "b", AccessKeyID: "a", SecretAccessKey: "s"},
		},
		{
			name: "minio requires endpoint_url",
			cfg:  StorageConfig{Provider: "minio", BucketName: "b", AccessKeyID: "a", SecretAccessKey: "s"},
		},
		{
			name: "ssrf metadata endpoint rejected",
			cfg: StorageConfig{
				Provider:        "minio",
				BucketName:      "b",
				EndpointURL:     "http://169.254.169.254/latest/meta-data",
				AccessKeyID:     "a",
				SecretAccessKey: "s",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.SaveStorageConfig(tc.cfg); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestStorageHandler_Endpoints(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(dir, "")
	h := NewHandler(svc)

	var testedCfg StorageConfig
	var testErr error
	h.SetStorageTester(func(ctx context.Context, cfg StorageConfig) error {
		testedCfg = cfg
		return testErr
	})

	app := fiber.New()
	app.Get("/api/v1/admin/storage", h.GetStorageConfig)
	app.Put("/api/v1/admin/storage", h.UpdateStorageConfig)
	app.Post("/api/v1/admin/storage/test", h.TestStorageConfig)

	// 1. Initial GET returns unconfigured
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/storage", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var got StorageConfig
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode GET: %v", err)
	}
	if got.Configured {
		t.Fatalf("expected configured=false initially")
	}

	// 2. PUT saves config and masks secret
	putBody := `{"provider":"s3","bucket_name":"ws-bucket","region":"us-east-1","access_key_id":"AKIA_WS","secret_access_key":"ws-secret","prefix_path":"kinetiq"}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/storage", strings.NewReader(putBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("PUT failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on PUT, got %d", resp.StatusCode)
	}
	rawBody, _ := io.ReadAll(resp.Body)
	if strings.Contains(string(rawBody), "ws-secret") {
		t.Fatalf("secret leaked in PUT response: %s", string(rawBody))
	}

	// 3. POST /test with masked secret resolves saved secret
	testBody := `{"provider":"s3","bucket_name":"ws-bucket","region":"us-east-1","access_key_id":"AKIA_WS","secret_access_key":"********"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/test", strings.NewReader(testBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("POST /test failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on POST /test, got %d", resp.StatusCode)
	}
	if testedCfg.SecretAccessKey != "ws-secret" {
		t.Fatalf("expected tester to receive saved secret, got %q", testedCfg.SecretAccessKey)
	}

	// 4. POST /test with empty body tests saved config
	testedCfg = StorageConfig{}
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/test", nil)
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("POST /test empty failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on empty POST /test when saved, got %d", resp.StatusCode)
	}
	if testedCfg.BucketName != "ws-bucket" || testedCfg.SecretAccessKey != "ws-secret" {
		t.Fatalf("expected saved config on empty test, got %+v", testedCfg)
	}

	// 5. POST /test malformed JSON returns 400
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/test", strings.NewReader(`{invalid`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("POST /test malformed failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on malformed JSON, got %d", resp.StatusCode)
	}

	// 6. POST /test SSRF rejected
	ssrfBody := `{"provider":"minio","bucket_name":"b","endpoint_url":"http://127.0.0.1:9000","access_key_id":"a","secret_access_key":"s"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/test", strings.NewReader(ssrfBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("POST /test SSRF failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on SSRF endpoint, got %d", resp.StatusCode)
	}

	// 7. POST /test propagates tester error as sanitized 400 without leaking raw error
	testErr = errors.New("403 Forbidden")
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/test", nil)
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("POST /test failure case failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 when tester fails, got %d", resp.StatusCode)
	}
	errBody, _ := io.ReadAll(resp.Body)
	if strings.Contains(string(errBody), "403 Forbidden") {
		t.Fatalf("expected raw tester error to be sanitized, got %s", string(errBody))
	}
}

func TestStorageHandler_ErrorSanitizationAndLogging(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(dir, "postgres://user:secret@10.20.30.40:5432/kinetiq")
	svc.minFreeBytes = 0
	svc.dumpFn = func(ctx context.Context, databaseURL string, w io.Writer) error {
		return errors.New(`pg_dump failed: connection to server at "10.20.30.40", port 5432 failed`)
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	h := NewHandler(svc)
	h.SetLogger(logger)
	h.SetStorageTester(func(ctx context.Context, cfg StorageConfig) error {
		return errors.New(`Head "https://internal-minio.corp:9000/bucket": dial tcp 10.0.12.5:9000: connect: connection refused`)
	})

	app := fiber.New()
	app.Post("/api/v1/admin/backup/run", h.RunNow)
	app.Put("/api/v1/admin/storage", h.UpdateStorageConfig)
	app.Post("/api/v1/admin/storage/test", h.TestStorageConfig)

	// 1. RunNow sanitizes pg_dump/host/port details
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/backup/run", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("RunNow failed: %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 from RunNow, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	for _, secret := range []string{"pg_dump", "10.20.30.40", "5432"} {
		if strings.Contains(string(body), secret) {
			t.Fatalf("RunNow leaked %q in response: %s", secret, string(body))
		}
	}
	if !strings.Contains(logBuf.String(), "10.20.30.40") {
		t.Fatalf("expected server-side log to capture pg_dump error, got %s", logBuf.String())
	}

	// 2. TestStorageConfig sanitizes transport/host/port error
	logBuf.Reset()
	testBody := `{"provider":"s3","bucket_name":"ws-bucket","region":"us-east-1","access_key_id":"AKIA","secret_access_key":"sec"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/test", strings.NewReader(testBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("TestStorageConfig failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 from TestStorageConfig, got %d", resp.StatusCode)
	}
	body, _ = io.ReadAll(resp.Body)
	for _, secret := range []string{"10.0.12.5", "9000", "internal-minio.corp", "connection refused"} {
		if strings.Contains(string(body), secret) {
			t.Fatalf("TestStorageConfig leaked %q in response: %s", secret, string(body))
		}
	}
	if !strings.Contains(logBuf.String(), "10.0.12.5:9000") {
		t.Fatalf("expected server-side log to capture transport error, got %s", logBuf.String())
	}

	// 3. UpdateStorageConfig preserves user-safe validation messages and sanitizes SSRF/DNS details
	logBuf.Reset()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/storage", strings.NewReader(`{"provider":"s3","bucket_name":"","access_key_id":""}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("UpdateStorageConfig validation failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on missing required fields, got %d", resp.StatusCode)
	}
	body, _ = io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "bucket_name and access_key_id are required") {
		t.Fatalf("expected user-safe validation message, got %s", string(body))
	}

	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/storage", strings.NewReader(`{"provider":"minio","bucket_name":"b","endpoint_url":"http://169.254.169.254/","access_key_id":"a","secret_access_key":"s"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("UpdateStorageConfig SSRF failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on SSRF endpoint, got %d", resp.StatusCode)
	}
	body, _ = io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "endpoint_url is invalid or targets a restricted network address") {
		t.Fatalf("expected safe SSRF message, got %s", string(body))
	}
	if !strings.Contains(logBuf.String(), "169.254.169.254") {
		t.Fatalf("expected server-side log to record blocked IP, got %s", logBuf.String())
	}

	// 4. UpdateStorageConfig sanitizes OS filesystem errors
	logBuf.Reset()
	fileAsDir := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(fileAsDir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	badSvc := NewService(fileAsDir, "")
	badHandler := NewHandler(badSvc)
	badHandler.SetLogger(logger)
	badApp := fiber.New()
	badApp.Put("/api/v1/admin/storage", badHandler.UpdateStorageConfig)
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/storage", strings.NewReader(`{"provider":"s3","bucket_name":"b","access_key_id":"a","secret_access_key":"s"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = badApp.Test(req)
	if err != nil {
		t.Fatalf("UpdateStorageConfig OS error test failed: %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on OS write error, got %d", resp.StatusCode)
	}
	body, _ = io.ReadAll(resp.Body)
	if strings.Contains(string(body), fileAsDir) || strings.Contains(string(body), "not a directory") {
		t.Fatalf("UpdateStorageConfig leaked OS error in response: %s", string(body))
	}
	if !strings.Contains(logBuf.String(), "create backup dir") {
		t.Fatalf("expected server-side log to record OS error, got %s", logBuf.String())
	}
}

func TestResolveRemoteKey_PrefixBoundary(t *testing.T) {
	cases := []struct {
		prefix string
		key    string
		want   string
	}{
		{prefix: "app", key: "app2/backups/postgres/b.sql.gz", want: "app/app2/backups/postgres/b.sql.gz"},
		{prefix: "app", key: "app/backups/postgres/b.sql.gz", want: "app/backups/postgres/b.sql.gz"},
		{prefix: "app", key: "app", want: "app"},
		{prefix: "/app/", key: "/backups/postgres/b.sql.gz", want: "app/backups/postgres/b.sql.gz"},
		{prefix: "/", key: "/backups/postgres/b.sql.gz", want: "backups/postgres/b.sql.gz"},
	}

	for _, tc := range cases {
		if got := resolveRemoteKey(tc.prefix, tc.key); got != tc.want {
			t.Errorf("resolveRemoteKey(%q, %q) = %q, want %q", tc.prefix, tc.key, got, tc.want)
		}
	}
}

func TestRunBackup_UploadsToWorkspaceStorage(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(dir, "postgres://localhost/test")
	svc.minFreeBytes = 0
	svc.dumpFn = func(ctx context.Context, databaseURL string, w io.Writer) error {
		_, err := io.WriteString(w, "-- backup SQL\nSELECT 42;\n")
		return err
	}

	if _, err := svc.SaveStorageConfig(StorageConfig{
		Provider:        "s3",
		BucketName:      "ws-backups",
		Region:          "us-east-1",
		AccessKeyID:     "AKIA_TEST",
		SecretAccessKey: "secret-test",
		PrefixPath:      "prod-kinetiq",
	}); err != nil {
		t.Fatalf("SaveStorageConfig failed: %v", err)
	}

	var uploadedKey string
	var uploadedBytes []byte
	var uploadedCfg StorageConfig
	svc.SetStorageUploader(func(ctx context.Context, cfg StorageConfig, key string, data io.Reader) error {
		uploadedCfg = cfg
		uploadedKey = key
		var err error
		uploadedBytes, err = io.ReadAll(data)
		return err
	})

	bf, err := svc.RunBackup(context.Background())
	if err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	expectedKey := "backups/postgres/" + bf.Name
	if uploadedKey != expectedKey {
		t.Fatalf("expected upload key %q, got %q", expectedKey, uploadedKey)
	}
	if uploadedCfg.BucketName != "ws-backups" || uploadedCfg.SecretAccessKey != "secret-test" {
		t.Fatalf("unexpected uploader config: %+v", uploadedCfg)
	}
	if bf.RemoteKey != "prod-kinetiq/"+expectedKey {
		t.Fatalf("expected RemoteKey %q, got %q", "prod-kinetiq/"+expectedKey, bf.RemoteKey)
	}

	gr, err := gzip.NewReader(bytes.NewReader(uploadedBytes))
	if err != nil {
		t.Fatalf("uploaded bytes are not valid gzip: %v", err)
	}
	defer gr.Close()
	sqlBytes, err := io.ReadAll(gr)
	if err != nil {
		t.Fatalf("read uploaded gzip: %v", err)
	}
	if !strings.Contains(string(sqlBytes), "SELECT 42;") {
		t.Fatalf("unexpected uploaded SQL content: %s", string(sqlBytes))
	}
}

func TestRunBackup_UploadFailureRecordsFailed(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(dir, "postgres://localhost/test")
	svc.minFreeBytes = 0
	svc.dumpFn = func(ctx context.Context, databaseURL string, w io.Writer) error {
		_, err := io.WriteString(w, "SELECT 1;\n")
		return err
	}

	if _, err := svc.SaveStorageConfig(StorageConfig{
		Provider:        "s3",
		BucketName:      "ws-backups",
		AccessKeyID:     "AKIA_TEST",
		SecretAccessKey: "secret-test",
	}); err != nil {
		t.Fatalf("SaveStorageConfig failed: %v", err)
	}

	svc.SetStorageUploader(func(ctx context.Context, cfg StorageConfig, key string, data io.Reader) error {
		return errors.New("s3 upload timeout")
	})

	if _, err := svc.RunBackup(context.Background()); err == nil {
		t.Fatalf("expected RunBackup to fail when upload fails")
	}

	pol, err := svc.GetPolicy()
	if err != nil {
		t.Fatalf("GetPolicy failed: %v", err)
	}
	if pol.LastStatus != "failed" || !strings.Contains(pol.LastError, "s3 upload timeout") {
		t.Fatalf("expected failed policy status with upload error, got %+v", pol)
	}

	// Local backup archive should still be preserved on disk
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	foundSQLGz := false
	for _, f := range files {
		if filepath.Ext(f.Name()) == ".gz" {
			foundSQLGz = true
		}
	}
	if !foundSQLGz {
		t.Fatalf("expected local .sql.gz file to remain on disk when remote upload fails")
	}
}
