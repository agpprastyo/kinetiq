package project

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "streampulse/db/sqlc"
)

type Project struct {
	ID          uuid.UUID `json:"id"`
	OwnerUserID string    `json:"owner_user_id,omitempty"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	APIKey      string    `json:"api_key,omitempty"`
}

type Repository interface {
	CreateProject(ctx context.Context, ownerUserID, name string) (*Project, error)
	ListProjects(ctx context.Context, ownerUserID string) ([]Project, error)
	GetProject(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*Project, error)
	RotateAPIKey(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*Project, string, error)
	CanUserManageOrg(ctx context.Context, userID, orgID string) (bool, error)
}

type SQLCRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	logger  *slog.Logger
}

func NewSQLCRepository(pool *pgxpool.Pool, logger *slog.Logger) *SQLCRepository {
	return &SQLCRepository{
		pool:    pool,
		queries: db.New(pool),
		logger:  logger,
	}
}

// GenerateAPIKey creates a raw key formatted as sp_live_<prefix>_<secret>
// and returns (rawKey, prefix, hash).
func GenerateAPIKey() (rawKey string, prefix string, hash string, err error) {
	prefixBytes := make([]byte, 6)
	if _, err := rand.Read(prefixBytes); err != nil {
		return "", "", "", err
	}
	prefix = hex.EncodeToString(prefixBytes)

	secretBytes := make([]byte, 16)
	if _, err := rand.Read(secretBytes); err != nil {
		return "", "", "", err
	}
	secret := hex.EncodeToString(secretBytes)

	rawKey = fmt.Sprintf("sp_live_%s_%s", prefix, secret)
	h := sha256.Sum256([]byte(rawKey))
	hash = hex.EncodeToString(h[:])

	return rawKey, prefix, hash, nil
}

func toUUID(pgUUID pgtype.UUID) uuid.UUID {
	return uuid.UUID(pgUUID.Bytes)
}

func toPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{
		Bytes: [16]byte(id),
		Valid: true,
	}
}

func (r *SQLCRepository) CreateProject(ctx context.Context, ownerUserID, name string) (*Project, error) {
	if r.logger != nil {
		r.logger.DebugContext(ctx, "executing SQL transaction to create project and api key",
			slog.String("owner_user_id", ownerUserID),
			slog.String("project_name", name),
		)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)

	projectID := uuid.New()
	pRow, err := qtx.CreateProject(ctx, db.CreateProjectParams{
		ID:          toPgUUID(projectID),
		OwnerUserID: ownerUserID,
		Name:        name,
		Status:      "active",
	})
	if err != nil {
		if r.logger != nil {
			r.logger.ErrorContext(ctx, "failed to insert project row", slog.String("error", err.Error()))
		}
		return nil, err
	}

	rawKey, prefix, keyHash, err := GenerateAPIKey()
	if err != nil {
		return nil, err
	}

	keyID := uuid.New()
	_, err = qtx.CreateProjectAPIKey(ctx, db.CreateProjectAPIKeyParams{
		ID:        toPgUUID(keyID),
		ProjectID: pRow.ID,
		KeyPrefix: prefix,
		KeyHash:   keyHash,
	})
	if err != nil {
		if r.logger != nil {
			r.logger.ErrorContext(ctx, "failed to insert api key", slog.String("error", err.Error()))
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	if r.logger != nil {
		r.logger.InfoContext(ctx, "successfully persisted new project",
			slog.String("project_id", projectID.String()),
			slog.String("key_prefix", prefix),
		)
	}

	return &Project{
		ID:          toUUID(pRow.ID),
		OwnerUserID: pRow.OwnerUserID,
		Name:        pRow.Name,
		Status:      pRow.Status,
		CreatedAt:   pRow.CreatedAt.Time,
		UpdatedAt:   pRow.UpdatedAt.Time,
		APIKey:      rawKey,
	}, nil
}

func (r *SQLCRepository) ListProjects(ctx context.Context, ownerUserID string) ([]Project, error) {
	if r.logger != nil {
		r.logger.DebugContext(ctx, "querying projects by owner", slog.String("owner_user_id", ownerUserID))
	}

	rows, err := r.queries.ListProjectsByOwner(ctx, ownerUserID)
	if err != nil {
		if r.logger != nil {
			r.logger.ErrorContext(ctx, "failed to list projects", slog.String("error", err.Error()))
		}
		return nil, err
	}

	projects := make([]Project, 0, len(rows))
	for _, row := range rows {
		projects = append(projects, Project{
			ID:          toUUID(row.ID),
			OwnerUserID: row.OwnerUserID,
			Name:        row.Name,
			Status:      row.Status,
			CreatedAt:   row.CreatedAt.Time,
			UpdatedAt:   row.UpdatedAt.Time,
		})
	}
	return projects, nil
}

func (r *SQLCRepository) GetProject(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*Project, error) {
	if r.logger != nil {
		r.logger.DebugContext(ctx, "querying project by id and owner",
			slog.String("project_id", projectID.String()),
			slog.String("owner_user_id", ownerUserID),
		)
	}

	row, err := r.queries.GetProjectByIDAndOwner(ctx, db.GetProjectByIDAndOwnerParams{
		ID:          toPgUUID(projectID),
		OwnerUserID: ownerUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil // Not found
		}
		if r.logger != nil {
			r.logger.ErrorContext(ctx, "error querying project", slog.String("error", err.Error()))
		}
		return nil, err
	}

	return &Project{
		ID:          toUUID(row.ID),
		OwnerUserID: row.OwnerUserID,
		Name:        row.Name,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}, nil
}

func (r *SQLCRepository) RotateAPIKey(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*Project, string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)

	pRow, err := qtx.GetProjectByIDAndOwner(ctx, db.GetProjectByIDAndOwnerParams{
		ID:          toPgUUID(projectID),
		OwnerUserID: ownerUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, "", errors.New("project not found or unauthorized")
		}
		return nil, "", err
	}

	// Revoke old active keys
	if err := qtx.RevokeActiveKeysForProject(ctx, toPgUUID(projectID)); err != nil {
		return nil, "", err
	}

	// Issue new key
	rawKey, prefix, keyHash, err := GenerateAPIKey()
	if err != nil {
		return nil, "", err
	}

	keyID := uuid.New()
	_, err = qtx.CreateProjectAPIKey(ctx, db.CreateProjectAPIKeyParams{
		ID:        toPgUUID(keyID),
		ProjectID: pRow.ID,
		KeyPrefix: prefix,
		KeyHash:   keyHash,
	})
	if err != nil {
		return nil, "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, "", err
	}

	return &Project{
		ID:          projectID,
		OwnerUserID: ownerUserID,
		Name:        pRow.Name,
		Status:      pRow.Status,
		CreatedAt:   pRow.CreatedAt.Time,
		UpdatedAt:   pRow.UpdatedAt.Time,
		APIKey:      rawKey,
	}, rawKey, nil
}
func (r *SQLCRepository) CanUserManageOrg(ctx context.Context, userID, orgID string) (bool, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM organization_members
		WHERE organization_id = $1
		  AND user_id = $2
		  AND role IN ('owner', 'admin')
	`, orgID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
