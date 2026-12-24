package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"kinetiq/internal/alerting"
	"kinetiq/internal/intelligence"
	"kinetiq/internal/memstore"
)

// InProcessDeps holds the dependencies needed to run background workers in-process inside cmd/api.
type InProcessDeps struct {
	DBPool              *pgxpool.Pool
	RedisClient         *redis.Client
	WAL                 *memstore.DiskWAL
	Broker              *memstore.Broker
	Logger              *slog.Logger
	AlertingService     alerting.Service
	IntelligenceService intelligence.Service
	MaxRetries          int
}

// StartInProcess launches the ingestion consumer (Redis Streams or DiskWAL), retention sweeper,
// and intelligence schedulers in background goroutines and returns a WaitGroup that settles after ctx is canceled.
func StartInProcess(ctx context.Context, deps InProcessDeps) (*sync.WaitGroup, error) {
	if deps.DBPool == nil || (deps.RedisClient == nil && deps.WAL == nil) {
		return nil, errors.New("DBPool and either RedisClient or WAL are required for in-process worker")
	}

	var wg sync.WaitGroup
	if deps.RedisClient != nil {
		cfg := DefaultConfig()
		if deps.MaxRetries > 0 {
			cfg.MaxRetries = int32(deps.MaxRetries) //nolint:gosec // bounded config value
		}
		consumer, err := NewConsumerWorker(deps.DBPool, deps.RedisClient, deps.Logger, cfg)
		if err != nil {
			return nil, err
		}
		if deps.AlertingService != nil {
			consumer.SetAlertingService(deps.AlertingService)
		}
		wg.Go(func() {
			consumer.Start(ctx)
		})
	} else {
		walConsumer, err := NewWALConsumer(deps.WAL, deps.DBPool, deps.Broker, deps.AlertingService, deps.Logger, deps.MaxRetries)
		if err != nil {
			return nil, err
		}
		wg.Go(func() {
			walConsumer.Start(ctx)
		})
	}

	retentionWG := StartRetentionSweeper(ctx, deps.DBPool, deps.Logger, 1*time.Hour, 90)
	wg.Go(retentionWG.Wait)

	if deps.IntelligenceService != nil {
		schedWG := StartIntelligenceSchedulers(ctx, deps.IntelligenceService, deps.Logger)
		wg.Go(schedWG.Wait)
	}

	return &wg, nil
}
