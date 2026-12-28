package sqlite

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
		SELECT `+taskCols+` FROM tasks WHERE user_id = ?
		ORDER BY completed ASC, updated_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("sqlite list tasks: %w", err)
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
	t, err := scanTask(db.sql.QueryRowContext(ctx, `SELECT `+taskCols+` FROM tasks WHERE user_id = ? AND id = ?`, userID, id))
	if err == sql.ErrNoRows {
		return store.Task{}, store.ErrNotFound
	}
	return t, err
}

// GetTaskByClientID returns a task by the client's idempotency key.
func (db *DB) GetTaskByClientID(ctx context.Context, userID, clientID string) (store.Task, error) {
	t, err := scanTask(db.sql.QueryRowContext(ctx, `SELECT `+taskCols+` FROM tasks WHERE user_id = ? AND client_id = ?`, userID, clientID))
	if err == sql.ErrNoRows {
		return store.Task{}, store.ErrNotFound
	}
	return t, err
}

// CreateTask inserts a new task.
func (db *DB) CreateTask(ctx context.Context, task store.Task) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO tasks (`+taskCols+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, task.ID, task.UserID, task.ClientID, task.Title, task.Body, boolToInt(task.Completed), task.Priority, task.DueDate, store.EncodeTags(task.Tags), formatTime(task.CreatedAt), formatTime(task.UpdatedAt))
	if err != nil {
		return fmt.Errorf("sqlite create task: %w", err)
	}
	return nil
}

// UpdateTask replaces mutable fields of an existing task.
func (db *DB) UpdateTask(ctx context.Context, task store.Task) error {
	res, err := db.sql.ExecContext(ctx, `
		UPDATE tasks SET title = ?, body = ?, completed = ?, priority = ?, due_date = ?, tags = ?, updated_at = ?
		WHERE user_id = ? AND id = ?
	`, task.Title, task.Body, boolToInt(task.Completed), task.Priority, task.DueDate, store.EncodeTags(task.Tags), formatTime(task.UpdatedAt), task.UserID, task.ID)
	if err != nil {
		return fmt.Errorf("sqlite update task: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// DeleteTask removes a task owned by userID.
func (db *DB) DeleteTask(ctx context.Context, userID, id string) error {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM tasks WHERE user_id = ? AND id = ?`, userID, id)
	if err != nil {
		return fmt.Errorf("sqlite delete task: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func scanTask(row rowScanner) (store.Task, error) {
	var t store.Task
	var completed int
	var due sql.NullString
	var tags, created, updated string
	if err := row.Scan(&t.ID, &t.UserID, &t.ClientID, &t.Title, &t.Body, &completed, &t.Priority, &due, &tags, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return store.Task{}, err
		}
		return store.Task{}, fmt.Errorf("sqlite scan task: %w", err)
	}
	t.Completed = completed == 1
	t.DueDate = nullString(due)
	t.Tags = store.DecodeTags(tags)
	var err error
	t.CreatedAt, err = parseTime(created)
	if err != nil {
		return store.Task{}, err
	}
	t.UpdatedAt, err = parseTime(updated)
	return t, err
}
