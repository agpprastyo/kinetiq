package analytics

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type SummaryResponse struct {
	From              string `json:"from"`
	To                string `json:"to"`
	TotalEvents       int64  `json:"total_events"`
	UniqueDistinctIds int64  `json:"unique_distinct_ids"`
}

type TopEventItem struct {
	EventName string `json:"event_name"`
	Count     int64  `json:"count"`
}

type TopEventsResponse struct {
	Items []TopEventItem `json:"items"`
}

type VolumePoint struct {
	Timestamp string `json:"timestamp"`
	Count     int64  `json:"count"`
}

type VolumeResponse struct {
	Interval string        `json:"interval"`
	Points   []VolumePoint `json:"points"`
}

type FunnelStepResult struct {
	Step           int     `json:"step"`
	EventName      string  `json:"event_name"`
	Count          int64   `json:"count"`
	ConversionRate float64 `json:"conversion_rate"`
}

type FunnelResponse struct {
	From  string             `json:"from"`
	To    string             `json:"to"`
	Steps []FunnelStepResult `json:"steps"`
}

type PropertyBreakdownItem struct {
	Value string `json:"value"`
	Count int64  `json:"count"`
}

type Service interface {
	GetSummary(ctx context.Context, projectID uuid.UUID, from, to time.Time) (*SummaryResponse, error)
	GetTopEvents(ctx context.Context, projectID uuid.UUID, from, to time.Time, limit int) (*TopEventsResponse, error)
	GetVolume(ctx context.Context, projectID uuid.UUID, from, to time.Time, interval string) (*VolumeResponse, error)
	GetFunnel(ctx context.Context, projectID uuid.UUID, from, to time.Time, steps []string) (*FunnelResponse, error)
	GetPropertyBreakdown(ctx context.Context, projectID uuid.UUID, eventName, property string, from, to time.Time, limit int) ([]PropertyBreakdownItem, error)
}
