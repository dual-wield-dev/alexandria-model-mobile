package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

// CreateUser inserts a new user row.
func (db *DB) CreateUser(ctx context.Context, user store.User) error {
	_, err := db.sql.ExecContext(ctx,
		`INSERT INTO users (id, email, role, created_at) VALUES (?, ?, ?, ?)`,
		user.ID, user.Email, user.Role, formatTime(user.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("sqlite create user: %w", err)
	}
	return nil
}

// GetUserByID returns a user by primary key.
func (db *DB) GetUserByID(ctx context.Context, id string) (store.User, error) {
	return db.scanUser(db.sql.QueryRowContext(ctx,
		`SELECT id, email, role, created_at FROM users WHERE id = ?`, id))
}

// GetUserByEmail returns a user by unique email.
func (db *DB) GetUserByEmail(ctx context.Context, email string) (store.User, error) {
	return db.scanUser(db.sql.QueryRowContext(ctx,
		`SELECT id, email, role, created_at FROM users WHERE email = ?`, email))
}

func (db *DB) scanUser(row *sql.Row) (store.User, error) {
	var u store.User
	var created string
	if err := row.Scan(&u.ID, &u.Email, &u.Role, &created); err != nil {
		if err == sql.ErrNoRows {
			return store.User{}, store.ErrNotFound
		}
		return store.User{}, fmt.Errorf("sqlite scan user: %w", err)
	}
	t, err := parseTime(created)
	if err != nil {
		return store.User{}, fmt.Errorf("sqlite user time: %w", err)
	}
	u.CreatedAt = t
	return u, nil
}
