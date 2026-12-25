package goauth

import (
	"errors"
	"log/slog"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const minPasswordLength = 12

var simpleEmailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// Handler serves Go-native /api/auth/*, /api/setup/*, and /api/v1/auth/providers endpoints.
type Handler struct {
	pool         *pgxpool.Pool
	client       *Client
	logger       *slog.Logger
	cookieSecure bool
}

// NewHandler creates a Go-native auth HTTP handler.
func NewHandler(pool *pgxpool.Pool, logger *slog.Logger, cookieSecure bool) *Handler {
	return &Handler{
		pool:         pool,
		client:       NewClient(pool),
		logger:       logger,
		cookieSecure: cookieSecure,
	}
}

// RegisterRoutes mounts Go-native auth and setup endpoints onto the Fiber app.
func (h *Handler) RegisterRoutes(app *fiber.App) {
	authGroup := app.Group("/api/auth")
	authGroup.Post("/sign-up/email", h.SignUpEmail)
	authGroup.Post("/sign-in/email", h.SignInEmail)
	authGroup.Post("/sign-out", h.SignOut)
	authGroup.Get("/get-session", h.GetSession)
	authGroup.Post("/two-factor/enable", h.TwoFactorEnable)
	authGroup.Post("/two-factor/verify-totp", h.TwoFactorVerifyTOTP)
	authGroup.Post("/two-factor/verify-backup-code", h.TwoFactorVerifyBackupCode)
	authGroup.Post("/two-factor/disable", h.TwoFactorDisable)

	setupGroup := app.Group("/api/setup")
	setupGroup.Get("/status", h.SetupStatus)
	setupGroup.Post("/", h.SetupInitialize)

	v1SetupGroup := app.Group("/api/v1/setup")
	v1SetupGroup.Get("/status", h.SetupStatus)
	v1SetupGroup.Post("/", h.SetupInitialize)

	app.Get("/api/v1/auth/providers", h.GetProviders)
}

type authEmailRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type setupRequest struct {
	Name          string `json:"name"`
	Email         string `json:"email"`
	Password      string `json:"password"`
	WorkspaceName string `json:"workspaceName"`
	AppURL        string `json:"appUrl"`
	Timezone      string `json:"timezone"`
}

// ValidateSetupInput validates first-run setup parameters matching apps/auth/src/setup.ts.
func ValidateSetupInput(req setupRequest) (setupRequest, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.WorkspaceName = strings.TrimSpace(req.WorkspaceName)
	req.AppURL = strings.TrimRight(strings.TrimSpace(req.AppURL), "/")
	req.Timezone = strings.TrimSpace(req.Timezone)
	if req.Timezone == "" {
		req.Timezone = "UTC"
	}

	if req.Name == "" || len(req.Name) > 100 {
		return setupRequest{}, errors.New("name is required (max 100 characters)")
	}
	if !simpleEmailRe.MatchString(req.Email) || len(req.Email) > 254 {
		return setupRequest{}, errors.New("a valid email is required")
	}
	if len(req.Password) < minPasswordLength || len(req.Password) > 128 {
		return setupRequest{}, errors.New("password must be 12-128 characters")
	}
	if req.WorkspaceName == "" || len(req.WorkspaceName) > 100 {
		return setupRequest{}, errors.New("workspace name is required (max 100 characters)")
	}
	u, err := url.Parse(req.AppURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return setupRequest{}, errors.New("app URL must be a valid http(s) URL")
	}
	if _, err := time.LoadLocation(req.Timezone); err != nil {
		return setupRequest{}, errors.New("timezone is not a valid IANA timezone")
	}
	return req, nil
}

func (h *Handler) setSessionCookie(c *fiber.Ctx, token string, expiresAt time.Time) {
	c.Cookie(&fiber.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HTTPOnly: true,
		Secure:   h.cookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
	})
}

func (h *Handler) clearSessionCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HTTPOnly: true,
		Secure:   h.cookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
	})
}

// GetProviders returns enabled OAuth providers (disabled in Go-native standalone mode).
func (h *Handler) GetProviders(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"google": false, "github": false})
}

// GetSession returns the current Better Auth-compatible session + user or null.
func (h *Handler) GetSession(c *fiber.Ctx) error {
	res, err := h.client.ValidateSession(c.Get("Cookie"))
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"message": "Authentication service unavailable"})
	}
	if !res.Authenticated {
		return c.JSON(nil)
	}
	return c.JSON(fiber.Map{
		"user": fiber.Map{
			"id":    res.User.ID,
			"email": res.User.Email,
			"role":  res.User.Role,
		},
		"session": fiber.Map{
			"expiresAt":            res.Session.ExpiresAt,
			"activeOrganizationId": res.Session.ActiveOrganizationID,
		},
	})
}

// SignUpEmail creates a user, credential account, and session.
func (h *Handler) SignUpEmail(c *fiber.Ctx) error {
	var req authEmailRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_BODY", "message": "Invalid JSON payload"})
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		req.Name = strings.Split(req.Email, "@")[0]
	}
	if !simpleEmailRe.MatchString(req.Email) || len(req.Password) < 8 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "VALIDATION_ERROR", "message": "Valid email and password (min 8 chars) are required."})
	}
	if h.pool == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"code": "SERVICE_UNAVAILABLE", "message": "Database unavailable"})
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to process credentials"})
	}

	userID, _ := randomHexID(16)
	accountID, _ := randomHexID(16)
	sessionID, _ := randomHexID(16)
	token, _ := randomHexID(32)
	expiresAt := time.Now().UTC().Add(defaultSessionTTL)

	ctx := c.UserContext()
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to create account"})
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO "user" (id, name, email, "emailVerified", role, "createdAt", "updatedAt")
		VALUES ($1, $2, $3, false, 'owner', NOW(), NOW())
	`, userID, req.Name, req.Email); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"code": "USER_ALREADY_EXISTS", "message": "User already exists."})
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO "account" (id, "accountId", "providerId", "userId", password, "createdAt", "updatedAt")
		VALUES ($1, $2, 'credential', $3, $4, NOW(), NOW())
	`, accountID, userID, userID, hash); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to create credential account"})
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO "session" (id, token, "expiresAt", "userId", "ipAddress", "userAgent", "createdAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
	`, sessionID, token, expiresAt, userID, c.IP(), c.Get("User-Agent")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to create session"})
	}

	if err := tx.Commit(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to commit sign-up"})
	}

	h.setSessionCookie(c, token, expiresAt)
	return c.JSON(fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":    userID,
			"name":  req.Name,
			"email": req.Email,
			"role":  "owner",
		},
	})
}

// SignInEmail verifies credentials and issues a session cookie.
func (h *Handler) SignInEmail(c *fiber.Ctx) error {
	var req authEmailRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_BODY", "message": "Invalid JSON payload"})
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_BODY", "message": "Email and password are required."})
	}
	if h.pool == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"code": "SERVICE_UNAVAILABLE", "message": "Database unavailable"})
	}

	ctx := c.UserContext()
	var userID, name, role, storedHash string
	var banned, twoFactorEnabled bool
	err := h.pool.QueryRow(ctx, `
		SELECT u.id, u.name, u.role, u.banned, COALESCE(u."twoFactorEnabled", false), a.password
		FROM "user" u
		JOIN "account" a ON a."userId" = u.id AND a."providerId" = 'credential'
		WHERE u.email = $1
		LIMIT 1
	`, req.Email).Scan(&userID, &name, &role, &banned, &twoFactorEnabled, &storedHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": "INVALID_EMAIL_OR_PASSWORD", "message": "Invalid email or password."})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Unable to sign in"})
	}

	if banned || !VerifyPassword(req.Password, storedHash) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": "INVALID_EMAIL_OR_PASSWORD", "message": "Invalid email or password."})
	}

	if twoFactorEnabled {
		h.setTwoFactorCookie(c, userID)
		return c.JSON(fiber.Map{
			"twoFactorRedirect": true,
		})
	}

	var activeOrgID *string
	_ = h.pool.QueryRow(ctx, `SELECT "organizationId" FROM "member" WHERE "userId" = $1 ORDER BY "createdAt" ASC LIMIT 1`, userID).Scan(&activeOrgID)

	sessionID, _ := randomHexID(16)
	token, _ := randomHexID(32)
	expiresAt := time.Now().UTC().Add(defaultSessionTTL)

	if _, err := h.pool.Exec(ctx, `
		INSERT INTO "session" (id, token, "expiresAt", "userId", "activeOrganizationId", "ipAddress", "userAgent", "createdAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
	`, sessionID, token, expiresAt, userID, activeOrgID, c.IP(), c.Get("User-Agent")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to create session"})
	}

	h.setSessionCookie(c, token, expiresAt)
	return c.JSON(fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":    userID,
			"name":  name,
			"email": req.Email,
			"role":  role,
		},
	})
}

// SignOut deletes the active session and clears the cookie.
func (h *Handler) SignOut(c *fiber.Ctx) error {
	if tok := ExtractSessionToken(c.Get("Cookie")); tok != "" && h.pool != nil {
		_, _ = h.pool.Exec(c.UserContext(), `DELETE FROM "session" WHERE token = $1`, tok)
	}
	h.clearSessionCookie(c)
	return c.JSON(fiber.Map{"success": true})
}

// SetupStatus reports whether an admin user already exists.
func (h *Handler) SetupStatus(c *fiber.Ctx) error {
	if h.pool == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": fiber.Map{"message": "Database unavailable"}})
	}
	var exists bool
	if err := h.pool.QueryRow(c.UserContext(), `SELECT EXISTS (SELECT 1 FROM "user" LIMIT 1)`).Scan(&exists); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Failed to check setup status"}})
	}
	return c.JSON(fiber.Map{"initialized": exists, "is_setup_completed": exists})
}

// SetupInitialize atomically creates the first admin user, workspace organization, and session.
func (h *Handler) SetupInitialize(c *fiber.Ctx) error {
	if h.pool == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": fiber.Map{"message": "Database unavailable"}})
	}

	var raw setupRequest
	if err := c.BodyParser(&raw); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fiber.Map{"message": "Invalid JSON payload."}})
	}
	req, err := ValidateSetupInput(raw)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fiber.Map{"message": err.Error()}})
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Unable to initialize instance."}})
	}

	ctx := c.UserContext()
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Unable to initialize instance."}})
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Serialize concurrent first-run setup calls
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(74291042)`); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Unable to initialize instance."}})
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM "user" LIMIT 1)`).Scan(&exists); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Unable to initialize instance."}})
	}
	if exists {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": fiber.Map{"message": "Instance is already set up."}})
	}

	userID, _ := randomHexID(16)
	accountID, _ := randomHexID(16)
	orgID, _ := randomHexID(16)
	memberID, _ := randomHexID(16)
	sessionID, _ := randomHexID(16)
	token, _ := randomHexID(32)
	expiresAt := time.Now().UTC().Add(defaultSessionTTL)
	slug := strings.ToLower(strings.ReplaceAll(req.WorkspaceName, " ", "-")) + "-" + orgID[:6]

	if _, err := tx.Exec(ctx, `
		INSERT INTO "user" (id, name, email, "emailVerified", role, "createdAt", "updatedAt")
		VALUES ($1, $2, $3, true, 'owner', NOW(), NOW())
	`, userID, req.Name, req.Email); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Unable to initialize instance."}})
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO "account" (id, "accountId", "providerId", "userId", password, "createdAt", "updatedAt")
		VALUES ($1, $2, 'credential', $3, $4, NOW(), NOW())
	`, accountID, userID, userID, hash); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Unable to initialize instance."}})
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO "organization" (id, name, slug, "createdAt")
		VALUES ($1, $2, $3, NOW())
	`, orgID, req.WorkspaceName, slug); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Unable to initialize instance."}})
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO "member" (id, "organizationId", "userId", role, "createdAt")
		VALUES ($1, $2, $3, 'owner', NOW())
	`, memberID, orgID, userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Unable to initialize instance."}})
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO "session" (id, token, "expiresAt", "userId", "activeOrganizationId", "ipAddress", "userAgent", "createdAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
	`, sessionID, token, expiresAt, userID, orgID, c.IP(), c.Get("User-Agent")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Unable to initialize instance."}})
	}

	if err := tx.Commit(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{"message": "Unable to initialize instance."}})
	}

	if h.logger != nil {
		h.logger.Info("first-run setup completed via Go-native auth", slog.String("user_id", userID), slog.String("org_id", orgID))
	}
	h.setSessionCookie(c, token, expiresAt)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"initialized": true})
}
