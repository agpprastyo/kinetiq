package export

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/valyala/fasthttp"

	"kinetiq/internal/project"
	"kinetiq/internal/response"
	"kinetiq/internal/webhook"
)

type WorkspaceStorageProvider func() (StorageConfig, bool)

type Handler struct {
	pool                     *pgxpool.Pool
	projectService           project.Service
	storageDriver            StorageDriver
	workspaceStorageProvider WorkspaceStorageProvider
	logger                   *slog.Logger
}

func NewHandler(pool *pgxpool.Pool, projectService project.Service, logger *slog.Logger) *Handler {
	return &Handler{
		pool:           pool,
		projectService: projectService,
		storageDriver:  NewS3StorageDriver(),
		logger:         logger,
	}
}

func (h *Handler) SetStorageDriver(driver StorageDriver) {
	h.storageDriver = driver
}

func (h *Handler) SetWorkspaceStorageProvider(provider WorkspaceStorageProvider) {
	h.workspaceStorageProvider = provider
}

func (h *Handler) ExportEvents(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	projectIDStr := c.Params("projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	// Verify project ownership
	proj, err := h.projectService.Get(c.UserContext(), userID, projectID)
	if err != nil || proj == nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	if format := c.Query("format", "csv"); format != "csv" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "Format must be 'csv'")
	}

	toTime := time.Now().UTC()
	if toStr := strings.TrimSpace(c.Query("to")); toStr != "" {
		t, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "INVALID_DATE_RANGE", "Invalid 'to' timestamp format. Must be RFC3339")
		}
		toTime = t.UTC()
	}
	fromTime := toTime.Add(-maxExportRange)
	if fromStr := strings.TrimSpace(c.Query("from")); fromStr != "" {
		t, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "INVALID_DATE_RANGE", "Invalid 'from' timestamp format. Must be RFC3339")
		}
		fromTime = t.UTC()
	}
	if fromTime.After(toTime) || toTime.Sub(fromTime) > maxExportRange {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_DATE_RANGE", "Date range must be ordered and at most 90 days")
	}

	userCtx := c.UserContext()
	var truncated bool
	if err := h.pool.QueryRow(userCtx, `
		SELECT EXISTS (
			SELECT 1 FROM events
			WHERE project_id = $1 AND occurred_at >= $2 AND occurred_at <= $3
			ORDER BY occurred_at DESC OFFSET $4
		)`, projectID, fromTime, toTime, maxExportRows).Scan(&truncated); err != nil {
		return h.exportFail(c, err)
	}
	rows, err := h.pool.Query(userCtx, `
		SELECT event_id, event_name, occurred_at, COALESCE(distinct_id, ''), properties::text
		FROM events
		WHERE project_id = $1 AND occurred_at >= $2 AND occurred_at <= $3
		ORDER BY occurred_at DESC
		LIMIT $4`, projectID, fromTime, toTime, maxExportRows)
	if err != nil {
		return h.exportFail(c, err)
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"events-%s.csv\"", projectID.String()))
	if truncated {
		// ponytail: hard cap at maxExportRows; add cursor pagination when users need full dumps (storage sync covers bulk).
		c.Set("X-Kinetiq-Truncated", "true")
	}
	c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		defer rows.Close()
		csvWriter := csv.NewWriter(w)
		_ = csvWriter.Write([]string{"event_id", "event_name", "timestamp", "distinct_id", "properties"})
		for rows.Next() {
			var eventID, eventName, distinctID, props string
			var occurredAt time.Time
			if err := rows.Scan(&eventID, &eventName, &occurredAt, &distinctID, &props); err != nil {
				break
			}
			_ = csvWriter.Write([]string{eventID, eventName, occurredAt.UTC().Format(time.RFC3339), distinctID, props})
		}
		csvWriter.Flush()
		if err := rows.Err(); err != nil {
			// Headers are already sent; log and leave an explicit marker instead of a silently short file.
			h.logger.ErrorContext(userCtx, "export stream aborted", slog.String("project_id", projectID.String()), slog.String("error", err.Error()))
			_, _ = w.WriteString("# export aborted: internal error\n")
		}
		_ = w.Flush()
	}))
	return nil
}

const (
	maxExportRows  = 10000
	maxExportRange = 90 * 24 * time.Hour
)

func (h *Handler) logError(c *fiber.Ctx, msg string, err error, attrs ...slog.Attr) {
	logger := h.logger
	if logger == nil {
		logger = slog.Default()
	}
	args := make([]any, 0, len(attrs)+1)
	args = append(args, slog.String("error", err.Error()))
	for _, attr := range attrs {
		args = append(args, attr)
	}
	logger.ErrorContext(c.UserContext(), msg, args...)
}

func (h *Handler) exportFail(c *fiber.Ctx, err error) error {
	h.logError(c, "export query failed", err)
	return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Export failed")
}

func isValidStorageProvider(provider string) bool {
	switch provider {
	case "s3", "r2", "gcs", "minio":
		return true
	default:
		return false
	}
}

// GetStorageSync retrieves project cloud storage sync configuration with secret masked
func (h *Handler) GetStorageSync(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	projectIDStr := c.Params("projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	proj, err := h.projectService.Get(c.UserContext(), userID, projectID)
	if err != nil || proj == nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	var syncCfg ProjectStorageSync
	row := h.pool.QueryRow(c.UserContext(), `
		SELECT id, project_id, provider, bucket_name, endpoint_url, region,
		       access_key_id, secret_access_key, prefix_path, frequency,
		       is_enabled, last_sync_at, last_sync_status, last_error_message,
		       created_at, updated_at
		FROM project_storage_sync
		WHERE project_id = $1
	`, projectID)

	err = row.Scan(
		&syncCfg.ID, &syncCfg.ProjectID, &syncCfg.Provider, &syncCfg.BucketName, &syncCfg.EndpointURL, &syncCfg.Region,
		&syncCfg.AccessKeyID, &syncCfg.SecretAccessKey, &syncCfg.PrefixPath, &syncCfg.Frequency,
		&syncCfg.IsEnabled, &syncCfg.LastSyncAt, &syncCfg.LastSyncStatus, &syncCfg.LastErrorMessage,
		&syncCfg.CreatedAt, &syncCfg.UpdatedAt,
	)
	workspaceConfigured := h.isWorkspaceStorageConfigured()

	if err != nil {
		if err == pgx.ErrNoRows {
			return response.Success(c, fiber.StatusOK, fiber.Map{
				"is_enabled":                   false,
				"frequency":                    "daily",
				"workspace_storage_configured": workspaceConfigured,
			})
		}
		h.logError(c, "failed to query storage sync", err, slog.String("project_id", projectID.String()))
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to query storage sync")
	}

	return response.Success(c, fiber.StatusOK, serializeSyncResponseMap(syncCfg, workspaceConfigured))
}

func (h *Handler) isWorkspaceStorageConfigured() bool {
	if h.workspaceStorageProvider == nil {
		return false
	}
	_, configured := h.workspaceStorageProvider()
	return configured
}

func serializeSyncResponseMap(syncCfg ProjectStorageSync, workspaceConfigured bool) map[string]any {
	resp := SerializeSyncResponse(syncCfg)
	return map[string]any{
		"id":                           resp.ID,
		"project_id":                   resp.ProjectID,
		"provider":                     resp.Provider,
		"bucket_name":                  resp.BucketName,
		"endpoint_url":                 resp.EndpointURL,
		"region":                       resp.Region,
		"access_key_id":                resp.AccessKeyID,
		"secret_access_key":            resp.SecretAccessKey,
		"prefix_path":                  resp.PrefixPath,
		"frequency":                    resp.Frequency,
		"is_enabled":                   resp.IsEnabled,
		"last_sync_at":                 resp.LastSyncAt,
		"last_sync_status":             resp.LastSyncStatus,
		"last_error_message":           resp.LastErrorMessage,
		"created_at":                   resp.CreatedAt,
		"updated_at":                   resp.UpdatedAt,
		"workspace_storage_configured": workspaceConfigured,
	}
}

type UpdateStorageSyncRequest struct {
	Provider        string `json:"provider"`
	BucketName      string `json:"bucket_name"`
	EndpointURL     string `json:"endpoint_url"`
	Region          string `json:"region"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	PrefixPath      string `json:"prefix_path"`
	Frequency       string `json:"frequency"`
	IsEnabled       bool   `json:"is_enabled"`
}

// PutStorageSync creates or updates storage sync configuration
func (h *Handler) PutStorageSync(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	projectIDStr := c.Params("projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	proj, err := h.projectService.Get(c.UserContext(), userID, projectID)
	if err != nil || proj == nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	var req UpdateStorageSyncRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body")
	}

	if err := validateEndpointURL(req.EndpointURL); err != nil {
		h.logError(c, "unsafe storage endpoint url rejected", err, slog.String("project_id", projectID.String()))
		return response.Error(c, fiber.StatusBadRequest, "UNSAFE_ENDPOINT_URL", "endpoint_url is invalid or targets a restricted network address")
	}

	reqProvider := strings.ToLower(strings.TrimSpace(req.Provider))
	if reqProvider != "" && !isValidStorageProvider(reqProvider) {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", fmt.Sprintf("unsupported storage provider %q", reqProvider))
	}

	// Preserve existing project storage sync columns when toggle/frequency-only updates omit them.
	var existing ProjectStorageSync
	if h.pool != nil {
		_ = h.pool.QueryRow(c.UserContext(), `
			SELECT provider, bucket_name, endpoint_url, region, access_key_id, secret_access_key, prefix_path, frequency
			FROM project_storage_sync
			WHERE project_id = $1
		`, projectID).Scan(
			&existing.Provider, &existing.BucketName, &existing.EndpointURL, &existing.Region,
			&existing.AccessKeyID, &existing.SecretAccessKey, &existing.PrefixPath, &existing.Frequency,
		)
	}

	provider := strings.ToLower(firstNonEmpty(reqProvider, existing.Provider, "s3"))
	if !isValidStorageProvider(provider) {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", fmt.Sprintf("unsupported storage provider %q", provider))
	}
	bucketName := firstNonEmpty(strings.TrimSpace(req.BucketName), existing.BucketName)
	endpointURL := firstNonEmpty(strings.TrimSpace(req.EndpointURL), existing.EndpointURL)
	region := firstNonEmpty(strings.TrimSpace(req.Region), existing.Region, "us-east-1")
	accessKeyID := firstNonEmpty(strings.TrimSpace(req.AccessKeyID), existing.AccessKeyID)
	prefixPath := firstNonEmpty(strings.TrimSpace(req.PrefixPath), existing.PrefixPath, "kinetiq-events")
	frequency := firstNonEmpty(strings.TrimSpace(req.Frequency), existing.Frequency, "daily")

	if frequency != "hourly" && frequency != "daily" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "frequency must be 'hourly' or 'daily'")
	}

	secretToSave := req.SecretAccessKey
	if secretToSave == "" || secretToSave == "********" {
		secretToSave = existing.SecretAccessKey
	}

	workspaceConfigured := h.isWorkspaceStorageConfigured()
	hasProjectCredentials := bucketName != "" && accessKeyID != "" && secretToSave != ""
	if req.IsEnabled && !workspaceConfigured && !hasProjectCredentials {
		return response.Error(c, fiber.StatusBadRequest, "WORKSPACE_STORAGE_NOT_CONFIGURED", "Workspace object storage must be configured before enabling automated event export")
	}

	var syncCfg ProjectStorageSync
	row := h.pool.QueryRow(c.UserContext(), `
		INSERT INTO project_storage_sync (
			project_id, provider, bucket_name, endpoint_url, region,
			access_key_id, secret_access_key, prefix_path, frequency, is_enabled, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
		ON CONFLICT (project_id) DO UPDATE SET
			provider = EXCLUDED.provider,
			bucket_name = EXCLUDED.bucket_name,
			endpoint_url = EXCLUDED.endpoint_url,
			region = EXCLUDED.region,
			access_key_id = EXCLUDED.access_key_id,
			secret_access_key = EXCLUDED.secret_access_key,
			prefix_path = EXCLUDED.prefix_path,
			frequency = EXCLUDED.frequency,
			is_enabled = EXCLUDED.is_enabled,
			updated_at = NOW()
		RETURNING id, project_id, provider, bucket_name, endpoint_url, region,
		          access_key_id, secret_access_key, prefix_path, frequency,
		          is_enabled, last_sync_at, last_sync_status, last_error_message,
		          created_at, updated_at
	`, projectID, provider, bucketName, endpointURL, region, accessKeyID, secretToSave, prefixPath, frequency, req.IsEnabled)

	err = row.Scan(
		&syncCfg.ID, &syncCfg.ProjectID, &syncCfg.Provider, &syncCfg.BucketName, &syncCfg.EndpointURL, &syncCfg.Region,
		&syncCfg.AccessKeyID, &syncCfg.SecretAccessKey, &syncCfg.PrefixPath, &syncCfg.Frequency,
		&syncCfg.IsEnabled, &syncCfg.LastSyncAt, &syncCfg.LastSyncStatus, &syncCfg.LastErrorMessage,
		&syncCfg.CreatedAt, &syncCfg.UpdatedAt,
	)
	if err != nil {
		h.logError(c, "failed to save storage sync", err, slog.String("project_id", projectID.String()))
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to save storage sync")
	}

	return response.Success(c, fiber.StatusOK, serializeSyncResponseMap(syncCfg, workspaceConfigured))
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// TestStorageSync tests the provided credentials or existing credentials
func (h *Handler) TestStorageSync(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	projectIDStr := c.Params("projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	proj, err := h.projectService.Get(c.UserContext(), userID, projectID)
	if err != nil || proj == nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	var req UpdateStorageSyncRequest
	_ = c.BodyParser(&req)

	if err := validateEndpointURL(req.EndpointURL); err != nil {
		h.logError(c, "unsafe storage endpoint url rejected", err, slog.String("project_id", projectID.String()))
		return response.Error(c, fiber.StatusBadRequest, "UNSAFE_ENDPOINT_URL", "endpoint_url is invalid or targets a restricted network address")
	}

	reqProvider := strings.ToLower(strings.TrimSpace(req.Provider))
	if reqProvider != "" && !isValidStorageProvider(reqProvider) {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", fmt.Sprintf("unsupported storage provider %q", reqProvider))
	}

	var cfg StorageConfig
	if req.BucketName == "" && req.AccessKeyID == "" && req.SecretAccessKey == "" && h.workspaceStorageProvider != nil {
		if wsCfg, ok := h.workspaceStorageProvider(); ok {
			cfg = wsCfg
		}
	}

	if cfg.BucketName == "" {
		secret := req.SecretAccessKey
		if (secret == "" || secret == "********") && h.pool != nil {
			_ = h.pool.QueryRow(c.UserContext(), `SELECT secret_access_key FROM project_storage_sync WHERE project_id = $1`, projectID).Scan(&secret)
		}

		if req.BucketName == "" || req.AccessKeyID == "" || secret == "" {
			return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "bucket_name, access_key_id, and secret_access_key are required to test connection")
		}

		provider := reqProvider
		if provider == "" {
			provider = "s3"
		}

		cfg = StorageConfig{
			Provider:        provider,
			BucketName:      req.BucketName,
			EndpointURL:     req.EndpointURL,
			Region:          req.Region,
			AccessKeyID:     req.AccessKeyID,
			SecretAccessKey: secret,
			PrefixPath:      req.PrefixPath,
		}
	}

	if err := h.storageDriver.TestConnection(c.UserContext(), cfg); err != nil {
		h.logError(c, "storage sync connection test failed", err,
			slog.String("project_id", projectID.String()),
			slog.String("provider", cfg.Provider),
			slog.String("bucket", cfg.BucketName),
		)
		return response.Error(c, fiber.StatusBadRequest, "STORAGE_CONNECTION_FAILED", "Failed to connect to cloud storage bucket. Please verify your bucket, credentials, and endpoint settings.")
	}

	return response.Success(c, fiber.StatusOK, fiber.Map{
		"success": true,
		"message": "Connection to cloud storage bucket verified successfully",
	})
}

// validateEndpointURL blocks SSRF via custom S3 endpoints (empty = AWS default).
func validateEndpointURL(endpoint string) error {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return nil
	}
	return webhook.IsSafeTargetURL(endpoint)
}
