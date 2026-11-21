package superadmin

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"kinetiq/internal/response"
)

type Repository interface {
	GetOverview(ctx context.Context) (*PlatformOverview, error)
	ListTenants(ctx context.Context, limit, offset int) ([]TenantDetail, int64, error)
	UpdateTenantQuota(ctx context.Context, orgID string, quota int64, plan string) error
	SetProjectStatus(ctx context.Context, projectID string, status string) error
	GetFinancialSummary(ctx context.Context, limit int) (*FinancialSummary, error)
	ReconcileTransaction(ctx context.Context, orderID string, status string) error
	RecordAuditLog(ctx context.Context, entry *AuditLogEntry) error
	ListAuditLogs(ctx context.Context, limit, offset int) ([]AuditLogEntry, int64, error)
}

type pgRepository struct {
	pool *pgxpool.Pool
	rdb  *redis.Client
}

func NewRepository(pool *pgxpool.Pool, rdb *redis.Client) Repository {
	return &pgRepository{
		pool: pool,
		rdb:  rdb,
	}
}

func (r *pgRepository) GetOverview(ctx context.Context) (*PlatformOverview, error) {
	overview := &PlatformOverview{
		Timestamp:    time.Now().UTC(),
		SystemHealth: "healthy",
	}

	// 1. Total users
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM "user"`).Scan(&overview.TotalUsers)

	// 2. Total organizations
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM "organization"`).Scan(&overview.TotalOrganizations)

	// 3. Total projects
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM projects`).Scan(&overview.TotalProjects)

	// 4. Total events
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM events`).Scan(&overview.TotalEvents)

	// 5. Total dead letters
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM event_dead_letters`).Scan(&overview.TotalDeadLetters)

	// 6. Redis stream metrics (Stream lag / pending)
	if r.rdb != nil {
		streamLen, err := r.rdb.XLen(ctx, "events:stream").Result()
		if err == nil {
			overview.LiveStreamLag = streamLen
		}
		// Active consumer worker groups
		groups, err := r.rdb.XInfoGroups(ctx, "events:stream").Result()
		if err == nil {
			consumersCount := 0
			for _, g := range groups {
				consumersCount += int(g.Consumers)
			}
			overview.ActiveWorkersCount = consumersCount
		}
	}

	// 7. Database connection pool stats
	stat := r.pool.Stat()
	overview.DatabaseStats = DatabasePoolStats{
		AcquiredConns: stat.AcquiredConns(),
		IdleConns:     stat.IdleConns(),
		TotalConns:    stat.TotalConns(),
		MaxConns:      stat.MaxConns(),
	}

	return overview, nil
}

func (r *pgRepository) ListTenants(ctx context.Context, limit, offset int) ([]TenantDetail, int64, error) {
	if limit <= 0 {
		limit = response.DefaultPageLimit
	}
	if limit > response.MaxPageLimit {
		limit = response.MaxPageLimit
	}
	if offset < 0 {
		offset = 0
	}

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM "organization"`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count tenants: %w", err)
	}

	query := `
		SELECT 
			o.id, 
			o.name, 
			o.slug, 
			o.plan, 
			o."monthlyEventQuota",
			o."createdAt",
			COALESCE(u.id, '') AS owner_user_id,
			COALESCE(u.email, '') AS owner_email,
			COALESCE(u."twoFactorEnabled", false) AS two_factor_enabled,
			COALESCE((
				SELECT COUNT(*) 
				FROM projects p 
				WHERE p.organization_id::text = o.id
				   OR p.owner_user_id IN (
				       SELECT m."userId" FROM "member" m WHERE m."organizationId" = o.id
				   )
			), 0) AS total_projects,
			COALESCE((
				SELECT COUNT(*) 
				FROM events e
				JOIN projects p ON p.id = e.project_id
				WHERE (
				    p.organization_id::text = o.id 
				    OR p.owner_user_id IN (
				        SELECT m."userId" FROM "member" m WHERE m."organizationId" = o.id
				    )
				)
				AND e.occurred_at >= date_trunc('month', NOW())
			), 0) AS current_usage
		FROM "organization" o
		LEFT JOIN "member" m ON m."organizationId" = o.id AND m.role = 'owner'
		LEFT JOIN "user" u ON u.id = m."userId"
		ORDER BY o."createdAt" DESC, o.id DESC
		LIMIT $1 OFFSET $2;
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query tenants: %w", err)
	}
	defer rows.Close()

	var tenants []TenantDetail
	for rows.Next() {
		var t TenantDetail
		err := rows.Scan(
			&t.OrganizationID,
			&t.OrganizationName,
			&t.Slug,
			&t.Plan,
			&t.MonthlyEventQuota,
			&t.CreatedAt,
			&t.OwnerUserID,
			&t.OwnerEmail,
			&t.TwoFactorEnabled,
			&t.TotalProjects,
			&t.CurrentMonthUsage,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan tenant: %w", err)
		}

		if t.MonthlyEventQuota > 0 {
			t.UsagePercentage = (float64(t.CurrentMonthUsage) / float64(t.MonthlyEventQuota)) * 100.0
		} else {
			t.UsagePercentage = 0.0
		}

		tenants = append(tenants, t)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return tenants, total, nil
}

func (r *pgRepository) UpdateTenantQuota(ctx context.Context, orgID string, quota int64, plan string) error {
	query := `
		UPDATE "organization"
		SET "monthlyEventQuota" = CASE WHEN $2 > 0 THEN $2 ELSE "monthlyEventQuota" END,
		    plan = CASE WHEN $3 <> '' THEN $3 ELSE plan END
		WHERE id = $1;
	`
	cmd, err := r.pool.Exec(ctx, query, orgID, quota, plan)
	if err != nil {
		return fmt.Errorf("failed to update quota: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("tenant %s not found", orgID)
	}
	return nil
}

func (r *pgRepository) SetProjectStatus(ctx context.Context, projectID string, status string) error {
	query := `
		UPDATE projects
		SET status = $2, updated_at = NOW()
		WHERE id = $1;
	`
	cmd, err := r.pool.Exec(ctx, query, projectID, status)
	if err != nil {
		return fmt.Errorf("failed to update project status: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("project %s not found", projectID)
	}
	return nil
}

func (r *pgRepository) GetFinancialSummary(ctx context.Context, limit int) (*FinancialSummary, error) {
	if limit <= 0 {
		limit = 50
	}

	summary := &FinancialSummary{
		RecentOrders: []FinancialTransaction{},
	}

	// Calculate aggregates
	aggQuery := `
		SELECT 
			COALESCE(SUM(CASE WHEN currency = 'IDR' AND status IN ('paid', 'settled') THEN amount ELSE 0 END), 0) AS total_idr,
			COALESCE(SUM(CASE WHEN currency = 'USD' AND status IN ('paid', 'settled') THEN amount ELSE 0 END), 0) AS total_usd,
			COUNT(CASE WHEN status IN ('paid', 'settled') THEN 1 END) AS paid_count,
			COUNT(CASE WHEN status = 'pending' THEN 1 END) AS pending_count
		FROM payment_transactions;
	`
	err := r.pool.QueryRow(ctx, aggQuery).Scan(
		&summary.TotalRevenueIDR,
		&summary.TotalRevenueUSD,
		&summary.PaidCount,
		&summary.PendingCount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query financial summary aggregates: %w", err)
	}

	// Fetch recent transactions
	txQuery := `
		SELECT 
			pt.id, 
			pt.organization_id, 
			o.name, 
			pt.user_id, 
			pt.order_id, 
			pt.provider, 
			pt.plan, 
			pt.amount, 
			pt.currency, 
			pt.status, 
			pt.created_at
		FROM payment_transactions pt
		LEFT JOIN "organization" o ON o.id = pt.organization_id
		ORDER BY pt.created_at DESC
		LIMIT $1;
	`
	rows, err := r.pool.Query(ctx, txQuery, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query transactions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var tx FinancialTransaction
		err := rows.Scan(
			&tx.ID,
			&tx.OrganizationID,
			&tx.OrganizationName,
			&tx.UserID,
			&tx.OrderID,
			&tx.Provider,
			&tx.Plan,
			&tx.Amount,
			&tx.Currency,
			&tx.Status,
			&tx.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		summary.RecentOrders = append(summary.RecentOrders, tx)
	}

	return summary, nil
}

func (r *pgRepository) ReconcileTransaction(ctx context.Context, orderID string, status string) error {
	query := `
		UPDATE payment_transactions
		SET status = $2, updated_at = NOW()
		WHERE order_id = $1 OR id = $1;
	`
	cmd, err := r.pool.Exec(ctx, query, orderID, status)
	if err != nil {
		return fmt.Errorf("failed to reconcile transaction: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("transaction %s not found", orderID)
	}
	return nil
}

func (r *pgRepository) RecordAuditLog(ctx context.Context, entry *AuditLogEntry) error {
	detailsJSON, err := json.Marshal(entry.Details)
	if err != nil {
		detailsJSON = []byte("{}")
	}

	query := `
		INSERT INTO platform_audit_logs (actor_id, actor_email, action, target_type, target_id, details, ip_address, user_agent, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		RETURNING id, created_at;
	`
	return r.pool.QueryRow(ctx, query,
		entry.ActorID,
		entry.ActorEmail,
		entry.Action,
		entry.TargetType,
		entry.TargetID,
		detailsJSON,
		entry.IPAddress,
		entry.UserAgent,
	).Scan(&entry.ID, &entry.CreatedAt)
}

func (r *pgRepository) ListAuditLogs(ctx context.Context, limit, offset int) ([]AuditLogEntry, int64, error) {
	if limit <= 0 {
		limit = response.DefaultPageLimit
	}
	if limit > response.MaxPageLimit {
		limit = response.MaxPageLimit
	}
	if offset < 0 {
		offset = 0
	}

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM platform_audit_logs`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count audit logs: %w", err)
	}

	query := `
		SELECT id, actor_id, actor_email, action, target_type, target_id, details, ip_address, user_agent, created_at
		FROM platform_audit_logs
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2;
	`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query audit logs: %w", err)
	}
	defer rows.Close()

	var logs []AuditLogEntry
	for rows.Next() {
		var entry AuditLogEntry
		var rawDetails []byte
		err := rows.Scan(
			&entry.ID,
			&entry.ActorID,
			&entry.ActorEmail,
			&entry.Action,
			&entry.TargetType,
			&entry.TargetID,
			&rawDetails,
			&entry.IPAddress,
			&entry.UserAgent,
			&entry.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan audit log: %w", err)
		}
		if len(rawDetails) > 0 {
			_ = json.Unmarshal(rawDetails, &entry.Details)
		}
		logs = append(logs, entry)
	}

	return logs, total, nil
}
