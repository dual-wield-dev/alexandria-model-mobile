package sqlite_test

import (
	"path/filepath"
	"testing"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store/sqlite"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store/storetest"
)

func TestSQLiteStoreContract(t *testing.T) {
	path := filepath.Join(t.TempDir(), "amm.db")
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	storetest.Run(t, db)
}

func TestSQLiteMigrationsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "amm.db")
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	_ = db.Close()
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	_ = db.Close()
}
