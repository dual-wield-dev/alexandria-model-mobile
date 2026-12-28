package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

// UpsertMagicCode inserts or replaces the login challenge for an email.
func (db *DB) UpsertMagicCode(ctx context.Context, code store.MagicCode) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO magic_codes (email, code_hash, expires_at, attempts, locked_until, last_sent_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (email) DO UPDATE SET
			code_hash = EXCLUDED.code_hash,
			expires_at = EXCLUDED.expires_at,
			attempts = EXCLUDED.attempts,
			locked_until = EXCLUDED.locked_until,
			last_sent_at = EXCLUDED.last_sent_at
	`, code.Email, code.CodeHash, code.ExpiresAt.UTC(), code.Attempts, optionalTime(code.LockedUntil), code.LastSentAt.UTC())
	if err != nil {
		return fmt.Errorf("postgres upsert magic code: %w", err)
	}
	return nil
}

// GetMagicCode returns the current challenge for an email.
func (db *DB) GetMagicCode(ctx context.Context, email string) (store.MagicCode, error) {
	var c store.MagicCode
	var locked sql.NullTime
	err := db.sql.QueryRowContext(ctx, `
		SELECT email, code_hash, expires_at, attempts, locked_until, last_sent_at
		FROM magic_codes WHERE email = $1
	`, email).Scan(&c.Email, &c.CodeHash, &c.ExpiresAt, &c.Attempts, &locked, &c.LastSentAt)
	if err == sql.ErrNoRows {
		return store.MagicCode{}, store.ErrNotFound
	}
	if err != nil {
		return store.MagicCode{}, fmt.Errorf("postgres get magic code: %w", err)
	}
	c.ExpiresAt = c.ExpiresAt.UTC()
	c.LastSentAt = c.LastSentAt.UTC()
	if locked.Valid {
		c.LockedUntil = locked.Time.UTC()
	}
	return c, nil
}

// UpdateMagicCode writes attempt/lockout fields for an existing challenge.
func (db *DB) UpdateMagicCode(ctx context.Context, code store.MagicCode) error {
	res, err := db.sql.ExecContext(ctx, `
		UPDATE magic_codes SET code_hash = $1, expires_at = $2, attempts = $3, locked_until = $4, last_sent_at = $5
		WHERE email = $6
	`, code.CodeHash, code.ExpiresAt.UTC(), code.Attempts, optionalTime(code.LockedUntil), code.LastSentAt.UTC(), code.Email)
	if err != nil {
		return fmt.Errorf("postgres update magic code: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// DeleteMagicCode removes a challenge after successful login.
func (db *DB) DeleteMagicCode(ctx context.Context, email string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM magic_codes WHERE email = $1`, email)
	if err != nil {
		return fmt.Errorf("postgres delete magic code: %w", err)
	}
	return nil
}

// CreateSession inserts a hashed cookie session.
func (db *DB) CreateSession(ctx context.Context, session store.Session) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at) VALUES ($1, $2, $3, $4, $5)
	`, session.ID, session.UserID, session.TokenHash, session.ExpiresAt.UTC(), session.CreatedAt.UTC())
	if err != nil {
		return fmt.Errorf("postgres create session: %w", err)
	}
	return nil
}

// GetSessionByTokenHash looks up a session by the SHA-256 of the cookie value.
func (db *DB) GetSessionByTokenHash(ctx context.Context, tokenHash string) (store.Session, error) {
	var s store.Session
	err := db.sql.QueryRowContext(ctx, `
		SELECT id, user_id, token_hash, expires_at, created_at FROM sessions WHERE token_hash = $1
	`, tokenHash).Scan(&s.ID, &s.UserID, &s.TokenHash, &s.ExpiresAt, &s.CreatedAt)
	if err == sql.ErrNoRows {
		return store.Session{}, store.ErrNotFound
	}
	if err != nil {
		return store.Session{}, fmt.Errorf("postgres get session: %w", err)
	}
	s.ExpiresAt = s.ExpiresAt.UTC()
	s.CreatedAt = s.CreatedAt.UTC()
	return s, nil
}

// DeleteSession removes one session by id.
func (db *DB) DeleteSession(ctx context.Context, id string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("postgres delete session: %w", err)
	}
	return nil
}

// DeleteSessionsByUser removes every session for a user (logout-all).
func (db *DB) DeleteSessionsByUser(ctx context.Context, userID string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	if err != nil {
		return fmt.Errorf("postgres delete user sessions: %w", err)
	}
	return nil
}

func optionalTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UTC()
}
