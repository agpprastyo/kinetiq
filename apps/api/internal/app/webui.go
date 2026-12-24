package app

import (
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func registerWebUI(app *fiber.App, webFS fs.FS) {
	if webFS == nil {
		return
	}

	app.Use(func(c *fiber.Ctx) error {
		method := c.Method()
		if method != fiber.MethodGet && method != fiber.MethodHead {
			return c.Next()
		}

		reqPath := c.Path()
		if isReservedBackendPath(reqPath) {
			return c.Next()
		}

		clean := strings.TrimPrefix(path.Clean("/"+reqPath), "/")
		if clean == "" {
			clean = "index.html"
		}

		if data, ct, ok := readStaticAsset(webFS, clean); ok {
			if strings.HasPrefix(clean, "_app/immutable/") {
				c.Set("Cache-Control", "public, max-age=31536000, immutable")
			} else if clean == "index.html" {
				c.Set("Cache-Control", "no-cache")
			}
			if ct != "" {
				c.Set("Content-Type", ct)
			}
			if method == fiber.MethodHead {
				return c.SendStatus(fiber.StatusOK)
			}
			return c.Status(fiber.StatusOK).Send(data)
		}

		// SPA fallback to index.html for client-side routes
		indexData, ct, ok := readStaticAsset(webFS, "index.html")
		if !ok {
			return c.Next()
		}
		c.Set("Cache-Control", "no-cache")
		c.Set("Content-Type", ct)
		if method == fiber.MethodHead {
			return c.SendStatus(fiber.StatusOK)
		}
		return c.Status(fiber.StatusOK).Send(indexData)
	})
}

func isReservedBackendPath(p string) bool {
	return p == "/api" ||
		strings.HasPrefix(p, "/api/") ||
		p == "/healthz" ||
		p == "/readyz" ||
		p == "/metrics" ||
		p == "/swagger" ||
		strings.HasPrefix(p, "/swagger/")
}

func readStaticAsset(webFS fs.FS, name string) ([]byte, string, bool) {
	f, err := webFS.Open(name)
	if err != nil {
		return nil, "", false
	}
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return nil, "", false
	}

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, "", false
	}

	ct := mime.TypeByExtension(path.Ext(name))
	if ct == "" {
		ct = http.DetectContentType(data)
	}
	return data, ct, true
}
