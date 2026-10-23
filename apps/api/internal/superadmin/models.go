package superadmin

import (
	"time"
)

// PlatformOverview summarizes global cluster and platform metrics
type PlatformOverview struct {
	TotalUsers         int64             `json:"total_users"`
	TotalOrganizations int64             `json:"total_organizations"`
	TotalProjects      int64             `json:"total_projects"`
	TotalEvents        int64             `json:"total_events"`
	TotalDeadLetters   int64             `json:"total_dead_letters"`
	LiveStreamLag      int64             `json:"live_stream_lag"`
	ActiveWorkersCount int               `json:"active_workers_count"`
	DatabaseStats      DatabasePoolStats `json:"database_stats"`
	SystemHealth       string            `json:"system_health"`
	Timestamp          time.Time         `json:"timestamp"`
}

type DatabasePoolStats struct {
	AcquiredConns int32 `json:"acquired_conns"`
	IdleConns     int32 `json:"idle_conns"`
	TotalConns    int32 `json:"total_conns"`
	MaxConns      int32 `json:"max_conns"`
}

// TenantDetail represents multi-tenant governance details
type TenantDetail struct {
	OrganizationID    string    `json:"organization_id"`
	OrganizationName  string    `json:"organization_name"`
	Slug              string    `json:"slug"`
	Plan              string    `json:"plan"`
	MonthlyEventQuota int64     `json:"monthly_event_quota"`
	CurrentMonthUsage int64     `json:"current_month_usage"`
	UsagePercentage   float64   `json:"usage_percentage"`
	TotalProjects     int       `json:"total_projects"`
	OwnerUserID       string    `json:"owner_user_id"`
	OwnerEmail        string    `json:"owner_email"`
	TwoFactorEnabled  bool      `json:"two_factor_enabled"`
	CreatedAt         time.Time `json:"created_at"`
}

// FinancialSummary models aggregated revenue across Midtrans IDR and Stripe USD
type FinancialSummary struct {
	TotalRevenueIDR float64                `json:"total_revenue_idr"`
	TotalRevenueUSD float64                `json:"total_revenue_usd"`
	PaidCount       int64                  `json:"paid_transactions_count"`
	PendingCount    int64                  `json:"pending_transactions_count"`
	RecentOrders    []FinancialTransaction `json:"recent_transactions"`
}

type FinancialTransaction struct {
	ID               string    `json:"id"`
	OrganizationID   *string   `json:"organization_id"`
	OrganizationName *string   `json:"organization_name"`
	UserID           string    `json:"user_id"`
	OrderID          string    `json:"order_id"`
	Provider         string    `json:"provider"`
	Plan             string    `json:"plan"`
	Amount           float64   `json:"amount"`
	Currency         string    `json:"currency"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

// AuditLogEntry models actions taken by platform administrators
type AuditLogEntry struct {
	ID         string                 `json:"id"`
	ActorID    string                 `json:"actor_id"`
	ActorEmail string                 `json:"actor_email"`
	Action     string                 `json:"action"`
	TargetType string                 `json:"target_type"`
	TargetID   string                 `json:"target_id"`
	Details    map[string]interface{} `json:"details"`
	IPAddress  string                 `json:"ip_address,omitempty"`
	UserAgent  string                 `json:"user_agent,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
}

// UpdateQuotaRequest payload to override workspace quota
type UpdateQuotaRequest struct {
	MonthlyEventQuota int64  `json:"monthly_event_quota"`
	Plan              string `json:"plan"`
}

// ForcePauseRequest payload to pause or resume project
type ForcePauseRequest struct {
	Reason string `json:"reason"`
	Status string `json:"status"` // "active" or "paused"
}
