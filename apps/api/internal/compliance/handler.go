package compliance

import (
	"context"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/response"
)

// ProjectAccessFunc resolves the caller's role on a project ("owner", "admin", ...).
// It must return a non-nil error or an empty role when the caller has no access.
type ProjectAccessFunc func(ctx context.Context, userID string, projectID uuid.UUID) (role string, err error)

// OrgAccessFunc checks whether the caller has owner/admin privileges in the given organization.
type OrgAccessFunc func(ctx context.Context, userID, orgID string) (bool, error)

type Handler struct {
	service   Service
	access    ProjectAccessFunc
	orgAccess OrgAccessFunc
	logger    *slog.Logger
}

func NewHandler(service Service, access ProjectAccessFunc, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		access:  access,
		logger:  logger,
	}
}

// SetOrgAccess wires organization-level owner/admin verification for workspace audit logs.
func (h *Handler) SetOrgAccess(fn OrgAccessFunc) {
	h.orgAccess = fn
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

	// Active workspace ID is identified by query param or user's personal workspace ID
	workspaceID := strings.TrimSpace(c.Query("workspace_id"))
	if workspaceID == "" {
		workspaceID = userID
	}

	// Enforce tenant isolation & RBAC:
	// Callers may read their own personal workspace logs (workspaceID == userID),
	// or an organization's audit logs only if they hold workspace owner/admin membership.
	if workspaceID != userID {
		if h.orgAccess == nil {
			return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "Only workspace owner or admin can view audit logs")
		}
		allowed, err := h.orgAccess(ctx, userID, workspaceID)
		if err != nil || !allowed {
			return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "Only workspace owner or admin can view audit logs")
		}
	}

	params := response.ParseOffsetParams(c, false)

	projectID, ok, err := h.resolveAuditProjectFilter(c, ctx, userID)
	if err != nil {
		return err
	}
	if !ok {
		return nil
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
		Limit:       params.Limit,
		Offset:      params.Offset,
	})
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to list workspace audit logs", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}

	return response.Success(c, fiber.StatusOK, response.Paginated(res.Items, params, res.Total))
}

// DeleteUserData godoc
// @Summary GDPR / Privacy Right-to-be-forgotten deletion
// @Description Purge or pseudonymize all events belonging to a user distinct_id
// @Tags compliance
// @Produce json
// @Router /api/v1/projects/{projectID}/compliance/users/{distinctID} [delete]
func (h *Handler) DeleteUserData(c *fiber.Ctx) error {
	ctx := c.UserContext()
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	projectIDStr := strings.TrimSpace(c.Params("projectID"))
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	distinctID := strings.TrimSpace(c.Params("distinctID"))
	if distinctID == "" {
		distinctID = strings.TrimSpace(c.Params("distinct_id"))
	}
	if distinctID == "" {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_DISTINCT_ID", "distinct_id is required")
	}

	// Tenant isolation: caller must own / hold owner|admin membership on this project.
	role := ""
	if h.access != nil {
		role, err = h.access(ctx, userID, projectID)
	}
	if err != nil || role == "" {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}
	if strings.ToLower(role) != "owner" && strings.ToLower(role) != "admin" {
		return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "Only project owner or admin can execute GDPR deletion")
	}

	mode := strings.ToLower(strings.TrimSpace(c.Query("mode", "delete")))
	if mode != "delete" && mode != "pseudonymize" {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_MODE", "mode must be 'delete' or 'pseudonymize'")
	}

	userName, _ := c.Locals("userName").(string)
	userEmail, _ := c.Locals("userEmail").(string)
	workspaceID, _ := c.Locals("activeOrganizationID").(string)
	if workspaceID == "" {
		workspaceID = userID
	}

	result, err := h.service.GDPRDelete(ctx, GDPRDeleteParams{
		WorkspaceID: workspaceID,
		ProjectID:   projectID,
		DistinctID:  distinctID,
		Mode:        mode,
		ActorID:     userID,
		ActorName:   userName,
		ActorEmail:  userEmail,
		IPAddress:   c.IP(),
		UserAgent:   c.Get("User-Agent"),
	})
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to execute GDPR user deletion", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to execute privacy deletion")
	}

	return response.Success(c, fiber.StatusOK, result)
}

func (h *Handler) resolveAuditProjectFilter(c *fiber.Ctx, ctx context.Context, userID string) (*uuid.UUID, bool, error) {
	pIDStr := strings.TrimSpace(c.Query("project_id"))
	if pIDStr == "" {
		return nil, true, nil
	}
	parsed, err := uuid.Parse(pIDStr)
	if err != nil {
		return nil, true, nil
	}
	if h.access != nil {
		role, accessErr := h.access(ctx, userID, parsed)
		if accessErr != nil || (strings.ToLower(role) != "owner" && strings.ToLower(role) != "admin") {
			return nil, false, response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "Only project owner or admin can view project audit logs")
		}
	}
	return &parsed, true, nil
}
