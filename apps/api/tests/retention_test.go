package tests

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "streampulse/db/sqlc"
	"streampulse/internal/app"
	"streampulse/internal/worker"
)

func TestPurgeExpiredEvents(t *testing.T) {
	os.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	os.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	ctx := context.Background()
	container, err := app.NewContainer(ctx)
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}
	queries := db.New(container.DBPool)

	projectID := uuid.New()
	_, err = queries.CreateProject(ctx, db.CreateProjectParams{
		ID:          pgtype.UUID{Bytes: projectID, Valid: true},
		OwnerUserID: "user-1-id",
		Name:        "Retention Project " + projectID.String()[:8],
		Status:      "active",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	now := time.Now().UTC()
	// Insert 1 fresh event (1 hour ago)
	err = queries.InsertEvent(ctx, db.InsertEventParams{
		ProjectID:  pgtype.UUID{Bytes: projectID, Valid: true},
		EventID:    uuid.New().String(),
		EventName:  "fresh_event",
		OccurredAt: pgtype.Timestamptz{Time: now.Add(-1 * time.Hour), Valid: true},
		ReceivedAt: pgtype.Timestamptz{Time: now.Add(-1 * time.Hour), Valid: true},
		Properties: []byte("{}"),
	})
	if err != nil {
		t.Fatalf("failed to insert fresh event: %v", err)
	}

	// Insert 1 expired event (60 days ago)
	err = queries.InsertEvent(ctx, db.InsertEventParams{
		ProjectID:  pgtype.UUID{Bytes: projectID, Valid: true},
		EventID:    uuid.New().String(),
		EventName:  "expired_event",
		OccurredAt: pgtype.Timestamptz{Time: now.Add(-60 * 24 * time.Hour), Valid: true},
		ReceivedAt: pgtype.Timestamptz{Time: now.Add(-60 * 24 * time.Hour), Valid: true},
		Properties: []byte("{}"),
	})
	if err != nil {
		t.Fatalf("failed to insert expired event: %v", err)
	}

	purged, err := worker.PurgeExpiredEvents(ctx, container.DBPool, 30) // 30 days retention
	if err != nil {
		t.Fatalf("failed to purge expired events: %v", err)
	}

	if purged != 1 {
		t.Errorf("expected 1 purged event, got %d", purged)
	}
}
