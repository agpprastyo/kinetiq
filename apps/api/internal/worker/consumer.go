package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	db "streampulse/db/sqlc"
	"streampulse/internal/ingestion"
)

type Config struct {
	StreamKey    string
	GroupName    string
	ConsumerName string
	BatchSize    int64
	BlockTimeout time.Duration
	MaxRetries   int32
}

func DefaultConfig() Config {
	return Config{
		StreamKey:    "events:stream",
		GroupName:    "streampulse-workers",
		ConsumerName: fmt.Sprintf("worker-%d", time.Now().UnixNano()),
		BatchSize:    50,
		BlockTimeout: 2 * time.Second,
		MaxRetries:   5,
	}
}

type ConsumerWorker struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	redis   *redis.Client
	logger  *slog.Logger
	cfg     Config
}

func NewConsumerWorker(pool *pgxpool.Pool, redisClient *redis.Client, logger *slog.Logger, cfg Config) (*ConsumerWorker, error) {
	if cfg.StreamKey == "" {
		cfg.StreamKey = "events:stream"
	}
	if cfg.GroupName == "" {
		cfg.GroupName = "streampulse-workers"
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 50
	}
	if cfg.BlockTimeout <= 0 {
		cfg.BlockTimeout = 2 * time.Second
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 5
	}

	w := &ConsumerWorker{
		pool:    pool,
		queries: db.New(pool),
		redis:   redisClient,
		logger:  logger,
		cfg:     cfg,
	}

	// Ensure consumer group exists
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := w.ensureGroup(ctx); err != nil {
		return nil, fmt.Errorf("failed to initialize consumer group: %w", err)
	}

	return w, nil
}

func (w *ConsumerWorker) ensureGroup(ctx context.Context) error {
	err := w.redis.XGroupCreateMkStream(ctx, w.cfg.StreamKey, w.cfg.GroupName, "$").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return err
	}
	return nil
}

// ProcessBatch reads a batch of messages from the consumer group and persists them
func (w *ConsumerWorker) ProcessBatch(ctx context.Context) (int, error) {
	streams, err := w.redis.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    w.cfg.GroupName,
		Consumer: w.cfg.ConsumerName,
		Streams:  []string{w.cfg.StreamKey, ">"},
		Count:    w.cfg.BatchSize,
		Block:    w.cfg.BlockTimeout,
	}).Result()

	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil
		}
		return 0, err
	}

	if len(streams) == 0 || len(streams[0].Messages) == 0 {
		return 0, nil
	}

	messages := streams[0].Messages
	processedCount := 0

	for _, msg := range messages {
		if err := w.processMessage(ctx, msg); err != nil {
			if w.logger != nil {
				w.logger.ErrorContext(ctx, "failed to process message",
					slog.String("message_id", msg.ID),
					slog.String("error", err.Error()),
				)
			}
			// In production, continue or handle transient retry
			continue
		}
		processedCount++
	}

	return processedCount, nil
}

func (w *ConsumerWorker) processMessage(ctx context.Context, msg redis.XMessage) error {
	rawPayload, ok := msg.Values["data"].(string)
	if !ok {
		return w.handleDeadLetter(ctx, msg, "missing or invalid data field in stream message", []byte(fmt.Sprintf("%v", msg.Values)))
	}

	var envelope ingestion.QueueMessage
	if err := json.Unmarshal([]byte(rawPayload), &envelope); err != nil {
		// Poison message: cannot parse envelope JSON -> route to dead letter storage
		return w.handleDeadLetter(ctx, msg, fmt.Sprintf("invalid JSON envelope: %v", err), []byte(rawPayload))
	}

	propsBytes, err := json.Marshal(envelope.Properties)
	if err != nil {
		propsBytes = []byte("{}")
	}

	distinctID := pgtype.Text{Valid: false}
	if envelope.DistinctID != "" {
		distinctID = pgtype.Text{String: envelope.DistinctID, Valid: true}
	}

	// Persist to database with ON CONFLICT DO NOTHING for idempotency
	err = w.queries.InsertEvent(ctx, db.InsertEventParams{
		ProjectID:  pgtype.UUID{Bytes: envelope.ProjectID, Valid: true},
		EventID:    envelope.EventID,
		EventName:  envelope.EventName,
		OccurredAt: pgtype.Timestamptz{Time: envelope.OccurredAt, Valid: true},
		ReceivedAt: pgtype.Timestamptz{Time: envelope.ReceivedAt, Valid: true},
		DistinctID: distinctID,
		Properties: propsBytes,
	})
	if err != nil {
		return fmt.Errorf("failed to persist event to database: %w", err)
	}

	// Acknowledge after successful commit
	if err := w.redis.XAck(ctx, w.cfg.StreamKey, w.cfg.GroupName, msg.ID).Err(); err != nil {
		return fmt.Errorf("failed to ack message %s: %w", msg.ID, err)
	}

	return nil
}

func (w *ConsumerWorker) handleDeadLetter(ctx context.Context, msg redis.XMessage, reason string, payload []byte) error {
	if w.logger != nil {
		w.logger.WarnContext(ctx, "routing message to dead-letter storage",
			slog.String("message_id", msg.ID),
			slog.String("reason", reason),
		)
	}

	// Ensure payload is valid JSONB
	jsonPayload := payload
	var js json.RawMessage
	if err := json.Unmarshal(payload, &js); err != nil {
		// Wrap string or invalid bytes as a JSON string
		wrapped, err := json.Marshal(map[string]string{
			"raw": string(payload),
		})
		if err == nil {
			jsonPayload = wrapped
		} else {
			jsonPayload = []byte("{}")
		}
	}

	_, err := w.queries.InsertDeadLetter(ctx, db.InsertDeadLetterParams{
		ProjectID: pgtype.UUID{Valid: false},
		EventID:   pgtype.Text{Valid: false},
		Reason:    reason,
		Payload:   jsonPayload,
		Attempts:  1,
		FailedAt:  pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to insert dead letter: %w", err)
	}

	// Acknowledge the poisoned message so stream doesn't block
	return w.redis.XAck(ctx, w.cfg.StreamKey, w.cfg.GroupName, msg.ID).Err()
}

// Start runs the worker loop until context is canceled
func (w *ConsumerWorker) Start(ctx context.Context) {
	if w.logger != nil {
		w.logger.Info("starting stream worker consumer loop",
			slog.String("group", w.cfg.GroupName),
			slog.String("consumer", w.cfg.ConsumerName),
			slog.String("stream", w.cfg.StreamKey),
		)
	}

	for {
		select {
		case <-ctx.Done():
			if w.logger != nil {
				w.logger.Info("shutting down stream worker loop")
			}
			return
		default:
			_, err := w.ProcessBatch(ctx)
			if err != nil && !errors.Is(err, context.Canceled) {
				if w.logger != nil {
					w.logger.Error("error processing batch from stream", slog.String("error", err.Error()))
				}
				time.Sleep(500 * time.Millisecond)
			}
		}
	}
}
