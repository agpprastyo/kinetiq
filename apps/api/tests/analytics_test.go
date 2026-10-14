package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "streampulse/db/sqlc"
	"streampulse/internal/app"
)

func TestAnalyticsSeam(t *testing.T) {
	os.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	os.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	ctx := context.Background()
	container, err := app.NewContainer(ctx)
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}
	server := app.SetupWithContainer(container)
	queries := db.New(container.DBPool)

	// User 1 project
	user1Cookie := "user1_session_cookie"
	projectID1 := uuid.New()
	_, err = queries.CreateProject(ctx, db.CreateProjectParams{
		ID:          pgtype.UUID{Bytes: projectID1, Valid: true},
		OwnerUserID: "user-1-id",
		Name:        "Analytics Project 1",
		Status:      "active",
	})
	if err != nil {
		t.Fatalf("failed to create project 1: %v", err)
	}

	// User 2 project
	user2Cookie := "user2_session_cookie"
	projectID2 := uuid.New()
	_, err = queries.CreateProject(ctx, db.CreateProjectParams{
		ID:          pgtype.UUID{Bytes: projectID2, Valid: true},
		OwnerUserID: "user-2-id",
		Name:        "Analytics Project 2",
		Status:      "active",
	})
	if err != nil {
		t.Fatalf("failed to create project 2: %v", err)
	}

	// Seed test events into project 1
	// T0: 2026-10-14 10:00:00 UTC
	t0 := time.Date(2026, 10, 14, 10, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 10, 14, 10, 30, 0, 0, time.UTC)
	t2 := time.Date(2026, 10, 14, 11, 15, 0, 0, time.UTC)

	// Project 1 events
	seedEvents := []struct {
		eventID    string
		eventName  string
		occurredAt time.Time
		distinctID string
	}{
		{"evt_a1", "page_view", t0, "user_alpha"},
		{"evt_a2", "page_view", t1, "user_alpha"},
		{"evt_a3", "click", t1, "user_beta"},
		{"evt_a4", "signup", t2, "user_beta"},
		{"evt_a5", "click", t2, ""}, // null distinct_id
	}

	for _, e := range seedEvents {
		distinct := pgtype.Text{Valid: false}
		if e.distinctID != "" {
			distinct = pgtype.Text{String: e.distinctID, Valid: true}
		}
		err = queries.InsertEvent(ctx, db.InsertEventParams{
			ProjectID:  pgtype.UUID{Bytes: projectID1, Valid: true},
			EventID:    e.eventID,
			EventName:  e.eventName,
			OccurredAt: pgtype.Timestamptz{Time: e.occurredAt, Valid: true},
			ReceivedAt: pgtype.Timestamptz{Time: e.occurredAt, Valid: true},
			DistinctID: distinct,
			Properties: []byte("{}"),
		})
		if err != nil {
			t.Fatalf("failed to seed event %s: %v", e.eventID, err)
		}
	}

	fromStr := "2026-10-14T09:00:00Z"
	toStr := "2026-10-14T12:00:00Z"

	t.Run("cross-user cannot access analytics (404/403)", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/analytics/summary?from=%s&to=%s", projectID1.String(), fromStr, toStr), nil)
		req.Header.Set("Cookie", user2Cookie) // User 2 trying to query User 1's project

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed request: %v", err)
		}
		if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 or 404, got %d", resp.StatusCode)
		}
	})

	t.Run("GET summary returns accurate total_events and unique_distinct_ids", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/analytics/summary?from=%s&to=%s", projectID1.String(), fromStr, toStr), nil)
		req.Header.Set("Cookie", user1Cookie)

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed request: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
		}

		var body struct {
			From              string `json:"from"`
			To                string `json:"to"`
			TotalEvents       int64  `json:"total_events"`
			UniqueDistinctIds int64  `json:"unique_distinct_ids"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if body.TotalEvents != 5 {
			t.Errorf("expected total_events=5, got %d", body.TotalEvents)
		}
		if body.UniqueDistinctIds != 2 { // user_alpha and user_beta (excluding empty)
			t.Errorf("expected unique_distinct_ids=2, got %d", body.UniqueDistinctIds)
		}
	})

	t.Run("GET top-events returns sorted events by count desc", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/analytics/top-events?from=%s&to=%s&limit=10", projectID1.String(), fromStr, toStr), nil)
		req.Header.Set("Cookie", user1Cookie)

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed request: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
		}

		var body struct {
			Items []struct {
				EventName string `json:"event_name"`
				Count     int64  `json:"count"`
			} `json:"items"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if len(body.Items) < 3 {
			t.Fatalf("expected at least 3 top events, got %d", len(body.Items))
		}
		// page_view (2), click (2), signup (1)
		if body.Items[0].Count < body.Items[len(body.Items)-1].Count {
			t.Errorf("top-events should be sorted descending")
		}
	})

	t.Run("GET volume returns bucketed points by hour", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/analytics/volume?from=%s&to=%s&interval=hour", projectID1.String(), fromStr, toStr), nil)
		req.Header.Set("Cookie", user1Cookie)

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed request: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
		}

		var body struct {
			Interval string `json:"interval"`
			Points   []struct {
				Timestamp string `json:"timestamp"`
				Count     int64  `json:"count"`
			} `json:"points"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if body.Interval != "hour" {
			t.Errorf("expected interval 'hour', got '%s'", body.Interval)
		}
		if len(body.Points) == 0 {
			t.Fatalf("expected volume points, got 0")
		}
	})

	t.Run("rejects invalid date range or invalid interval with 400 Bad Request", func(t *testing.T) {
		// from > to
		req1 := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/analytics/summary?from=%s&to=%s", projectID1.String(), toStr, fromStr), nil)
		req1.Header.Set("Cookie", user1Cookie)
		resp1, _ := server.Test(req1)
		if resp1.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request for reversed date range, got %d", resp1.StatusCode)
		}

		// arbitrary interval
		req2 := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/analytics/volume?from=%s&to=%s&interval=arbitrary_interval", projectID1.String(), fromStr, toStr), nil)
		req2.Header.Set("Cookie", user1Cookie)
		resp2, _ := server.Test(req2)
		if resp2.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request for invalid interval, got %d", resp2.StatusCode)
		}
	})
}
