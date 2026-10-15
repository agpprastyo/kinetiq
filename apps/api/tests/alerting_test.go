package tests

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"streampulse/internal/alerting"
)

func TestWebhookDispatchSignature(t *testing.T) {
	var receivedSig string
	var receivedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedSig = r.Header.Get("X-StreamPulse-Signature")
		receivedBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	secret := "wh_sec_9999"
	dispatcher := alerting.NewDispatcher()
	payload := []byte(`{"event":"alert.triggered","count":150}`)

	err := dispatcher.Dispatch(context.Background(), server.URL, secret, payload)
	if err != nil {
		t.Fatalf("failed to dispatch webhook: %v", err)
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	if receivedSig != expectedSig {
		t.Errorf("expected signature %s, got %s", expectedSig, receivedSig)
	}
	if string(receivedBody) != string(payload) {
		t.Errorf("expected body %s, got %s", string(payload), string(receivedBody))
	}
}

func TestAlertEvaluator(t *testing.T) {
	ruleSpike := alerting.AlertRule{
		Condition:      "spike_gt",
		ThresholdCount: 100,
	}

	if !alerting.EvaluateAlert(ruleSpike, 150) {
		t.Errorf("expected volume 150 to trigger spike_gt > 100")
	}
	if alerting.EvaluateAlert(ruleSpike, 50) {
		t.Errorf("expected volume 50 NOT to trigger spike_gt > 100")
	}

	ruleDrop := alerting.AlertRule{
		Condition:      "drop_lt",
		ThresholdCount: 10,
	}

	if !alerting.EvaluateAlert(ruleDrop, 5) {
		t.Errorf("expected volume 5 to trigger drop_lt < 10")
	}
	if alerting.EvaluateAlert(ruleDrop, 25) {
		t.Errorf("expected volume 25 NOT to trigger drop_lt < 10")
	}
}
