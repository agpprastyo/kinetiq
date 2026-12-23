package backup

import (
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidateBackupFilename(t *testing.T) {
	dir := t.TempDir()
	valid, err := ValidateBackupFilename(dir, "kinetiq-pg-20261129-090000.sql.gz")
	if err != nil {
		t.Fatalf("expected valid filename, got %v", err)
	}
	if valid != filepath.Join(dir, "kinetiq-pg-20261129-090000.sql.gz") {
		t.Fatalf("unexpected path: %s", valid)
	}

	invalidCases := []string{
		"",
		"../secret.sql.gz",
		"sub/file.sql.gz",
		`sub\file.sql.gz`,
		"backup.tar.gz",
		"..",
	}
	for _, tc := range invalidCases {
		if _, err := ValidateBackupFilename(dir, tc); !errors.Is(err, ErrInvalidFilename) {
			t.Errorf("expected ErrInvalidFilename for %q, got %v", tc, err)
		}
	}
}

func TestRunBackupAndGzipVerify(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(dir, "postgres://localhost/test")
	svc.minFreeBytes = 0
	svc.dumpFn = func(ctx context.Context, databaseURL string, w io.Writer) error {
		_, err := io.WriteString(w, "-- Kinetiq SQL dump\nSELECT 1;\n")
		return err
	}

	bf, err := svc.RunBackup(context.Background())
	if err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}
	if !strings.HasSuffix(bf.Name, ".sql.gz") {
		t.Fatalf("expected .sql.gz suffix, got %s", bf.Name)
	}
	if bf.SHA256 == "" {
		t.Fatalf("expected non-empty SHA256")
	}

	f, err := os.Open(filepath.Join(dir, bf.Name)) // #nosec G304 -- test opens temp backup file in t.TempDir()
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	defer f.Close()
	gr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	defer gr.Close()
	content, err := io.ReadAll(gr)
	if err != nil {
		t.Fatalf("read gzip: %v", err)
	}
	if !strings.Contains(string(content), "SELECT 1;") {
		t.Fatalf("unexpected dump content: %s", string(content))
	}
}

func TestPruneRetentionPolicy(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	svc := NewService(dir, "")
	svc.nowFn = func() time.Time { return now }

	files := []struct {
		name string
		age  time.Duration
	}{
		{"kinetiq-pg-new1.sql.gz", 1 * time.Hour},
		{"kinetiq-pg-new2.sql.gz", 2 * 24 * time.Hour},
		{"kinetiq-pg-old1.sql.gz", 10 * 24 * time.Hour},
		{"kinetiq-pg-old2.sql.gz", 20 * 24 * time.Hour},
	}
	for _, f := range files {
		p := filepath.Join(dir, f.name)
		if err := os.WriteFile(p, []byte("gz"), 0o600); err != nil {
			t.Fatal(err)
		}
		mt := now.Add(-f.age)
		if err := os.Chtimes(p, mt, mt); err != nil {
			t.Fatal(err)
		}
	}

	res, err := svc.Prune(7, 2)
	if err != nil {
		t.Fatalf("Prune failed: %v", err)
	}
	if res.Kept != 2 || len(res.Deleted) != 2 {
		t.Fatalf("expected kept=2 deleted=2, got kept=%d deleted=%v", res.Kept, res.Deleted)
	}
}

func TestFlockAllowsReacquireWithExistingLockFile(t *testing.T) {
	dir := t.TempDir()
	// Simulate a leftover backup.lock file from a crashed process
	if err := os.WriteFile(filepath.Join(dir, lockFileName), []byte{}, 0o600); err != nil {
		t.Fatal(err)
	}
	svc := NewService(dir, "postgres://localhost/test")
	svc.minFreeBytes = 0
	svc.dumpFn = func(ctx context.Context, databaseURL string, w io.Writer) error {
		_, err := io.WriteString(w, "SELECT 1;\n")
		return err
	}
	if _, err := svc.RunBackup(context.Background()); err != nil {
		t.Fatalf("expected RunBackup to succeed despite existing lock file, got %v", err)
	}
}

func TestRunScheduledTick(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	svc := NewService(dir, "postgres://localhost/test")
	svc.minFreeBytes = 0
	svc.nowFn = func() time.Time { return now }
	svc.dumpFn = func(ctx context.Context, databaseURL string, w io.Writer) error {
		_, err := io.WriteString(w, "SELECT 1;\n")
		return err
	}

	// Disabled by default -> should not run
	ran, err := svc.RunScheduledTick(context.Background())
	if err != nil || ran {
		t.Fatalf("expected ran=false, err=nil when disabled, got ran=%v, err=%v", ran, err)
	}

	// Enable daily schedule -> should run
	if _, err := svc.SavePolicy(Policy{Enabled: true, Schedule: "daily", RetentionDays: 7, RetentionCount: 5}); err != nil {
		t.Fatal(err)
	}
	ran, err = svc.RunScheduledTick(context.Background())
	if err != nil || !ran {
		t.Fatalf("expected ran=true, err=nil when enabled and due, got ran=%v, err=%v", ran, err)
	}

	// 1 hour later -> should not run again yet
	now = now.Add(1 * time.Hour)
	ran, err = svc.RunScheduledTick(context.Background())
	if err != nil || ran {
		t.Fatalf("expected ran=false within 24h interval, got ran=%v, err=%v", ran, err)
	}
}
