package billing

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	QuotaStarterFree = int64(100_000)
	QuotaGrowthPro   = int64(1_000_000)
	QuotaEnterprise  = int64(10_000_000)
)

type QuotaResult struct {
	Allowed   bool      `json:"allowed"`
	Limit     int64     `json:"limit"`
	Used      int64     `json:"used"`
	Remaining int64     `json:"remaining"`
	ResetTime time.Time `json:"reset_time"`
	Warning80 bool      `json:"warning_80"`
}

type ProjectQuotaInfo struct {
	ProjectID       string    `json:"project_id"`
	Plan            string    `json:"plan"`
	BillingProvider string    `json:"billing_provider"`
	MonthlyLimit    int64     `json:"monthly_limit"`
	UsedThisMonth   int64     `json:"used_this_month"`
	Remaining       int64     `json:"remaining"`
	UsagePct        float64   `json:"usage_pct"`
	ResetTime       time.Time `json:"reset_time"`
}

type QuotaEnforcer interface {
	CheckAndRecordUsage(ctx context.Context, projectID uuid.UUID, eventCount int) (*QuotaResult, error)
	GetProjectQuota(ctx context.Context, projectID uuid.UUID) (*ProjectQuotaInfo, error)
}

type RedisQuotaEnforcer struct {
	pool   *pgxpool.Pool
	redis  *redis.Client
	logger *slog.Logger
}

func NewRedisQuotaEnforcer(pool *pgxpool.Pool, redisClient *redis.Client, logger *slog.Logger) *RedisQuotaEnforcer {
	return &RedisQuotaEnforcer{
		pool:   pool,
		redis:  redisClient,
		logger: logger,
	}
}

// GetProjectQuota resolves the current month's event quota and usage for a project
func (q *RedisQuotaEnforcer) GetProjectQuota(ctx context.Context, projectID uuid.UUID) (*ProjectQuotaInfo, error) {
	now := time.Now().UTC()
	resetTime := endOfMonth(now)
	monthKey := now.Format("2006-01")

	// 1. Query project's organization plan & quota
	plan := "starter"
	provider := "midtrans"
	limit := QuotaStarterFree

	if q.pool != nil {
		var orgPlan, orgProvider *string
		var orgQuota *int64

		err := q.pool.QueryRow(ctx, `
			SELECT o."plan", o."billingProvider", o."monthlyEventQuota"
			FROM projects p
			LEFT JOIN "organization" o ON (
				p.organization_id::text = o.id 
				OR o.id IN (
					SELECT m."organizationId" FROM "member" m WHERE m."userId" = p.owner_user_id LIMIT 1
				)
			)
			WHERE p.id = $1
			LIMIT 1
		`, projectID).Scan(&orgPlan, &orgProvider, &orgQuota)

		if err == nil {
			if orgPlan != nil && *orgPlan != "" {
				plan = strings.ToLower(*orgPlan)
			}
			if orgProvider != nil && *orgProvider != "" {
				provider = strings.ToLower(*orgProvider)
			}
			if orgQuota != nil && *orgQuota > 0 {
				limit = *orgQuota
			} else {
				switch plan {
				case "growth":
					limit = QuotaGrowthPro
				case "enterprise":
					limit = QuotaEnterprise
				default:
					limit = QuotaStarterFree
				}
			}
		}
	}

	// 2. Query usage from Redis
	var used int64
	if q.redis != nil {
		usageKey := fmt.Sprintf("quota:usage:%s:%s", projectID.String(), monthKey)
		val, err := q.redis.Get(ctx, usageKey).Int64()
		if err == nil {
			used = val
		}
	}

	remaining := limit - used
	if remaining < 0 {
		remaining = 0
	}

	usagePct := 0.0
	if limit > 0 {
		usagePct = (float64(used) / float64(limit)) * 100.0
	}

	return &ProjectQuotaInfo{
		ProjectID:       projectID.String(),
		Plan:            plan,
		BillingProvider: provider,
		MonthlyLimit:    limit,
		UsedThisMonth:   used,
		Remaining:       remaining,
		UsagePct:        usagePct,
		ResetTime:       resetTime,
	}, nil
}

// CheckAndRecordUsage checks if project has quota available and atomically records usage
func (q *RedisQuotaEnforcer) CheckAndRecordUsage(ctx context.Context, projectID uuid.UUID, eventCount int) (*QuotaResult, error) {
	now := time.Now().UTC()
	resetTime := endOfMonth(now)
	monthKey := now.Format("2006-01")

	quotaInfo, err := q.GetProjectQuota(ctx, projectID)
	if err != nil {
		// Fallback to starter limit on DB error to avoid blocking ingestion
		quotaInfo = &ProjectQuotaInfo{
			ProjectID:    projectID.String(),
			Plan:         "starter",
			MonthlyLimit: QuotaStarterFree,
			ResetTime:    resetTime,
		}
	}

	limit := quotaInfo.MonthlyLimit
	addCount := int64(eventCount)
	if addCount < 1 {
		addCount = 1
	}

	if q.redis == nil {
		// When redis is not connected, allow with standard starter metrics
		return &QuotaResult{
			Allowed:   true,
			Limit:     limit,
			Used:      addCount,
			Remaining: limit - addCount,
			ResetTime: resetTime,
			Warning80: false,
		}, nil
	}

	usageKey := fmt.Sprintf("quota:usage:%s:%s", projectID.String(), monthKey)

	// Fetch current usage first
	currentUsed, err := q.redis.Get(ctx, usageKey).Int64()
	if err != nil && err != redis.Nil {
		if q.logger != nil {
			q.logger.WarnContext(ctx, "failed to get quota usage from redis", slog.String("error", err.Error()))
		}
		currentUsed = 0
	}

	// Check if already exceeded or adding these events will breach 100%
	if currentUsed+addCount > limit {
		return &QuotaResult{
			Allowed:   false,
			Limit:     limit,
			Used:      currentUsed,
			Remaining: 0,
			ResetTime: resetTime,
			Warning80: true,
		}, nil
	}

	// Atomically increment and set TTL of 65 days
	pipe := q.redis.Pipeline()
	incrCmd := pipe.IncrBy(ctx, usageKey, addCount)
	pipe.Expire(ctx, usageKey, 65*24*time.Hour)
	_, err = pipe.Exec(ctx)
	if err != nil {
		if q.logger != nil {
			q.logger.WarnContext(ctx, "failed to increment quota usage in redis", slog.String("error", err.Error()))
		}
	}

	newUsed := incrCmd.Val()
	remaining := limit - newUsed
	if remaining < 0 {
		remaining = 0
	}

	warning80 := float64(newUsed) >= float64(limit)*0.8

	return &QuotaResult{
		Allowed:   true,
		Limit:     limit,
		Used:      newUsed,
		Remaining: remaining,
		ResetTime: resetTime,
		Warning80: warning80,
	}, nil
}

func endOfMonth(t time.Time) time.Time {
	// 1st of next month minus 1 millisecond
	year, month, _ := t.Date()
	firstOfNextMonth := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
	return firstOfNextMonth.Add(-time.Millisecond)
}
