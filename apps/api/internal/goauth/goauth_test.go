package goauth

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !VerifyPassword("correct-horse-battery-staple", hash) {
		t.Fatal("expected valid password to verify")
	}
	if VerifyPassword("wrong-password", hash) {
		t.Fatal("expected wrong password to fail")
	}
	if VerifyPassword("anything", "malformed-without-colon") {
		t.Fatal("expected malformed hash to fail")
	}
}

func TestExtractSessionToken(t *testing.T) {
	if got := ExtractSessionToken(""); got != "" {
		t.Fatalf("expected empty token, got %q", got)
	}
	if got := ExtractSessionToken("better-auth.session_token=" + "tok123" + ".sig456; Path=/"); got != "tok123" {
		t.Fatalf("expected tok123, got %q", got)
	}
	if got := ExtractSessionToken("__Secure-better-auth.session_token=" + "sec999"); got != "sec999" {
		t.Fatalf("expected sec999, got %q", got)
	}
}

func TestValidateSetupInput(t *testing.T) {
	valid := setupRequest{
		Name:          "Admin User",
		Email:         "ADMIN@Example.COM ",
		Password:      "super-secure-password-123",
		WorkspaceName: "Acme Corp",
		AppURL:        "https://analytics.example.com/",
		Timezone:      "Asia/Jakarta",
	}
	got, err := ValidateSetupInput(valid)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Email != "admin@example.com" || got.AppURL != "https://analytics.example.com" {
		t.Fatalf("unexpected normalized setup: %+v", got)
	}

	shortPwd := valid
	shortPwd.Password = "short"
	if _, err := ValidateSetupInput(shortPwd); err == nil {
		t.Fatal("expected error for short password")
	}

	badTZ := valid
	badTZ.Timezone = "Mars/Olympus"
	if _, err := ValidateSetupInput(badTZ); err == nil {
		t.Fatal("expected error for invalid timezone")
	}
}

func TestGoAuthRoutesWithoutDB(t *testing.T) {
	h := NewHandler(nil, slog.New(slog.NewTextHandler(io.Discard, nil)), false)
	app := fiber.New()
	h.RegisterRoutes(app)

	// 1. Providers endpoint returns 200
	resp, err := app.Test(httptest.NewRequest("GET", "/api/v1/auth/providers", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 on /api/v1/auth/providers, got %d", resp.StatusCode)
	}

	// 2. get-session without cookie returns null
	sessResp, err := app.Test(httptest.NewRequest("GET", "/api/auth/get-session", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(sessResp.Body)
	if sessResp.StatusCode != fiber.StatusOK || strings.TrimSpace(string(body)) != "null" {
		t.Fatalf("expected 200 null on get-session without cookie, got %d %q", sessResp.StatusCode, string(body))
	}

	// 3. sign-in with missing fields returns 400
	req := httptest.NewRequest("POST", "/api/auth/sign-in/email", strings.NewReader(`{"email":""}`))
	req.Header.Set("Content-Type", "application/json")
	badResp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if badResp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for empty sign-in, got %d", badResp.StatusCode)
	}
	var errMap map[string]any
	_ = json.NewDecoder(badResp.Body).Decode(&errMap)
	if errMap["code"] != "INVALID_BODY" {
		t.Fatalf("unexpected error body: %v", errMap)
	}
}
