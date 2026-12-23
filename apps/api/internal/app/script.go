package app

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"strings"

	"github.com/gofiber/fiber/v2"
)

//go:embed assets/kinetiq.min.js
var kinetiqJSBytes []byte

var (
	kinetiqJSETag string
	kinetiqJSGzip []byte
)

func init() {
	sum := sha256.Sum256(kinetiqJSBytes)
	kinetiqJSETag = `"` + hex.EncodeToString(sum[:8]) + `"`

	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err == nil {
		if _, wErr := gz.Write(kinetiqJSBytes); wErr == nil {
			if cErr := gz.Close(); cErr == nil {
				kinetiqJSGzip = buf.Bytes()
			}
		}
	}
}

func serveKinetiqScript(c *fiber.Ctx) error {
	c.Set("Content-Type", "application/javascript; charset=utf-8")
	c.Set("Cache-Control", "public, max-age=3600")
	c.Set("ETag", kinetiqJSETag)
	c.Set("Access-Control-Allow-Origin", "*")
	c.Set("Vary", "Accept-Encoding")

	if inm := strings.TrimSpace(c.Get("If-None-Match")); inm != "" && inm == kinetiqJSETag {
		return c.SendStatus(fiber.StatusNotModified)
	}

	if len(kinetiqJSGzip) > 0 && strings.Contains(strings.ToLower(c.Get("Accept-Encoding")), "gzip") {
		c.Set("Content-Encoding", "gzip")
		return c.Status(fiber.StatusOK).Send(kinetiqJSGzip)
	}

	return c.Status(fiber.StatusOK).Send(kinetiqJSBytes)
}
