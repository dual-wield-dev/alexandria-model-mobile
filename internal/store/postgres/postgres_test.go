package postgres_test

import (
	"database/sql"
	"os"
	"testing"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store/postgres"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store/storetest"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestPostgresStoreContract(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}
	db, err := postgres.Open(dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	for _, table := range []string{"notes", "tasks", "api_keys", "sessions", "magic_codes", "users"} {
		if _, err := sqlDB.Exec("TRUNCATE " + table + " CASCADE"); err != nil {
			t.Fatalf("truncate %s: %v", table, err)
		}
	}

	storetest.Run(t, db)
}
