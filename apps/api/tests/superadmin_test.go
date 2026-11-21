package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"kinetiq/internal/config"
	"kinetiq/internal/superadmin"
)

func TestSuperadminMissionControl(t *testing.T) {
	os.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	os.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	server := setupTestServer()
	adminCookie := "admin_session_cookie"
	regularUserCookie := "user1_session_cookie"

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("failed to connect to db: %v", err)
	}
	defer pool.Close()

	// 1. Seed a test organization and project for governance testing
	testOrgID := fmt.Sprintf("org_%s", uuid.NewString()[:8])
	_, err = pool.Exec(context.Background(),
		`INSERT INTO "organization" (id, name, slug, plan, "monthlyEventQuota", "createdAt")
		 VALUES ($1, $2, $3, 'starter', 100000, NOW())
		 ON CONFLICT (id) DO NOTHING`,
		testOrgID, "Test Superadmin Org", "superadmin-org-"+testOrgID,
	)
	if err != nil {
		t.Fatalf("failed to seed test organization: %v", err)
	}

	testProjectID := uuid.New()
	projectName := fmt.Sprintf("Superadmin Target Project %s", testProjectID.String()[:8])
	_, err = pool.Exec(context.Background(),
		`INSERT INTO projects (id, name, owner_user_id, status, created_at, updated_at)
		 VALUES ($1, $2, 'admin-1-id', 'active', NOW(), NOW())
		 ON CONFLICT (id) DO NOTHING`,
		testProjectID, projectName,
	)
	if err != nil {
		t.Fatalf("failed to seed test project: %v", err)
	}

	// Seed a test payment transaction
	testOrderID := fmt.Sprintf("order_%s", uuid.NewString()[:8])
	_, err = pool.Exec(context.Background(),
		`INSERT INTO payment_transactions (id, organization_id, user_id, order_id, provider, plan, amount, currency, status, created_at)
		 VALUES ($1, $2, 'admin-1-id', $3, 'midtrans', 'growth', 499000, 'IDR', 'pending', NOW())
		 ON CONFLICT (id) DO NOTHING`,
		"tx_"+testOrderID, testOrgID, testOrderID,
	)
	if err != nil {
		t.Fatalf("failed to seed test payment transaction: %v", err)
	}

	// 2. Test RBAC: Regular user must get 403 Forbidden
	t.Run("RBAC: Regular user gets 403 Forbidden on /ops/overview", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/ops/overview", nil)
		req.Header.Set("Cookie", regularUserCookie)

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("unexpected request error: %v", err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected status 403 Forbidden, got %d", resp.StatusCode)
		}
	})

	// 3. Test Superadmin Overview: Platform metrics & health
	t.Run("Superadmin: GET /api/v1/ops/overview returns platform telemetry", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/ops/overview", nil)
		req.Header.Set("Cookie", adminCookie)

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed to fetch overview: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 OK, got %d", resp.StatusCode)
		}

		var body struct {
			Data superadmin.PlatformOverview `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if body.Data.SystemHealth != "healthy" {
			t.Errorf("expected SystemHealth 'healthy', got '%s'", body.Data.SystemHealth)
		}
		if body.Data.DatabaseStats.TotalConns <= 0 {
			t.Errorf("expected database TotalConns > 0, got %d", body.Data.DatabaseStats.TotalConns)
		}
	})

	// 4. Test Superadmin Tenants Governance: List & Override Quota
	t.Run("Superadmin: GET /api/v1/ops/tenants and PATCH quota override", func(t *testing.T) {
		// List
		listReq := httptest.NewRequest(http.MethodGet, "/api/v1/ops/tenants?limit=10", nil)
		listReq.Header.Set("Cookie", adminCookie)

		listResp, err := server.Test(listReq)
		if err != nil {
			t.Fatalf("failed to list tenants: %v", err)
		}
		if listResp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 OK, got %d", listResp.StatusCode)
		}

		// Override Quota
		quotaPayload, _ := json.Marshal(map[string]interface{}{
			"monthly_event_quota": 5000000,
			"plan":                "enterprise",
		})
		patchReq := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/ops/tenants/%s/quota", testOrgID), bytes.NewReader(quotaPayload))
		patchReq.Header.Set("Content-Type", "application/json")
		patchReq.Header.Set("Cookie", adminCookie)

		patchResp, err := server.Test(patchReq)
		if err != nil {
			t.Fatalf("failed to patch quota: %v", err)
		}
		if patchResp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 OK on quota override, got %d", patchResp.StatusCode)
		}

		// Verify database reflected new quota
		var updatedQuota int64
		var updatedPlan string
		err = pool.QueryRow(context.Background(), `SELECT "monthlyEventQuota", plan FROM "organization" WHERE id = $1`, testOrgID).Scan(&updatedQuota, &updatedPlan)
		if err != nil {
			t.Fatalf("failed to verify quota in db: %v", err)
		}
		if updatedQuota != 5000000 || updatedPlan != "enterprise" {
			t.Errorf("expected quota 5000000 and plan enterprise, got quota=%d plan=%s", updatedQuota, updatedPlan)
		}
	})

	// 5. Test Project Emergency Pause & Resume
	t.Run("Superadmin: Emergency Pause and Resume Project", func(t *testing.T) {
		// Pause
		pausePayload, _ := json.Marshal(map[string]interface{}{
			"status": "paused",
			"reason": "Abusive event spam detected",
		})
		pauseReq := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/ops/projects/%s/status", testProjectID.String()), bytes.NewReader(pausePayload))
		pauseReq.Header.Set("Content-Type", "application/json")
		pauseReq.Header.Set("Cookie", adminCookie)

		pauseResp, err := server.Test(pauseReq)
		if err != nil {
			t.Fatalf("failed to pause project: %v", err)
		}
		if pauseResp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 OK on project pause, got %d", pauseResp.StatusCode)
		}

		var projectStatus string
		err = pool.QueryRow(context.Background(), `SELECT status FROM projects WHERE id = $1`, testProjectID).Scan(&projectStatus)
		if err != nil || projectStatus != "paused" {
			t.Fatalf("expected project status 'paused', got '%s'", projectStatus)
		}

		// Resume
		resumePayload, _ := json.Marshal(map[string]interface{}{
			"status": "active",
			"reason": "Investigation resolved",
		})
		resumeReq := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/ops/projects/%s/status", testProjectID.String()), bytes.NewReader(resumePayload))
		resumeReq.Header.Set("Content-Type", "application/json")
		resumeReq.Header.Set("Cookie", adminCookie)

		resumeResp, err := server.Test(resumeReq)
		if err != nil {
			t.Fatalf("failed to resume project: %v", err)
		}
		if resumeResp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 OK on project resume, got %d", resumeResp.StatusCode)
		}
	})

	// 6. Test Financials and Transaction Reconciliation
	t.Run("Superadmin: Financials overview & manual reconciliation", func(t *testing.T) {
		// Get Financials
		finReq := httptest.NewRequest(http.MethodGet, "/api/v1/ops/financials", nil)
		finReq.Header.Set("Cookie", adminCookie)

		finResp, err := server.Test(finReq)
		if err != nil {
			t.Fatalf("failed to get financials: %v", err)
		}
		if finResp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 OK, got %d", finResp.StatusCode)
		}

		// Reconcile transaction
		reconPayload, _ := json.Marshal(map[string]interface{}{
			"status": "settled",
		})
		reconReq := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/ops/financials/reconcile/%s", testOrderID), bytes.NewReader(reconPayload))
		reconReq.Header.Set("Content-Type", "application/json")
		reconReq.Header.Set("Cookie", adminCookie)

		reconResp, err := server.Test(reconReq)
		if err != nil {
			t.Fatalf("failed to reconcile transaction: %v", err)
		}
		if reconResp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 OK on reconcile, got %d", reconResp.StatusCode)
		}

		var txStatus string
		err = pool.QueryRow(context.Background(), `SELECT status FROM payment_transactions WHERE order_id = $1`, testOrderID).Scan(&txStatus)
		if err != nil || txStatus != "settled" {
			t.Fatalf("expected transaction status 'settled', got '%s'", txStatus)
		}
	})

	// 7. Test Audit Logs: Ensure all administrative actions were recorded
	t.Run("Superadmin: Audit trail inspection", func(t *testing.T) {
		auditReq := httptest.NewRequest(http.MethodGet, "/api/v1/ops/audit-logs?limit=10", nil)
		auditReq.Header.Set("Cookie", adminCookie)

		auditResp, err := server.Test(auditReq)
		if err != nil {
			t.Fatalf("failed to list audit logs: %v", err)
		}
		if auditResp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 OK on audit logs, got %d", auditResp.StatusCode)
		}

		var auditBody struct {
			Data struct {
				Items      []superadmin.AuditLogEntry `json:"items"`
				Pagination struct {
					Total int64 `json:"total"`
				} `json:"pagination"`
			} `json:"data"`
		}
		if err := json.NewDecoder(auditResp.Body).Decode(&auditBody); err != nil {
			t.Fatalf("failed to decode audit logs: %v", err)
		}

		if auditBody.Data.Pagination.Total == 0 || len(auditBody.Data.Items) == 0 {
			t.Errorf("expected audit logs total > 0 after performing admin actions, got %d", auditBody.Data.Pagination.Total)
		}

		// Verify action presence
		hasQuotaAudit := false
		hasPauseAudit := false
		for _, log := range auditBody.Data.Items {
			if log.Action == "TENANT_QUOTA_OVERRIDE" {
				hasQuotaAudit = true
			}
			if log.Action == "PROJECT_FORCE_PAUSE" {
				hasPauseAudit = true
			}
		}

		if !hasQuotaAudit {
			t.Errorf("expected audit log for TENANT_QUOTA_OVERRIDE")
		}
		if !hasPauseAudit {
			t.Errorf("expected audit log for PROJECT_FORCE_PAUSE")
		}
	})
}
