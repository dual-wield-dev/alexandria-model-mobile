package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

// CreateAPIKey inserts a hashed API key.
func (db *DB) CreateAPIKey(ctx context.Context, key store.APIKey) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO api_keys (id, user_id, name, prefix, key_hash, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, key.ID, key.UserID, key.Name, key.Prefix, key.KeyHash, key.CreatedAt.UTC())
	if err != nil {
		return fmt.Errorf("postgres create api key: %w", err)
	}
	return nil
}

// ListAPIKeys returns keys for a user, newest first, including revoked keys.
func (db *DB) ListAPIKeys(ctx context.Context, userID string) ([]store.APIKey, error) {
	rows, err := db.sql.QueryContext(ctx, `
		SELECT id, user_id, name, prefix, key_hash, created_at, revoked_at, last_used_at
		FROM api_keys WHERE user_id = $1 ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("postgres list api keys: %w", err)
	}
	defer rows.Close()
	var out []store.APIKey
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	if out == nil {
		out = []store.APIKey{}
	}
	return out, rows.Err()
}

// GetAPIKeyByHash looks up a key by SHA-256 of the Bearer secret.
func (db *DB) GetAPIKeyByHash(ctx context.Context, keyHash string) (store.APIKey, error) {
	row := db.sql.QueryRowContext(ctx, `
		SELECT id, user_id, name, prefix, key_hash, created_at, revoked_at, last_used_at
		FROM api_keys WHERE key_hash = $1
	`, keyHash)
	k, err := scanAPIKey(row)
	if err == sql.ErrNoRows {
		return store.APIKey{}, store.ErrNotFound
	}
	return k, err
}

// RevokeAPIKey marks a key revoked if it belongs to the user and is still active.
func (db *DB) RevokeAPIKey(ctx context.Context, userID, id string) error {
	res, err := db.sql.ExecContext(ctx, `
		UPDATE api_keys SET revoked_at = $1 WHERE id = $2 AND user_id = $3 AND revoked_at IS NULL
	`, time.Now().UTC(), id, userID)
	if err != nil {
		return fmt.Errorf("postgres revoke api key: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// TouchAPIKey records last-used time for a successful Bearer authentication.
func (db *DB) TouchAPIKey(ctx context.Context, id string) error {
	_, err := db.sql.ExecContext(ctx, `UPDATE api_keys SET last_used_at = $1 WHERE id = $2`, time.Now().UTC(), id)
	if err != nil {
		return fmt.Errorf("postgres touch api key: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAPIKey(row rowScanner) (store.APIKey, error) {
	var k store.APIKey
	var revoked, used sql.NullTime
	if err := row.Scan(&k.ID, &k.UserID, &k.Name, &k.Prefix, &k.KeyHash, &k.CreatedAt, &revoked, &used); err != nil {
		if err == sql.ErrNoRows {
			return store.APIKey{}, err
		}
		return store.APIKey{}, fmt.Errorf("postgres scan api key: %w", err)
	}
	k.CreatedAt = k.CreatedAt.UTC()
	if revoked.Valid {
		t := revoked.Time.UTC()
		k.RevokedAt = &t
	}
	if used.Valid {
		t := used.Time.UTC()
		k.LastUsedAt = &t
	}
	return k, nil
}
