package goauth

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
)

type twoFactorPasswordRequest struct {
	Password string `json:"password"`
}

type twoFactorCodeRequest struct {
	Code string `json:"code"`
}

// TwoFactorEnable generates a TOTP secret and backup codes for an authenticated user.
func (h *Handler) TwoFactorEnable(c *fiber.Ctx) error {
	if h.pool == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"code": "SERVICE_UNAVAILABLE", "message": "Database unavailable"})
	}
	sess, err := h.client.ValidateSession(c.Get("Cookie"))
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"code": "SERVICE_UNAVAILABLE", "message": "Authentication service unavailable"})
	}
	if !sess.Authenticated {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": "UNAUTHORIZED", "message": "Unauthorized"})
	}

	var req twoFactorPasswordRequest
	if err := c.BodyParser(&req); err != nil || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_BODY", "message": "Password is required."})
	}

	ctx := c.UserContext()
	var twoFactorEnabled bool
	var storedHash string
	err = h.pool.QueryRow(ctx, `
		SELECT u."twoFactorEnabled", a.password
		FROM "user" u
		JOIN "account" a ON a."userId" = u.id AND a."providerId" = 'credential'
		WHERE u.id = $1
		LIMIT 1
	`, sess.User.ID).Scan(&twoFactorEnabled, &storedHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "CREDENTIAL_ACCOUNT_NOT_FOUND", "message": "Credential account not found."})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to verify account"})
	}

	if !VerifyPassword(req.Password, storedHash) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_PASSWORD", "message": "Invalid password."})
	}
	if twoFactorEnabled {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "TOTP_ALREADY_ENABLED", "message": "Two-factor authentication is already enabled."})
	}

	secret, err := generateTOTPSecret()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to generate TOTP secret"})
	}
	backupCodes, err := generateBackupCodes()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to generate backup codes"})
	}

	encSecret, err := encryptSecret(secret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to encrypt TOTP secret"})
	}
	backupJSON, _ := json.Marshal(backupCodes)
	encBackup, err := encryptSecret(string(backupJSON))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to encrypt backup codes"})
	}

	tfID, _ := randomHexID(16)
	if _, err := h.pool.Exec(ctx, `
		DELETE FROM "twoFactor" WHERE "userId" = $1
	`, sess.User.ID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to reset two-factor state"})
	}
	if _, err := h.pool.Exec(ctx, `
		INSERT INTO "twoFactor" (id, secret, "backupCodes", "userId", verified, "failedVerificationCount", "lockedUntil")
		VALUES ($1, $2, $3, $4, false, 0, NULL)
	`, tfID, encSecret, encBackup, sess.User.ID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to save two-factor setup"})
	}

	return c.JSON(fiber.Map{
		"totpURI":     buildTOTPURI(sess.User.Email, secret),
		"backupCodes": backupCodes,
	})
}

// TwoFactorVerifyTOTP verifies a 6-digit TOTP code for either setup completion or sign-in challenge.
func (h *Handler) TwoFactorVerifyTOTP(c *fiber.Ctx) error {
	if h.pool == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"code": "SERVICE_UNAVAILABLE", "message": "Database unavailable"})
	}

	var req twoFactorCodeRequest
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Code) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_BODY", "message": "Verification code is required."})
	}

	userID, isChallenge, err := h.resolveTwoFactorUser(c)
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"code": "SERVICE_UNAVAILABLE", "message": "Authentication service unavailable"})
	}
	if userID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": "UNAUTHORIZED", "message": "Unauthorized"})
	}

	ctx := c.UserContext()
	var encSecret string
	var failCount int
	var lockedUntil *time.Time
	err = h.pool.QueryRow(ctx, `
		SELECT secret, COALESCE("failedVerificationCount", 0), "lockedUntil"
		FROM "twoFactor"
		WHERE "userId" = $1
		LIMIT 1
	`, userID).Scan(&encSecret, &failCount, &lockedUntil)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_CODE", "message": "Two-factor authentication is not configured."})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to load two-factor configuration"})
	}

	now := time.Now().UTC()
	if lockedUntil != nil && now.Before(*lockedUntil) {
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"code": "TOO_MANY_REQUESTS", "message": "Too many failed attempts. Please try again later."})
	}

	secret, err := decryptSecret(encSecret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to decrypt two-factor secret"})
	}

	if !verifyTOTPCode(secret, req.Code, now) {
		newCount := failCount + 1
		var lockTime *time.Time
		if newCount >= maxTwoFactorFail {
			t := now.Add(twoFactorLockTTL)
			lockTime = &t
		}
		_, _ = h.pool.Exec(ctx, `
			UPDATE "twoFactor"
			SET "failedVerificationCount" = $1, "lockedUntil" = $2
			WHERE "userId" = $3
		`, newCount, lockTime, userID)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_CODE", "message": "Invalid two-factor code."})
	}

	_, _ = h.pool.Exec(ctx, `
		UPDATE "twoFactor"
		SET verified = true, "failedVerificationCount" = 0, "lockedUntil" = NULL
		WHERE "userId" = $1
	`, userID)
	_, _ = h.pool.Exec(ctx, `
		UPDATE "user" SET "twoFactorEnabled" = true, "updatedAt" = NOW() WHERE id = $1
	`, userID)

	if isChallenge {
		return h.completeTwoFactorChallenge(c, userID)
	}
	return c.JSON(fiber.Map{"status": true})
}

// TwoFactorVerifyBackupCode verifies a one-time backup code for 2FA challenge or authenticated session.
func (h *Handler) TwoFactorVerifyBackupCode(c *fiber.Ctx) error {
	if h.pool == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"code": "SERVICE_UNAVAILABLE", "message": "Database unavailable"})
	}

	var req twoFactorCodeRequest
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Code) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_BODY", "message": "Backup code is required."})
	}

	userID, isChallenge, err := h.resolveTwoFactorUser(c)
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"code": "SERVICE_UNAVAILABLE", "message": "Authentication service unavailable"})
	}
	if userID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": "UNAUTHORIZED", "message": "Unauthorized"})
	}

	ctx := c.UserContext()
	var encBackup string
	err = h.pool.QueryRow(ctx, `
		SELECT "backupCodes" FROM "twoFactor" WHERE "userId" = $1 LIMIT 1
	`, userID).Scan(&encBackup)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_CODE", "message": "Two-factor authentication is not configured."})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to load backup codes"})
	}

	plainBackup, err := decryptSecret(encBackup)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to decrypt backup codes"})
	}

	var codes []string
	if err := json.Unmarshal([]byte(plainBackup), &codes); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Invalid backup code store"})
	}

	candidate := strings.ToUpper(strings.TrimSpace(req.Code))
	matchedIdx := -1
	for i, code := range codes {
		if subtle.ConstantTimeCompare([]byte(candidate), []byte(strings.ToUpper(code))) == 1 {
			matchedIdx = i
			break
		}
	}
	if matchedIdx == -1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_CODE", "message": "Invalid backup code."})
	}

	remaining := make([]string, 0, len(codes)-1)
	remaining = append(remaining, codes[:matchedIdx]...)
	remaining = append(remaining, codes[matchedIdx+1:]...)
	updatedJSON, _ := json.Marshal(remaining)
	encUpdated, err := encryptSecret(string(updatedJSON))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to update backup codes"})
	}
	_, _ = h.pool.Exec(ctx, `
		UPDATE "twoFactor" SET "backupCodes" = $1, "failedVerificationCount" = 0, "lockedUntil" = NULL WHERE "userId" = $2
	`, encUpdated, userID)

	if isChallenge {
		return h.completeTwoFactorChallenge(c, userID)
	}
	return c.JSON(fiber.Map{"status": true})
}

// TwoFactorDisable verifies the user's password and disables 2FA.
func (h *Handler) TwoFactorDisable(c *fiber.Ctx) error {
	if h.pool == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"code": "SERVICE_UNAVAILABLE", "message": "Database unavailable"})
	}
	sess, err := h.client.ValidateSession(c.Get("Cookie"))
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"code": "SERVICE_UNAVAILABLE", "message": "Authentication service unavailable"})
	}
	if !sess.Authenticated {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": "UNAUTHORIZED", "message": "Unauthorized"})
	}

	var req twoFactorPasswordRequest
	if err := c.BodyParser(&req); err != nil || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_BODY", "message": "Password is required."})
	}

	ctx := c.UserContext()
	var storedHash string
	err = h.pool.QueryRow(ctx, `
		SELECT a.password
		FROM "account" a
		WHERE a."userId" = $1 AND a."providerId" = 'credential'
		LIMIT 1
	`, sess.User.ID).Scan(&storedHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "CREDENTIAL_ACCOUNT_NOT_FOUND", "message": "Credential account not found."})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to verify password"})
	}

	if !VerifyPassword(req.Password, storedHash) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_PASSWORD", "message": "Invalid password."})
	}

	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to disable two-factor authentication"})
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM "twoFactor" WHERE "userId" = $1`, sess.User.ID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to remove two-factor configuration"})
	}
	if _, err := tx.Exec(ctx, `UPDATE "user" SET "twoFactorEnabled" = false, "updatedAt" = NOW() WHERE id = $1`, sess.User.ID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to update user"})
	}
	if err := tx.Commit(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to commit two-factor disable"})
	}

	return c.JSON(fiber.Map{"status": true})
}

func (h *Handler) resolveTwoFactorUser(c *fiber.Ctx) (userID string, isChallenge bool, err error) {
	if challengeVal := c.Cookies(twoFactorCookie); challengeVal != "" {
		if uid, ok := verifyTwoFactorCookie(challengeVal, time.Now().UTC()); ok {
			return uid, true, nil
		}
	}
	sess, err := h.client.ValidateSession(c.Get("Cookie"))
	if err != nil {
		return "", false, err
	}
	if !sess.Authenticated {
		return "", false, nil
	}
	return sess.User.ID, false, nil
}

func (h *Handler) completeTwoFactorChallenge(c *fiber.Ctx, userID string) error {
	ctx := c.UserContext()
	var name, email, role string
	if err := h.pool.QueryRow(ctx, `SELECT name, email, role FROM "user" WHERE id = $1 LIMIT 1`, userID).Scan(&name, &email, &role); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to load user"})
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

	h.clearTwoFactorCookie(c)
	h.setSessionCookie(c, token, expiresAt)
	return c.JSON(fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":    userID,
			"name":  name,
			"email": email,
			"role":  role,
		},
	})
}

func (h *Handler) setTwoFactorCookie(c *fiber.Ctx, userID string) {
	exp := time.Now().UTC().Add(twoFactorTTL)
	c.Cookie(&fiber.Cookie{
		Name:     twoFactorCookie,
		Value:    signTwoFactorCookie(userID, exp),
		Path:     "/",
		Expires:  exp,
		HTTPOnly: true,
		Secure:   h.cookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
	})
}

func (h *Handler) clearTwoFactorCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     twoFactorCookie,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HTTPOnly: true,
		Secure:   h.cookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
	})
}
