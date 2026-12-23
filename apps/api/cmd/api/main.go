package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kinetiq/internal/app"
	"kinetiq/internal/healthprobe"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "run healthcheck against local API /readyz endpoint")
	flag.Parse()
	if *healthcheck {
		os.Exit(runHealthcheck())
	}
	container, err := app.NewContainer(context.Background())
	if err != nil {
		log.Fatalf("failed to initialize dependencies container: %v", err)
	}
	defer container.DBRouter.Close()
	defer func() {
		if err := container.RedisClient.Close(); err != nil {
			log.Printf("Error closing redis client: %v", err)
		}
	}()

	port := container.Config.Port
	fiberApp := app.SetupWithContainer(container)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("Kinetiq API listening on port %s", port)
	serveErr := app.Serve(ctx, fiberApp, ":"+port, container, app.ServeOptions{
		DrainDelay: container.Config.ShutdownDrainDelay,
		Timeout:    container.Config.ShutdownTimeout,
	})
	if serveErr != nil {
		log.Printf("Server error: %v", serveErr)
	}

	tctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	if err := container.TracerShutdown(tctx); err != nil {
		log.Printf("Error during tracer shutdown: %v", err)
	}
	cancel()
	container.DBPool.Close()
	if err := container.RedisClient.Close(); err != nil {
		log.Printf("Error closing redis client: %v", err)
	}

	if serveErr != nil {
		os.Exit(1)
	}
	log.Println("Server gracefully stopped.")
}

func runHealthcheck() int {
	return healthprobe.Run("PORT", "8080", "/readyz")
}
