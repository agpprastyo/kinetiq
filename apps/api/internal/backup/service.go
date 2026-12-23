package backup

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

var (
	ErrBackupInProgress = errors.New("backup is already in progress")
	ErrInvalidFilename  = errors.New("invalid backup filename")
	ErrInsufficientDisk = errors.New("insufficient disk space for backup")
)

const (
	defaultMinFreeBytes int64 = 50 * 1024 * 1024 // 50 MB
	policyFileName            = "backup-policy.json"
	lockFileName              = "backup.lock"
	backupFileSuffix          = ".sql.gz"
)

// Policy defines the automated Postgres backup and retention configuration.
type Policy struct {
	Enabled        bool       `json:"enabled"`
	Schedule       string     `json:"schedule"` // "daily", "weekly", or 5-field cron
	RetentionDays  int        `json:"retentionDays"`
	RetentionCount int        `json:"retentionCount"`
	BackupDir      string     `json:"backupDir"`
	LastRunAt      *time.Time `json:"lastRunAt,omitempty"`
	LastStatus     string     `json:"lastStatus,omitempty"`
	LastError      string     `json:"lastError,omitempty"`
}

// BackupFile represents a single .sql.gz backup file on disk.
type BackupFile struct {
	Name      string    `json:"name"`
	SizeBytes int64     `json:"sizeBytes"`
	CreatedAt time.Time `json:"createdAt"`
	SHA256    string    `json:"sha256,omitempty"`
	RemoteKey string    `json:"remoteKey,omitempty"`
}

// PruneResult summarizes deleted and kept backups after a prune operation.
type PruneResult struct {
	Deleted []string `json:"deleted"`
	Kept    int      `json:"kept"`
}

// DumpFunc executes pg_dump and writes raw SQL to w.
type DumpFunc func(ctx context.Context, databaseURL string, w io.Writer) error

// Service manages Postgres backups, retention pruning, and policy persistence.
type Service struct {
	mu              sync.Mutex
	backupDir       string
	databaseURL     string
	minFreeBytes    int64
	dumpFn          DumpFunc
	nowFn           func() time.Time
	storageUploader StorageUploader
}

// SetStorageUploader sets the callback used to upload .sql.gz backups to workspace object storage.
func (s *Service) SetStorageUploader(uploader StorageUploader) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.storageUploader = uploader
}

// NewService creates a new backup Service.
func NewService(backupDir, databaseURL string) *Service {
	if backupDir == "" {
		backupDir = "./backups"
	}
	return &Service{
		backupDir:    filepath.Clean(backupDir),
		databaseURL:  databaseURL,
		minFreeBytes: defaultMinFreeBytes,
		dumpFn:       defaultPgDump,
		nowFn:        time.Now,
	}
}

// pgDumpPaths are fixed system locations; PATH is deliberately not consulted (Sonar S4036).
var pgDumpPaths = []string{
	"/usr/bin/pg_dump",
	"/usr/local/bin/pg_dump",
	"/opt/homebrew/bin/pg_dump",
	"/usr/lib/postgresql/16/bin/pg_dump",
	"/usr/lib/postgresql/15/bin/pg_dump",
}

func findPgDump() (string, error) {
	for _, p := range pgDumpPaths {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("pg_dump not found in %s", strings.Join(pgDumpPaths, ", "))
}

func defaultPgDump(ctx context.Context, databaseURL string, w io.Writer) error {
	if databaseURL == "" {
		return errors.New("DATABASE_URL is not configured")
	}
	pgDump, err := findPgDump()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, pgDump, "--no-owner", "--no-acl", databaseURL) // #nosec G204 -- pgDump resolved via LookPath("pg_dump")
	cmd.Stdout = w
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return fmt.Errorf("pg_dump failed: %w: %s", err, msg)
		}
		return fmt.Errorf("pg_dump failed: %w", err)
	}
	return nil
}

// ValidateBackupFilename ensures name is a safe .sql.gz filename inside dir without path traversal.
func ValidateBackupFilename(dir, name string) (string, error) {
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") {
		return "", ErrInvalidFilename
	}
	if !strings.HasSuffix(name, backupFileSuffix) {
		return "", ErrInvalidFilename
	}
	cleanDir := filepath.Clean(dir)
	joined := filepath.Clean(filepath.Join(cleanDir, name))
	if filepath.Dir(joined) != cleanDir {
		return "", ErrInvalidFilename
	}
	return joined, nil
}

func (s *Service) ensureDir() error {
	return os.MkdirAll(s.backupDir, 0o750)
}

func (s *Service) acquireLock() (func(), error) {
	if !s.mu.TryLock() {
		return nil, ErrBackupInProgress
	}
	if err := s.ensureDir(); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	lockPath := filepath.Join(s.backupDir, lockFileName)
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600) // #nosec G304 -- lockPath is fixed inside s.backupDir
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		s.mu.Unlock()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, ErrBackupInProgress
		}
		return nil, err
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
		s.mu.Unlock()
	}, nil
}

func (s *Service) checkDiskSpace() error {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(s.backupDir, &stat); err != nil {
		return nil // non-fatal if statfs is unsupported
	}
	avail := int64(stat.Bavail) * int64(stat.Bsize)
	if avail < s.minFreeBytes {
		return fmt.Errorf("%w: available %d bytes, required %d bytes", ErrInsufficientDisk, avail, s.minFreeBytes)
	}
	return nil
}

// GetPolicy returns the current backup policy, or defaults if none is saved.
func (s *Service) GetPolicy() (Policy, error) {
	p := Policy{
		Enabled:        false,
		Schedule:       "daily",
		RetentionDays:  14,
		RetentionCount: 10,
		BackupDir:      s.backupDir,
	}
	data, err := os.ReadFile(filepath.Join(s.backupDir, policyFileName))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return p, nil
		}
		return p, err
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return p, err
	}
	p.BackupDir = s.backupDir
	return p, nil
}

// SavePolicy validates and persists the backup policy.
func (s *Service) SavePolicy(p Policy) (Policy, error) {
	if p.RetentionDays < 0 || p.RetentionCount < 0 {
		return p, newValidationError("retentionDays and retentionCount must be non-negative", nil)
	}
	if p.Schedule == "" {
		p.Schedule = "daily"
	}
	p.BackupDir = s.backupDir
	if err := s.ensureDir(); err != nil {
		return p, err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return p, err
	}
	if err := os.WriteFile(filepath.Join(s.backupDir, policyFileName), data, 0o600); err != nil {
		return p, err
	}
	return p, nil
}

// RunBackup executes a compressed pg_dump to a timestamped .sql.gz file.
func (s *Service) RunBackup(ctx context.Context) (*BackupFile, error) {
	unlock, err := s.acquireLock()
	if err != nil {
		return nil, err
	}
	defer unlock()

	if err := s.checkDiskSpace(); err != nil {
		s.recordRun("failed", err.Error())
		return nil, err
	}

	now := s.nowFn().UTC()
	name := fmt.Sprintf("kinetiq-pg-%s%s", now.Format("20060102-150405"), backupFileSuffix)
	finalPath := filepath.Join(s.backupDir, name)
	tmpPath := finalPath + ".tmp"

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600) // #nosec G304 -- tmpPath is timestamp-generated inside s.backupDir
	if err != nil {
		s.recordRun("failed", err.Error())
		return nil, err
	}

	hasher := sha256.New()
	mw := io.MultiWriter(f, hasher)
	gw := gzip.NewWriter(mw)

	dumpErr := s.dumpFn(ctx, s.databaseURL, gw)
	closeGzErr := gw.Close()
	closeFileErr := f.Close()

	if dumpErr != nil {
		_ = os.Remove(tmpPath)
		s.recordRun("failed", dumpErr.Error())
		return nil, dumpErr
	}
	if closeGzErr != nil {
		_ = os.Remove(tmpPath)
		s.recordRun("failed", closeGzErr.Error())
		return nil, closeGzErr
	}
	if closeFileErr != nil {
		_ = os.Remove(tmpPath)
		s.recordRun("failed", closeFileErr.Error())
		return nil, closeFileErr
	}

	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		s.recordRun("failed", err.Error())
		return nil, err
	}

	info, err := os.Stat(finalPath)
	if err != nil {
		return nil, err
	}

	remoteKey, err := s.uploadBackupIfConfiguredLocked(ctx, finalPath, name)
	if err != nil {
		s.recordRun("failed", err.Error())
		return nil, err
	}

	s.recordRun("succeeded", "")
	return &BackupFile{
		Name:      name,
		SizeBytes: info.Size(),
		CreatedAt: info.ModTime().UTC(),
		SHA256:    hex.EncodeToString(hasher.Sum(nil)),
		RemoteKey: remoteKey,
	}, nil
}

func (s *Service) uploadBackupIfConfiguredLocked(ctx context.Context, localPath, name string) (string, error) {
	if s.storageUploader == nil {
		return "", nil
	}
	storageCfg, err := s.loadStorageConfigLocked()
	if err != nil {
		return "", fmt.Errorf("load storage config: %w", err)
	}
	if !storageCfg.Configured {
		return "", nil
	}

	f, err := os.Open(localPath) // #nosec G304 -- localPath is generated inside s.backupDir
	if err != nil {
		return "", fmt.Errorf("open backup for upload: %w", err)
	}
	defer f.Close()

	key := "backups/postgres/" + name
	if err := s.storageUploader(ctx, storageCfg, key, f); err != nil {
		return "", fmt.Errorf("upload backup to workspace storage: %w", err)
	}
	return resolveRemoteKey(storageCfg.PrefixPath, key), nil
}

func (s *Service) recordRun(status, errMsg string) {
	p, err := s.GetPolicy()
	if err != nil {
		return
	}
	now := s.nowFn().UTC()
	p.LastRunAt = &now
	p.LastStatus = status
	p.LastError = errMsg
	_, _ = s.SavePolicy(p)
}

// ListBackups returns all .sql.gz backup files sorted newest first.
func (s *Service) ListBackups() ([]BackupFile, error) {
	entries, err := os.ReadDir(s.backupDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []BackupFile{}, nil
		}
		return nil, err
	}
	files := make([]BackupFile, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), backupFileSuffix) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, BackupFile{
			Name:      entry.Name(),
			SizeBytes: info.Size(),
			CreatedAt: info.ModTime().UTC(),
		})
	}
	sort.Slice(files, func(i, j int) bool {
		if files[i].CreatedAt.Equal(files[j].CreatedAt) {
			return files[i].Name > files[j].Name
		}
		return files[i].CreatedAt.After(files[j].CreatedAt)
	})
	return files, nil
}

// Prune removes backup files exceeding keepCount or older than keepDays.
func (s *Service) Prune(keepDays, keepCount int) (PruneResult, error) {
	files, err := s.ListBackups()
	if err != nil {
		return PruneResult{}, err
	}
	cutoff := s.nowFn().UTC().Add(-time.Duration(keepDays) * 24 * time.Hour)
	res := PruneResult{Deleted: []string{}}

	for idx, f := range files {
		exceedsCount := keepCount > 0 && idx >= keepCount
		exceedsAge := keepDays > 0 && f.CreatedAt.Before(cutoff)
		if exceedsCount || exceedsAge {
			target, err := ValidateBackupFilename(s.backupDir, f.Name)
			if err != nil {
				continue
			}
			if err := os.Remove(target); err == nil {
				res.Deleted = append(res.Deleted, f.Name)
				continue
			}
		}
		res.Kept++
	}
	return res, nil
}

// GetBackupPath validates name and verifies the backup file exists on disk.
func (s *Service) GetBackupPath(name string) (string, error) {
	target, err := ValidateBackupFilename(s.backupDir, name)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(target)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", ErrInvalidFilename
	}
	return target, nil
}

// DeleteBackup removes a single validated backup file.
func (s *Service) DeleteBackup(name string) error {
	target, err := ValidateBackupFilename(s.backupDir, name)
	if err != nil {
		return err
	}
	return os.Remove(target)
}

func scheduleInterval(schedule string) time.Duration {
	switch strings.ToLower(strings.TrimSpace(schedule)) {
	case "weekly":
		return 7 * 24 * time.Hour
	default:
		return 24 * time.Hour
	}
}

// RunScheduledTick checks the saved policy and executes a backup + prune if due.
func (s *Service) RunScheduledTick(ctx context.Context) (bool, error) {
	p, err := s.GetPolicy()
	if err != nil || !p.Enabled {
		return false, err
	}
	now := s.nowFn().UTC()
	if p.LastRunAt != nil && now.Sub(*p.LastRunAt) < scheduleInterval(p.Schedule) {
		return false, nil
	}
	if _, err := s.RunBackup(ctx); err != nil {
		return false, err
	}
	if p.RetentionDays > 0 || p.RetentionCount > 0 {
		_, _ = s.Prune(p.RetentionDays, p.RetentionCount)
	}
	return true, nil
}

// StartScheduler runs a background loop that triggers scheduled backups and retention pruning.
func (s *Service) StartScheduler(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _ = s.RunScheduledTick(ctx)
			}
		}
	}()
}
