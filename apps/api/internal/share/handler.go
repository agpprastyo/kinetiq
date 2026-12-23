package share

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"kinetiq/internal/analytics"
	"kinetiq/internal/annotation"
	"kinetiq/internal/response"
)

const (
	publicCacheTTL     = 45 * time.Second
	publicRateLimitMax = 60
	publicRateWindow   = time.Minute
)

var validSlugRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{4,62}[a-z0-9]$`)

// ProjectAccessFunc checks userID's access to projectID and returns their role.
type ProjectAccessFunc func(ctx context.Context, userID string, projectID uuid.UUID) (string, error)

type Handler struct {
	repo           Repository
	projectAccess  ProjectAccessFunc
	analyticsSvc   analytics.Service
	annotationRepo annotation.Repository
	redis          *redis.Client
	logger         *slog.Logger
}

func NewHandler(
	repo Repository,
	projectAccess ProjectAccessFunc,
	analyticsSvc analytics.Service,
	annotationRepo annotation.Repository,
	rdb *redis.Client,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		repo:           repo,
		projectAccess:  projectAccess,
		analyticsSvc:   analyticsSvc,
		annotationRepo: annotationRepo,
		redis:          rdb,
		logger:         logger,
	}
}

type createRequest struct {
	Title           string  `json:"title"`
	Slug            string  `json:"slug"`
	Range           string  `json:"range"`
	ShowTopEvents   *bool   `json:"show_top_events"`
	ShowVolume      *bool   `json:"show_volume"`
	ShowAnnotations *bool   `json:"show_annotations"`
	ExpiresInHours  *int    `json:"expires_in_hours"`
	ExpiresAt       *string `json:"expires_at"`
}

func (h *Handler) ListShares(c *fiber.Ctx) error {
	projectID, ok, err := h.authorizeMember(c, false)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}

	items, err := h.repo.ListByProject(c.UserContext(), projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list shared dashboards")
	}
	return response.Success(c, fiber.StatusOK, items)
}

func (h *Handler) CreateShare(c *fiber.Ctx) error {
	projectID, ok, err := h.authorizeMember(c, true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}

	var req createRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "Invalid JSON payload")
	}

	slug := strings.ToLower(strings.TrimSpace(req.Slug))
	if slug == "" {
		var genErr error
		slug, genErr = generateSlug()
		if genErr != nil {
			return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to generate share slug")
		}
	} else if !validSlugRegex.MatchString(slug) {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "slug must be 6-64 chars of lowercase letters, digits, '-' or '_'")
	}

	scope := ScopeConfig{
		Title:           strings.TrimSpace(req.Title),
		Range:           normalizeRange(req.Range),
		ShowTopEvents:   req.ShowTopEvents == nil || *req.ShowTopEvents,
		ShowVolume:      req.ShowVolume == nil || *req.ShowVolume,
		ShowAnnotations: req.ShowAnnotations == nil || *req.ShowAnnotations,
	}.WithDefaults()
	if len(scope.Title) > 120 {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "title must be at most 120 characters")
	}

	var expiresAt *time.Time
	if req.ExpiresAt != nil && strings.TrimSpace(*req.ExpiresAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(*req.ExpiresAt))
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "expires_at must be an RFC3339 timestamp")
		}
		utc := parsed.UTC()
		expiresAt = &utc
	} else if req.ExpiresInHours != nil && *req.ExpiresInHours > 0 {
		t := time.Now().UTC().Add(time.Duration(*req.ExpiresInHours) * time.Hour)
		expiresAt = &t
	}

	sum := sha256.Sum256([]byte(slug))
	tokenHash := hex.EncodeToString(sum[:])

	created, err := h.repo.Create(c.UserContext(), projectID, slug, tokenHash, scope, expiresAt)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(err.Error(), "23505") {
			return response.Error(c, fiber.StatusConflict, "SLUG_TAKEN", "This share slug is already in use")
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create shared dashboard")
	}

	return response.Success(c, fiber.StatusCreated, created)
}

func (h *Handler) RevokeShare(c *fiber.Ctx) error {
	projectID, ok, err := h.authorizeMember(c, true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}

	shareID, err := uuid.Parse(c.Params("shareID"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_SHARE_ID", "Invalid share ID")
	}

	if err := h.repo.Delete(c.UserContext(), projectID, shareID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Shared dashboard not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to revoke shared dashboard")
	}

	return response.Success(c, fiber.StatusOK, fiber.Map{"revoked": true})
}

// GetPublicData serves read-only aggregate metrics for a shared dashboard slug.
// Zero PII is returned; responses are Redis-cached (45s) and IP rate-limited.
func (h *Handler) GetPublicData(c *fiber.Ctx) error {
	slug := strings.ToLower(strings.TrimSpace(c.Params("slug")))
	if !validSlugRegex.MatchString(slug) {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Shared dashboard not found")
	}

	ctx := c.UserContext()
	if !h.allowPublicRateLimit(ctx, c.IP()) {
		return response.Error(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "Too many requests, please try again shortly")
	}

	cacheKey := "public_dashboard:" + slug
	if payload, ok := h.loadCachedPublicData(ctx, cacheKey); ok {
		return response.Success(c, fiber.StatusOK, payload)
	}

	sd, err := h.repo.GetBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Shared dashboard not found or expired")
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load shared dashboard")
	}
	if sd.ExpiresAt != nil && sd.ExpiresAt.Before(time.Now().UTC()) {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Shared dashboard expired")
	}

	scope := sd.ScopeConfig.WithDefaults()
	from, to, interval := resolveRange(scope.Range)

	sum, err := h.analyticsSvc.GetSummary(ctx, sd.ProjectID, from, to, analytics.QueryOptions{})
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load dashboard summary")
	}

	payload := PublicDashboardData{
		Slug:    sd.Slug,
		Title:   scope.Title,
		Range:   scope.Range,
		From:    from.Format(time.RFC3339),
		To:      to.Format(time.RFC3339),
		Summary: sum,
	}
	h.populatePublicSections(ctx, sd.ProjectID, scope, from, to, interval, &payload)
	h.storeCachedPublicData(ctx, cacheKey, &payload)

	return response.Success(c, fiber.StatusOK, payload)
}

func (h *Handler) loadCachedPublicData(ctx context.Context, cacheKey string) (*PublicDashboardData, bool) {
	if h.redis == nil {
		return nil, false
	}
	cached, err := h.redis.Get(ctx, cacheKey).Bytes()
	if err != nil || len(cached) == 0 {
		return nil, false
	}
	var payload PublicDashboardData
	if json.Unmarshal(cached, &payload) != nil {
		return nil, false
	}
	payload.Cached = true
	return &payload, true
}

func (h *Handler) storeCachedPublicData(ctx context.Context, cacheKey string, payload *PublicDashboardData) {
	if h.redis == nil {
		return
	}
	if encoded, err := json.Marshal(payload); err == nil {
		_ = h.redis.Set(ctx, cacheKey, encoded, publicCacheTTL).Err()
	}
}

func (h *Handler) populatePublicSections(ctx context.Context, projectID uuid.UUID, scope ScopeConfig, from, to time.Time, interval string, payload *PublicDashboardData) {
	if scope.ShowVolume {
		if vol, err := h.analyticsSvc.GetVolume(ctx, projectID, from, to, interval, analytics.QueryOptions{}); err == nil {
			payload.Volume = vol
		}
	}
	if scope.ShowTopEvents {
		if top, err := h.analyticsSvc.GetTopEvents(ctx, projectID, from, to, 10, analytics.QueryOptions{}); err == nil && top != nil {
			payload.TopEvents = top.Items
		}
	}
	if scope.ShowAnnotations && h.annotationRepo != nil {
		if anns, err := h.annotationRepo.List(ctx, projectID, from, to); err == nil {
			payload.Annotations = anns
		}
	}
}

func (h *Handler) authorizeMember(c *fiber.Ctx, requireAdmin bool) (uuid.UUID, bool, error) {
	projectID, err := uuid.Parse(c.Params("projectID"))
	if err != nil {
		return uuid.Nil, false, response.Error(c, fiber.StatusBadRequest, "INVALID_PROJECT_ID", "Invalid project ID")
	}

	userID, ok := c.Locals("userID").(string)
	if !ok || strings.TrimSpace(userID) == "" {
		return uuid.Nil, false, response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	role, err := h.projectAccess(c.UserContext(), userID, projectID)
	if err != nil {
		return uuid.Nil, false, response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	if requireAdmin && role != "owner" && role != "admin" {
		return uuid.Nil, false, response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "Only project owners or admins can manage shared dashboards")
	}
	return projectID, true, nil
}

func (h *Handler) allowPublicRateLimit(ctx context.Context, ip string) bool {
	if h.redis == nil {
		return true
	}
	key := "rl:pub_dash:" + ip
	count, err := h.redis.Incr(ctx, key).Result()
	if err != nil {
		return true
	}
	if count == 1 {
		_ = h.redis.Expire(ctx, key, publicRateWindow).Err()
	}
	return count <= publicRateLimitMax
}

func generateSlug() (string, error) {
	buf := make([]byte, 10)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "pub_" + hex.EncodeToString(buf), nil
}

func normalizeRange(r string) string {
	switch strings.ToLower(strings.TrimSpace(r)) {
	case "24h", "7d", "30d":
		return strings.ToLower(strings.TrimSpace(r))
	default:
		return "7d"
	}
}

func resolveRange(r string) (from, to time.Time, interval string) {
	to = time.Now().UTC()
	switch normalizeRange(r) {
	case "24h":
		return to.Add(-24 * time.Hour), to, "hour"
	case "30d":
		return to.Add(-30 * 24 * time.Hour), to, "day"
	default:
		return to.Add(-7 * 24 * time.Hour), to, "day"
	}
}
