package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "kinetiq/db/sqlc"
	"kinetiq/internal/alerting"
	"kinetiq/internal/ingestion"
	"kinetiq/internal/memstore"
	"kinetiq/internal/observability"
	"kinetiq/internal/person"
)

// WALConsumer drains durable DiskWAL records into PostgreSQL when Redis is disabled.
type WALConsumer struct {
	wal         *memstore.DiskWAL
	queries     *db.Queries
	persons     *person.Service
	broker      *memstore.Broker
	alertingSvc alerting.Service
	logger      *slog.Logger
	maxRetries  int32
}

// NewWALConsumer constructs a DiskWAL consumer for standalone mode.
func NewWALConsumer(
	wal *memstore.DiskWAL,
	pool *pgxpool.Pool,
	broker *memstore.Broker,
	alertingSvc alerting.Service,
	logger *slog.Logger,
	maxRetries int,
) (*WALConsumer, error) {
	if wal == nil || pool == nil {
		return nil, errors.New("wal and pool are required for WALConsumer")
	}
	if maxRetries <= 0 {
		maxRetries = 5
	}
	return &WALConsumer{
		wal:         wal,
		queries:     db.New(pool),
		persons:     person.NewService(pool),
		broker:      broker,
		alertingSvc: alertingSvc,
		logger:      logger,
		maxRetries:  int32(maxRetries), //nolint:gosec // bounded config value
	}, nil
}

// Start drains the WAL until ctx is canceled, flushing any remaining batch before returning.
func (c *WALConsumer) Start(ctx context.Context) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		c.drainOnce(ctx)

		select {
		case <-ctx.Done():
			c.drainOnce(context.Background())
			return
		case <-c.wal.Notify():
		case <-ticker.C:
		}
	}
}

func (c *WALConsumer) drainOnce(ctx context.Context) {
	for {
		recs, nextOffset, err := c.wal.ReadBatch(100)
		if err != nil {
			if c.logger != nil {
				c.logger.Error("failed reading WAL batch", slog.String("error", err.Error()))
			}
			return
		}
		if len(recs) == 0 {
			return
		}

		for _, rec := range recs {
			c.processRecord(ctx, rec)
		}
		if err := c.wal.Commit(nextOffset); err != nil && c.logger != nil {
			c.logger.Error("failed committing WAL offset", slog.String("error", err.Error()))
			return
		}
	}
}

func (c *WALConsumer) processRecord(ctx context.Context, raw []byte) {
	var envelope ingestion.QueueMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		if c.logger != nil {
			c.logger.Warn("skipping invalid WAL envelope", slog.String("error", err.Error()))
		}
		return
	}

	propsBytes, err := json.Marshal(envelope.Properties)
	if err != nil {
		propsBytes = []byte("{}")
	}

	distinctID := pgtype.Text{Valid: false}
	if envelope.DistinctID != "" {
		distinctID = pgtype.Text{String: envelope.DistinctID, Valid: true}
	}

	var persistErr error
	for attempt := int32(1); attempt <= c.maxRetries; attempt++ {
		persistErr = c.queries.InsertEvent(ctx, db.InsertEventParams{
			ProjectID:  pgtype.UUID{Bytes: envelope.ProjectID, Valid: true},
			EventID:    envelope.EventID,
			EventName:  envelope.EventName,
			OccurredAt: pgtype.Timestamptz{Time: envelope.OccurredAt, Valid: true},
			ReceivedAt: pgtype.Timestamptz{Time: envelope.ReceivedAt, Valid: true},
			DistinctID: distinctID,
			Properties: propsBytes,
		})
		if persistErr == nil {
			observability.DefaultMetrics.WorkerEventPersisted(1)
			break
		}
		observability.DefaultMetrics.WorkerRetry(1)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(attempt*50) * time.Millisecond):
		}
	}

	if persistErr != nil {
		if c.logger != nil {
			c.logger.Error("failed persisting WAL event after retries", slog.String("event_id", envelope.EventID), slog.String("error", persistErr.Error()))
		}
		return
	}

	if envelope.DistinctID != "" {
		set, _ := envelope.Properties["$set"].(map[string]interface{})
		setOnce, _ := envelope.Properties["$set_once"].(map[string]interface{})
		_ = c.persons.Capture(ctx, envelope.ProjectID, envelope.DistinctID, set, setOnce)
	}

	if c.broker != nil {
		liveEvt := PublishedEvent{
			EventID:    envelope.EventID,
			ProjectID:  envelope.ProjectID.String(),
			Name:       envelope.EventName,
			DistinctID: envelope.DistinctID,
			Properties: envelope.Properties,
			Timestamp:  envelope.OccurredAt.UTC().Format(time.RFC3339),
		}
		if payload, err := json.Marshal(liveEvt); err == nil {
			c.broker.Publish(fmt.Sprintf("events:pubsub:%s", envelope.ProjectID.String()), string(payload))
		}
	}

	if c.alertingSvc != nil {
		go func(pID uuid.UUID, evName string) { // #nosec G118 -- async alert evaluation outlives batch context
			evalCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = c.alertingSvc.TrackEventAndEvaluate(evalCtx, pID, evName)
		}(envelope.ProjectID, envelope.EventName)
	}
}
