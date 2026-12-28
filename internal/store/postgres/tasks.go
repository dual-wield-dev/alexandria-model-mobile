package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

const taskCols = `id, user_id, client_id, title, body, completed, priority, due_date, tags, created_at, updated_at`

// ListTasks returns a user's tasks ordered by incomplete first, then updated_at desc.
func (db *DB) ListTasks(ctx context.Context, userID string) ([]store.Task, error) {
	rows, err := db.sql.QueryContext(ctx, `
		SELECT `+taskCols+` FROM tasks WHERE user_id = $1
		ORDER BY completed ASC, updated_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("postgres list tasks: %w", err)
	}
	defer rows.Close()
	var out []store.Task
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if out == nil {
		out = []store.Task{}
	}
	return out, rows.Err()
}

// GetTask returns one task owned by userID.
func (db *DB) GetTask(ctx context.Context, userID, id string) (store.Task, error) {
	t, err := scanTask(db.sql.QueryRowContext(ctx, `SELECT `+taskCols+` FROM tasks WHERE user_id = $1 AND id = $2`, userID, id))
	if err == sql.ErrNoRows {
		return store.Task{}, store.ErrNotFound
	}
	return t, err
}

// GetTaskByClientID returns a task by the client's idempotency key.
func (db *DB) GetTaskByClientID(ctx context.Context, userID, clientID string) (store.Task, error) {
	t, err := scanTask(db.sql.QueryRowContext(ctx, `SELECT `+taskCols+` FROM tasks WHERE user_id = $1 AND client_id = $2`, userID, clientID))
	if err == sql.ErrNoRows {
		return store.Task{}, store.ErrNotFound
	}
	return t, err
}

// CreateTask inserts a new task.
func (db *DB) CreateTask(ctx context.Context, task store.Task) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO tasks (`+taskCols+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::jsonb, $10, $11)
	`, task.ID, task.UserID, task.ClientID, task.Title, task.Body, task.Completed, task.Priority, task.DueDate, store.EncodeTags(task.Tags), task.CreatedAt.UTC(), task.UpdatedAt.UTC())
	if err != nil {
		return fmt.Errorf("postgres create task: %w", err)
	}
	return nil
}

// UpdateTask replaces mutable fields of an existing task.
func (db *DB) UpdateTask(ctx context.Context, task store.Task) error {
	res, err := db.sql.ExecContext(ctx, `
		UPDATE tasks SET title = $1, body = $2, completed = $3, priority = $4, due_date = $5, tags = $6::jsonb, updated_at = $7
		WHERE user_id = $8 AND id = $9
	`, task.Title, task.Body, task.Completed, task.Priority, task.DueDate, store.EncodeTags(task.Tags), task.UpdatedAt.UTC(), task.UserID, task.ID)
	if err != nil {
		return fmt.Errorf("postgres update task: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// DeleteTask removes a task owned by userID.
func (db *DB) DeleteTask(ctx context.Context, userID, id string) error {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM tasks WHERE user_id = $1 AND id = $2`, userID, id)
	if err != nil {
		return fmt.Errorf("postgres delete task: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func scanTask(row rowScanner) (store.Task, error) {
	var t store.Task
	var due sql.NullString
	var tags []byte
	if err := row.Scan(&t.ID, &t.UserID, &t.ClientID, &t.Title, &t.Body, &t.Completed, &t.Priority, &due, &tags, &t.CreatedAt, &t.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return store.Task{}, err
		}
		return store.Task{}, fmt.Errorf("postgres scan task: %w", err)
	}
	if due.Valid && due.String != "" {
		s := due.String
		t.DueDate = &s
	}
	t.Tags = store.DecodeTags(string(tags))
	t.CreatedAt = t.CreatedAt.UTC()
	t.UpdatedAt = t.UpdatedAt.UTC()
	return t, nil
}
