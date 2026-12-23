package importer

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Importer struct {
	pool *pgxpool.Pool
}

func NewImporter(pool *pgxpool.Pool) *Importer {
	return &Importer{pool: pool}
}

func (imp *Importer) ImportStream(ctx context.Context, source string, r io.Reader, opts ImportOptions, progressFn func(read int64)) (*ImportStats, error) {
	start := time.Now()
	source = strings.ToLower(strings.TrimSpace(source))
	if source != "posthog" && source != "mixpanel" {
		return nil, fmt.Errorf("unsupported source: %s (supported: 'posthog', 'mixpanel')", source)
	}

	if opts.BatchSize <= 0 {
		opts.BatchSize = 500
	}

	stats := &ImportStats{
		Source: source,
		DryRun: opts.DryRun,
	}

	scanner := bufio.NewScanner(r)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024) // up to 10MB per line

	var batch []StandardEvent

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		stats.TotalRead++
		if progressFn != nil && stats.TotalRead%500 == 0 {
			progressFn(stats.TotalRead)
		}

		evt, err := parseImportLine(source, line)
		if err != nil {
			stats.ErrorCount++
			continue
		}

		batch = append(batch, *evt)
		if len(batch) >= opts.BatchSize {
			imp.flushBatch(ctx, opts, stats, batch)
			batch = batch[:0]
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error during import: %w", err)
	}

	imp.flushBatch(ctx, opts, stats, batch)

	if progressFn != nil {
		progressFn(stats.TotalRead)
	}

	stats.DurationMs = time.Since(start).Milliseconds()
	return stats, nil
}

func parseImportLine(source, line string) (*StandardEvent, error) {
	if source == "posthog" {
		return ParsePostHog([]byte(line))
	}
	return ParseMixpanel([]byte(line))
}

func (imp *Importer) flushBatch(ctx context.Context, opts ImportOptions, stats *ImportStats, batch []StandardEvent) {
	if len(batch) == 0 {
		return
	}

	if opts.DryRun || imp.pool == nil {
		stats.Imported += int64(len(batch))
		return
	}

	// Insert batch into PostgreSQL with ON CONFLICT DO NOTHING
	b := &pgx.Batch{}
	for _, evt := range batch {
		propsJSON, err := json.Marshal(evt.Properties)
		if err != nil {
			propsJSON = []byte("{}")
		}
		query := `
			INSERT INTO events (
				project_id, event_id, event_name, occurred_at, received_at, distinct_id, properties
			) VALUES (
				$1, $2, $3, $4, NOW(), $5, $6
			) ON CONFLICT (project_id, event_id) DO NOTHING;
		`
		var did *string
		if evt.DistinctID != "" {
			did = &evt.DistinctID
		}
		b.Queue(query, opts.ProjectID, evt.EventID, evt.EventName, evt.OccurredAt, did, propsJSON)
	}

	br := imp.pool.SendBatch(ctx, b)
	defer func() {
		_ = br.Close()
	}()

	for i := 0; i < len(batch); i++ {
		cmdTag, err := br.Exec()
		switch {
		case err != nil:
			stats.ErrorCount++
		case cmdTag.RowsAffected() > 0:
			stats.Imported++
		default:
			stats.Skipped++ // deduplicated
		}
	}
}

// NormalizeProjectID parses a string or generates a default UUID if empty (for dry-run)
func NormalizeProjectID(s string) (uuid.UUID, error) {
	if s == "" {
		return uuid.Nil, fmt.Errorf("project-id is required")
	}
	return uuid.Parse(s)
}
