package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

// CreateUser inserts a new user row.
func (db *DB) CreateUser(ctx context.Context, user store.User) error {
	_, err := db.sql.ExecContext(ctx,
		`INSERT INTO users (id, email, role, created_at) VALUES ($1, $2, $3, $4)`,
		user.ID, user.Email, user.Role, user.CreatedAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("postgres create user: %w", err)
	}
	return nil
}

// GetUserByID returns a user by primary key.
func (db *DB) GetUserByID(ctx context.Context, id string) (store.User, error) {
	return db.scanUser(db.sql.QueryRowContext(ctx,
		`SELECT id, email, role, created_at FROM users WHERE id = $1`, id))
}

// GetUserByEmail returns a user by unique email.
func (db *DB) GetUserByEmail(ctx context.Context, email string) (store.User, error) {
	return db.scanUser(db.sql.QueryRowContext(ctx,
		`SELECT id, email, role, created_at FROM users WHERE email = $1`, email))
}

func (db *DB) scanUser(row *sql.Row) (store.User, error) {
	var u store.User
	if err := row.Scan(&u.ID, &u.Email, &u.Role, &u.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return store.User{}, store.ErrNotFound
		}
		return store.User{}, fmt.Errorf("postgres scan user: %w", err)
	}
	u.CreatedAt = u.CreatedAt.UTC()
	return u, nil
}
