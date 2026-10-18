package tests

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "streampulse/db/sqlc"
	"streampulse/internal/app"
)

func TestCSVExportStream(t *testing.T) {
	os.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	os.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	ctx := context.Background()
	container, err := app.NewContainer(ctx)
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}
	server := app.SetupWithContainer(container)
	queries := db.New(container.DBPool)

	projectID := uuid.New()
	_, err = queries.CreateProject(ctx, db.CreateProjectParams{
		ID:          pgtype.UUID{Bytes: projectID, Valid: true},
		OwnerUserID: "user-1-id",
		Name:        "Export Project " + projectID.String()[:8],
		Status:      "active",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	now := time.Now().UTC()
	_ = queries.InsertEvent(ctx, db.InsertEventParams{
		ProjectID:  pgtype.UUID{Bytes: projectID, Valid: true},
		EventID:    uuid.New().String(),
		EventName:  "purchase_completed",
		OccurredAt: pgtype.Timestamptz{Time: now, Valid: true},
		ReceivedAt: pgtype.Timestamptz{Time: now, Valid: true},
		DistinctID: pgtype.Text{String: "cust_42", Valid: true},
		Properties: []byte(`{"amount":99.5}`),
	})

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/export?format=csv", projectID.String()), nil)
	req.Header.Set("Cookie", "user1_session_cookie")

	resp, err := server.Test(req)
	if err != nil {
		t.Fatalf("failed to execute request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "text/csv") {
		t.Errorf("expected Content-Type text/csv, got %s", contentType)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read body: %v", err)
	}
	content := string(bodyBytes)
	if !strings.Contains(content, "event_id,event_name,timestamp,distinct_id,properties") {
		t.Errorf("expected header row, got %s", content)
	}
	if !strings.Contains(content, "purchase_completed") {
		t.Errorf("expected body to contain purchase_completed, got %s", content)
	}
	if !strings.Contains(content, "cust_42") {
		t.Errorf("expected body to contain cust_42, got %s", content)
	}
}
