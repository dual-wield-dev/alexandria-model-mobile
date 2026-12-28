package sqlite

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
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(email) DO UPDATE SET
			code_hash = excluded.code_hash,
			expires_at = excluded.expires_at,
			attempts = excluded.attempts,
			locked_until = excluded.locked_until,
			last_sent_at = excluded.last_sent_at
	`, code.Email, code.CodeHash, formatTime(code.ExpiresAt), code.Attempts, formatOptionalTime(code.LockedUntil), formatTime(code.LastSentAt))
	if err != nil {
		return fmt.Errorf("sqlite upsert magic code: %w", err)
	}
	return nil
}

// GetMagicCode returns the current challenge for an email.
func (db *DB) GetMagicCode(ctx context.Context, email string) (store.MagicCode, error) {
	var c store.MagicCode
	var expires, locked, sent string
	err := db.sql.QueryRowContext(ctx, `
		SELECT email, code_hash, expires_at, attempts, locked_until, last_sent_at
		FROM magic_codes WHERE email = ?
	`, email).Scan(&c.Email, &c.CodeHash, &expires, &c.Attempts, &locked, &sent)
	if err == sql.ErrNoRows {
		return store.MagicCode{}, store.ErrNotFound
	}
	if err != nil {
		return store.MagicCode{}, fmt.Errorf("sqlite get magic code: %w", err)
	}
	c.ExpiresAt, err = parseTime(expires)
	if err != nil {
		return store.MagicCode{}, err
	}
	c.LockedUntil, _ = parseTime(locked)
	c.LastSentAt, err = parseTime(sent)
	return c, err
}

// UpdateMagicCode writes attempt/lockout fields for an existing challenge.
func (db *DB) UpdateMagicCode(ctx context.Context, code store.MagicCode) error {
	res, err := db.sql.ExecContext(ctx, `
		UPDATE magic_codes SET code_hash = ?, expires_at = ?, attempts = ?, locked_until = ?, last_sent_at = ?
		WHERE email = ?
	`, code.CodeHash, formatTime(code.ExpiresAt), code.Attempts, formatOptionalTime(code.LockedUntil), formatTime(code.LastSentAt), code.Email)
	if err != nil {
		return fmt.Errorf("sqlite update magic code: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// DeleteMagicCode removes a challenge after successful login.
func (db *DB) DeleteMagicCode(ctx context.Context, email string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM magic_codes WHERE email = ?`, email)
	if err != nil {
		return fmt.Errorf("sqlite delete magic code: %w", err)
	}
	return nil
}

// CreateSession inserts a hashed cookie session.
func (db *DB) CreateSession(ctx context.Context, session store.Session) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at) VALUES (?, ?, ?, ?, ?)
	`, session.ID, session.UserID, session.TokenHash, formatTime(session.ExpiresAt), formatTime(session.CreatedAt))
	if err != nil {
		return fmt.Errorf("sqlite create session: %w", err)
	}
	return nil
}

// GetSessionByTokenHash looks up a session by the SHA-256 of the cookie value.
func (db *DB) GetSessionByTokenHash(ctx context.Context, tokenHash string) (store.Session, error) {
	var s store.Session
	var expires, created string
	err := db.sql.QueryRowContext(ctx, `
		SELECT id, user_id, token_hash, expires_at, created_at FROM sessions WHERE token_hash = ?
	`, tokenHash).Scan(&s.ID, &s.UserID, &s.TokenHash, &expires, &created)
	if err == sql.ErrNoRows {
		return store.Session{}, store.ErrNotFound
	}
	if err != nil {
		return store.Session{}, fmt.Errorf("sqlite get session: %w", err)
	}
	s.ExpiresAt, err = parseTime(expires)
	if err != nil {
		return store.Session{}, err
	}
	s.CreatedAt, err = parseTime(created)
	return s, err
}

// DeleteSession removes one session by id.
func (db *DB) DeleteSession(ctx context.Context, id string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("sqlite delete session: %w", err)
	}
	return nil
}

// DeleteSessionsByUser removes every session for a user (logout-all).
func (db *DB) DeleteSessionsByUser(ctx context.Context, userID string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID)
	if err != nil {
		return fmt.Errorf("sqlite delete user sessions: %w", err)
	}
	return nil
}

func formatOptionalTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return formatTime(t)
}
