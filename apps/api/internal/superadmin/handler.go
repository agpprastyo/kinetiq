package superadmin

import (
	"log/slog"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"kinetiq/internal/response"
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

// GetOverview returns global platform statistics and telemetry
func (h *Handler) GetOverview(c *fiber.Ctx) error {
	ctx := c.UserContext()
	overview, err := h.service.GetOverview(ctx)
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to get platform overview", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "OVERVIEW_FETCH_FAILED", "Failed to retrieve platform overview")
	}

	return response.Success(c, fiber.StatusOK, overview)
}

// ListTenants returns registered workspaces with quotas and usage metrics as {items, pagination}.
// Legacy ?offset is still accepted (deprecated) when ?page is absent.
func (h *Handler) ListTenants(c *fiber.Ctx) error {
	ctx := c.UserContext()
	params := response.ParseOffsetParams(c, true)

	tenants, total, err := h.service.ListTenants(ctx, params.Limit, params.Offset)
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to list tenants", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "TENANTS_FETCH_FAILED", "Failed to retrieve platform tenants")
	}

	return response.Success(c, fiber.StatusOK, response.Paginated(tenants, params, total))
}

// OverrideQuota allows superadmin to manually adjust tenant limits and tier
func (h *Handler) OverrideQuota(c *fiber.Ctx) error {
	ctx := c.UserContext()
	orgID := c.Params("orgID")
	if orgID == "" {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_ORG_ID", "Organization ID is required")
	}

	var req UpdateQuotaRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "Invalid JSON payload")
	}

	actorID, _ := c.Locals("userID").(string)
	actorEmail, _ := c.Locals("userEmail").(string)
	ip := c.IP()
	ua := c.Get("User-Agent")

	err := h.service.OverrideTenantQuota(ctx, actorID, actorEmail, orgID, req.MonthlyEventQuota, req.Plan, ip, ua)
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to override tenant quota", slog.String("org_id", orgID), slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "QUOTA_OVERRIDE_FAILED", err.Error())
	}

	return response.Success(c, fiber.StatusOK, fiber.Map{
		"updated":             true,
		"organization_id":     orgID,
		"monthly_event_quota": req.MonthlyEventQuota,
		"plan":                req.Plan,
	})
}

// SetProjectStatus enables superadmin to emergency-pause or resume a tenant project
func (h *Handler) SetProjectStatus(c *fiber.Ctx) error {
	ctx := c.UserContext()
	projectID := c.Params("projectID")
	if projectID == "" {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_PROJECT_ID", "Project ID is required")
	}

	var req ForcePauseRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "Invalid JSON payload")
	}

	actorID, _ := c.Locals("userID").(string)
	actorEmail, _ := c.Locals("userEmail").(string)
	ip := c.IP()
	ua := c.Get("User-Agent")

	err := h.service.SetProjectStatus(ctx, actorID, actorEmail, projectID, req.Status, req.Reason, ip, ua)
	if err != nil {
		if err == ErrInvalidStatus {
			return response.Error(c, fiber.StatusBadRequest, "INVALID_STATUS", "Status must be 'active' or 'paused'")
		}
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to update project status", slog.String("project_id", projectID), slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "STATUS_UPDATE_FAILED", err.Error())
	}

	return response.Success(c, fiber.StatusOK, fiber.Map{
		"updated":    true,
		"project_id": projectID,
		"status":     req.Status,
		"reason":     req.Reason,
	})
}

// GetFinancials retrieves platform billing transactions and revenue aggregates
func (h *Handler) GetFinancials(c *fiber.Ctx) error {
	ctx := c.UserContext()
	limit, _ := strconv.Atoi(c.Query("limit", "50"))

	financials, err := h.service.GetFinancials(ctx, limit)
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to get financial summary", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "FINANCIALS_FETCH_FAILED", "Failed to retrieve financial summary")
	}

	return response.Success(c, fiber.StatusOK, financials)
}

// ReconcileTransaction allows superadmins to resolve or override a payment transaction
func (h *Handler) ReconcileTransaction(c *fiber.Ctx) error {
	ctx := c.UserContext()
	txID := c.Params("txID")
	if txID == "" {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_TX_ID", "Transaction ID or Order ID is required")
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil || req.Status == "" {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "Status field is required")
	}

	actorID, _ := c.Locals("userID").(string)
	actorEmail, _ := c.Locals("userEmail").(string)
	ip := c.IP()
	ua := c.Get("User-Agent")

	err := h.service.ReconcileTransaction(ctx, actorID, actorEmail, txID, req.Status, ip, ua)
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to reconcile transaction", slog.String("tx_id", txID), slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "RECONCILE_FAILED", err.Error())
	}

	return response.Success(c, fiber.StatusOK, fiber.Map{
		"reconciled":     true,
		"transaction_id": txID,
		"status":         req.Status,
	})
}

// ListAuditLogs returns superadmin action audit trails as {items, pagination}.
// Legacy ?offset is still accepted (deprecated) when ?page is absent.
func (h *Handler) ListAuditLogs(c *fiber.Ctx) error {
	ctx := c.UserContext()
	params := response.ParseOffsetParams(c, true)

	logs, total, err := h.service.ListAuditLogs(ctx, params.Limit, params.Offset)
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to list audit logs", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "AUDIT_LOGS_FETCH_FAILED", "Failed to retrieve platform audit logs")
	}

	return response.Success(c, fiber.StatusOK, response.Paginated(logs, params, total))
}
