package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnvOrSecretPrefersEnvThenFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "AUTH_PEPPER"), []byte("from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SECRETS_DIR", dir)
	t.Setenv("AUTH_PEPPER", "")
	t.Setenv("DB_DRIVER", "sqlite")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AuthPepper != "from-file" {
		t.Fatalf("pepper = %q", cfg.AuthPepper)
	}

	t.Setenv("AUTH_PEPPER", "from-env")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AuthPepper != "from-env" {
		t.Fatalf("pepper = %q", cfg.AuthPepper)
	}
}

func TestPostgresRequiresDSN(t *testing.T) {
	t.Setenv("DB_DRIVER", "postgres")
	t.Setenv("POSTGRES_DSN", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SECRETS_DIR", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error")
	}
}
