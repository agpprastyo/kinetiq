package compliance

import (
	"log/slog"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"streampulse/internal/response"
)

type Handler struct {
	service Service
	logger  *slog.Logger
}

func NewHandler(service Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

// ListWorkspaceAuditLogs godoc
// @Summary List workspace audit trail logs
// @Description Retrieve append-only audit trail logs for workspace actions (owner/admin only)
// @Tags compliance
// @Produce json
// @Router /api/v1/workspace/audit-logs [get]
func (h *Handler) ListWorkspaceAuditLogs(c *fiber.Ctx) error {
	ctx := c.UserContext()
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	// Active workspace ID is identified by user's organization context or primary user ID
	workspaceID := strings.TrimSpace(c.Query("workspace_id"))
	if workspaceID == "" {
		workspaceID = userID
	}

	// Enforce RBAC: Caller must be owner/admin of the workspace
	userRole, _ := c.Locals("userRole").(string)
	isStaff, _ := c.Locals("isPlatformStaff").(bool)

	// If requesting another workspace's audit log, caller must be owner/admin or platform staff
	if workspaceID != userID {
		if !isStaff && userRole != "owner" && userRole != "admin" && userRole != "superadmin" {
			return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "Only workspace owner or admin can view audit logs")
		}
	} else {
		// Even for self workspace, role "user" or "member" cannot view enterprise compliance audit log if organization role restricts it
		if !isStaff && userRole != "owner" && userRole != "admin" && userRole != "superadmin" {
			return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "Only workspace owner or admin can view audit logs")
		}
	}

	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	page := 1
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	offset := (page - 1) * limit

	var projectID *uuid.UUID
	if pIDStr := strings.TrimSpace(c.Query("project_id")); pIDStr != "" {
		if parsed, err := uuid.Parse(pIDStr); err == nil {
			projectID = &parsed
		}
	}

	action := strings.TrimSpace(c.Query("action"))
	targetType := strings.TrimSpace(c.Query("target_type"))
	search := strings.TrimSpace(c.Query("search"))

	res, err := h.service.List(ctx, ListAuditLogsParams{
		WorkspaceID: workspaceID,
		ProjectID:   projectID,
		Action:      action,
		TargetType:  targetType,
		Search:      search,
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to list workspace audit logs", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}

	return response.Success(c, fiber.StatusOK, res)
}
