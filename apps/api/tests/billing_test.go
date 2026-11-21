package tests

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"

	"kinetiq/internal/app"
	"kinetiq/internal/billing"
)

func TestBillingAndQuotaEnforcement(t *testing.T) {
	os.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	os.Setenv("AUTH_BASE_URL", "http://localhost:3001")
	os.Setenv("MIDTRANS_SERVER_KEY", "dummy-midtrans-server-key")
	os.Setenv("STRIPE_WEBHOOK_SECRET", "dummy-stripe-wh-secret")

	server := setupTestServer()
	userCookie := "user1_session_cookie"

	// 1. Create a test project
	body, _ := json.Marshal(map[string]string{"name": "Billing Test Project " + uuid.NewString()[:8]})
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
	_ = json.NewDecoder(resp.Body).Decode(&createResp)
	projectID := createResp.Data.ID
	apiKey := createResp.Data.APIKey

	t.Run("ingest sets X-RateLimit headers", func(t *testing.T) {
		eventPayload := []byte(`{"event_id":"evt_bl_1","event_name":"page_view","distinct_id":"usr_10"}`)
		ingestReq := httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewReader(eventPayload))
		ingestReq.Header.Set("Content-Type", "application/json")
		ingestReq.Header.Set("Authorization", "Bearer "+apiKey)

		ingestResp, err := server.Test(ingestReq)
		if err != nil {
			t.Fatalf("failed to execute ingest request: %v", err)
		}
		if ingestResp.StatusCode != http.StatusAccepted {
			t.Fatalf("expected 202 Accepted, got %d", ingestResp.StatusCode)
		}

		limitHdr := ingestResp.Header.Get("X-RateLimit-Limit")
		remainHdr := ingestResp.Header.Get("X-RateLimit-Remaining")
		resetHdr := ingestResp.Header.Get("X-RateLimit-Reset")

		if limitHdr == "" || remainHdr == "" || resetHdr == "" {
			t.Errorf("expected X-RateLimit headers to be populated, got Limit=%s, Remain=%s, Reset=%s", limitHdr, remainHdr, resetHdr)
		}
	})

	t.Run("GET /api/v1/projects/:projectID/quota returns quota breakdown", func(t *testing.T) {
		quotaReq := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+projectID+"/quota", nil)
		quotaReq.Header.Set("Cookie", userCookie)

		quotaResp, err := server.Test(quotaReq)
		if err != nil {
			t.Fatalf("failed to get project quota: %v", err)
		}
		if quotaResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from quota endpoint, got %d", quotaResp.StatusCode)
		}

		var qData struct {
			Data billing.ProjectQuotaInfo `json:"data"`
		}
		_ = json.NewDecoder(quotaResp.Body).Decode(&qData)

		if qData.Data.ProjectID != projectID {
			t.Errorf("expected project_id %s, got %s", projectID, qData.Data.ProjectID)
		}
		if qData.Data.MonthlyLimit <= 0 {
			t.Errorf("expected positive monthly limit, got %d", qData.Data.MonthlyLimit)
		}
	})

	t.Run("POST /api/v1/billing/checkout initiates Midtrans session", func(t *testing.T) {
		checkoutPayload, _ := json.Marshal(billing.CheckoutRequest{
			Plan:     "growth",
			Provider: "midtrans",
		})
		coReq := httptest.NewRequest(http.MethodPost, "/api/v1/billing/checkout", bytes.NewReader(checkoutPayload))
		coReq.Header.Set("Content-Type", "application/json")
		coReq.Header.Set("Cookie", userCookie)

		coResp, err := server.Test(coReq)
		if err != nil {
			t.Fatalf("failed to initiate checkout: %v", err)
		}
		if coResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from checkout, got %d", coResp.StatusCode)
		}

		var coData struct {
			Data billing.CheckoutResponse `json:"data"`
		}
		_ = json.NewDecoder(coResp.Body).Decode(&coData)

		if coData.Data.Provider != "midtrans" {
			t.Errorf("expected midtrans provider, got %s", coData.Data.Provider)
		}
		if coData.Data.Currency != "IDR" {
			t.Errorf("expected IDR currency for midtrans, got %s", coData.Data.Currency)
		}
		if coData.Data.OrderID == "" || coData.Data.PaymentURL == "" {
			t.Errorf("expected order_id and payment_url to be returned")
		}

		// Test Midtrans Webhook settlement with valid signature
		serverKey := os.Getenv("MIDTRANS_SERVER_KEY")
		statusCode := "200"
		grossAmount := fmt.Sprintf("%.2f", coData.Data.Amount)
		sigData := coData.Data.OrderID + statusCode + grossAmount + serverKey
		h := sha512.New()
		h.Write([]byte(sigData))
		validSig := hex.EncodeToString(h.Sum(nil))

		whPayload, _ := json.Marshal(map[string]interface{}{
			"order_id":           coData.Data.OrderID,
			"status_code":        statusCode,
			"gross_amount":       grossAmount,
			"signature_key":      validSig,
			"transaction_status": "settlement",
		})
		whReq := httptest.NewRequest(http.MethodPost, "/api/v1/billing/webhook/midtrans", bytes.NewReader(whPayload))
		whReq.Header.Set("Content-Type", "application/json")

		whResp, err := server.Test(whReq)
		if err != nil {
			t.Fatalf("failed to post midtrans webhook: %v", err)
		}
		if whResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from webhook, got %d", whResp.StatusCode)
		}
	})

	t.Run("POST /api/v1/billing/checkout initiates Stripe session and webhook", func(t *testing.T) {
		checkoutPayload, _ := json.Marshal(billing.CheckoutRequest{
			Plan:     "growth",
			Provider: "stripe",
		})
		coReq := httptest.NewRequest(http.MethodPost, "/api/v1/billing/checkout", bytes.NewReader(checkoutPayload))
		coReq.Header.Set("Content-Type", "application/json")
		coReq.Header.Set("Cookie", userCookie)

		coResp, err := server.Test(coReq)
		if err != nil {
			t.Fatalf("failed to initiate stripe checkout: %v", err)
		}
		if coResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from stripe checkout, got %d", coResp.StatusCode)
		}

		var coData struct {
			Data billing.CheckoutResponse `json:"data"`
		}
		_ = json.NewDecoder(coResp.Body).Decode(&coData)

		if coData.Data.Provider != "stripe" {
			t.Errorf("expected stripe provider, got %s", coData.Data.Provider)
		}
		if coData.Data.Currency != "USD" {
			t.Errorf("expected USD currency for stripe, got %s", coData.Data.Currency)
		}

		// Test Stripe Webhook completion
		stripePayload, _ := json.Marshal(map[string]interface{}{
			"type": "checkout.session.completed",
			"data": map[string]interface{}{
				"object": map[string]interface{}{
					"id":                  coData.Data.OrderID,
					"client_reference_id": coData.Data.OrderID,
					"payment_status":      "paid",
				},
			},
		})
		whReq := httptest.NewRequest(http.MethodPost, "/api/v1/billing/webhook/stripe", bytes.NewReader(stripePayload))
		whReq.Header.Set("Content-Type", "application/json")

		stripeSecret := os.Getenv("STRIPE_WEBHOOK_SECRET")
		nowUnix := strconv.FormatInt(time.Now().Unix(), 10)
		signedPayload := nowUnix + "." + string(stripePayload)
		mac := hmac.New(sha256.New, []byte(stripeSecret))
		mac.Write([]byte(signedPayload))
		stripeSig := hex.EncodeToString(mac.Sum(nil))
		whReq.Header.Set("Stripe-Signature", fmt.Sprintf("t=%s,v1=%s", nowUnix, stripeSig))

		whResp, err := server.Test(whReq)
		if err != nil {
			t.Fatalf("failed to post stripe webhook: %v", err)
		}
		if whResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from stripe webhook, got %d", whResp.StatusCode)
		}
	})

	t.Run("GET /api/v1/billing/transactions lists payment history", func(t *testing.T) {
		txReq := httptest.NewRequest(http.MethodGet, "/api/v1/billing/transactions", nil)
		txReq.Header.Set("Cookie", userCookie)

		txResp, err := server.Test(txReq)
		if err != nil {
			t.Fatalf("failed to fetch transactions: %v", err)
		}
		if txResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK from transactions, got %d", txResp.StatusCode)
		}

		var txList struct {
			Data struct {
				Items      []billing.Transaction `json:"items"`
				Pagination struct {
					Total int64 `json:"total"`
				} `json:"pagination"`
			} `json:"data"`
		}
		_ = json.NewDecoder(txResp.Body).Decode(&txList)

		if len(txList.Data.Items) == 0 || txList.Data.Pagination.Total == 0 {
			t.Errorf("expected at least 1 recorded transaction, got 0")
		}
	})

	t.Run("quota breach triggers 429 QUOTA_EXCEEDED", func(t *testing.T) {
		ctx := context.Background()
		container, err := app.NewContainer(ctx)
		if err != nil {
			t.Skip("skipping redis quota breach test")
			return
		}

		// Artificially simulate 100,000 events reached in Redis for project
		nowKey := time.Now().UTC().Format("2006-01")
		usageKey := fmt.Sprintf("quota:usage:%s:%s", projectID, nowKey)
		if container.RedisClient != nil {
			container.RedisClient.Set(ctx, usageKey, 100000000, 24*time.Hour)
			defer container.RedisClient.Del(ctx, usageKey)
		}

		eventPayload := []byte(`{"event_id":"evt_bl_2","event_name":"checkout_attempt","distinct_id":"usr_exceed"}`)
		ingestReq := httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewReader(eventPayload))
		ingestReq.Header.Set("Content-Type", "application/json")
		ingestReq.Header.Set("Authorization", "Bearer "+apiKey)

		ingestResp, err := server.Test(ingestReq)
		if err != nil {
			t.Fatalf("failed to execute ingest request: %v", err)
		}
		if ingestResp.StatusCode != http.StatusTooManyRequests {
			t.Fatalf("expected 429 Too Many Requests when quota exceeded, got %d", ingestResp.StatusCode)
		}

		retryAfter := ingestResp.Header.Get("Retry-After")
		if retryAfter == "" {
			t.Errorf("expected Retry-After header to be present on 429 response")
		}
	})
}
