package annotation

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/auth"
	"kinetiq/internal/response"
)

// ProjectAccessFunc checks whether userID can access projectID and returns their role.
type ProjectAccessFunc func(ctx context.Context, userID string, projectID uuid.UUID) (string, error)

type Handler struct {
	repo          Repository
	projectAccess ProjectAccessFunc
	authClient    auth.Client
	keyValidator  auth.APIKeyValidator
	logger        *slog.Logger
}

func NewHandler(
	repo Repository,
	projectAccess ProjectAccessFunc,
	authClient auth.Client,
	keyValidator auth.APIKeyValidator,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		repo:          repo,
		projectAccess: projectAccess,
		authClient:    authClient,
		keyValidator:  keyValidator,
		logger:        logger,
	}
}

type createRequest struct {
	Label      string          `json:"label"`
	Category   string          `json:"category"`
	OccurredAt string          `json:"occurred_at"`
	Metadata   json.RawMessage `json:"metadata"`
}

func (h *Handler) ListAnnotations(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectID"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_PROJECT_ID", "Invalid project ID")
	}

	userID, ok := c.Locals("userID").(string)
	if !ok || strings.TrimSpace(userID) == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	if _, err := h.projectAccess(c.UserContext(), userID, projectID); err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	now := time.Now().UTC()
	from := now.Add(-30 * 24 * time.Hour)
	to := now.Add(time.Second)

	if fromStr := strings.TrimSpace(c.Query("from")); fromStr != "" {
		parsed, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "INVALID_DATE_RANGE", "from must be an RFC3339 timestamp")
		}
		from = parsed.UTC()
	}
	if toStr := strings.TrimSpace(c.Query("to")); toStr != "" {
		parsed, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "INVALID_DATE_RANGE", "to must be an RFC3339 timestamp")
		}
		to = parsed.UTC()
	}

	if !to.After(from) {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_DATE_RANGE", "to must be after from")
	}

	items, err := h.repo.List(c.UserContext(), projectID, from, to)
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(c.UserContext(), "failed to list project annotations", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load annotations")
	}

	return response.Success(c, fiber.StatusOK, items)
}

// CreateAnnotation supports both project API key auth (Bearer / X-API-Key for CI/CD)
// and dashboard session cookie auth.
func (h *Handler) CreateAnnotation(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectID"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_PROJECT_ID", "Invalid project ID")
	}

	authorized, err := h.authorizeCreate(c, projectID)
	if err != nil {
		return err
	}
	if !authorized {
		return nil
	}

	var req createRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "Invalid JSON payload")
	}

	label := strings.TrimSpace(req.Label)
	if label == "" || len(label) > 200 {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "label is required and must be at most 200 characters")
	}

	category := strings.ToLower(strings.TrimSpace(req.Category))
	if category == "" {
		category = "deploy"
	}
	if !ValidCategories[category] {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "category must be one of: deploy, campaign, release, incident, other")
	}

	occurredAt := time.Now().UTC()
	if ts := strings.TrimSpace(req.OccurredAt); ts != "" {
		parsed, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "occurred_at must be an RFC3339 timestamp")
		}
		occurredAt = parsed.UTC()
	}

	metadata := json.RawMessage(`{}`)
	if len(req.Metadata) > 0 {
		var obj map[string]any
		if err := json.Unmarshal(req.Metadata, &obj); err != nil || obj == nil {
			return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "metadata must be a JSON object")
		}
		metadata = req.Metadata
	}

	created, err := h.repo.Create(c.UserContext(), projectID, label, category, occurredAt, metadata)
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(c.UserContext(), "failed to create project annotation", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create annotation")
	}

	return response.Success(c, fiber.StatusCreated, created)
}

func (h *Handler) DeleteAnnotation(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectID"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "Invalid project ID")
	}

	rawAnnID := c.Params("annId")
	if rawAnnID == "" {
		rawAnnID = c.Params("annotationID")
	}
	annotationID, err := uuid.Parse(rawAnnID)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "Invalid annotation ID")
	}

	userID, ok := c.Locals("userID").(string)
	if !ok || strings.TrimSpace(userID) == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Missing user context")
	}
	if _, err := h.projectAccess(c.UserContext(), userID, projectID); err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	deleted, err := h.repo.Delete(c.UserContext(), projectID, annotationID)
	if err != nil {
		if h.logger != nil {
			h.logger.ErrorContext(c.UserContext(), "failed to delete project annotation", slog.String("error", err.Error()))
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete annotation")
	}
	if !deleted {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Annotation not found")
	}

	return response.Success(c, fiber.StatusOK, fiber.Map{"deleted": true})
}

func (h *Handler) authorizeCreate(c *fiber.Ctx, projectID uuid.UUID) (bool, error) {
	rawKey := extractBearerOrAPIKey(c)
	if rawKey != "" {
		if h.keyValidator == nil {
			return false, response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "API key authentication unavailable")
		}
		keyProjectID, err := h.keyValidator.ValidateKey(c.UserContext(), rawKey)
		if err != nil {
			return false, response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Invalid API key")
		}
		if keyProjectID != projectID {
			return false, response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "API key does not belong to this project")
		}
		return true, nil
	}

	// Fallback to session cookie auth (or pre-populated Locals in unit tests)
	if userID, ok := c.Locals("userID").(string); ok && strings.TrimSpace(userID) != "" {
		if _, err := h.projectAccess(c.UserContext(), userID, projectID); err != nil {
			return false, response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
		}
		return true, nil
	}

	cookie := c.Get("Cookie")
	if strings.TrimSpace(cookie) == "" || h.authClient == nil {
		return false, response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Missing authentication credentials")
	}
	res, err := h.authClient.ValidateSession(cookie)
	if err != nil {
		return false, response.Error(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Authentication service unavailable")
	}
	if !res.Authenticated || strings.TrimSpace(res.User.ID) == "" {
		return false, response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired session")
	}
	if _, err := h.projectAccess(c.UserContext(), res.User.ID, projectID); err != nil {
		return false, response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}
	return true, nil
}

func extractBearerOrAPIKey(c *fiber.Ctx) string {
	authHeader := strings.TrimSpace(c.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	if apiKey := strings.TrimSpace(c.Get("X-API-Key")); apiKey != "" {
		return apiKey
	}
	return ""
}
