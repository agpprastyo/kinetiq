package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"kinetiq/internal/webhook"
)

type validationError struct {
	msg   string
	cause error
}

func (e *validationError) Error() string {
	return e.msg
}

func (e *validationError) Unwrap() error {
	return e.cause
}

func newValidationError(msg string, cause error) error {
	return &validationError{msg: msg, cause: cause}
}

const storageConfigFileName = "storage-config.json"

// StorageConfig defines the unified workspace S3/R2/GCS/MinIO storage configuration
// shared by Postgres backups and project event exports.
type StorageConfig struct {
	Provider        string `json:"provider"`
	BucketName      string `json:"bucket_name"`
	EndpointURL     string `json:"endpoint_url"`
	Region          string `json:"region"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key,omitempty"`
	PrefixPath      string `json:"prefix_path"`
	Configured      bool   `json:"configured"`
}

// StorageTester tests connectivity to an object storage bucket.
type StorageTester func(ctx context.Context, cfg StorageConfig) error

// StorageUploader uploads a compressed backup stream to workspace object storage.
type StorageUploader func(ctx context.Context, cfg StorageConfig, key string, data io.Reader) error

func (s *Service) storageConfigPath() string {
	return filepath.Join(s.backupDir, storageConfigFileName)
}

// GetStorageConfig returns the workspace storage configuration with SecretAccessKey masked.
func (s *Service) GetStorageConfig() (StorageConfig, error) {
	cfg, err := s.GetRawStorageConfig()
	if err != nil {
		return StorageConfig{}, err
	}
	if cfg.SecretAccessKey != "" {
		cfg.SecretAccessKey = "********"
	}
	return cfg, nil
}

// GetRawStorageConfig returns the workspace storage configuration including the unmasked secret.
func (s *Service) GetRawStorageConfig() (StorageConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.loadStorageConfigLocked()
}

func (s *Service) loadStorageConfigLocked() (StorageConfig, error) {
	data, err := os.ReadFile(s.storageConfigPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return StorageConfig{
				Provider:   "s3",
				Region:     "us-east-1",
				PrefixPath: "kinetiq",
				Configured: false,
			}, nil
		}
		return StorageConfig{}, fmt.Errorf("read storage config: %w", err)
	}
	var cfg StorageConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return StorageConfig{}, fmt.Errorf("parse storage config: %w", err)
	}
	cfg.Configured = cfg.BucketName != "" && cfg.AccessKeyID != "" && cfg.SecretAccessKey != ""
	return cfg, nil
}

// SaveStorageConfig validates and persists the workspace storage configuration.
func (s *Service) SaveStorageConfig(cfg StorageConfig) (StorageConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	normalized, err := normalizeAndValidateStorageConfig(cfg)
	if err != nil {
		return StorageConfig{}, err
	}

	existing, _ := s.loadStorageConfigLocked()
	if normalized.SecretAccessKey == "" || normalized.SecretAccessKey == "********" {
		normalized.SecretAccessKey = existing.SecretAccessKey
	}
	if normalized.SecretAccessKey == "" {
		return StorageConfig{}, newValidationError("secret_access_key is required", nil)
	}

	normalized.Configured = true

	if err := os.MkdirAll(s.backupDir, 0o750); err != nil {
		return StorageConfig{}, fmt.Errorf("create backup dir: %w", err)
	}

	data, err := json.MarshalIndent(normalized, "", "  ")
	if err != nil {
		return StorageConfig{}, fmt.Errorf("marshal storage config: %w", err)
	}
	if err := os.WriteFile(s.storageConfigPath(), data, 0o600); err != nil {
		return StorageConfig{}, fmt.Errorf("write storage config: %w", err)
	}

	masked := normalized
	masked.SecretAccessKey = "********"
	return masked, nil
}

func normalizeAndValidateStorageConfig(cfg StorageConfig) (StorageConfig, error) {
	cfg.Provider = strings.ToLower(strings.TrimSpace(cfg.Provider))
	if cfg.Provider == "" {
		cfg.Provider = "s3"
	}
	switch cfg.Provider {
	case "s3", "r2", "gcs", "minio":
	default:
		return StorageConfig{}, newValidationError(fmt.Sprintf("unsupported storage provider %q", cfg.Provider), nil)
	}

	cfg.BucketName = strings.TrimSpace(cfg.BucketName)
	cfg.EndpointURL = strings.TrimSpace(cfg.EndpointURL)
	cfg.Region = strings.TrimSpace(cfg.Region)
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	cfg.AccessKeyID = strings.TrimSpace(cfg.AccessKeyID)
	cfg.PrefixPath = strings.TrimSpace(cfg.PrefixPath)
	if cfg.PrefixPath == "" {
		cfg.PrefixPath = "kinetiq"
	}

	if err := validateStorageEndpointURL(cfg.EndpointURL); err != nil {
		return StorageConfig{}, err
	}
	if (cfg.Provider == "r2" || cfg.Provider == "minio") && cfg.EndpointURL == "" {
		return StorageConfig{}, newValidationError(fmt.Sprintf("endpoint_url is required for %s provider", cfg.Provider), nil)
	}
	if cfg.BucketName == "" || cfg.AccessKeyID == "" {
		return StorageConfig{}, newValidationError("bucket_name and access_key_id are required", nil)
	}
	return cfg, nil
}

func resolveRemoteKey(prefixPath, key string) string {
	cleanKey := strings.TrimPrefix(key, "/")
	if prefix := strings.Trim(prefixPath, "/"); prefix != "" && cleanKey != prefix && !strings.HasPrefix(cleanKey, prefix+"/") {
		return prefix + "/" + cleanKey
	}
	return cleanKey
}

func validateStorageEndpointURL(endpoint string) error {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return nil
	}
	if err := webhook.IsSafeTargetURL(endpoint); err != nil {
		return newValidationError("endpoint_url is invalid or targets a restricted network address", err)
	}
	return nil
}
