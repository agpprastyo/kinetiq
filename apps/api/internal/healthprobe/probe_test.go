package healthprobe

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProbe(t *testing.T) {
	t.Run("returns 0 for 200 OK", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		if code := Probe(srv.URL, DefaultTimeout); code != 0 {
			t.Fatalf("expected exit code 0, got %d", code)
		}
	})

	t.Run("returns 1 for non-200", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		if code := Probe(srv.URL, DefaultTimeout); code != 1 {
			t.Fatalf("expected exit code 1, got %d", code)
		}
	})

	t.Run("returns 1 when the server is unreachable", func(t *testing.T) {
		if code := Probe("http://127.0.0.1:1/healthz", 250*time.Millisecond); code != 1 {
			t.Fatalf("expected exit code 1, got %d", code)
		}
	})
}
