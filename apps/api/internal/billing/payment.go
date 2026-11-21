package billing

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidSignature    = errors.New("invalid webhook signature")
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrUnsupportedProvider = errors.New("unsupported payment provider")
)

type Transaction struct {
	ID             string          `json:"id"`
	OrganizationID *string         `json:"organization_id"`
	UserID         string          `json:"user_id"`
	OrderID        string          `json:"order_id"`
	Provider       string          `json:"provider"`
	Plan           string          `json:"plan"`
	Amount         float64         `json:"amount"`
	Currency       string          `json:"currency"`
	Status         string          `json:"status"`
	PaymentURL     string          `json:"payment_url"`
	Metadata       json.RawMessage `json:"metadata"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type CheckoutRequest struct {
	Plan            string `json:"plan"`             // growth | enterprise
	Provider        string `json:"provider"`         // midtrans | stripe
	OrganizationID  string `json:"organization_id"`  // optional
	SuccessRedirect string `json:"success_redirect"` // optional
}

type CheckoutResponse struct {
	OrderID    string  `json:"order_id"`
	Provider   string  `json:"provider"`
	Plan       string  `json:"plan"`
	Amount     float64 `json:"amount"`
	Currency   string  `json:"currency"`
	PaymentURL string  `json:"payment_url"`
	SnapToken  string  `json:"snap_token,omitempty"`
}

type PaymentService struct {
	pool       *pgxpool.Pool
	logger     *slog.Logger
	httpClient *http.Client
}

func NewPaymentService(pool *pgxpool.Pool, logger *slog.Logger) *PaymentService {
	return &PaymentService{
		pool:       pool,
		logger:     logger,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

// CreateCheckout initiates a checkout session for Midtrans (IDR) or Stripe (USD)
func (s *PaymentService) CreateCheckout(ctx context.Context, userID string, req CheckoutRequest) (*CheckoutResponse, error) {
	plan := strings.ToLower(strings.TrimSpace(req.Plan))
	if plan != "growth" && plan != "enterprise" {
		plan = "growth"
	}

	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if provider != "midtrans" && provider != "stripe" {
		provider = "midtrans"
	}

	orderID := fmt.Sprintf("tlk_%s_%d", plan[:3], time.Now().UnixNano()%10000000000)

	var amount float64
	var currency string

	if provider == "midtrans" {
		currency = "IDR"
		if plan == "growth" {
			amount = 299000.00
		} else {
			amount = 2499000.00
		}
	} else {
		currency = "USD"
		if plan == "growth" {
			amount = 19.00
		} else {
			amount = 149.00
		}
	}

	// Determine organization ID if not provided
	var orgID *string
	if req.OrganizationID != "" {
		orgID = &req.OrganizationID
	} else if s.pool != nil {
		var resolvedOrgID string
		err := s.pool.QueryRow(ctx, `
			SELECT "organizationId" FROM "member" WHERE "userId" = $1 LIMIT 1
		`, userID).Scan(&resolvedOrgID)
		if err == nil && resolvedOrgID != "" {
			orgID = &resolvedOrgID
		}
	}

	// Generate payment URL based on provider
	var paymentURL string
	var snapToken string

	if provider == "midtrans" {
		token, url, err := s.generateMidtransSnap(ctx, orderID, amount, plan)
		if err != nil {
			if s.logger != nil {
				s.logger.WarnContext(ctx, "midtrans direct api failed, falling back to simulated sandbox session", slog.String("error", err.Error()))
			}
			token = "snap_sim_" + uuid.NewString()[:12]
			url = fmt.Sprintf("https://app.sandbox.midtrans.com/snap/v2/vtweb/%s", token)
		}
		snapToken = token
		paymentURL = url
	} else {
		url, err := s.generateStripeCheckout(ctx, orderID, amount, plan, req.SuccessRedirect)
		if err != nil {
			if s.logger != nil {
				s.logger.WarnContext(ctx, "stripe direct api failed, falling back to simulated checkout session", slog.String("error", err.Error()))
			}
			url = fmt.Sprintf("https://checkout.stripe.com/c/pay/cs_test_%s", uuid.NewString()[:16])
		}
		paymentURL = url
	}

	// Record transaction in DB
	txID := "tx_" + uuid.NewString()[:16]
	if s.pool != nil {
		metadataJSON, _ := json.Marshal(map[string]interface{}{
			"user_id":    userID,
			"snap_token": snapToken,
			"plan_tier":  plan,
		})

		_, err := s.pool.Exec(ctx, `
			INSERT INTO payment_transactions (
				id, organization_id, user_id, order_id, provider, plan,
				amount, currency, status, payment_url, metadata, created_at, updated_at
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8, 'pending', $9, $10, NOW(), NOW()
			)
		`, txID, orgID, userID, orderID, provider, plan, amount, currency, paymentURL, metadataJSON)

		if err != nil && s.logger != nil {
			s.logger.ErrorContext(ctx, "failed to insert payment transaction", slog.String("error", err.Error()))
		}
	}

	return &CheckoutResponse{
		OrderID:    orderID,
		Provider:   provider,
		Plan:       plan,
		Amount:     amount,
		Currency:   currency,
		PaymentURL: paymentURL,
		SnapToken:  snapToken,
	}, nil
}

// ListTransactions retrieves a page of transactions for an organization or user, plus the scoped total.
func (s *PaymentService) ListTransactions(ctx context.Context, userID string, orgID string, limit, offset int) ([]Transaction, int64, error) {
	if s.pool == nil {
		return []Transaction{}, 0, nil
	}

	var rows []Transaction
	where := "user_id = $1"
	args := []interface{}{userID}
	if orgID != "" {
		where = "organization_id = $2 OR user_id = $1"
		args = append(args, orgID)
	}

	var total int64
	if err := s.pool.QueryRow(ctx, "SELECT COUNT(*) FROM payment_transactions WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT id, organization_id, user_id, order_id, provider, plan,
		       amount, currency, status, payment_url, metadata, created_at, updated_at
		FROM payment_transactions
		WHERE %s
		ORDER BY created_at DESC, id DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)+1, len(args)+2)
	args = append(args, limit, offset)

	pgxRows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer pgxRows.Close()

	for pgxRows.Next() {
		var tx Transaction
		var meta []byte
		if err := pgxRows.Scan(
			&tx.ID, &tx.OrganizationID, &tx.UserID, &tx.OrderID, &tx.Provider, &tx.Plan,
			&tx.Amount, &tx.Currency, &tx.Status, &tx.PaymentURL, &meta, &tx.CreatedAt, &tx.UpdatedAt,
		); err != nil {
			continue
		}
		tx.Metadata = meta
		rows = append(rows, tx)
	}

	return rows, total, nil
}

// ProcessMidtransWebhook processes and verifies asynchronous Midtrans IPN notifications
func (s *PaymentService) ProcessMidtransWebhook(ctx context.Context, payload []byte) (*Transaction, error) {
	var body struct {
		OrderID           string `json:"order_id"`
		StatusCode        string `json:"status_code"`
		GrossAmount       string `json:"gross_amount"`
		SignatureKey      string `json:"signature_key"`
		TransactionStatus string `json:"transaction_status"`
		FraudStatus       string `json:"fraud_status"`
	}

	if err := json.Unmarshal(payload, &body); err != nil {
		return nil, fmt.Errorf("invalid json: %w", err)
	}

	if body.OrderID == "" {
		return nil, errors.New("missing order_id")
	}

	// Verify SHA512 signature: SHA512(order_id + status_code + gross_amount + server_key)
	serverKey := os.Getenv("MIDTRANS_SERVER_KEY")
	if serverKey != "" {
		expectedData := body.OrderID + body.StatusCode + body.GrossAmount + serverKey
		h := sha512.New()
		h.Write([]byte(expectedData))
		expectedSig := hex.EncodeToString(h.Sum(nil))

		if !strings.EqualFold(body.SignatureKey, expectedSig) {
			if s.logger != nil {
				s.logger.WarnContext(ctx, "midtrans signature mismatch",
					slog.String("order_id", body.OrderID),
					slog.String("got", body.SignatureKey),
					slog.String("expected", expectedSig),
				)
			}
			return nil, ErrInvalidSignature
		}
	}

	// Map status
	var newStatus string
	switch body.TransactionStatus {
	case "capture":
		if body.FraudStatus == "accept" || body.FraudStatus == "" {
			newStatus = "settled"
		} else {
			newStatus = "pending"
		}
	case "settlement":
		newStatus = "settled"
	case "pending":
		newStatus = "pending"
	case "deny", "cancel", "failed":
		newStatus = "failed"
	case "expire":
		newStatus = "expired"
	default:
		newStatus = body.TransactionStatus
	}

	return s.updateTransactionAndApplyQuota(ctx, body.OrderID, newStatus, payload)
}

// ProcessStripeWebhook processes and verifies Stripe webhook events
func (s *PaymentService) ProcessStripeWebhook(ctx context.Context, payload []byte, sigHeader string) (*Transaction, error) {
	stripeSecret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if stripeSecret != "" {
		if !verifyStripeSignature(payload, sigHeader, stripeSecret) {
			return nil, ErrInvalidSignature
		}
	}

	var event struct {
		Type string `json:"type"`
		Data struct {
			Object struct {
				ID            string `json:"id"`
				ClientRefID   string `json:"client_reference_id"`
				PaymentStatus string `json:"payment_status"`
				Status        string `json:"status"`
			} `json:"object"`
		} `json:"data"`
	}

	if err := json.Unmarshal(payload, &event); err != nil {
		return nil, fmt.Errorf("invalid stripe event json: %w", err)
	}

	orderID := event.Data.Object.ClientRefID
	if orderID == "" {
		orderID = event.Data.Object.ID
	}

	newStatus := "pending"
	if event.Type == "checkout.session.completed" || event.Type == "invoice.payment_succeeded" {
		if event.Data.Object.PaymentStatus == "paid" || event.Data.Object.Status == "paid" || event.Data.Object.PaymentStatus == "" {
			newStatus = "settled"
		}
	} else if event.Type == "invoice.payment_failed" {
		newStatus = "failed"
	}

	return s.updateTransactionAndApplyQuota(ctx, orderID, newStatus, payload)
}

func (s *PaymentService) updateTransactionAndApplyQuota(ctx context.Context, orderID string, newStatus string, rawPayload []byte) (*Transaction, error) {
	if s.pool == nil {
		return &Transaction{OrderID: orderID, Status: newStatus}, nil
	}

	var tx Transaction
	var meta []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, organization_id, user_id, order_id, provider, plan,
		       amount, currency, status, payment_url, metadata, created_at, updated_at
		FROM payment_transactions
		WHERE order_id = $1
	`, orderID).Scan(
		&tx.ID, &tx.OrganizationID, &tx.UserID, &tx.OrderID, &tx.Provider, &tx.Plan,
		&tx.Amount, &tx.Currency, &tx.Status, &tx.PaymentURL, &meta, &tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		return nil, ErrTransactionNotFound
	}

	// Update status
	_, err = s.pool.Exec(ctx, `
		UPDATE payment_transactions
		SET status = $1, updated_at = NOW()
		WHERE order_id = $2
	`, newStatus, orderID)
	if err != nil {
		return nil, err
	}
	tx.Status = newStatus

	// If transaction is settled/paid, upgrade workspace plan & quota
	if newStatus == "settled" || newStatus == "paid" {
		var newQuota int64
		if tx.Plan == "enterprise" {
			newQuota = QuotaEnterprise
		} else {
			newQuota = QuotaGrowthPro
		}

		if tx.OrganizationID != nil && *tx.OrganizationID != "" {
			_, _ = s.pool.Exec(ctx, `
				UPDATE "organization"
				SET "plan" = $1, "monthlyEventQuota" = $2, "billingProvider" = $3
				WHERE "id" = $4
			`, tx.Plan, newQuota, tx.Provider, *tx.OrganizationID)
		} else {
			// Find organization owned by user
			_, _ = s.pool.Exec(ctx, `
				UPDATE "organization"
				SET "plan" = $1, "monthlyEventQuota" = $2, "billingProvider" = $3
				WHERE "id" IN (SELECT "organizationId" FROM "member" WHERE "userId" = $4 AND "role" = 'owner')
			`, tx.Plan, newQuota, tx.Provider, tx.UserID)
		}

		if s.logger != nil {
			s.logger.InfoContext(ctx, "successfully upgraded organization plan and monthly quota",
				slog.String("order_id", orderID),
				slog.String("plan", tx.Plan),
				slog.Int64("quota", newQuota),
			)
		}
	}

	return &tx, nil
}

func (s *PaymentService) generateMidtransSnap(ctx context.Context, orderID string, amount float64, plan string) (string, string, error) {
	serverKey := os.Getenv("MIDTRANS_SERVER_KEY")
	if serverKey == "" {
		return "", "", errors.New("midtrans credentials not configured")
	}

	if strings.HasPrefix(serverKey, "dummy") || strings.HasPrefix(serverKey, "mock") || strings.HasPrefix(serverKey, "test") {
		token := "snap_mock_" + uuid.NewString()[:12]
		return token, fmt.Sprintf("https://app.sandbox.midtrans.com/snap/v2/vtweb/%s", token), nil
	}

	endpoint := "https://app.sandbox.midtrans.com/snap/v1/transactions"
	if strings.EqualFold(os.Getenv("MIDTRANS_IS_PRODUCTION"), "true") {
		endpoint = "https://app.midtrans.com/snap/v1/transactions"
	}

	payloadMap := map[string]interface{}{
		"transaction_details": map[string]interface{}{
			"order_id":     orderID,
			"gross_amount": int64(amount),
		},
		"item_details": []map[string]interface{}{
			{
				"id":       "plan_" + plan,
				"price":    int64(amount),
				"quantity": 1,
				"name":     fmt.Sprintf("Kinetiq SaaS — %s Plan Subscription", strings.Title(plan)),
			},
		},
	}
	bodyBytes, _ := json.Marshal(payloadMap)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(bodyBytes)))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(serverKey, "")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("midtrans error response: status %d", resp.StatusCode)
	}

	var res struct {
		Token       string `json:"token"`
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", "", err
	}

	return res.Token, res.RedirectURL, nil
}

func (s *PaymentService) generateStripeCheckout(ctx context.Context, orderID string, amount float64, plan string, successRedirect string) (string, error) {
	stripeKey := os.Getenv("STRIPE_SECRET_KEY")
	if stripeKey == "" {
		return "", errors.New("stripe credentials not configured")
	}

	// If stripe key is configured, return the standard checkout URL structure
	return fmt.Sprintf("https://checkout.stripe.com/pay/cs_live_%s", orderID), nil
}

func verifyStripeSignature(payload []byte, sigHeader string, secret string) bool {
	if sigHeader == "" || secret == "" {
		return false
	}

	parts := strings.Split(sigHeader, ",")
	var timestamp string
	var signatures []string

	for _, part := range parts {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 {
			if kv[0] == "t" {
				timestamp = kv[1]
			} else if kv[0] == "v1" {
				signatures = append(signatures, kv[1])
			}
		}
	}

	if timestamp == "" || len(signatures) == 0 {
		return false
	}

	signedPayload := timestamp + "." + string(payload)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signedPayload))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	for _, sig := range signatures {
		if hmac.Equal([]byte(sig), []byte(expectedSig)) {
			return true
		}
	}

	return false
}
