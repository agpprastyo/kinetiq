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

	f, err := os.Open(filepath.Join(dir, bf.Name))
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
