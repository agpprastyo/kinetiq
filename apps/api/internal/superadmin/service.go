package superadmin

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidStatus = errors.New("invalid status: must be active or paused")
	ErrNotFound      = errors.New("resource not found")
)

type Service interface {
	GetOverview(ctx context.Context) (*PlatformOverview, error)
	ListTenants(ctx context.Context, limit, offset int) ([]TenantDetail, int64, error)
	OverrideTenantQuota(ctx context.Context, actorID, actorEmail, orgID string, quota int64, plan, ip, ua string) error
	SetProjectStatus(ctx context.Context, actorID, actorEmail, projectID, status, reason, ip, ua string) error
	GetFinancials(ctx context.Context, limit int) (*FinancialSummary, error)
	ReconcileTransaction(ctx context.Context, actorID, actorEmail, orderID, status, ip, ua string) error
	ListAuditLogs(ctx context.Context, limit, offset int) ([]AuditLogEntry, int64, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) GetOverview(ctx context.Context) (*PlatformOverview, error) {
	return s.repo.GetOverview(ctx)
}

func (s *service) ListTenants(ctx context.Context, limit, offset int) ([]TenantDetail, int64, error) {
	return s.repo.ListTenants(ctx, limit, offset)
}

func (s *service) OverrideTenantQuota(ctx context.Context, actorID, actorEmail, orgID string, quota int64, plan, ip, ua string) error {
	if quota < 0 {
		quota = 0
	}
	err := s.repo.UpdateTenantQuota(ctx, orgID, quota, plan)
	if err != nil {
		return err
	}

	// Audit trail record
	_ = s.repo.RecordAuditLog(ctx, &AuditLogEntry{
		ActorID:    actorID,
		ActorEmail: actorEmail,
		Action:     "TENANT_QUOTA_OVERRIDE",
		TargetType: "organization",
		TargetID:   orgID,
		Details: map[string]interface{}{
			"monthly_event_quota": quota,
			"plan":                plan,
		},
		IPAddress: ip,
		UserAgent: ua,
	})

	return nil
}

func (s *service) SetProjectStatus(ctx context.Context, actorID, actorEmail, projectID, status, reason, ip, ua string) error {
	normalized := strings.ToLower(strings.TrimSpace(status))
	if normalized != "active" && normalized != "paused" {
		return ErrInvalidStatus
	}

	err := s.repo.SetProjectStatus(ctx, projectID, normalized)
	if err != nil {
		return err
	}

	action := "PROJECT_FORCE_PAUSE"
	if normalized == "active" {
		action = "PROJECT_RESUME"
	}

	_ = s.repo.RecordAuditLog(ctx, &AuditLogEntry{
		ActorID:    actorID,
		ActorEmail: actorEmail,
		Action:     action,
		TargetType: "project",
		TargetID:   projectID,
		Details: map[string]interface{}{
			"status": normalized,
			"reason": reason,
		},
		IPAddress: ip,
		UserAgent: ua,
	})

	return nil
}

func (s *service) GetFinancials(ctx context.Context, limit int) (*FinancialSummary, error) {
	return s.repo.GetFinancialSummary(ctx, limit)
}

func (s *service) ReconcileTransaction(ctx context.Context, actorID, actorEmail, orderID, status, ip, ua string) error {
	normalizedStatus := strings.ToLower(strings.TrimSpace(status))
	validStatuses := map[string]bool{
		"paid":    true,
		"settled": true,
		"pending": true,
		"expired": true,
		"failed":  true,
	}
	if !validStatuses[normalizedStatus] {
		return fmt.Errorf("invalid transaction status: %s", status)
	}

	err := s.repo.ReconcileTransaction(ctx, orderID, normalizedStatus)
	if err != nil {
		return err
	}

	_ = s.repo.RecordAuditLog(ctx, &AuditLogEntry{
		ActorID:    actorID,
		ActorEmail: actorEmail,
		Action:     "FINANCIAL_RECONCILE",
		TargetType: "payment_transaction",
		TargetID:   orderID,
		Details: map[string]interface{}{
			"status": normalizedStatus,
		},
		IPAddress: ip,
		UserAgent: ua,
	})

	return nil
}

func (s *service) ListAuditLogs(ctx context.Context, limit, offset int) ([]AuditLogEntry, int64, error) {
	return s.repo.ListAuditLogs(ctx, limit, offset)
}
