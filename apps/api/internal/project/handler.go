package project

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"streampulse/internal/response"
	"streampulse/internal/validator"
)

type CreateProjectRequest struct {
	Name string `json:"name" validate:"required,min=1,max=100" example:"My Web App"`
}

type ProjectResponse struct {
	ID        string `json:"id" example:"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"`
	Name      string `json:"name" example:"My Web App"`
	CreatedAt string `json:"created_at" example:"2026-10-14T12:00:00Z"`
	APIKey    string `json:"api_key,omitempty" example:"sp_live_abcdef123456_7890abcdef"`
}

type Handler struct {
	service   Service
	validator *validator.CustomValidator
	logger    *slog.Logger
}

func NewHandler(service Service, v *validator.CustomValidator, logger *slog.Logger) *Handler {
	return &Handler{
		service:   service,
		validator: v,
		logger:    logger,
	}
}

// CreateProject godoc
// @Summary Create a new analytics project
// @Description Creates a new project and returns the initial raw ingestion API key (shown only once)
// @Tags projects
// @Accept json
// @Produce json
// @Param request body CreateProjectRequest true "Project details"
// @Success 201 {object} ProjectResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/projects [post]
func (h *Handler) CreateProject(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	var req CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "Invalid request body")
	}

	if errs := h.validator.Validate(req); len(errs) > 0 {
		var details []response.ErrorDetail
		for _, e := range errs {
			details = append(details, response.ErrorDetail{
				Field:   e.Field,
				Message: e.Message,
			})
		}
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "Validation failed", details...)
	}

	project, err := h.service.Create(c.UserContext(), userID, req.Name)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", err.Error())
	}

	return response.Success(c, fiber.StatusCreated, ProjectResponse{
		ID:        project.ID.String(),
		Name:      project.Name,
		CreatedAt: project.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		APIKey:    project.APIKey,
	})
}

// ListProjects godoc
// @Summary List projects
// @Description Returns all projects owned by the currently authenticated user
// @Tags projects
// @Produce json
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/projects [get]
func (h *Handler) ListProjects(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	projects, err := h.service.List(c.UserContext(), userID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list projects")
	}

	return response.Success(c, fiber.StatusOK, projects)
}

// GetProject godoc
// @Summary Get project details
// @Description Returns project details by ID for the owner (never returns API key hash)
// @Tags projects
// @Produce json
// @Param projectID path string true "Project UUID"
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/projects/{projectID} [get]
func (h *Handler) GetProject(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	projectIDStr := c.Params("projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	project, err := h.service.Get(c.UserContext(), userID, projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
	if project == nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	return response.Success(c, fiber.StatusOK, project)
}

// RotateKey godoc
// @Summary Rotate project API key
// @Description Revokes active API keys for project and generates a brand new key
// @Tags projects
// @Produce json
// @Param projectID path string true "Project UUID"
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/projects/{projectID}/rotate-key [post]
func (h *Handler) RotateKey(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	projectIDStr := c.Params("projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	proj, newKey, err := h.service.RotateKey(c.UserContext(), userID, projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to rotate API key: "+err.Error())
	}

	return response.Success(c, fiber.StatusOK, fiber.Map{
		"project": proj,
		"api_key": newKey,
	})
}
