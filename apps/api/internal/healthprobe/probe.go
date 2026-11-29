// Package healthprobe implements the HTTP probes behind the `-healthcheck`
// flags of the API and worker binaries. The distroless runtime images ship
// neither a shell nor wget/curl/pgrep, so container healthchecks exec the
// binary itself.
package healthprobe

import (
	"net/http"
	"time"
)

// DefaultTimeout bounds a single probe. Compose healthchecks expect a fast
// answer, so the probe never waits longer than this.
const DefaultTimeout = 2 * time.Second

// Probe returns 0 when url answers 200 OK and 1 otherwise, matching the process
// exit code a container healthcheck expects.
func Probe(url string, timeout time.Duration) int {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url) //nolint:gosec // URL is built from a local port, not user input.
	if err != nil {
		return 1
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
