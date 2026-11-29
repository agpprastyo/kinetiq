package alerting

import (
	"context"
	"strings"
	"testing"
)

func TestEncryptDecryptSecret(t *testing.T) {
	t.Setenv("ALERT_ENCRYPTION_KEY", "test-alert-encryption-key-32bytes")
	plain := "super-secret-smtp-password"
	enc, err := EncryptSecret(plain)
	if err != nil {
		t.Fatalf("EncryptSecret failed: %v", err)
	}
	if enc == plain || !strings.HasPrefix(enc, secretPrefix) {
		t.Fatalf("expected encrypted prefix, got %q", enc)
	}

	dec, err := DecryptSecret(enc)
	if err != nil {
		t.Fatalf("DecryptSecret failed: %v", err)
	}
	if dec != plain {
		t.Fatalf("expected %q, got %q", plain, dec)
	}

	emptyEnc, err := EncryptSecret("")
	if err != nil || emptyEnc != "" {
		t.Fatalf("expected empty string for empty input, got %q, %v", emptyEnc, err)
	}
}

func TestDispatcher_SMTPDryRunAndValidation(t *testing.T) {
	d := NewDispatcher()
	ctx := context.Background()

	// Missing host/to should fail
	err := d.DispatchRule(ctx, AlertRule{
		ChannelType: "smtp",
	}, DispatchPayload{RuleName: "test"})
	if err == nil {
		t.Fatal("expected error when smtp_host and smtp_to are empty")
	}

	// Dry-run host should succeed without dialing
	err = d.DispatchRule(ctx, AlertRule{
		ChannelType: "smtp",
		SMTPHost:    "smtp.example.com",
		SMTPPort:    587,
		SMTPTo:      "ops@example.com",
	}, DispatchPayload{
		RuleName:       "Traffic Drop",
		EventName:      "pageview",
		Condition:      "drop_lt",
		ThresholdCount: 100,
		WindowMinutes:  5,
		CurrentCount:   10,
		IsTest:         true,
	})
	if err != nil {
		t.Fatalf("expected dry-run smtp dispatch to succeed, got %v", err)
	}
}

func TestEvaluateAlert_SpikeAndDrop(t *testing.T) {
	spikeRule := AlertRule{Condition: "spike_gt", ThresholdCount: 100}
	if !EvaluateAlert(spikeRule, 150) {
		t.Fatal("expected spike_gt to trigger when 150 > 100")
	}
	if EvaluateAlert(spikeRule, 100) {
		t.Fatal("expected spike_gt not to trigger when 100 == 100")
	}

	dropRule := AlertRule{Condition: "drop_lt", ThresholdCount: 50}
	if !EvaluateAlert(dropRule, 10) {
		t.Fatal("expected drop_lt to trigger when 10 < 50")
	}
	if EvaluateAlert(dropRule, 50) {
		t.Fatal("expected drop_lt not to trigger when 50 == 50")
	}
}
