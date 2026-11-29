package backup

import (
	"errors"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
)

// Handler exposes HTTP endpoints for backup policy, listing, manual run, and pruning.
type Handler struct {
	service *Service
}

// NewHandler creates a new backup HTTP handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetPolicy handles GET /api/v1/admin/backup/policy.
func (h *Handler) GetPolicy(c *fiber.Ctx) error {
	p, err := h.service.GetPolicy()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(saved)
}

// ListFiles handles GET /api/v1/admin/backup/files.
func (h *Handler) ListFiles(c *fiber.Ctx) error {
	files, err := h.service.ListBackups()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"items": files})
}

// RunNow handles POST /api/v1/admin/backup/run.
func (h *Handler) RunNow(c *fiber.Ctx) error {
	file, err := h.service.RunBackup(c.Context())
	if err != nil {
		if errors.Is(err, ErrBackupInProgress) {
			return c.Status(http.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		if errors.Is(err, ErrInsufficientDisk) {
			return c.Status(http.StatusInsufficientStorage).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(file)
}

// Prune handles POST /api/v1/admin/backup/prune.
func (h *Handler) Prune(c *fiber.Ctx) error {
	p, err := h.service.GetPolicy()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	res, err := h.service.Prune(p.RetentionDays, p.RetentionCount)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(res)
}

// DeleteFile handles DELETE /api/v1/admin/backup/files/:filename.
func (h *Handler) DeleteFile(c *fiber.Ctx) error {
	name := c.Params("filename")
	if err := h.service.DeleteBackup(name); err != nil {
		if errors.Is(err, ErrInvalidFilename) {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		if errors.Is(err, os.ErrNotExist) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "backup file not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(http.StatusNoContent)
}
