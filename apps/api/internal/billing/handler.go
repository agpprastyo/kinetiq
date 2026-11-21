package billing

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/project"
	"kinetiq/internal/response"
)

type Handler struct {
	paymentService *PaymentService
	quotaEnforcer  QuotaEnforcer
	projectService project.Service
	logger         *slog.Logger
}

func NewHandler(
	paymentService *PaymentService,
	quotaEnforcer QuotaEnforcer,
	projectService project.Service,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		paymentService: paymentService,
		quotaEnforcer:  quotaEnforcer,
		projectService: projectService,
		logger:         logger,
	}
}

// CreateCheckout handles initiation of payment checkout for Midtrans or Stripe
func (h *Handler) CreateCheckout(c *fiber.Ctx) error {
	ctx := c.UserContext()
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "User session required")
	}

	var req CheckoutRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "Invalid checkout payload")
	}

	checkout, err := h.paymentService.CreateCheckout(ctx, userID, req)
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(ctx, "failed to create checkout session", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "CHECKOUT_FAILED", "Unable to create payment session")
	}

	return response.Success(c, fiber.StatusOK, checkout)
}

// ListTransactions returns payment history for user's organization
func (h *Handler) ListTransactions(c *fiber.Ctx) error {
	ctx := c.UserContext()
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "User session required")
	}

	orgID := c.Query("organization_id")
	params := response.ParseOffsetParams(c, false)
	txs, total, err := h.paymentService.ListTransactions(ctx, userID, orgID, params.Limit, params.Offset)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "FETCH_FAILED", "Failed to retrieve transactions")
	}

	return response.Success(c, fiber.StatusOK, response.Paginated(txs, params, total))
}

// GetQuota returns current event quota and usage breakdown for a given project
func (h *Handler) GetQuota(c *fiber.Ctx) error {
	ctx := c.UserContext()
	projectIDStr := c.Params("projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_PROJECT_ID", "Invalid project ID format")
	}

	// Verify project access
	userID, ok := c.Locals("userID").(string)
	if ok && userID != "" && h.projectService != nil {
		_, err := h.projectService.Get(ctx, userID, projectID)
		if err != nil {
			return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found or inaccessible")
		}
	}

	quotaInfo, err := h.quotaEnforcer.GetProjectQuota(ctx, projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "QUOTA_FAILED", "Failed to retrieve quota status")
	}

	return response.Success(c, fiber.StatusOK, quotaInfo)
}

// HandleMidtransWebhook processes Midtrans IPN notifications
func (h *Handler) HandleMidtransWebhook(c *fiber.Ctx) error {
	ctx := c.UserContext()
	payload := c.Body()

	tx, err := h.paymentService.ProcessMidtransWebhook(ctx, payload)
	if err != nil {
		if errors.Is(err, ErrInvalidSignature) {
			return response.Error(c, fiber.StatusUnauthorized, "INVALID_SIGNATURE", "Invalid Midtrans signature key")
		}
		if errors.Is(err, ErrTransactionNotFound) {
			return response.Error(c, fiber.StatusNotFound, "TRANSACTION_NOT_FOUND", "Order ID not recognized")
		}
		return response.Error(c, fiber.StatusBadRequest, "WEBHOOK_FAILED", err.Error())
	}

	return response.Success(c, fiber.StatusOK, fiber.Map{
		"status":   "processed",
		"order_id": tx.OrderID,
		"state":    tx.Status,
	})
}

// HandleStripeWebhook processes Stripe webhook events
func (h *Handler) HandleStripeWebhook(c *fiber.Ctx) error {
	ctx := c.UserContext()
	payload := c.Body()
	sigHeader := c.Get("Stripe-Signature")

	tx, err := h.paymentService.ProcessStripeWebhook(ctx, payload, sigHeader)
	if err != nil {
		if errors.Is(err, ErrInvalidSignature) {
			return response.Error(c, fiber.StatusUnauthorized, "INVALID_SIGNATURE", "Invalid Stripe signature")
		}
		if errors.Is(err, ErrTransactionNotFound) {
			return response.Error(c, fiber.StatusNotFound, "TRANSACTION_NOT_FOUND", "Order ID not recognized")
		}
		return response.Error(c, fiber.StatusBadRequest, "WEBHOOK_FAILED", err.Error())
	}

	return response.Success(c, fiber.StatusOK, fiber.Map{
		"status":   "processed",
		"order_id": tx.OrderID,
		"state":    tx.Status,
	})
}
