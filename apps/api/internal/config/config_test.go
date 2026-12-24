package config_test

import (
	"testing"

	"kinetiq/internal/config"
)

func TestConfig_Load(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("APP_ENV", "testing")
	t.Setenv("INGESTION_MAX_BATCH_SIZE", "250")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected config to load successfully: %v", err)
	}

	if cfg.Port != "9090" {
		t.Errorf("expected port 9090, got %s", cfg.Port)
	}
	if cfg.AppEnv != "testing" {
		t.Errorf("expected app_env 'testing', got %s", cfg.AppEnv)
	}
	if cfg.IngestionMaxBatchSize != 250 {
		t.Errorf("expected batch size 250, got %d", cfg.IngestionMaxBatchSize)
	}
	// Verify defaults
	if cfg.LogLevel == "" {
		t.Errorf("expected default log_level, got empty")
	}
}

func TestConfig_HardeningDefaults(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBStatementTimeout <= 0 || cfg.AnalyticsQueryTimeout <= 0 ||
		cfg.HTTPReadTimeout <= 0 || cfg.HTTPWriteTimeout <= 0 || cfg.HTTPIdleTimeout <= 0 {
		t.Errorf("timeout defaults must be positive: %+v", cfg)
	}
	if cfg.DBStatementTimeout >= cfg.AnalyticsQueryTimeout {
		t.Errorf("statement_timeout should fire before handler deadline")
	}
}

func TestConfig_RedisDisable(t *testing.T) {
	for _, val := range []string{"", "none", "off", "disabled", "NONE"} {
		t.Run("val="+val, func(t *testing.T) {
			t.Setenv("REDIS_URL", val)
			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected load error: %v", err)
			}
			if cfg.RedisURL != "" {
				t.Errorf("expected empty RedisURL for %q, got %q", val, cfg.RedisURL)
			}
		})
	}
}

