package sqlite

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
		INSERT INTO api_keys (id, user_id, name, prefix, key_hash, created_at, revoked_at, last_used_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, key.ID, key.UserID, key.Name, key.Prefix, key.KeyHash, formatTime(key.CreatedAt), nil, nil)
	if err != nil {
		return fmt.Errorf("sqlite create api key: %w", err)
	}
	return nil
}

// ListAPIKeys returns keys for a user, newest first, including revoked keys.
func (db *DB) ListAPIKeys(ctx context.Context, userID string) ([]store.APIKey, error) {
	rows, err := db.sql.QueryContext(ctx, `
		SELECT id, user_id, name, prefix, key_hash, created_at, revoked_at, last_used_at
		FROM api_keys WHERE user_id = ? ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("sqlite list api keys: %w", err)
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
		FROM api_keys WHERE key_hash = ?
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
		UPDATE api_keys SET revoked_at = ? WHERE id = ? AND user_id = ? AND revoked_at IS NULL
	`, formatTime(time.Now().UTC()), id, userID)
	if err != nil {
		return fmt.Errorf("sqlite revoke api key: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// TouchAPIKey records last-used time for a successful Bearer authentication.
func (db *DB) TouchAPIKey(ctx context.Context, id string) error {
	_, err := db.sql.ExecContext(ctx, `UPDATE api_keys SET last_used_at = ? WHERE id = ?`, formatTime(time.Now().UTC()), id)
	if err != nil {
		return fmt.Errorf("sqlite touch api key: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAPIKey(row rowScanner) (store.APIKey, error) {
	var k store.APIKey
	var created string
	var revoked, used sql.NullString
	if err := row.Scan(&k.ID, &k.UserID, &k.Name, &k.Prefix, &k.KeyHash, &created, &revoked, &used); err != nil {
		if err == sql.ErrNoRows {
			return store.APIKey{}, err
		}
		return store.APIKey{}, fmt.Errorf("sqlite scan api key: %w", err)
	}
	t, err := parseTime(created)
	if err != nil {
		return store.APIKey{}, err
	}
	k.CreatedAt = t
	if revoked.Valid && revoked.String != "" {
		rt, err := parseTime(revoked.String)
		if err != nil {
			return store.APIKey{}, err
		}
		k.RevokedAt = &rt
	}
	if used.Valid && used.String != "" {
		ut, err := parseTime(used.String)
		if err != nil {
			return store.APIKey{}, err
		}
		k.LastUsedAt = &ut
	}
	return k, nil
}
