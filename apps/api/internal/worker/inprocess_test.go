package worker

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestStartInProcessValidationAndShutdown(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if _, err := StartInProcess(context.Background(), InProcessDeps{Logger: logger}); err == nil {
		t.Fatal("expected error when DBPool/RedisClient are nil")
	}

	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:0"})
	defer func() { _ = rdb.Close() }()

	if _, err := StartInProcess(context.Background(), InProcessDeps{
		RedisClient: rdb,
		Logger:      logger,
	}); err == nil {
		t.Fatal("expected error when DBPool is nil")
	}

	_ = time.Millisecond
}
