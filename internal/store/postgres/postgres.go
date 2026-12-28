package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// DB is the Postgres implementation of store.Store.
type DB struct {
	sql *sql.DB
}

// Open connects to Postgres using dsn, applies idempotent migrations, and
// verifies connectivity.
func Open(dsn string) (*DB, error) {
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres open: %w", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	db := &DB{sql: sqlDB}
	if err := db.Ping(context.Background()); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("postgres ping: %w", err)
	}
	if err := db.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return db, nil
}

// Ping verifies the database is reachable.
func (db *DB) Ping(ctx context.Context) error {
	return db.sql.PingContext(ctx)
}

// Close closes the underlying database handle.
func (db *DB) Close() error {
	return db.sql.Close()
}

var _ store.Store = (*DB)(nil)
