package goauth

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

func TestTOTPSecretEncryptDecryptAndVerify(t *testing.T) {
	t.Setenv("BETTER_AUTH_SECRET", "test-secret-for-2fa-encryption-32bytes!")

	secret, err := generateTOTPSecret()
	if err != nil {
		t.Fatalf("generateTOTPSecret: %v", err)
	}
	if secret == "" {
		t.Fatal("expected non-empty secret")
	}

	enc, err := encryptSecret(secret)
	if err != nil {
		t.Fatalf("encryptSecret: %v", err)
	}
	if !strings.HasPrefix(enc, "v1:") || strings.Contains(enc, secret) {
		t.Fatalf("expected encrypted v1 payload not containing plaintext secret")
	}

	dec, err := decryptSecret(enc)
	if err != nil {
		t.Fatalf("decryptSecret: %v", err)
	}
	if dec != secret {
		t.Fatalf("decrypted secret mismatch: got %q want %q", dec, secret)
	}

	uri := buildTOTPURI("alice@example.com", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/Kinetiq:alice@example.com?") || !strings.Contains(uri, "secret="+secret) {
		t.Fatalf("unexpected totpURI: %q", uri)
	}

	now := time.Unix(1700000000, 0).UTC()
	code, err := generateTOTPCode(secret, now)
	if err != nil {
		t.Fatalf("generateTOTPCode: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("expected 6-digit code, got %q", code)
	}
	if !verifyTOTPCode(secret, code, now) {
		t.Fatal("expected current TOTP code to verify")
	}
	if !verifyTOTPCode(secret, code, now.Add(30*time.Second)) {
		t.Fatal("expected TOTP code within +1 step skew to verify")
	}
	if verifyTOTPCode(secret, "000000", now) && code != "000000" {
		t.Fatal("expected invalid TOTP code to fail")
	}
	if verifyTOTPCode(secret, "12345", now) {
		t.Fatal("expected short TOTP code to fail")
	}
}

func TestBackupCodesGeneration(t *testing.T) {
	codes, err := generateBackupCodes()
	if err != nil {
		t.Fatalf("generateBackupCodes: %v", err)
	}
	if len(codes) != backupCodeCount {
		t.Fatalf("expected %d backup codes, got %d", backupCodeCount, len(codes))
	}
	seen := make(map[string]bool, len(codes))
	for _, c := range codes {
		if len(c) != 9 || c[4] != '-' {
			t.Fatalf("unexpected backup code format: %q", c)
		}
		if seen[c] {
			t.Fatalf("duplicate backup code generated: %q", c)
		}
		seen[c] = true
	}
}

func TestTwoFactorCookieSignAndVerify(t *testing.T) {
	t.Setenv("BETTER_AUTH_SECRET", "test-cookie-secret")
	now := time.Now().UTC()
	val := signTwoFactorCookie("user-123", now.Add(5*time.Minute))

	uid, ok := verifyTwoFactorCookie(val, now)
	if !ok || uid != "user-123" {
		t.Fatalf("expected valid cookie for user-123, got ok=%v uid=%q", ok, uid)
	}

	if _, ok := verifyTwoFactorCookie(val, now.Add(10*time.Minute)); ok {
		t.Fatal("expected expired cookie to fail")
	}

	if _, ok := verifyTwoFactorCookie(val+"tamper", now); ok {
		t.Fatal("expected tampered cookie to fail")
	}
}

func TestTwoFactorRoutesWithoutDB(t *testing.T) {
	h := NewHandler(nil, slog.New(slog.NewTextHandler(io.Discard, nil)), false)
	app := fiber.New()
	h.RegisterRoutes(app)

	routes := []string{
		"/api/auth/two-factor/enable",
		"/api/auth/two-factor/verify-totp",
		"/api/auth/two-factor/verify-backup-code",
		"/api/auth/two-factor/disable",
	}
	for _, path := range routes {
		req := httptest.NewRequest("POST", path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if resp.StatusCode != fiber.StatusServiceUnavailable {
			t.Fatalf("%s: expected 503 without DB, got %d", path, resp.StatusCode)
		}
	}
}
