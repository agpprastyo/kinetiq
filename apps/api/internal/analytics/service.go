package analytics

import (
	"context"
	"fmt"
	"log/slog"
	"math"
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
	} else if interval == "minute" {
		rows, err := s.queries.GetMinuteVolume(ctx, db.GetMinuteVolumeParams{
			ProjectID:    pgtype.UUID{Bytes: projectID, Valid: true},
			OccurredAt:   pgtype.Timestamptz{Time: from, Valid: true},
			OccurredAt_2: pgtype.Timestamptz{Time: to, Valid: true},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to query minute volume: %w", err)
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

func (s *AnalyticsService) GetFunnel(ctx context.Context, projectID uuid.UUID, from, to time.Time, steps []string) (*FunnelResponse, error) {
	rows, err := s.queries.GetEventsForFunnel(ctx, db.GetEventsForFunnelParams{
		ProjectID:    pgtype.UUID{Bytes: projectID, Valid: true},
		OccurredAt:   pgtype.Timestamptz{Time: from, Valid: true},
		OccurredAt_2: pgtype.Timestamptz{Time: to, Valid: true},
		Column4:      steps,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query events for funnel: %w", err)
	}

	// Group chronologically sorted events per distinct_id
	userEvents := make(map[string][]string)
	for _, r := range rows {
		if r.DistinctID.Valid && r.DistinctID.String != "" {
			dID := r.DistinctID.String
			userEvents[dID] = append(userEvents[dID], r.EventName)
		}
	}

	stepCounts := make([]int64, len(steps))

	// For each distinct user, verify how far along the sequential steps they progressed
	for _, events := range userEvents {
		stepIdx := 0
		for _, evt := range events {
			if stepIdx < len(steps) && evt == steps[stepIdx] {
				stepIdx++
			}
		}
		// User completed up to stepIdx steps
		for i := 0; i < stepIdx; i++ {
			stepCounts[i]++
		}
	}

	stepResults := make([]FunnelStepResult, len(steps))
	baseCount := float64(stepCounts[0])

	for i, stepName := range steps {
		count := stepCounts[i]
		conversionRate := 0.0
		if i == 0 {
			if count > 0 {
				conversionRate = 100.0
			}
		} else if baseCount > 0 {
			conversionRate = math.Round((float64(count)/baseCount)*10000.0) / 100.0
		}

		stepResults[i] = FunnelStepResult{
			Step:           i + 1,
			EventName:      stepName,
			Count:          count,
			ConversionRate: conversionRate,
		}
	}

	return &FunnelResponse{
		From:  from.UTC().Format(time.RFC3339),
		To:    to.UTC().Format(time.RFC3339),
		Steps: stepResults,
	}, nil
}

func (s *AnalyticsService) GetPropertyBreakdown(ctx context.Context, projectID uuid.UUID, eventName, property string, from, to time.Time, limit int) ([]PropertyBreakdownItem, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	rows, err := s.queries.GetPropertyBreakdown(ctx, db.GetPropertyBreakdownParams{
		ProjectID:    pgtype.UUID{Bytes: projectID, Valid: true},
		EventName:    eventName,
		OccurredAt:   pgtype.Timestamptz{Time: from, Valid: true},
		OccurredAt_2: pgtype.Timestamptz{Time: to, Valid: true},
		Limit:        int32(limit),
		PropertyKey:  property,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query property breakdown: %w", err)
	}

	items := make([]PropertyBreakdownItem, len(rows))
	for i, r := range rows {
		val := "unknown"
		if r.PropertyValue != nil {
			val = fmt.Sprintf("%v", r.PropertyValue)
		}
		items[i] = PropertyBreakdownItem{
			Value: val,
			Count: r.Count,
		}
	}
	return items, nil
}
