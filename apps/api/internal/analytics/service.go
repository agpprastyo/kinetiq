package analytics

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "streampulse/db/sqlc"
)

type AnalyticsService struct {
	queries *db.Queries
	logger  *slog.Logger
}

func NewAnalyticsService(queries *db.Queries, logger *slog.Logger) *AnalyticsService {
	return &AnalyticsService{
		queries: queries,
		logger:  logger,
	}
}

func (s *AnalyticsService) GetSummary(ctx context.Context, projectID uuid.UUID, from, to time.Time) (*SummaryResponse, error) {
	row, err := s.queries.GetAnalyticsSummary(ctx, db.GetAnalyticsSummaryParams{
		ProjectID:    pgtype.UUID{Bytes: projectID, Valid: true},
		OccurredAt:   pgtype.Timestamptz{Time: from, Valid: true},
		OccurredAt_2: pgtype.Timestamptz{Time: to, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query analytics summary: %w", err)
	}

	return &SummaryResponse{
		From:              from.UTC().Format(time.RFC3339),
		To:                to.UTC().Format(time.RFC3339),
		TotalEvents:       row.TotalEvents,
		UniqueDistinctIds: row.UniqueDistinctIds,
	}, nil
}

func (s *AnalyticsService) GetTopEvents(ctx context.Context, projectID uuid.UUID, from, to time.Time, limit int) (*TopEventsResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	rows, err := s.queries.GetTopEvents(ctx, db.GetTopEventsParams{
		ProjectID:    pgtype.UUID{Bytes: projectID, Valid: true},
		OccurredAt:   pgtype.Timestamptz{Time: from, Valid: true},
		OccurredAt_2: pgtype.Timestamptz{Time: to, Valid: true},
		Limit:        int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query top events: %w", err)
	}

	items := make([]TopEventItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, TopEventItem{
			EventName: r.EventName,
			Count:     r.Count,
		})
	}

	return &TopEventsResponse{
		Items: items,
	}, nil
}

func (s *AnalyticsService) GetVolume(ctx context.Context, projectID uuid.UUID, from, to time.Time, interval string) (*VolumeResponse, error) {
	points := make([]VolumePoint, 0)

	if interval == "day" {
		rows, err := s.queries.GetDailyVolume(ctx, db.GetDailyVolumeParams{
			ProjectID:    pgtype.UUID{Bytes: projectID, Valid: true},
			OccurredAt:   pgtype.Timestamptz{Time: from, Valid: true},
			OccurredAt_2: pgtype.Timestamptz{Time: to, Valid: true},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to query daily volume: %w", err)
		}
		for _, r := range rows {
			points = append(points, VolumePoint{
				Timestamp: r.Bucket.Time.UTC().Format(time.RFC3339),
				Count:     r.Count,
			})
		}
	} else {
		// default / hour
		rows, err := s.queries.GetHourlyVolume(ctx, db.GetHourlyVolumeParams{
			ProjectID:    pgtype.UUID{Bytes: projectID, Valid: true},
			OccurredAt:   pgtype.Timestamptz{Time: from, Valid: true},
			OccurredAt_2: pgtype.Timestamptz{Time: to, Valid: true},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to query hourly volume: %w", err)
		}
		for _, r := range rows {
			points = append(points, VolumePoint{
				Timestamp: r.Bucket.Time.UTC().Format(time.RFC3339),
				Count:     r.Count,
			})
		}
	}

	return &VolumeResponse{
		Interval: interval,
		Points:   points,
	}, nil
}
