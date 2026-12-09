package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "kinetiq/db/sqlc"
	"kinetiq/internal/app"
	"kinetiq/internal/export"
)

func TestCSVExportStream(t *testing.T) {
	os.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	os.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	ctx := context.Background()
	container, err := app.NewContainer(ctx)
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}
	server := app.SetupWithContainer(withFakeAuth(container))
	queries := db.New(container.DBPool)

	projectID := uuid.New()
	_, err = queries.CreateProject(ctx, db.CreateProjectParams{
		ID:          pgtype.UUID{Bytes: projectID, Valid: true},
		OwnerUserID: "user-1-id",
		Name:        "Export Project " + projectID.String()[:8],
		Status:      "active",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	now := time.Now().UTC()
	_ = queries.InsertEvent(ctx, db.InsertEventParams{
		ProjectID:  pgtype.UUID{Bytes: projectID, Valid: true},
		EventID:    uuid.New().String(),
		EventName:  "purchase_completed",
		OccurredAt: pgtype.Timestamptz{Time: now, Valid: true},
		ReceivedAt: pgtype.Timestamptz{Time: now, Valid: true},
		DistinctID: pgtype.Text{String: "cust_42", Valid: true},
		Properties: []byte(`{"amount":99.5}`),
	})

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/export?format=csv", projectID.String()), nil)
	req.Header.Set("Cookie", "user1_session_cookie")

	resp, err := server.Test(req)
	if err != nil {
		t.Fatalf("failed to execute request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "text/csv") {
		t.Errorf("expected Content-Type text/csv, got %s", contentType)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read body: %v", err)
	}
	content := string(bodyBytes)
	if !strings.Contains(content, "event_id,event_name,timestamp,distinct_id,properties") {
		t.Errorf("expected header row, got %s", content)
	}
	if !strings.Contains(content, "purchase_completed") {
		t.Errorf("expected body to contain purchase_completed, got %s", content)
	}
	if !strings.Contains(content, "cust_42") {
		t.Errorf("expected body to contain cust_42, got %s", content)
	}

	// Test date filtering: matching range includes event
	fromValid := now.Add(-10 * time.Minute).Format(time.RFC3339)
	toValid := now.Add(10 * time.Minute).Format(time.RFC3339)
	reqFiltered := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/export?format=csv&from=%s&to=%s", projectID.String(), fromValid, toValid), nil)
	reqFiltered.Header.Set("Cookie", "user1_session_cookie")
	respFiltered, err := server.Test(reqFiltered)
	if err != nil || respFiltered.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on filtered export, got %d", respFiltered.StatusCode)
	}
	bodyFiltered, _ := io.ReadAll(respFiltered.Body)
	if !strings.Contains(string(bodyFiltered), "purchase_completed") {
		t.Errorf("expected filtered export to contain purchase_completed")
	}

	// Test date filtering: past range excludes event
	fromPast := now.Add(-2 * time.Hour).Format(time.RFC3339)
	toPast := now.Add(-1 * time.Hour).Format(time.RFC3339)
	reqPast := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/export?format=csv&from=%s&to=%s", projectID.String(), fromPast, toPast), nil)
	reqPast.Header.Set("Cookie", "user1_session_cookie")
	respPast, err := server.Test(reqPast)
	if err != nil || respPast.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on past filtered export, got %d", respPast.StatusCode)
	}
	bodyPast, _ := io.ReadAll(respPast.Body)
	if strings.Contains(string(bodyPast), "purchase_completed") {
		t.Errorf("expected past filtered export to exclude purchase_completed, got %s", string(bodyPast))
	}

	// Test GET /storage-sync initially empty
	reqGetSync := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/storage-sync", projectID.String()), nil)
	reqGetSync.Header.Set("Cookie", "user1_session_cookie")
	respGetSync, err := server.Test(reqGetSync)
	if err != nil || respGetSync.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on get storage-sync, got %d", respGetSync.StatusCode)
	}

	// Test PUT /storage-sync
	syncPayload := `{"provider":"s3","bucket_name":"my-test-lake","region":"us-east-1","access_key_id":"AKIA123","secret_access_key":"supersecret","prefix_path":"events","frequency":"hourly","is_enabled":true}`
	reqPutSync := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/projects/%s/storage-sync", projectID.String()), strings.NewReader(syncPayload))
	reqPutSync.Header.Set("Cookie", "user1_session_cookie")
	reqPutSync.Header.Set("Content-Type", "application/json")
	respPutSync, err := server.Test(reqPutSync)
	if err != nil || respPutSync.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on put storage-sync, got %d", respPutSync.StatusCode)
	}

	bodyPut, _ := io.ReadAll(respPutSync.Body)
	if strings.Contains(string(bodyPut), "supersecret") {
		t.Errorf("CRITICAL SECURITY: secret_access_key was not masked in response!")
	}
	if !strings.Contains(string(bodyPut), "********") {
		t.Errorf("expected masked secret in response, got %s", string(bodyPut))
	}

	// SSRF: custom endpoint_url pointing at metadata/internal hosts is rejected on save and test
	for _, path := range []string{"/storage-sync", "/storage-sync/test"} {
		method := http.MethodPut
		if strings.HasSuffix(path, "/test") {
			method = http.MethodPost
		}
		ssrfPayload := `{"provider":"minio","bucket_name":"b","endpoint_url":"http://169.254.169.254/","access_key_id":"a","secret_access_key":"s"}`
		reqSSRF := httptest.NewRequest(method, fmt.Sprintf("/api/v1/projects/%s%s", projectID.String(), path), strings.NewReader(ssrfPayload))
		reqSSRF.Header.Set("Cookie", "user1_session_cookie")
		reqSSRF.Header.Set("Content-Type", "application/json")
		respSSRF, err := server.Test(reqSSRF)
		if err != nil {
			t.Fatalf("ssrf request failed: %v", err)
		}
		if respSSRF.StatusCode != http.StatusBadRequest {
			t.Errorf("%s %s: expected 400 for metadata endpoint_url, got %d", method, path, respSSRF.StatusCode)
		}
	}

	// Test POST /storage-sync/test with invalid missing credentials
	reqTestSync := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/projects/%s/storage-sync/test", projectID.String()), strings.NewReader(`{"provider":"s3","bucket_name":""}`))
	reqTestSync.Header.Set("Cookie", "user1_session_cookie")
	reqTestSync.Header.Set("Content-Type", "application/json")
	respTestSync, err := server.Test(reqTestSync)
	if err != nil {
		t.Fatalf("failed to execute test sync request: %v", err)
	}
	if respTestSync.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request on empty test config, got %d", respTestSync.StatusCode)
	}

	// Test SyncWorker.ExecuteProjectSync seam
	worker := export.NewSyncWorker(container.DBPool, nil, nil)
	syncCfg := export.ProjectStorageSync{
		ID:              uuid.New(),
		ProjectID:       projectID,
		Provider:        "s3",
		BucketName:      "my-test-lake",
		AccessKeyID:     "AKIA123",
		SecretAccessKey: "supersecret",
		PrefixPath:      "events",
		Frequency:       "daily",
		IsEnabled:       true,
	}
	_ = worker.ExecuteProjectSync(ctx, syncCfg, time.Now())
}

type stubStorageDriver struct {
	uploadedCfg export.StorageConfig
	uploadedKey string
	uploadedLen int
}

func (s *stubStorageDriver) TestConnection(ctx context.Context, cfg export.StorageConfig) error {
	return nil
}

func (s *stubStorageDriver) UploadGzip(ctx context.Context, cfg export.StorageConfig, key string, data io.Reader) error {
	b, err := io.ReadAll(data)
	if err != nil {
		return err
	}
	s.uploadedCfg = cfg
	s.uploadedKey = key
	s.uploadedLen = len(b)
	return nil
}

func TestWorkspaceStorageAndProjectSync(t *testing.T) {
	t.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	t.Setenv("AUTH_BASE_URL", "http://localhost:3001")
	t.Setenv("KINETIQ_BACKUP_DIR", t.TempDir())

	ctx := context.Background()
	container, err := app.NewContainer(ctx)
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}
	server := app.SetupWithContainer(withFakeAuth(container))
	queries := db.New(container.DBPool)

	projectID := uuid.New()
	_, err = queries.CreateProject(ctx, db.CreateProjectParams{
		ID:          pgtype.UUID{Bytes: projectID, Valid: true},
		OwnerUserID: "user-1-id",
		Name:        "Workspace Storage Sync " + projectID.String()[:8],
		Status:      "active",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	now := time.Now().UTC()
	_ = queries.InsertEvent(ctx, db.InsertEventParams{
		ProjectID:  pgtype.UUID{Bytes: projectID, Valid: true},
		EventID:    uuid.New().String(),
		EventName:  "signup",
		OccurredAt: pgtype.Timestamptz{Time: now.Add(-5 * time.Minute), Valid: true},
		ReceivedAt: pgtype.Timestamptz{Time: now, Valid: true},
		DistinctID: pgtype.Text{String: "u_1", Valid: true},
		Properties: []byte(`{"plan":"ce"}`),
	})

	// 1. Non-staff cannot access /api/v1/admin/storage
	reqForbidden := httptest.NewRequest(http.MethodGet, "/api/v1/admin/storage", nil)
	reqForbidden.Header.Set("Cookie", "user1_session_cookie")
	respForbidden, err := server.Test(reqForbidden)
	if err != nil {
		t.Fatalf("forbidden storage request failed: %v", err)
	}
	if respForbidden.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-staff on /admin/storage, got %d", respForbidden.StatusCode)
	}

	// 2. Enabling project export fails when workspace storage is not configured
	reqEnableEarly := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/projects/%s/storage-sync", projectID.String()), strings.NewReader(`{"frequency":"hourly","is_enabled":true}`))
	reqEnableEarly.Header.Set("Cookie", "user1_session_cookie")
	reqEnableEarly.Header.Set("Content-Type", "application/json")
	respEnableEarly, err := server.Test(reqEnableEarly)
	if err != nil {
		t.Fatalf("early enable request failed: %v", err)
	}
	if respEnableEarly.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 when enabling export without workspace storage, got %d", respEnableEarly.StatusCode)
	}

	// 3. Saving disabled frequency-only config succeeds and reports workspace_storage_configured=false
	reqDisabled := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/projects/%s/storage-sync", projectID.String()), strings.NewReader(`{"frequency":"daily","is_enabled":false}`))
	reqDisabled.Header.Set("Cookie", "user1_session_cookie")
	reqDisabled.Header.Set("Content-Type", "application/json")
	respDisabled, err := server.Test(reqDisabled)
	if err != nil || respDisabled.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 saving disabled sync config, got err=%v status=%d", err, respDisabled.StatusCode)
	}
	var disabledEnv struct {
		Data struct {
			IsEnabled                  bool `json:"is_enabled"`
			WorkspaceStorageConfigured bool `json:"workspace_storage_configured"`
		} `json:"data"`
	}
	if err := json.NewDecoder(respDisabled.Body).Decode(&disabledEnv); err != nil {
		t.Fatalf("decode disabled sync response: %v", err)
	}
	if disabledEnv.Data.IsEnabled || disabledEnv.Data.WorkspaceStorageConfigured {
		t.Fatalf("unexpected disabled sync payload: %+v", disabledEnv.Data)
	}

	// 4. Ops staff configures workspace object storage via PUT /api/v1/admin/storage
	wsPayload := `{"provider":"s3","bucket_name":"ws-shared-bucket","region":"us-east-1","access_key_id":"AKIA_SHARED","secret_access_key":"ws-shared-secret","prefix_path":"kinetiq"}`
	reqPutWS := httptest.NewRequest(http.MethodPut, "/api/v1/admin/storage", strings.NewReader(wsPayload))
	reqPutWS.Header.Set("Cookie", "ops_session_cookie")
	reqPutWS.Header.Set("Content-Type", "application/json")
	respPutWS, err := server.Test(reqPutWS)
	if err != nil || respPutWS.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on PUT /admin/storage, got err=%v status=%d", err, respPutWS.StatusCode)
	}
	wsBody, _ := io.ReadAll(respPutWS.Body)
	if strings.Contains(string(wsBody), "ws-shared-secret") || !strings.Contains(string(wsBody), `"configured":true`) {
		t.Fatalf("unexpected /admin/storage response: %s", string(wsBody))
	}

	// 5. GET /api/v1/admin/storage returns configured=true and masked secret
	reqGetWS := httptest.NewRequest(http.MethodGet, "/api/v1/admin/storage", nil)
	reqGetWS.Header.Set("Cookie", "ops_session_cookie")
	respGetWS, err := server.Test(reqGetWS)
	if err != nil || respGetWS.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on GET /admin/storage, got err=%v status=%d", err, respGetWS.StatusCode)
	}
	getWSBody, _ := io.ReadAll(respGetWS.Body)
	if strings.Contains(string(getWSBody), "ws-shared-secret") || !strings.Contains(string(getWSBody), `"********"`) {
		t.Fatalf("unexpected GET /admin/storage body: %s", string(getWSBody))
	}

	// 6. Toggle-only PUT /storage-sync enables export using workspace storage and returns workspace_storage_configured=true
	reqEnable := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/projects/%s/storage-sync", projectID.String()), strings.NewReader(`{"frequency":"hourly","is_enabled":true}`))
	reqEnable.Header.Set("Cookie", "user1_session_cookie")
	reqEnable.Header.Set("Content-Type", "application/json")
	respEnable, err := server.Test(reqEnable)
	if err != nil || respEnable.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 enabling export with workspace storage, got err=%v status=%d", err, respEnable.StatusCode)
	}
	var enabledEnv struct {
		Data struct {
			Frequency                  string `json:"frequency"`
			IsEnabled                  bool   `json:"is_enabled"`
			WorkspaceStorageConfigured bool   `json:"workspace_storage_configured"`
		} `json:"data"`
	}
	if err := json.NewDecoder(respEnable.Body).Decode(&enabledEnv); err != nil {
		t.Fatalf("decode enabled sync response: %v", err)
	}
	if !enabledEnv.Data.IsEnabled || enabledEnv.Data.Frequency != "hourly" || !enabledEnv.Data.WorkspaceStorageConfigured {
		t.Fatalf("unexpected enabled sync response: %+v", enabledEnv.Data)
	}

	// 7. SyncWorker uses workspace storage config when executing project sync
	driver := &stubStorageDriver{}
	worker := export.NewSyncWorker(container.DBPool, driver, nil)
	worker.SetWorkspaceStorageProvider(func() (export.StorageConfig, bool) {
		raw, err := container.BackupService.GetRawStorageConfig()
		if err != nil || !raw.Configured {
			return export.StorageConfig{}, false
		}
		return export.StorageConfig{
			Provider:        raw.Provider,
			BucketName:      raw.BucketName,
			EndpointURL:     raw.EndpointURL,
			Region:          raw.Region,
			AccessKeyID:     raw.AccessKeyID,
			SecretAccessKey: raw.SecretAccessKey,
			PrefixPath:      raw.PrefixPath,
		}, true
	})

	syncCfg := export.ProjectStorageSync{
		ID:        uuid.New(),
		ProjectID: projectID,
		Frequency: "hourly",
		IsEnabled: true,
	}
	if err := worker.ExecuteProjectSync(ctx, syncCfg, now); err != nil {
		t.Fatalf("ExecuteProjectSync failed: %v", err)
	}
	if driver.uploadedCfg.BucketName != "ws-shared-bucket" || driver.uploadedCfg.SecretAccessKey != "ws-shared-secret" {
		t.Fatalf("expected SyncWorker to upload using workspace storage config, got %+v", driver.uploadedCfg)
	}
	if driver.uploadedLen == 0 || !strings.Contains(driver.uploadedKey, projectID.String()) {
		t.Fatalf("expected non-empty gzipped upload for project, got len=%d key=%q", driver.uploadedLen, driver.uploadedKey)
	}
}
