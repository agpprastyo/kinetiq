package main

import (
	"os"

	"kinetiq/internal/healthprobe"
)

// runHealthcheck probes the worker's own /healthz endpoint and returns a process
// exit code. Compose healthchecks exec `kinetiq-worker -healthcheck` because the
// distroless image has no shell, wget or pgrep.
func runHealthcheck() int {
	port := os.Getenv("WORKER_HEALTH_PORT")
	if port == "" {
		port = "8081"
	}
	return healthprobe.Probe("http://127.0.0.1:"+port+"/healthz", healthprobe.DefaultTimeout)
}
