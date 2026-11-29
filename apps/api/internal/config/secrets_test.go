package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSecretsFile(t *testing.T) {
	writeSecrets := func(t *testing.T, content string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "env")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write secrets file: %v", err)
		}
		return path
	}

	t.Run("fills unset and placeholder secrets", func(t *testing.T) {
		path := writeSecrets(t, "BETTER_AUTH_SECRET=generated-better\nINTERNAL_AUTH_SECRET=generated-internal\n")
		t.Setenv(secretsFilePathEnv, path)
		t.Setenv("BETTER_AUTH_SECRET", "")
		t.Setenv("INTERNAL_AUTH_SECRET", weakSecretPrefix+"from_env")

		loadSecretsFile()

		if got := os.Getenv("BETTER_AUTH_SECRET"); got != "generated-better" {
			t.Fatalf("BETTER_AUTH_SECRET = %q, want %q", got, "generated-better")
		}
		if got := os.Getenv("INTERNAL_AUTH_SECRET"); got != "generated-internal" {
			t.Fatalf("INTERNAL_AUTH_SECRET = %q, want %q", got, "generated-internal")
		}
	})

	t.Run("keeps strong values from the environment", func(t *testing.T) {
		path := writeSecrets(t, "BETTER_AUTH_SECRET=generated-better\n")
		t.Setenv(secretsFilePathEnv, path)
		t.Setenv("BETTER_AUTH_SECRET", "explicit-strong-secret")

		loadSecretsFile()

		if got := os.Getenv("BETTER_AUTH_SECRET"); got != "explicit-strong-secret" {
			t.Fatalf("BETTER_AUTH_SECRET = %q, want %q", got, "explicit-strong-secret")
		}
	})

	t.Run("ignores a missing file", func(t *testing.T) {
		t.Setenv(secretsFilePathEnv, filepath.Join(t.TempDir(), "absent"))
		t.Setenv("BETTER_AUTH_SECRET", "")

		loadSecretsFile()

		if got := os.Getenv("BETTER_AUTH_SECRET"); got != "" {
			t.Fatalf("BETTER_AUTH_SECRET = %q, want empty", got)
		}
	})

	t.Run("ignores an unparsable file", func(t *testing.T) {
		path := writeSecrets(t, "not a valid env line\n")
		t.Setenv(secretsFilePathEnv, path)
		t.Setenv("BETTER_AUTH_SECRET", "")

		loadSecretsFile()

		if got := os.Getenv("BETTER_AUTH_SECRET"); got != "" {
			t.Fatalf("BETTER_AUTH_SECRET = %q, want empty", got)
		}
	})
}

func TestIsWeakSecret(t *testing.T) {
	tests := map[string]bool{
		"":                         true,
		"changeme_internal":        true,
		"changeme_":                true,
		"generated-strong-secret":  false,
		"another-strong-secret-32": false,
	}
	for value, want := range tests {
		if got := isWeakSecret(value); got != want {
			t.Fatalf("isWeakSecret(%q) = %v, want %v", value, got, want)
		}
	}
}
