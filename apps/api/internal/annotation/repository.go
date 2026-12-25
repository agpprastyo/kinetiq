package annotation

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	List(ctx context.Context, projectID uuid.UUID, from, to time.Time) ([]Annotation, error)
	Create(ctx context.Context, projectID uuid.UUID, label, category string, occurredAt time.Time, metadata json.RawMessage) (*Annotation, error)
	Delete(ctx context.Context, projectID, annotationID uuid.UUID) (bool, error)
}

type SQLRepository struct {
	pool *pgxpool.Pool
}

func NewSQLRepository(pool *pgxpool.Pool) *SQLRepository {
	return &SQLRepository{pool: pool}
}

func (r *SQLRepository) List(ctx context.Context, projectID uuid.UUID, from, to time.Time) ([]Annotation, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, project_id, label, category, occurred_at, metadata, created_at
		FROM project_annotations
		WHERE project_id = $1 AND occurred_at >= $2 AND occurred_at < $3
		ORDER BY occurred_at ASC, created_at ASC
		LIMIT 200
	`, projectID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Annotation, 0)
	for rows.Next() {
		var item Annotation
		if err := rows.Scan(
			&item.ID,
			&item.ProjectID,
			&item.Label,
			&item.Category,
			&item.OccurredAt,
			&item.Metadata,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		if len(item.Metadata) == 0 {
			item.Metadata = json.RawMessage(`{}`)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *SQLRepository) Create(ctx context.Context, projectID uuid.UUID, label, category string, occurredAt time.Time, metadata json.RawMessage) (*Annotation, error) {
	if len(metadata) == 0 {
		metadata = json.RawMessage(`{}`)
	}
	var item Annotation
	err := r.pool.QueryRow(ctx, `
		INSERT INTO project_annotations (project_id, label, category, occurred_at, metadata)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, project_id, label, category, occurred_at, metadata, created_at
	`, projectID, label, category, occurredAt, metadata).Scan(
		&item.ID,
		&item.ProjectID,
		&item.Label,
		&item.Category,
		&item.OccurredAt,
		&item.Metadata,
		&item.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if len(item.Metadata) == 0 {
		item.Metadata = json.RawMessage(`{}`)
	}
	return &item, nil
}

func (r *SQLRepository) Delete(ctx context.Context, projectID, annotationID uuid.UUID) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM project_annotations
		WHERE id = $1 AND project_id = $2
	`, annotationID, projectID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
