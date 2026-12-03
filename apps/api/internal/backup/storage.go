package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"kinetiq/internal/webhook"
)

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

	if err := validateStorageEndpointURL(cfg.EndpointURL); err != nil {
		return StorageConfig{}, err
	}
	if cfg.Provider == "" {
		cfg.Provider = "s3"
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	if cfg.PrefixPath == "" {
		cfg.PrefixPath = "kinetiq"
	}
	if cfg.BucketName == "" || cfg.AccessKeyID == "" {
		return StorageConfig{}, errors.New("bucket_name and access_key_id are required")
	}

	existing, _ := s.loadStorageConfigLocked()
	if cfg.SecretAccessKey == "" || cfg.SecretAccessKey == "********" {
		cfg.SecretAccessKey = existing.SecretAccessKey
	}
	if cfg.SecretAccessKey == "" {
		return StorageConfig{}, errors.New("secret_access_key is required")
	}

	cfg.Configured = true

	if err := os.MkdirAll(s.backupDir, 0o750); err != nil {
		return StorageConfig{}, fmt.Errorf("create backup dir: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return StorageConfig{}, fmt.Errorf("marshal storage config: %w", err)
	}
	if err := os.WriteFile(s.storageConfigPath(), data, 0o600); err != nil {
		return StorageConfig{}, fmt.Errorf("write storage config: %w", err)
	}

	masked := cfg
	masked.SecretAccessKey = "********"
	return masked, nil
}

func validateStorageEndpointURL(endpoint string) error {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return nil
	}
	if err := webhook.IsSafeTargetURL(endpoint); err != nil {
		return fmt.Errorf("endpoint_url rejected: %w", err)
	}
	return nil
}
