package app

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gofiber/fiber/v2"
)

func TestRegisterWebUIServesStaticAndSPAFallback(t *testing.T) {
	mockFS := fstest.MapFS{
		"index.html":               {Data: []byte("<!doctype html><html><body>SPA</body></html>")},
		"_app/immutable/app.js":    {Data: []byte("console.log('kinetiq');")},
		"favicon.svg":              {Data: []byte("<svg></svg>")},
	}

	a := fiber.New()
	a.Get("/api/v1/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	})
	registerWebUI(a, mockFS)

	// 1. Root serves index.html with no-cache
	resp, err := a.Test(httptest.NewRequest("GET", "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != fiber.StatusOK || !strings.Contains(string(body), "SPA") {
		t.Fatalf("expected index.html on /, got %d %q", resp.StatusCode, string(body))
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("expected no-cache on index.html, got %q", cc)
	}

	// 2. Immutable asset gets long-lived Cache-Control
	respAsset, err := a.Test(httptest.NewRequest("GET", "/_app/immutable/app.js", nil))
	if err != nil {
		t.Fatal(err)
	}
	if respAsset.StatusCode != fiber.StatusOK || !strings.Contains(respAsset.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("expected immutable cache header for _app/immutable asset, got status=%d cc=%q", respAsset.StatusCode, respAsset.Header.Get("Cache-Control"))
	}

	// 3. Unknown client route falls back to index.html
	respSPA, err := a.Test(httptest.NewRequest("GET", "/app/projects/123", nil))
	if err != nil {
		t.Fatal(err)
	}
	spaBody, _ := io.ReadAll(respSPA.Body)
	if respSPA.StatusCode != fiber.StatusOK || !strings.Contains(string(spaBody), "SPA") {
		t.Fatalf("expected SPA fallback on /app/projects/123, got %d %q", respSPA.StatusCode, string(spaBody))
	}

	// 4. /api/* routes are never hijacked by SPA fallback
	respAPI, err := a.Test(httptest.NewRequest("GET", "/api/v1/does-not-exist", nil))
	if err != nil {
		t.Fatal(err)
	}
	if respAPI.StatusCode != fiber.StatusNotFound {
		t.Fatalf("expected 404 on unknown /api/v1 path, got %d", respAPI.StatusCode)
	}
}
