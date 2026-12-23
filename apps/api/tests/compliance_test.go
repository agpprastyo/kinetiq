package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"kinetiq/internal/app"
	"kinetiq/internal/auth"
)

func TestWorkspaceAudit_RecordAndQuery(t *testing.T) {
	t.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	t.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	container, err := app.NewContainer(context.Background())
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}
	server := app.SetupWithContainer(withFakeAuth(container))

	t.Run("creating project and API key records audit logs", func(t *testing.T) {
		// 1. Create a project
		projName := "Compliance Proj " + uuid.NewString()[:8]
		projBody, _ := json.Marshal(map[string]string{"name": projName})
		createReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(projBody))
		createReq.Header.Set("Content-Type", "application/json")
		createReq.Header.Set("Cookie", "user1_session_cookie")

		createResp, err := server.Test(createReq)
		if err != nil {
			t.Fatalf("failed to create project: %v", err)
		}
		if createResp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201 Created, got %d", createResp.StatusCode)
		}

		var projResult struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := json.NewDecoder(createResp.Body).Decode(&projResult); err != nil {
			t.Fatalf("failed to decode project response: %v", err)
		}
		projectID := projResult.Data.ID

		// 2. Create an additional API key
		keyBody, _ := json.Marshal(map[string]string{"name": "Audit Key Test", "environment": "live"})
		keyReq := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/projects/%s/keys", projectID), bytes.NewReader(keyBody))
		keyReq.Header.Set("Content-Type", "application/json")
		keyReq.Header.Set("Cookie", "user1_session_cookie")
		keyResp, err := server.Test(keyReq)
		if err != nil {
			t.Fatalf("failed to create key: %v", err)
		}
		if keyResp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201 Created, got %d", keyResp.StatusCode)
		}

		var keyResult struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := json.NewDecoder(keyResp.Body).Decode(&keyResult); err != nil {
			t.Fatalf("failed to decode key response: %v", err)
		}
		keyID := keyResult.Data.ID

		// 3. Revoke the API key
		delReq := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/projects/%s/keys/%s", projectID, keyID), nil)
		delReq.Header.Set("Cookie", "user1_session_cookie")
		delResp, err := server.Test(delReq)
		if err != nil {
			t.Fatalf("failed to revoke key: %v", err)
		}
		if delResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", delResp.StatusCode)
		}

		// 4. Query audit logs via GET /api/v1/workspace/audit-logs
		auditReq := httptest.NewRequest(http.MethodGet, "/api/v1/workspace/audit-logs?workspace_id=user-1-id", nil)
		auditReq.Header.Set("Cookie", "user1_session_cookie")
		auditResp, err := server.Test(auditReq)
		if err != nil {
			t.Fatalf("failed to query audit logs: %v", err)
		}
		if auditResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", auditResp.StatusCode)
		}

		var auditResult struct {
			Success bool `json:"success"`
			Data    struct {
				Pagination struct {
					Total int64 `json:"total"`
				} `json:"pagination"`
				Items []struct {
					Action     string `json:"action"`
					TargetType string `json:"target_type"`
					TargetID   string `json:"target_id"`
				} `json:"items"`
			} `json:"data"`
		}
		if err := json.NewDecoder(auditResp.Body).Decode(&auditResult); err != nil {
			t.Fatalf("failed to decode audit response: %v", err)
		}

		if auditResult.Data.Pagination.Total < 3 {
			t.Errorf("expected at least 3 audit log entries, got %d", auditResult.Data.Pagination.Total)
		}

		// Verify expected actions exist
		foundProjectCreate := false
		foundKeyCreate := false
		foundKeyRevoke := false

		for _, item := range auditResult.Data.Items {
			if item.Action == "project.create" {
				foundProjectCreate = true
			}
			if item.Action == "api_key.create" && item.TargetID == keyID {
				foundKeyCreate = true
			}
			if item.Action == "api_key.revoke" && item.TargetID == keyID {
				foundKeyRevoke = true
			}
		}

		if !foundProjectCreate || !foundKeyCreate || !foundKeyRevoke {
			t.Errorf("audit actions missing: project.create=%v, key.create=%v, key.revoke=%v", foundProjectCreate, foundKeyCreate, foundKeyRevoke)
		}
	})

	t.Run("cross-tenant / unauthorized audit access is forbidden (403)", func(t *testing.T) {
		// user2 attempting to query user1's workspace audit log with member role
		req := httptest.NewRequest(http.MethodGet, "/api/v1/workspace/audit-logs?workspace_id=user-1-id", nil)
		req.Header.Set("Cookie", "user2_session_cookie") // user2 has role "member"

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 Forbidden for unauthorized audit view, got %d", resp.StatusCode)
		}
	})
}

type staticAuthClient struct {
	resp *auth.IntrospectResponse
}

func (s staticAuthClient) ValidateSession(string) (*auth.IntrospectResponse, error) {
	return s.resp, nil
}

func TestComplianceRBAC_DefaultRoleAndOrgIsolation(t *testing.T) {
	t.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	t.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	ctx := context.Background()

	t.Run("user with userRole=owner cannot read another user's or org's audit logs", func(t *testing.T) {
		c, err := app.NewContainer(ctx)
		if err != nil {
			t.Fatalf("container: %v", err)
		}
		// Simulate legacy user-2-id having user.role = "owner" (without org membership in user-1-id's org)
		r := &auth.IntrospectResponse{Authenticated: true}
		r.User.ID = "user-2-id"
		r.User.Email = "user2@example.com"
		r.User.Role = "owner"
		c.AuthClient = staticAuthClient{resp: r}
		srv := app.SetupWithContainer(c)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/workspace/audit-logs?workspace_id=user-1-id", nil)
		req.Header.Set("Cookie", "any")
		resp, err := srv.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 Forbidden when userRole=owner lacks org membership, got %d", resp.StatusCode)
		}
	})

	t.Run("org member role enforced on workspace audit logs and userRole=user can manage own project GDPR", func(t *testing.T) {
		c, err := app.NewContainer(ctx)
		if err != nil {
			t.Fatalf("container: %v", err)
		}
		ensureTestUser(t, ctx, c.DBPool, "user-2-id")
		orgID := "org_comp_" + uuid.NewString()[:8]
		_, err = c.DBPool.Exec(ctx, `INSERT INTO "organization" (id, name, slug) VALUES ($1, 'Compliance Org', $1)`, orgID)
		if err != nil {
			t.Fatalf("seed org: %v", err)
		}
		defer func() {
			_, _ = c.DBPool.Exec(ctx, `DELETE FROM "organization" WHERE id = $1`, orgID)
		}()
		_, err = c.DBPool.Exec(ctx, `
			INSERT INTO "member" (id, "organizationId", "userId", role, "scopeType")
			VALUES ($1, $2, 'user-2-id', 'viewer', 'workspace')
		`, "mem_c_v_"+uuid.NewString()[:8], orgID)
		if err != nil {
			t.Fatalf("seed member: %v", err)
		}

		// user2 with userRole="user" and org role="viewer" is rejected from orgID audit logs (403)
		// while allowed to query their own personal workspace audit logs (200)
		r := &auth.IntrospectResponse{Authenticated: true}
		r.User.ID = "user-2-id"
		r.User.Email = "user2@example.com"
		r.User.Role = "user"
		r.Session.ActiveOrganizationID = &orgID
		c.AuthClient = staticAuthClient{resp: r}
		srv := app.SetupWithContainer(c)

		orgAuditReq := httptest.NewRequest(http.MethodGet, "/api/v1/workspace/audit-logs?workspace_id="+orgID, nil)
		orgAuditReq.Header.Set("Cookie", "any")
		if resp, err := srv.Test(orgAuditReq); err != nil || resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 for org viewer on audit logs, got %v err=%v", resp.StatusCode, err)
		}

		selfAuditReq := httptest.NewRequest(http.MethodGet, "/api/v1/workspace/audit-logs", nil)
		selfAuditReq.Header.Set("Cookie", "any")
		if resp, err := srv.Test(selfAuditReq); err != nil || resp.StatusCode != http.StatusOK {
			t.Errorf("expected 200 for userRole=user viewing own personal audit logs, got %v err=%v", resp.StatusCode, err)
		}

		// Promote user-2-id to org admin -> allowed to view orgID audit logs (200)
		_, _ = c.DBPool.Exec(ctx, `UPDATE "member" SET role = 'admin' WHERE "organizationId" = $1 AND "userId" = 'user-2-id'`, orgID)
		orgAdminReq := httptest.NewRequest(http.MethodGet, "/api/v1/workspace/audit-logs?workspace_id="+orgID, nil)
		orgAdminReq.Header.Set("Cookie", "any")
		if resp, err := srv.Test(orgAdminReq); err != nil || resp.StatusCode != http.StatusOK {
			t.Errorf("expected 200 for org admin on audit logs, got %v err=%v", resp.StatusCode, err)
		}

		// user2 (with userRole="user") creates a project and executes GDPR delete -> allowed (200) & records activeOrganizationID
		projBody, _ := json.Marshal(map[string]string{"name": "GDPR DefaultUserRole " + uuid.NewString()[:8]})
		cpReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(projBody))
		cpReq.Header.Set("Content-Type", "application/json")
		cpReq.Header.Set("Cookie", "any")
		cpResp, _ := srv.Test(cpReq)
		if cpResp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201 creating project, got %d", cpResp.StatusCode)
		}
		var cpData struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		_ = json.NewDecoder(cpResp.Body).Decode(&cpData)

		gdprReq := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/projects/%s/compliance/users/target_123?mode=delete", cpData.Data.ID), nil)
		gdprReq.Header.Set("Cookie", "any")
		gdprResp, err := srv.Test(gdprReq)
		if err != nil {
			t.Fatal(err)
		}
		if gdprResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 for project owner with userRole=user executing GDPR delete, got %d", gdprResp.StatusCode)
		}

		var recordedWS string
		err = c.DBPool.QueryRow(ctx, `
			SELECT workspace_id FROM workspace_audit_logs
			WHERE project_id = $1 AND action = 'compliance.gdpr_delete'
			ORDER BY created_at DESC LIMIT 1
		`, cpData.Data.ID).Scan(&recordedWS)
		if err != nil {
			t.Fatalf("failed to query recorded audit log: %v", err)
		}
		if recordedWS != orgID {
			t.Errorf("expected compliance audit log workspace_id=%s (from activeOrganizationID), got %s", orgID, recordedWS)
		}
	})
}
