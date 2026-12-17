package backup

import (
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
)

// Handler exposes HTTP endpoints for backup policy, listing, manual run, and pruning.
type Handler struct {
	service       *Service
	storageTester StorageTester
	logger        *slog.Logger
}

// NewHandler creates a new backup HTTP handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  slog.Default(),
	}
}

// SetLogger sets the structured logger used for server-side error logging.
func (h *Handler) SetLogger(logger *slog.Logger) {
	if logger != nil {
		h.logger = logger
	}
}

// SetStorageTester sets the callback used to test S3/R2/GCS/MinIO storage connectivity.
func (h *Handler) SetStorageTester(tester StorageTester) {
	h.storageTester = tester
}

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

func (h *Handler) respondValidationOrInternal(c *fiber.Ctx, logMsg, internalMsg string, err error) error {
	var verr *validationError
	if errors.As(err, &verr) {
		if verr.cause != nil {
			h.logError(c, logMsg, verr.cause)
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": verr.Error()})
	}
	h.logError(c, logMsg, err)
	return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": internalMsg})
}

// GetPolicy handles GET /api/v1/admin/backup/policy.
func (h *Handler) GetPolicy(c *fiber.Ctx) error {
	p, err := h.service.GetPolicy()
	if err != nil {
		h.logError(c, "failed to get backup policy", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load backup policy"})
	}
	return c.JSON(p)
}

// UpdatePolicy handles PUT /api/v1/admin/backup/policy.
func (h *Handler) UpdatePolicy(c *fiber.Ctx) error {
	var p Policy
	if err := c.BodyParser(&p); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	saved, err := h.service.SavePolicy(p)
	if err != nil {
		return h.respondValidationOrInternal(c, "failed to save backup policy", "failed to save backup policy", err)
	}
	return c.JSON(saved)
}

// ListFiles handles GET /api/v1/admin/backup/files.
func (h *Handler) ListFiles(c *fiber.Ctx) error {
	files, err := h.service.ListBackups()
	if err != nil {
		h.logError(c, "failed to list backups", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list backup files"})
	}
	return c.JSON(fiber.Map{"items": files})
}

// RunNow handles POST /api/v1/admin/backup/run.
func (h *Handler) RunNow(c *fiber.Ctx) error {
	file, err := h.service.RunBackup(c.Context())
	if err != nil {
		if errors.Is(err, ErrBackupInProgress) {
			return c.Status(http.StatusConflict).JSON(fiber.Map{"error": ErrBackupInProgress.Error()})
		}
		if errors.Is(err, ErrInsufficientDisk) {
			h.logError(c, "backup failed due to insufficient disk space", err)
			return c.Status(http.StatusInsufficientStorage).JSON(fiber.Map{"error": ErrInsufficientDisk.Error()})
		}
		h.logError(c, "backup run failed", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "backup failed"})
	}
	return c.Status(http.StatusCreated).JSON(file)
}

// Prune handles POST /api/v1/admin/backup/prune.
func (h *Handler) Prune(c *fiber.Ctx) error {
	p, err := h.service.GetPolicy()
	if err != nil {
		h.logError(c, "failed to load backup policy for prune", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load backup policy"})
	}
	res, err := h.service.Prune(p.RetentionDays, p.RetentionCount)
	if err != nil {
		h.logError(c, "failed to prune backups", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to prune backups"})
	}
	return c.JSON(res)
}

// DownloadFile handles GET /api/v1/admin/backup/files/:filename.
func (h *Handler) DownloadFile(c *fiber.Ctx) error {
	name := c.Params("filename")
	target, err := h.service.GetBackupPath(name)
	if err != nil {
		if errors.Is(err, ErrInvalidFilename) {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": ErrInvalidFilename.Error()})
		}
		if errors.Is(err, os.ErrNotExist) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "backup file not found"})
		}
		h.logError(c, "failed to resolve backup file", err, slog.String("filename", name))
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to download backup file"})
	}
	c.Set("Content-Type", "application/gzip")
	return c.Download(target, name)
}

// DeleteFile handles DELETE /api/v1/admin/backup/files/:filename.
func (h *Handler) DeleteFile(c *fiber.Ctx) error {
	name := c.Params("filename")
	if err := h.service.DeleteBackup(name); err != nil {
		if errors.Is(err, ErrInvalidFilename) {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": ErrInvalidFilename.Error()})
		}
		if errors.Is(err, os.ErrNotExist) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "backup file not found"})
		}
		h.logError(c, "failed to delete backup file", err, slog.String("filename", name))
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete backup file"})
	}
	return c.SendStatus(http.StatusNoContent)
}

// GetStorageConfig handles GET /api/v1/admin/storage.
func (h *Handler) GetStorageConfig(c *fiber.Ctx) error {
	cfg, err := h.service.GetStorageConfig()
	if err != nil {
		h.logError(c, "failed to get storage config", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load storage configuration"})
	}
	return c.JSON(cfg)
}

// UpdateStorageConfig handles PUT /api/v1/admin/storage.
func (h *Handler) UpdateStorageConfig(c *fiber.Ctx) error {
	var cfg StorageConfig
	if err := c.BodyParser(&cfg); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	saved, err := h.service.SaveStorageConfig(cfg)
	if err != nil {
		return h.respondValidationOrInternal(c, "failed to save workspace storage config", "failed to save storage configuration", err)
	}
	return c.JSON(saved)
}

// TestStorageConfig handles POST /api/v1/admin/storage/test.
func (h *Handler) TestStorageConfig(c *fiber.Ctx) error {
	var cfg StorageConfig
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&cfg); err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
		}
	}

	if cfg.BucketName == "" && cfg.AccessKeyID == "" && cfg.EndpointURL == "" && cfg.SecretAccessKey == "" {
		if existing, err := h.service.GetRawStorageConfig(); err == nil && existing.Configured {
			cfg = existing
		}
	} else if cfg.SecretAccessKey == "" || cfg.SecretAccessKey == "********" {
		if existing, err := h.service.GetRawStorageConfig(); err == nil {
			cfg.SecretAccessKey = existing.SecretAccessKey
		}
	}

	normalized, err := normalizeAndValidateStorageConfig(cfg)
	if err != nil {
		return h.respondValidationOrInternal(c, "workspace storage config validation failed", "invalid storage configuration", err)
	}
	if normalized.SecretAccessKey == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "bucket_name, access_key_id, and secret_access_key are required to test connection"})
	}

	if h.storageTester == nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "storage tester not configured"})
	}

	if err := h.storageTester(c.UserContext(), normalized); err != nil {
		h.logError(c, "workspace storage connection test failed", err,
			slog.String("provider", normalized.Provider),
			slog.String("bucket", normalized.BucketName),
		)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "failed to connect to object storage; please verify your bucket, credentials, and endpoint settings"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Connection to cloud storage bucket verified successfully",
	})
}
