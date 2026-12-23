package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"kinetiq/internal/intelligence"
)

// StartIntelligenceSchedulers starts background cron routines for anomaly sweeps and weekly digests
func StartIntelligenceSchedulers(ctx context.Context, intelSvc intelligence.Service, logger *slog.Logger) *sync.WaitGroup {
	wg := &sync.WaitGroup{}
	if intelSvc == nil {
		return wg
	}
	wg.Add(2)

	// 1. Hourly anomaly detection sweep across active alert rules
	go runAnomalyLoop(ctx, wg, intelSvc, logger)

	// 2. Periodic check for weekly digest dispatch (runs daily, checks if Monday UTC)
	go runDigestLoop(ctx, wg, intelSvc, logger)
	return wg
}

func runAnomalyLoop(ctx context.Context, wg *sync.WaitGroup, intelSvc intelligence.Service, logger *slog.Logger) {
	defer wg.Done()
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			anomalies, err := intelSvc.RunAnomalySweep(ctx)
			if err != nil && logger != nil {
				logger.WarnContext(ctx, "failed anomaly detection sweep", slog.String("error", err.Error()))
			} else if len(anomalies) > 0 && logger != nil {
				logger.WarnContext(ctx, "traffic anomaly sweep detected drops", slog.Int("detected_count", len(anomalies)))
			}
		}
	}
}

func runDigestLoop(ctx context.Context, wg *sync.WaitGroup, intelSvc intelligence.Service, logger *slog.Logger) {
	defer wg.Done()
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now().UTC()
			if now.Weekday() != time.Monday || now.Hour() < 8 || now.Hour() > 14 {
				continue
			}
			count, err := intelSvc.DispatchWeeklyDigests(ctx)
			if err != nil && logger != nil {
				logger.ErrorContext(ctx, "failed weekly digest dispatch", slog.String("error", err.Error()))
			} else if count > 0 && logger != nil {
				logger.InfoContext(ctx, "weekly performance digests dispatched", slog.Int("count", count))
			}
		}
	}
}
