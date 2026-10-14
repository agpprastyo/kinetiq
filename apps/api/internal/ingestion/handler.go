package ingestion

import (
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"

	"streampulse/internal/auth"
	"streampulse/internal/response"
	"streampulse/internal/validator"
)

type Handler struct {
	service     Service
	keyAuth     auth.APIKeyValidator
	validator   *validator.CustomValidator
	logger      *slog.Logger
	maxBatchLen int
}

func NewHandler(
	service Service,
	keyAuth auth.APIKeyValidator,
	v *validator.CustomValidator,
	logger *slog.Logger,
	maxBatchLen int,
) *Handler {
	return &Handler{
		service:     service,
		keyAuth:     keyAuth,
		validator:   v,
		logger:      logger,
		maxBatchLen: maxBatchLen,
	}
}

// IngestEvents godoc
// @Summary Ingest one or a batch of analytics events
// @Description Accepts single event or batch, authenticates with project API key, and enqueues to Redis
// @Tags ingestion
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param Authorization header string true "Project API Key (Bearer sp_live_...)"
// @Success 202 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 503 {object} response.Response
// @Router /api/v1/ingest [post]
func (h *Handler) IngestEvents(c *fiber.Ctx) error {
	ctx := c.UserContext()

	// 1. Authenticate API Key
	authHeader := c.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid Bearer API key")
	}
	rawKey := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

	projectID, err := h.keyAuth.ValidateKey(ctx, rawKey)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Invalid API key")
	}

	// 2. Parse payload (single or batch)
	body := c.Body()
	events, err := NormalizeEvents(body)
	if err != nil || len(events) == 0 {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "Invalid event JSON payload")
	}

	// 3. Check batch limits
	if h.maxBatchLen > 0 && len(events) > h.maxBatchLen {
		return response.Error(c, fiber.StatusBadRequest, "BATCH_TOO_LARGE", "Batch size exceeds configured limit")
	}

	// 4. Atomic Validation: every event must be valid
	for idx, evt := range events {
		if errs := h.validator.Validate(evt); len(errs) > 0 {
			var details []response.ErrorDetail
			for _, e := range errs {
				details = append(details, response.ErrorDetail{
					Field:   e.Field,
					Message: e.Message,
				})
			}
			if h.logger != nil {
				h.logger.WarnContext(ctx, "ingestion batch rejected: validation failure",
					slog.Int("event_index", idx),
				)
			}
			return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "Validation failed on event", details...)
		}
	}

	// 5. Enqueue to Redis Stream
	accepted, err := h.service.EnqueueEvents(ctx, projectID, events)
	if err != nil {
		return response.Error(c, fiber.StatusServiceUnavailable, "QUEUE_UNAVAILABLE", "Queue service unavailable")
	}

	return response.Success(c, fiber.StatusAccepted, IngestResponseData{
		Status:   "accepted",
		Accepted: accepted,
		Rejected: 0,
	})
}
