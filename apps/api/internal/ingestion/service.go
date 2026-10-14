package ingestion

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const StreamKey = "events:stream"

type Service interface {
	EnqueueEvents(ctx context.Context, projectID uuid.UUID, events []EventPayload) (int, error)
}

type IngestionService struct {
	redis  *redis.Client
	logger *slog.Logger
}

func NewIngestionService(redisClient *redis.Client, logger *slog.Logger) *IngestionService {
	return &IngestionService{
		redis:  redisClient,
		logger: logger,
	}
}

func (s *IngestionService) EnqueueEvents(ctx context.Context, projectID uuid.UUID, events []EventPayload) (int, error) {
	now := time.Now().UTC()

	pipe := s.redis.Pipeline()
	for _, evt := range events {
		occurredAt := now
		if evt.OccurredAt != nil {
			occurredAt = evt.OccurredAt.UTC()
		}
		props := evt.Properties
		if props == nil {
			props = make(map[string]interface{})
		}

		envelope := QueueMessage{
			ProjectID:  projectID,
			EventID:    evt.EventID,
			EventName:  evt.EventName,
			OccurredAt: occurredAt,
			ReceivedAt: now,
			DistinctID: evt.DistinctID,
			Properties: props,
		}

		payloadBytes, err := json.Marshal(envelope)
		if err != nil {
			return 0, fmt.Errorf("failed to marshal envelope: %w", err)
		}

		pipe.XAdd(ctx, &redis.XAddArgs{
			Stream: StreamKey,
			Values: map[string]interface{}{
				"data": string(payloadBytes),
			},
		})
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		if s.logger != nil {
			s.logger.ErrorContext(ctx, "failed to enqueue events to redis stream",
				slog.String("stream", StreamKey),
				slog.String("error", err.Error()),
			)
		}
		return 0, err
	}

	if s.logger != nil {
		s.logger.InfoContext(ctx, "successfully enqueued events to redis stream",
			slog.String("project_id", projectID.String()),
			slog.Int("event_count", len(events)),
		)
	}

	return len(events), nil
}
