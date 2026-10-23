package analytics_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"streampulse/internal/analytics"
)

type mockAnalyticsService struct {
	analytics.Service
	listUsersFunc       func(ctx context.Context, projectID uuid.UUID, search string, limit, offset int) ([]analytics.UserExplorerItem, error)
	getUserTimelineFunc func(ctx context.Context, projectID uuid.UUID, distinctID string, limit int, before *time.Time) ([]analytics.UserTimelineItem, error)
}

func (m *mockAnalyticsService) ListUsers(ctx context.Context, projectID uuid.UUID, search string, limit, offset int) ([]analytics.UserExplorerItem, error) {
	if m.listUsersFunc != nil {
		return m.listUsersFunc(ctx, projectID, search, limit, offset)
	}
	return nil, nil
}

func (m *mockAnalyticsService) GetUserTimeline(ctx context.Context, projectID uuid.UUID, distinctID string, limit int, before *time.Time) ([]analytics.UserTimelineItem, error) {
	if m.getUserTimelineFunc != nil {
		return m.getUserTimelineFunc(ctx, projectID, distinctID, limit, before)
	}
	return nil, nil
}

func TestAnalytics_ListUsers_Unit(t *testing.T) {
	mockSvc := &mockAnalyticsService{
		listUsersFunc: func(ctx context.Context, pID uuid.UUID, search string, limit, offset int) ([]analytics.UserExplorerItem, error) {
			if search == "user-123" {
				return []analytics.UserExplorerItem{
					{
						DistinctID:  "user-123",
						TotalEvents: 42,
						FirstSeen:   time.Now().Add(-48 * time.Hour),
						LastActive:  time.Now(),
					},
				}, nil
			}
			return []analytics.UserExplorerItem{}, nil
		},
	}

	cached := analytics.NewCachedAnalyticsService(mockSvc, nil, nil)
	projectID := uuid.New()

	users, err := cached.ListUsers(context.Background(), projectID, "user-123", 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}
	if users[0].DistinctID != "user-123" {
		t.Errorf("expected distinct_id user-123, got %s", users[0].DistinctID)
	}
	if users[0].TotalEvents != 42 {
		t.Errorf("expected 42 events, got %d", users[0].TotalEvents)
	}
}

func TestAnalytics_UserTimeline_Unit(t *testing.T) {
	now := time.Now().UTC()
	mockSvc := &mockAnalyticsService{
		getUserTimelineFunc: func(ctx context.Context, pID uuid.UUID, distinctID string, limit int, before *time.Time) ([]analytics.UserTimelineItem, error) {
			return []analytics.UserTimelineItem{
				{
					EventID:    "evt-1",
					EventName:  "checkout_completed",
					OccurredAt: now,
					Properties: map[string]interface{}{"amount": 250000},
				},
				{
					EventID:    "evt-2",
					EventName:  "view_item",
					OccurredAt: now.Add(-10 * time.Minute),
					Properties: map[string]interface{}{"item_id": "item-99"},
				},
			}, nil
		},
	}

	cached := analytics.NewCachedAnalyticsService(mockSvc, nil, nil)
	projectID := uuid.New()

	timeline, err := cached.GetUserTimeline(context.Background(), projectID, "user-123", 50, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(timeline) != 2 {
		t.Fatalf("expected 2 timeline items, got %d", len(timeline))
	}
	if timeline[0].EventName != "checkout_completed" {
		t.Errorf("expected event_name checkout_completed, got %s", timeline[0].EventName)
	}
	if timeline[0].Properties["amount"] != 250000 {
		t.Errorf("expected property amount 250000, got %v", timeline[0].Properties["amount"])
	}
}
