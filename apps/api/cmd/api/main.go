package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"kinetiq/internal/app"
	"kinetiq/internal/healthprobe"
	"kinetiq/internal/worker"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "run healthcheck against local API /readyz endpoint")
	withWorker := flag.Bool("with-worker", false, "run background event consumer and schedulers in-process")
	flag.Parse()
	if *healthcheck {
		os.Exit(runHealthcheck())
	}
	os.Exit(run(*withWorker))
}

func shouldRunInProcessWorker(flagVal, cfgVal bool) bool {
	return flagVal || cfgVal
}

func run(withWorkerFlag bool) int {
	container, err := app.NewContainer(context.Background())
	if err != nil {
		log.Printf("failed to initialize dependencies container: %v", err)
		return 1
	}
	defer container.DBRouter.Close()
	defer func() {
		if container.RedisClient != nil {
			if err := container.RedisClient.Close(); err != nil {
				log.Printf("Error closing redis client: %v", err)
			}
		}
		if container.WAL != nil {
			if err := container.WAL.Close(); err != nil {
				log.Printf("Error closing disk WAL: %v", err)
			}
		}
	}()

	var workerCancel context.CancelFunc
	var workerWG *sync.WaitGroup
	if shouldRunInProcessWorker(withWorkerFlag, container.Config.WithWorker) {
		var wctx context.Context
		wctx, workerCancel = context.WithCancel(context.Background())
		var werr error
		workerWG, werr = worker.StartInProcess(wctx, worker.InProcessDeps{
			DBPool:              container.DBPool,
			RedisClient:         container.RedisClient,
			WAL:                 container.WAL,
			Broker:              container.Broker,
			Logger:              container.Logger,
			AlertingService:     container.AlertingService,
			IntelligenceService: container.IntelligenceService,
			MaxRetries:          container.Config.QueueMaxRetries,
		})
		if werr != nil {
			workerCancel()
			log.Printf("failed to start in-process worker: %v", werr)
			return 1
		}
		log.Println("Kinetiq in-process worker started.")
	}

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

	if workerCancel != nil {
		workerCancel()
		if !worker.WaitTimeout(workerWG, container.Config.ShutdownTimeout) {
			log.Printf("in-process worker did not finish before shutdown timeout (%s)", container.Config.ShutdownTimeout)
		} else {
			log.Println("Kinetiq in-process worker stopped cleanly.")
		}
	}

	tctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	if err := container.TracerShutdown(tctx); err != nil {
		log.Printf("Error during tracer shutdown: %v", err)
	}
	cancel()
	container.DBPool.Close()

	if serveErr != nil {
		return 1
	}
	log.Println("Server gracefully stopped.")
	return 0
}

func runHealthcheck() int {
	return healthprobe.Run("PORT", "8080", "/readyz")
}
