package app

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServeKinetiqScript(t *testing.T) {
	app := SetupWithContainer(&Container{})

	t.Run("serves uncompressed script with Cache-Control, ETag, and CORS", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/kinetiq.js", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/javascript") {
			t.Fatalf("unexpected Content-Type: %q", ct)
		}
		if cc := resp.Header.Get("Cache-Control"); !strings.Contains(cc, "max-age=3600") {
			t.Fatalf("unexpected Cache-Control: %q", cc)
		}
		if etag := resp.Header.Get("ETag"); etag == "" {
			t.Fatal("expected non-empty ETag")
		}
		if acao := resp.Header.Get("Access-Control-Allow-Origin"); acao != "*" {
			t.Fatalf("expected Access-Control-Allow-Origin=*, got %q", acao)
		}
		body, _ := io.ReadAll(resp.Body)
		if len(body) == 0 {
			t.Fatal("expected non-empty script body")
		}
	})

	t.Run("returns 304 Not Modified when If-None-Match matches ETag", func(t *testing.T) {
		firstResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/kinetiq.js", nil))
		if err != nil {
			t.Fatal(err)
		}
		etag := firstResp.Header.Get("ETag")

		req := httptest.NewRequest(http.MethodGet, "/kinetiq.js", nil)
		req.Header.Set("If-None-Match", etag)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNotModified {
			t.Fatalf("expected 304, got %d", resp.StatusCode)
		}
	})

	t.Run("serves gzipped script when Accept-Encoding includes gzip", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/kinetiq.js", nil)
		req.Header.Set("Accept-Encoding", "gzip, deflate, br")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		if ce := resp.Header.Get("Content-Encoding"); ce != "gzip" {
			t.Fatalf("expected Content-Encoding=gzip, got %q", ce)
		}
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			t.Fatalf("expected valid gzip body: %v", err)
		}
		defer gzReader.Close()
		decompressed, err := io.ReadAll(gzReader)
		if err != nil || len(decompressed) == 0 {
			t.Fatalf("failed to decompress gzip body: %v", err)
		}
	})
}
