package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCECleanupGuards_NoCloudPlatformStaffOrBilling(t *testing.T) {
	files := []string{
		filepath.Join("..", "app", "app.go"),
		filepath.Join("..", "auth", "middleware.go"),
		filepath.Join("..", "compliance", "handler.go"),
	}

	forbidden := []string{
		"RequirePlatformStaff",
		"RequirePlatformPermission",
		"RequirePlatformAdmin",
		"isPlatformStaff",
		"Protected billing & quota endpoints",
	}

	for _, rel := range files {
		raw, err := os.ReadFile(rel) //nolint:gosec // test reads static repo source files
		if err != nil {
			t.Fatalf("failed to read %s: %v", rel, err)
		}
		content := string(raw)
		for _, sym := range forbidden {
			if strings.Contains(content, sym) {
				t.Errorf("%s still contains Cloud-only symbol %q", rel, sym)
			}
		}
	}
}
