package export

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/valyala/fasthttp"

	"streampulse/internal/project"
	"streampulse/internal/response"
)

type Handler struct {
	pool           *pgxpool.Pool
	projectService project.Service
	logger         *slog.Logger
}

func NewHandler(pool *pgxpool.Pool, projectService project.Service, logger *slog.Logger) *Handler {
	return &Handler{
		pool:           pool,
		projectService: projectService,
		logger:         logger,
	}
}

func (h *Handler) ExportEvents(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}

	projectIDStr := c.Params("projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	// Verify project ownership
	proj, err := h.projectService.Get(c.UserContext(), userID, projectID)
	if err != nil || proj == nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}

	format := c.Query("format", "csv")
	if format != "csv" && format != "json" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "Format must be 'csv' or 'json'")
	}

	var fromTime, toTime *time.Time
	if fromStr := strings.TrimSpace(c.Query("from")); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			tUTC := t.UTC()
			fromTime = &tUTC
		} else {
			return response.Error(c, fiber.StatusBadRequest, "INVALID_DATE_RANGE", "Invalid 'from' timestamp format. Must be RFC3339")
		}
	}
	if toStr := strings.TrimSpace(c.Query("to")); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			tUTC := t.UTC()
			toTime = &tUTC
		} else {
			return response.Error(c, fiber.StatusBadRequest, "INVALID_DATE_RANGE", "Invalid 'to' timestamp format. Must be RFC3339")
		}
	}

	if format == "csv" {
		c.Set("Content-Type", "text/csv")
		c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"events-%s.csv\"", projectID.String()))

		userCtx := c.UserContext()
		c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
			csvWriter := csv.NewWriter(w)
			_ = csvWriter.Write([]string{"event_id", "event_name", "timestamp", "distinct_id", "properties"})
			csvWriter.Flush()

			rows, err := h.pool.Query(userCtx, `
				SELECT event_id, event_name, occurred_at, COALESCE(distinct_id, ''), properties::text
				FROM events
				WHERE project_id = $1
				  AND ($2::timestamptz IS NULL OR occurred_at >= $2)
				  AND ($3::timestamptz IS NULL OR occurred_at <= $3)
				ORDER BY occurred_at DESC
				LIMIT 10000
			`, projectID, fromTime, toTime)
			if err != nil {
				return
			}
			defer rows.Close()

			for rows.Next() {
				var eventID, eventName, distinctID, props string
				var occurredAt time.Time
				if err := rows.Scan(&eventID, &eventName, &occurredAt, &distinctID, &props); err == nil {
					_ = csvWriter.Write([]string{
						eventID,
						eventName,
						occurredAt.UTC().Format(time.RFC3339),
						distinctID,
						props,
					})
					csvWriter.Flush()
				}
			}
		}))
		return nil
	}

	return response.Error(c, fiber.StatusBadRequest, "INVALID_FORMAT", "Unsupported format")
}
