package healthprobe

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// newServer starts a test server answering status on every path and returns its
// port.
func newServer(t *testing.T, status int) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse server URL: %v", err)
	}
	return u.Port()
}

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   int
	}{
		{name: "healthy endpoint exits 0", status: http.StatusOK, want: 0},
		{name: "unhealthy endpoint exits 1", status: http.StatusServiceUnavailable, want: 1},
		{name: "not found exits 1", status: http.StatusNotFound, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PROBE_TEST_PORT", newServer(t, tt.status))

			if got := Run("PROBE_TEST_PORT", "1", "/healthz"); got != tt.want {
				t.Fatalf("Run() = %d, want %d", got, tt.want)
			}
		})
	}

	t.Run("unreachable endpoint exits 1", func(t *testing.T) {
		t.Setenv("PROBE_TEST_PORT", "1")

		if got := Run("PROBE_TEST_PORT", "1", "/healthz"); got != 1 {
			t.Fatalf("Run() = %d, want 1", got)
		}
	})
}

func TestURL(t *testing.T) {
	t.Run("uses the environment port", func(t *testing.T) {
		t.Setenv("PROBE_TEST_PORT", "9999")

		if got := URL("PROBE_TEST_PORT", "8080", "/readyz"); got != "http://127.0.0.1:9999/readyz" {
			t.Fatalf("URL() = %q", got)
		}
	})

	t.Run("falls back to the default port", func(t *testing.T) {
		t.Setenv("PROBE_TEST_PORT", "")

		if got := URL("PROBE_TEST_PORT", "8080", "/readyz"); got != "http://127.0.0.1:8080/readyz" {
			t.Fatalf("URL() = %q", got)
		}
	})
}

func TestProbe(t *testing.T) {
	t.Run("honours the timeout argument", func(t *testing.T) {
		if got := Probe("http://127.0.0.1:1/healthz", 100*time.Millisecond); got != 1 {
			t.Fatalf("Probe() = %d, want 1", got)
		}
	})

	t.Run("treats a non-positive timeout as the default", func(t *testing.T) {
		t.Setenv("PROBE_TEST_PORT", newServer(t, http.StatusOK))

		if got := Probe(URL("PROBE_TEST_PORT", "1", "/healthz"), 0); got != 0 {
			t.Fatalf("Probe() = %d, want 0", got)
		}
	})
}
