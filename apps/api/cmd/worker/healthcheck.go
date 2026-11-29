package main

import "kinetiq/internal/healthprobe"

// runHealthcheck probes the worker's own /healthz endpoint and returns a process
// exit code. Compose healthchecks exec `kinetiq-worker -healthcheck` because the
// distroless image has no shell, wget or pgrep.
func runHealthcheck() int {
	return healthprobe.Run("WORKER_HEALTH_PORT", "8081", "/healthz")
}
