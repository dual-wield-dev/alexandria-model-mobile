package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	DriverSQLite   = "sqlite"
	DriverPostgres = "postgres"

	defaultPort       = "8780"
	defaultSQLitePath = "./data/amm.db"
	defaultVersion    = "0.1.0"
	defaultPublicURL  = "http://localhost:8780"
)

// Config holds process configuration loaded from the environment.
// Secret values may also be read from files under SECRETS_DIR.
type Config struct {
	Port          string
	DBDriver      string
	SQLitePath    string
	PostgresDSN   string
	SecretsDir    string
	AuthPepper    string
	SessionTTL    time.Duration
	CodeTTL       time.Duration
	PublicURL     string
	CookieSecure  bool
	EmailSender   string
	Version       string
	LogLevel      string
}

// Load reads configuration from environment variables, falling back to
// files in SECRETS_DIR via envOrSecret for sensitive values.
func Load() (Config, error) {
	secretsDir := os.Getenv("SECRETS_DIR")
	cfg := Config{
		Port:        envOr("PORT", defaultPort),
		DBDriver:    strings.ToLower(envOr("DB_DRIVER", DriverSQLite)),
		SQLitePath:  envOr("SQLITE_PATH", defaultSQLitePath),
		PostgresDSN: envOrSecret("POSTGRES_DSN", secretsDir),
		SecretsDir:  secretsDir,
		AuthPepper:  envOrSecret("AUTH_PEPPER", secretsDir),
		PublicURL:   envOr("PUBLIC_URL", defaultPublicURL),
		EmailSender: envOr("EMAIL_SENDER", "log"),
		Version:     envOr("APP_VERSION", defaultVersion),
		LogLevel:    envOr("LOG_LEVEL", "info"),
	}
	if cfg.PostgresDSN == "" {
		cfg.PostgresDSN = envOrSecret("DATABASE_URL", secretsDir)
	}
	ttlHours, err := strconv.Atoi(envOr("SESSION_TTL_HOURS", "720"))
	if err != nil {
		return Config{}, fmt.Errorf("SESSION_TTL_HOURS: %w", err)
	}
	cfg.SessionTTL = time.Duration(ttlHours) * time.Hour
	codeMin, err := strconv.Atoi(envOr("CODE_TTL_MINUTES", "10"))
	if err != nil {
		return Config{}, fmt.Errorf("CODE_TTL_MINUTES: %w", err)
	}
	cfg.CodeTTL = time.Duration(codeMin) * time.Minute

	if cfg.AuthPepper == "" {
		cfg.AuthPepper = "dev-pepper-change-me"
	}

	secure := envOr("COOKIE_SECURE", "")
	switch strings.ToLower(secure) {
	case "1", "true", "yes":
		cfg.CookieSecure = true
	case "0", "false", "no":
		cfg.CookieSecure = false
	default:
		cfg.CookieSecure = strings.HasPrefix(cfg.PublicURL, "https://")
	}

	if cfg.DBDriver != DriverSQLite && cfg.DBDriver != DriverPostgres {
		return Config{}, fmt.Errorf("DB_DRIVER must be sqlite or postgres")
	}
	if cfg.DBDriver == DriverPostgres && cfg.PostgresDSN == "" {
		return Config{}, fmt.Errorf("POSTGRES_DSN or DATABASE_URL is required when DB_DRIVER=postgres")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// envOrSecret returns the environment variable when set; otherwise it reads
// SECRETS_DIR/<KEY> (or SECRETS_DIR/<key>) so docker-compose.yml can stay secret-free.
func envOrSecret(key, secretsDir string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	if secretsDir == "" {
		return ""
	}
	for _, name := range []string{key, strings.ToLower(key)} {
		b, err := os.ReadFile(filepath.Join(secretsDir, name))
		if err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return ""
}
