package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestRunHealthcheck(t *testing.T) {
	t.Run("returns 0 when /readyz responds 200 OK", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/readyz" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		u, err := url.Parse(srv.URL)
		if err != nil {
			t.Fatalf("parse server URL: %v", err)
		}
		t.Setenv("PORT", u.Port())

		if code := runHealthcheck(); code != 0 {
			t.Fatalf("expected exit code 0, got %d", code)
		}
	})

	t.Run("returns 1 when /readyz responds 503", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		u, err := url.Parse(srv.URL)
		if err != nil {
			t.Fatalf("parse server URL: %v", err)
		}
		t.Setenv("PORT", u.Port())

		if code := runHealthcheck(); code != 1 {
			t.Fatalf("expected exit code 1, got %d", code)
		}
	})

	t.Run("returns 1 when port is unreachable", func(t *testing.T) {
		t.Setenv("PORT", "1")
		if code := runHealthcheck(); code != 1 {
			t.Fatalf("expected exit code 1, got %d", code)
		}
	})
}
