package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"kinetiq/internal/app"
)

func TestProjectSeam(t *testing.T) {
	t.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	t.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	server := setupTestServer()

	t.Run("unauthenticated request returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed to execute request: %v", err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", resp.StatusCode)
		}
	})

	t.Run("authenticated project CRUD and isolation across users", func(t *testing.T) {
		// Mock/stub or authenticated user sessions
		user1Cookie := "user1_session_cookie"
		user2Cookie := "user2_session_cookie"
		uniqueSuffix := uuid.NewString()[:8]
		alphaName := "Project Alpha " + uniqueSuffix

		// 1. User 1 creates project
		body, _ := json.Marshal(map[string]string{"name": alphaName})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", user1Cookie)

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed to create project: %v", err)
		}
		if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200/201, got %d", resp.StatusCode)
		}

		var createResp struct {
			Success bool `json:"success"`
			Data    struct {
				ID     string `json:"id"`
				Name   string `json:"name"`
				APIKey string `json:"api_key"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&createResp); err != nil {
			t.Fatalf("failed to decode created project: %v", err)
		}
		createdProject := createResp.Data

		if createdProject.ID == "" {
			t.Errorf("expected project ID to be non-empty")
		}
		if createdProject.Name != alphaName {
			t.Errorf("expected project name '%s', got '%s'", alphaName, createdProject.Name)
		}
		if !strings.HasPrefix(createdProject.APIKey, "sp_live_") && !strings.HasPrefix(createdProject.APIKey, "tlk_live_") {
			t.Errorf("expected raw API key starting with 'sp_live_' or 'tlk_live_', got '%s'", createdProject.APIKey)
		}

		// 1b. User 1 tries to create another project with the SAME name (case-insensitive) -> 409 Conflict
		dupBody, _ := json.Marshal(map[string]string{"name": strings.ToLower(alphaName)})
		dupReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(dupBody))
		dupReq.Header.Set("Content-Type", "application/json")
		dupReq.Header.Set("Cookie", user1Cookie)
		dupResp, _ := server.Test(dupReq)
		if dupResp.StatusCode != http.StatusConflict {
			t.Errorf("expected 409 Conflict for duplicate project name, got %d", dupResp.StatusCode)
		}

		// 2. User 1 lists projects -> Project Alpha is present
		reqList1 := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
		reqList1.Header.Set("Cookie", user1Cookie)
		respList1, err := server.Test(reqList1)
		if err != nil {
			t.Fatalf("failed to list projects: %v", err)
		}
		if respList1.StatusCode != http.StatusOK {
			t.Errorf("expected status 200, got %d", respList1.StatusCode)
		}

		var listResp1 struct {
			Success bool `json:"success"`
			Data    struct {
				Items []struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"items"`
				Pagination struct {
					Limit      int     `json:"limit"`
					NextCursor *string `json:"next_cursor"`
					HasMore    bool    `json:"has_more"`
				} `json:"pagination"`
			} `json:"data"`
		}
		if err := json.NewDecoder(respList1.Body).Decode(&listResp1); err != nil {
			t.Fatalf("failed to decode project list: %v", err)
		}
		if listResp1.Data.Pagination.Limit != 24 || listResp1.Data.Pagination.HasMore || listResp1.Data.Pagination.NextCursor != nil {
			t.Errorf("unexpected pagination meta: %+v", listResp1.Data.Pagination)
		}
		user1Projects := listResp1.Data.Items
		found := false
		for _, p := range user1Projects {
			if p.ID == createdProject.ID {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected user1 to find project %s in list", createdProject.ID)
		}

		// 3. User 1 gets project details -> does not leak API key hash
		reqDetail := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+createdProject.ID, nil)
		reqDetail.Header.Set("Cookie", user1Cookie)
		respDetail, _ := server.Test(reqDetail)
		if respDetail.StatusCode != http.StatusOK {
			t.Errorf("expected status 200 on detail, got %d", respDetail.StatusCode)
		}
		var detailWrapper struct {
			Data map[string]interface{} `json:"data"`
		}
		if err := json.NewDecoder(respDetail.Body).Decode(&detailWrapper); err != nil {
			t.Fatalf("failed to decode project detail: %v", err)
		}
		detailMap := detailWrapper.Data
		if _, exists := detailMap["key_hash"]; exists {
			t.Errorf("detail response leaked key_hash!")
		}
		if _, exists := detailMap["api_key"]; exists {
			t.Errorf("detail response leaked raw api_key!")
		}

		// 4. User 2 lists projects -> Project Alpha is NOT in the list
		reqList2 := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
		reqList2.Header.Set("Cookie", user2Cookie)
		respList2, _ := server.Test(reqList2)
		var listResp2 struct {
			Data struct {
				Items []struct {
					ID string `json:"id"`
				} `json:"items"`
			} `json:"data"`
		}
		if err := json.NewDecoder(respList2.Body).Decode(&listResp2); err != nil {
			t.Fatalf("failed to decode user2 project list: %v", err)
		}
		for _, p := range listResp2.Data.Items {
			if p.ID == createdProject.ID {
				t.Errorf("leak! User 2 should not see User 1's project")
			}
		}

		// 5. User 2 tries to get User 1's project -> returns 404 Not Found (avoids leaking existence)
		reqAccessOther := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+createdProject.ID, nil)
		reqAccessOther.Header.Set("Cookie", user2Cookie)
		respAccessOther, _ := server.Test(reqAccessOther)
		if respAccessOther.StatusCode != http.StatusNotFound {
			t.Errorf("expected status 404 for cross-user project access, got %d", respAccessOther.StatusCode)
		}

		// 6. User 1 updates project settings (rename, status to paused & retention) and manages multiple API keys
		renamed := "Project Alpha Renamed " + uniqueSuffix
		patchBody, _ := json.Marshal(map[string]interface{}{
			"name":               renamed,
			"status":             "paused",
			"retention_days":     180,
			"allowed_origins":    "https://kinetiq.dev",
			"rate_limit_per_sec": 1000,
			"anonymize_ip":       true,
		})
		patchReq := httptest.NewRequest(http.MethodPatch, "/api/v1/projects/"+createdProject.ID, bytes.NewReader(patchBody))
		patchReq.Header.Set("Content-Type", "application/json")
		patchReq.Header.Set("Cookie", user1Cookie)
		patchResp, _ := server.Test(patchReq)
		if patchResp.StatusCode != http.StatusOK {
			t.Errorf("expected 200 OK on project PATCH, got %d", patchResp.StatusCode)
		}
		var patchRespData struct {
			Data struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		_ = json.NewDecoder(patchResp.Body).Decode(&patchRespData)
		if patchRespData.Data.Status != "paused" {
			t.Errorf("expected project status 'paused', got '%s'", patchRespData.Data.Status)
		}

		// 7. Create a second API key for the same project
		newKeyBody, _ := json.Marshal(map[string]string{
			"name":        "Mobile iOS SDK",
			"environment": "live",
		})
		newKeyReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+createdProject.ID+"/keys", bytes.NewReader(newKeyBody))
		newKeyReq.Header.Set("Content-Type", "application/json")
		newKeyReq.Header.Set("Cookie", user1Cookie)
		newKeyResp, _ := server.Test(newKeyReq)
		if newKeyResp.StatusCode != http.StatusCreated {
			t.Errorf("expected 201 Created for second API key, got %d", newKeyResp.StatusCode)
		}
		var createdKeyResp struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		_ = json.NewDecoder(newKeyResp.Body).Decode(&createdKeyResp)

		// 8. List API keys -> should have at least 2 active keys
		listKeysReq := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+createdProject.ID+"/keys", nil)
		listKeysReq.Header.Set("Cookie", user1Cookie)
		listKeysResp, _ := server.Test(listKeysReq)
		if listKeysResp.StatusCode != http.StatusOK {
			t.Errorf("expected 200 OK listing API keys, got %d", listKeysResp.StatusCode)
		}
		var keysBody struct {
			Data struct {
				Items []struct {
					ID string `json:"id"`
				} `json:"items"`
				Pagination struct {
					Total int64 `json:"total"`
				} `json:"pagination"`
			} `json:"data"`
		}
		_ = json.NewDecoder(listKeysResp.Body).Decode(&keysBody)
		if len(keysBody.Data.Items) < 2 || keysBody.Data.Pagination.Total < 2 {
			t.Errorf("expected >=2 keys in paginated envelope, got %+v", keysBody.Data)
		}

		// 9. Revoke the newly created key
		if createdKeyResp.Data.ID != "" {
			revReq := httptest.NewRequest(http.MethodDelete, "/api/v1/projects/"+createdProject.ID+"/keys/"+createdKeyResp.Data.ID, nil)
			revReq.Header.Set("Cookie", user1Cookie)
			revResp, _ := server.Test(revReq)
			if revResp.StatusCode != http.StatusOK {
				t.Errorf("expected 200 OK revoking API key, got %d", revResp.StatusCode)
			}
		}

		// 10. Purge events for project
		purgeReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+createdProject.ID+"/purge-events", nil)
		purgeReq.Header.Set("Cookie", user1Cookie)
		purgeResp, _ := server.Test(purgeReq)
		if purgeResp.StatusCode != http.StatusOK {
			t.Errorf("expected 200 OK purging events, got %d", purgeResp.StatusCode)
		}

		// 11. Create and delete a temporary project
		tmpBody, _ := json.Marshal(map[string]string{"name": "Temp Delete Project " + uniqueSuffix})
		tmpReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(tmpBody))
		tmpReq.Header.Set("Content-Type", "application/json")
		tmpReq.Header.Set("Cookie", user1Cookie)
		tmpResp, _ := server.Test(tmpReq)
		var tmpCreated struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		_ = json.NewDecoder(tmpResp.Body).Decode(&tmpCreated)
		if tmpCreated.Data.ID != "" {
			delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/projects/"+tmpCreated.Data.ID, nil)
			delReq.Header.Set("Cookie", user1Cookie)
			delResp, _ := server.Test(delReq)
			if delResp.StatusCode != http.StatusOK {
				t.Errorf("expected 200 OK deleting project, got %d", delResp.StatusCode)
			}
		}
	})

	t.Run("Create project rejects empty name with 400 Bad Request", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{"name": "   "})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", "user1_session_cookie")

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed to execute request: %v", err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", resp.StatusCode)
		}
	})

	t.Run("Swagger UI route returns 200 OK", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed to execute request: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected status 200 for Swagger UI, got %d", resp.StatusCode)
		}
	})

	t.Run("propagates incoming X-Request-ID and sets W3C traceparent header", func(t *testing.T) {
		incomingReqID := "custom-fe-request-id-12345"
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		req.Header.Set("X-Request-ID", incomingReqID)

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed to execute request: %v", err)
		}

		gotReqID := resp.Header.Get("X-Request-ID")
		if gotReqID != incomingReqID {
			t.Errorf("expected X-Request-ID %s, got %s", incomingReqID, gotReqID)
		}

		traceParent := resp.Header.Get("traceparent")
		if !strings.HasPrefix(traceParent, "00-") {
			t.Errorf("expected valid W3C traceparent header, got %s", traceParent)
		}
	})

	t.Run("rotate_project_api_key_revokes_old_and_issues_new_key", func(t *testing.T) {
		userCookie := "user1_session_cookie"

		// 1. Create project
		body, _ := json.Marshal(map[string]string{"name": "Rotation Test Project " + uuid.NewString()[:8]})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", userCookie)

		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed to create project: %v", err)
		}

		var createResp struct {
			Data struct {
				ID     string `json:"id"`
				APIKey string `json:"api_key"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&createResp); err != nil {
			t.Fatalf("failed to decode: %v", err)
		}
		origKey := createResp.Data.APIKey
		projectID := createResp.Data.ID

		// 2. Call rotate-key endpoint
		rotReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID+"/rotate-key", nil)
		rotReq.Header.Set("Cookie", userCookie)

		rotResp, err := server.Test(rotReq)
		if err != nil {
			t.Fatalf("failed to execute rotate-key: %v", err)
		}
		if rotResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from rotate-key, got %d", rotResp.StatusCode)
		}

		var rotData struct {
			Success bool `json:"success"`
			Data    struct {
				APIKey string `json:"api_key"`
			} `json:"data"`
		}
		if err := json.NewDecoder(rotResp.Body).Decode(&rotData); err != nil {
			t.Fatalf("failed to decode rotate response: %v", err)
		}

		if rotData.Data.APIKey == "" || rotData.Data.APIKey == origKey {
			t.Fatalf("expected new distinct api_key, got %s (orig: %s)", rotData.Data.APIKey, origKey)
		}
	})

	t.Run("alert_rules_CRUD_and_test_dispatch", func(t *testing.T) {
		userCookie := "user1_session_cookie"

		// 1. Create project
		body, _ := json.Marshal(map[string]string{"name": "Alert Test Project " + uuid.NewString()[:8]})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", userCookie)
		resp, err := server.Test(req)
		if err != nil {
			t.Fatalf("failed to create project: %v", err)
		}

		var createResp struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&createResp)
		projectID := createResp.Data.ID

		// 2. Create alert rule
		rulePayload, _ := json.Marshal(map[string]interface{}{
			"name":             "High Traffic Spike",
			"event_name":       "api_call",
			"condition":        "spike_gt",
			"threshold_count":  500,
			"window_minutes":   5,
			"channel_type":     "slack",
			"webhook_url":      "https://example.com/slack/webhook",
			"cooldown_minutes": 10,
		})
		ruleReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID+"/alerts", bytes.NewReader(rulePayload))
		ruleReq.Header.Set("Content-Type", "application/json")
		ruleReq.Header.Set("Cookie", userCookie)
		ruleResp, err := server.Test(ruleReq)
		if err != nil {
			t.Fatalf("failed to create rule: %v", err)
		}
		if ruleResp.StatusCode != http.StatusCreated && ruleResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 201 Created from create rule, got %d", ruleResp.StatusCode)
		}

		var createdRule struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		_ = json.NewDecoder(ruleResp.Body).Decode(&createdRule)
		ruleID := createdRule.Data.ID

		// 3. List alert rules
		listReq := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+projectID+"/alerts", nil)
		listReq.Header.Set("Cookie", userCookie)
		listResp, err := server.Test(listReq)
		if err != nil {
			t.Fatalf("failed to list alert rules: %v", err)
		}
		if listResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from list alert rules, got %d", listResp.StatusCode)
		}
		var rulesBody struct {
			Data struct {
				Items []struct {
					ID string `json:"id"`
				} `json:"items"`
				Pagination struct {
					Total      int64 `json:"total"`
					TotalPages int   `json:"total_pages"`
				} `json:"pagination"`
			} `json:"data"`
		}
		_ = json.NewDecoder(listResp.Body).Decode(&rulesBody)
		if len(rulesBody.Data.Items) != 1 || rulesBody.Data.Pagination.Total != 1 || rulesBody.Data.Pagination.TotalPages != 1 {
			t.Errorf("expected 1 rule in paginated envelope, got %+v", rulesBody.Data)
		}

		// 3b. SSRF: metadata / internal webhook targets rejected on create and update
		for _, bad := range []string{"http://169.254.169.254/latest/meta-data/", "http://127.0.0.1:6379/"} {
			badPayload, _ := json.Marshal(map[string]interface{}{
				"name": "ssrf", "event_name": "x", "condition": "spike_gt", "threshold_count": 1,
				"channel_type": "webhook", "webhook_url": bad,
			})
			badReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID+"/alerts", bytes.NewReader(badPayload))
			badReq.Header.Set("Content-Type", "application/json")
			badReq.Header.Set("Cookie", userCookie)
			badResp, err := server.Test(badReq)
			if err != nil {
				t.Fatal(err)
			}
			if badResp.StatusCode != http.StatusBadRequest {
				t.Errorf("create with %s: expected 400, got %d", bad, badResp.StatusCode)
			}

			upPayload, _ := json.Marshal(map[string]interface{}{"webhook_url": bad})
			upReq := httptest.NewRequest(http.MethodPut, "/api/v1/projects/"+projectID+"/alerts/"+ruleID, bytes.NewReader(upPayload))
			upReq.Header.Set("Content-Type", "application/json")
			upReq.Header.Set("Cookie", userCookie)
			upResp, err := server.Test(upReq)
			if err != nil {
				t.Fatal(err)
			}
			if upResp.StatusCode != http.StatusBadRequest {
				t.Errorf("update with %s: expected 400, got %d", bad, upResp.StatusCode)
			}
		}

		// 4. Update alert rule
		updatePayload, _ := json.Marshal(map[string]interface{}{
			"name":            "Updated High Traffic Spike",
			"threshold_count": 1000,
		})
		updateReq := httptest.NewRequest(http.MethodPut, "/api/v1/projects/"+projectID+"/alerts/"+ruleID, bytes.NewReader(updatePayload))
		updateReq.Header.Set("Content-Type", "application/json")
		updateReq.Header.Set("Cookie", userCookie)
		updateResp, err := server.Test(updateReq)
		if err != nil {
			t.Fatalf("failed to update alert rule: %v", err)
		}
		if updateResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from update alert rule, got %d", updateResp.StatusCode)
		}

		// 5. Test alert rule (dry-run bypass for example.com)
		testReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID+"/alerts/"+ruleID+"/test", nil)
		testReq.Header.Set("Cookie", userCookie)
		testResp, err := server.Test(testReq)
		if err != nil {
			t.Fatalf("failed to test alert rule: %v", err)
		}
		if testResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from test alert rule, got %d", testResp.StatusCode)
		}

		// 6. Delete alert rule
		delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/projects/"+projectID+"/alerts/"+ruleID, nil)
		delReq.Header.Set("Cookie", userCookie)
		delResp, err := server.Test(delReq)
		if err != nil {
			t.Fatalf("failed to delete alert rule: %v", err)
		}
		if delResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from delete alert rule, got %d", delResp.StatusCode)
		}
	})
}

func TestSecurity_CrossTenantProjectIDORAndAlertingIDOR(t *testing.T) {
	t.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	t.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	ctx := context.Background()
	container, err := app.NewContainer(ctx)
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}
	server := app.SetupWithContainer(withFakeAuth(container))
	db := container.DBPool

	ensureTestUser(t, ctx, db, "user-1-id")
	ensureTestUser(t, ctx, db, "user-2-id")

	// Clean up any orgs created for this test
	orgA := "org_sec_a_" + uuid.NewString()[:8]
	orgB := "org_sec_b_" + uuid.NewString()[:8]
	defer func() {
		_, _ = db.Exec(ctx, `DELETE FROM "organization" WHERE id IN ($1, $2)`, orgA, orgB)
	}()

	// Org A owned by user-1-id; Org B owned by user-2-id with user-1-id planted in metadata (metadata-ILIKE spoof attempt)
	_, err = db.Exec(ctx, `
		INSERT INTO "organization" (id, name, slug, metadata)
		VALUES
			($1, 'Tenant A Org', $1, '{}'),
			($2, 'Tenant B Org', $2, '{"spoof":"user-1-id"}')
	`, orgA, orgB)
	if err != nil {
		t.Fatalf("failed to seed orgs: %v", err)
	}
	_, err = db.Exec(ctx, `
		INSERT INTO "member" (id, "organizationId", "userId", role, "scopeType")
		VALUES
			($1, $3, 'user-1-id', 'owner', 'workspace'),
			($2, $4, 'user-2-id', 'owner', 'workspace')
	`, "mem_a_"+uuid.NewString()[:8], "mem_b_"+uuid.NewString()[:8], orgA, orgB)
	if err != nil {
		t.Fatalf("failed to seed workspace owners: %v", err)
	}

	// User 1 creates two projects (A1, A2); User 2 creates one project (B1)
	createProj := func(cookie, name string) string {
		b, _ := json.Marshal(map[string]string{"name": name})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", cookie)
		resp, err := server.Test(req)
		if err != nil || resp.StatusCode != http.StatusCreated {
			t.Fatalf("createProj(%s) failed: status=%v err=%v", name, resp.StatusCode, err)
		}
		var res struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&res)
		return res.Data.ID
	}

	projA1 := createProj("user1_session_cookie", "Sec TenantA1 "+uuid.NewString()[:8])
	projA2 := createProj("user1_session_cookie", "Sec TenantA2 "+uuid.NewString()[:8])
	projB1 := createProj("user2_session_cookie", "Sec TenantB1 "+uuid.NewString()[:8])

	t.Run("workspace member of Org B cannot list or get Org A projects", func(t *testing.T) {
		listReq := httptest.NewRequest(http.MethodGet, "/api/v1/projects?limit=100", nil)
		listReq.Header.Set("Cookie", "user2_session_cookie")
		listResp, err := server.Test(listReq)
		if err != nil || listResp.StatusCode != http.StatusOK {
			t.Fatalf("list projects failed: %v", err)
		}
		raw, _ := io.ReadAll(listResp.Body)
		if strings.Contains(string(raw), projA1) || strings.Contains(string(raw), projA2) {
			t.Fatalf("cross-tenant IDOR: user2 (in Org B) listed Org A projects: %s", string(raw))
		}

		for _, pid := range []string{projA1, projA2} {
			getReq := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+pid, nil)
			getReq.Header.Set("Cookie", "user2_session_cookie")
			getResp, err := server.Test(getReq)
			if err != nil {
				t.Fatal(err)
			}
			if getResp.StatusCode != http.StatusNotFound {
				t.Fatalf("cross-tenant IDOR: expected 404 for GetProject(%s), got %d", pid, getResp.StatusCode)
			}
		}
	})

	t.Run("project-scoped member sees only invited project; workspace viewer sees Org A projects as viewer", func(t *testing.T) {
		// Invite user-2-id specifically to projA1 with role 'admin'
		memProjID := "mem_pa1_" + uuid.NewString()[:8]
		_, err := db.Exec(ctx, `
			INSERT INTO "member" (id, "organizationId", "userId", role, "scopeType", "projectId")
			VALUES ($1, $2, 'user-2-id', 'admin', 'project', $3)
		`, memProjID, orgA, projA1)
		if err != nil {
			t.Fatalf("failed to seed project member: %v", err)
		}

		getA1 := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+projA1, nil)
		getA1.Header.Set("Cookie", "user2_session_cookie")
		respA1, _ := server.Test(getA1)
		if respA1.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 for invited projA1, got %d", respA1.StatusCode)
		}

		getA2 := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+projA2, nil)
		getA2.Header.Set("Cookie", "user2_session_cookie")
		respA2, _ := server.Test(getA2)
		if respA2.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404 for uninvited projA2, got %d", respA2.StatusCode)
		}

		// Clean up projA1 project-scoped membership
		_, _ = db.Exec(ctx, `DELETE FROM "member" WHERE id = $1`, memProjID)
	})

	t.Run("alerting ruleID IDOR blocked across projects and secrets masked", func(t *testing.T) {
		// User 1 creates a Telegram rule (with bot token) and a Webhook rule (with webhook_secret) in projA1
		tgPayload, _ := json.Marshal(map[string]interface{}{
			"name":             "TG Secret Rule",
			"event_name":       "err",
			"condition":        "spike_gt",
			"threshold_count":  10,
			"window_minutes":   5,
			"channel_type":     "telegram",
			"webhook_url":      "123456:ABC-DEF-SECRET-TOKEN-9876",
			"telegram_chat_id": "-100999",
			"webhook_secret":   "super_secret_hmac_key",
		})
		createRuleReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projA1+"/alerts", bytes.NewReader(tgPayload))
		createRuleReq.Header.Set("Content-Type", "application/json")
		createRuleReq.Header.Set("Cookie", "user1_session_cookie")
		createRuleResp, err := server.Test(createRuleReq)
		if err != nil || createRuleResp.StatusCode != http.StatusCreated {
			t.Fatalf("create telegram rule failed: status=%v err=%v", createRuleResp.StatusCode, err)
		}
		createRaw, _ := io.ReadAll(createRuleResp.Body)
		if strings.Contains(string(createRaw), "super_secret_hmac_key") || strings.Contains(string(createRaw), "ABC-DEF-SECRET-TOKEN") {
			t.Fatalf("alert rule create leaked secret/token in response: %s", string(createRaw))
		}
		var ruleEnv struct {
			Data struct {
				ID         string `json:"id"`
				WebhookURL string `json:"webhook_url"`
			} `json:"data"`
		}
		_ = json.Unmarshal(createRaw, &ruleEnv)
		ruleA1 := ruleEnv.Data.ID
		if ruleEnv.Data.WebhookURL != "****9876" {
			t.Errorf("expected masked telegram token ****9876, got %q", ruleEnv.Data.WebhookURL)
		}

		// User 2 tries to access/modify/delete/test/snooze ruleA1 using projB1 in URL
		idorChecks := []struct {
			name   string
			method string
			path   string
			body   string
		}{
			{"UpdateRule IDOR", http.MethodPut, fmt.Sprintf("/api/v1/projects/%s/alerts/%s", projB1, ruleA1), `{"name":"Pwned"}`},
			{"SnoozeRule IDOR", http.MethodPost, fmt.Sprintf("/api/v1/projects/%s/alerts/%s/snooze", projB1, ruleA1), `{"duration_hours":24}`},
			{"TestRule IDOR", http.MethodPost, fmt.Sprintf("/api/v1/projects/%s/alerts/%s/test", projB1, ruleA1), ``},
			{"DeleteRule IDOR", http.MethodDelete, fmt.Sprintf("/api/v1/projects/%s/alerts/%s", projB1, ruleA1), ``},
		}
		for _, tc := range idorChecks {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			req.Header.Set("Cookie", "user2_session_cookie")
			resp, err := server.Test(req)
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			if resp.StatusCode != http.StatusNotFound {
				t.Errorf("%s: expected 404 Not Found, got %d", tc.name, resp.StatusCode)
			}
		}

		// Verify ruleA1 in projA1 was NOT modified or deleted
		var persistedName string
		if err := db.QueryRow(ctx, `SELECT name FROM alert_rules WHERE id = $1`, ruleA1).Scan(&persistedName); err != nil {
			t.Fatalf("victim ruleA1 should still exist: %v", err)
		}
		if persistedName != "TG Secret Rule" {
			t.Fatalf("victim ruleA1 was modified via IDOR! got name=%q", persistedName)
		}

		// Viewer on projA1 gets masked webhook_url on ListRules and 403 on TestRule
		whPayload, _ := json.Marshal(map[string]interface{}{
			"name":            "Slack Rule",
			"event_name":      "err",
			"condition":       "spike_gt",
			"threshold_count": 5,
			"channel_type":    "slack",
			"webhook_url":     "https://example.com/services/T000/B000/SECRET123",
			"webhook_secret":  "wh_secret_abc",
		})
		whReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projA1+"/alerts", bytes.NewReader(whPayload))
		whReq.Header.Set("Content-Type", "application/json")
		whReq.Header.Set("Cookie", "user1_session_cookie")
		if whResp, err := server.Test(whReq); err != nil || whResp.StatusCode != http.StatusCreated {
			t.Fatalf("create slack rule failed: %v", err)
		}

		viewerMemID := "mem_view_" + uuid.NewString()[:8]
		_, err = db.Exec(ctx, `
			INSERT INTO "member" (id, "organizationId", "userId", role, "scopeType", "projectId")
			VALUES ($1, $2, 'user-2-id', 'viewer', 'project', $3)
		`, viewerMemID, orgA, projA1)
		if err != nil {
			t.Fatalf("seed viewer failed: %v", err)
		}
		defer func() {
			_, _ = db.Exec(ctx, `DELETE FROM "member" WHERE id = $1`, viewerMemID)
		}()

		listViewerReq := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+projA1+"/alerts", nil)
		listViewerReq.Header.Set("Cookie", "user2_session_cookie")
		listViewerResp, err := server.Test(listViewerReq)
		if err != nil || listViewerResp.StatusCode != http.StatusOK {
			t.Fatalf("viewer list alerts failed: %v", err)
		}
		listViewerRaw, _ := io.ReadAll(listViewerResp.Body)
		if strings.Contains(string(listViewerRaw), "SECRET123") || strings.Contains(string(listViewerRaw), "wh_secret_abc") || strings.Contains(string(listViewerRaw), "ABC-DEF-SECRET-TOKEN") {
			t.Fatalf("viewer alert list leaked secret/webhook path: %s", string(listViewerRaw))
		}

		testViewerReq := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/projects/%s/alerts/%s/test", projA1, ruleA1), nil)
		testViewerReq.Header.Set("Cookie", "user2_session_cookie")
		testViewerResp, _ := server.Test(testViewerReq)
		if testViewerResp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 for viewer TestRule, got %d", testViewerResp.StatusCode)
		}
	})
}
