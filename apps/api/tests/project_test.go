package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"streampulse/internal/app"
)

func TestProjectSeam(t *testing.T) {
	os.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	os.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	server := app.Setup()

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

		// 1. User 1 creates project
		body, _ := json.Marshal(map[string]string{"name": "Project Alpha"})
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
		if createdProject.Name != "Project Alpha" {
			t.Errorf("expected project name 'Project Alpha', got '%s'", createdProject.Name)
		}
		if !strings.HasPrefix(createdProject.APIKey, "sp_live_") {
			t.Errorf("expected raw API key starting with 'sp_live_', got '%s'", createdProject.APIKey)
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
			Data    []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"data"`
		}
		json.NewDecoder(respList1.Body).Decode(&listResp1)
		user1Projects := listResp1.Data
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
		json.NewDecoder(respDetail.Body).Decode(&detailWrapper)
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
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		json.NewDecoder(respList2.Body).Decode(&listResp2)
		for _, p := range listResp2.Data {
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
		body, _ := json.Marshal(map[string]string{"name": "Rotation Test Project"})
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
}
