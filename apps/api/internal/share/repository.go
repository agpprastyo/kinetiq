package share

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("shared dashboard not found")

type Repository interface {
	Create(ctx context.Context, projectID uuid.UUID, slug, tokenHash string, scope ScopeConfig, expiresAt *time.Time) (*SharedDashboard, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]SharedDashboard, error)
	Delete(ctx context.Context, projectID, shareID uuid.UUID) error
	GetBySlug(ctx context.Context, slug string) (*SharedDashboard, error)
}

type SQLRepository struct {
	pool *pgxpool.Pool
}

func NewSQLRepository(pool *pgxpool.Pool) *SQLRepository {
	return &SQLRepository{pool: pool}
}

func (r *SQLRepository) Create(ctx context.Context, projectID uuid.UUID, slug, tokenHash string, scope ScopeConfig, expiresAt *time.Time) (*SharedDashboard, error) {
	scopeBytes, err := json.Marshal(scope)
	if err != nil {
		return nil, err
	}
	var out SharedDashboard
	var rawScope []byte
	err = r.pool.QueryRow(ctx, `
		INSERT INTO shared_dashboards (project_id, slug, token_hash, scope_config, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, project_id, slug, scope_config, expires_at, created_at
	`, projectID, slug, tokenHash, scopeBytes, expiresAt).Scan(
		&out.ID,
		&out.ProjectID,
		&out.Slug,
		&rawScope,
		&out.ExpiresAt,
		&out.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if len(rawScope) > 0 {
		_ = json.Unmarshal(rawScope, &out.ScopeConfig)
	}
	out.ScopeConfig = out.ScopeConfig.WithDefaults()
	return &out, nil
}

func (r *SQLRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]SharedDashboard, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, project_id, slug, scope_config, expires_at, created_at
		FROM shared_dashboards
		WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT 50
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]SharedDashboard, 0)
	for rows.Next() {
		var item SharedDashboard
		var rawScope []byte
		if err := rows.Scan(&item.ID, &item.ProjectID, &item.Slug, &rawScope, &item.ExpiresAt, &item.CreatedAt); err != nil {
			return nil, err
		}
		if len(rawScope) > 0 {
			_ = json.Unmarshal(rawScope, &item.ScopeConfig)
		}
		item.ScopeConfig = item.ScopeConfig.WithDefaults()
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *SQLRepository) Delete(ctx context.Context, projectID, shareID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM shared_dashboards
		WHERE id = $1 AND project_id = $2
	`, shareID, projectID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) GetBySlug(ctx context.Context, slug string) (*SharedDashboard, error) {
	var item SharedDashboard
	var rawScope []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, project_id, slug, scope_config, expires_at, created_at
		FROM shared_dashboards
		WHERE slug = $1 AND (expires_at IS NULL OR expires_at > NOW())
	`, slug).Scan(&item.ID, &item.ProjectID, &item.Slug, &rawScope, &item.ExpiresAt, &item.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(rawScope) > 0 {
		_ = json.Unmarshal(rawScope, &item.ScopeConfig)
	}
	item.ScopeConfig = item.ScopeConfig.WithDefaults()
	return &item, nil
}
