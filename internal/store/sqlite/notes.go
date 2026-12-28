package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

const noteCols = `id, user_id, client_id, title, content, pinned, tags, created_at, updated_at`

// ListNotes returns a user's notes with pinned items first.
func (db *DB) ListNotes(ctx context.Context, userID string) ([]store.Note, error) {
	rows, err := db.sql.QueryContext(ctx, `
		SELECT `+noteCols+` FROM notes WHERE user_id = ?
		ORDER BY pinned DESC, updated_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("sqlite list notes: %w", err)
	}
	defer rows.Close()
	var out []store.Note
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	if out == nil {
		out = []store.Note{}
	}
	return out, rows.Err()
}

// GetNote returns one note owned by userID.
func (db *DB) GetNote(ctx context.Context, userID, id string) (store.Note, error) {
	n, err := scanNote(db.sql.QueryRowContext(ctx, `SELECT `+noteCols+` FROM notes WHERE user_id = ? AND id = ?`, userID, id))
	if err == sql.ErrNoRows {
		return store.Note{}, store.ErrNotFound
	}
	return n, err
}

// GetNoteByClientID returns a note by the client's idempotency key.
func (db *DB) GetNoteByClientID(ctx context.Context, userID, clientID string) (store.Note, error) {
	n, err := scanNote(db.sql.QueryRowContext(ctx, `SELECT `+noteCols+` FROM notes WHERE user_id = ? AND client_id = ?`, userID, clientID))
	if err == sql.ErrNoRows {
		return store.Note{}, store.ErrNotFound
	}
	return n, err
}

// CreateNote inserts a new note.
func (db *DB) CreateNote(ctx context.Context, note store.Note) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO notes (`+noteCols+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, note.ID, note.UserID, note.ClientID, note.Title, note.Content, boolToInt(note.Pinned), store.EncodeTags(note.Tags), formatTime(note.CreatedAt), formatTime(note.UpdatedAt))
	if err != nil {
		return fmt.Errorf("sqlite create note: %w", err)
	}
	return nil
}

// UpdateNote replaces mutable fields of an existing note.
func (db *DB) UpdateNote(ctx context.Context, note store.Note) error {
	res, err := db.sql.ExecContext(ctx, `
		UPDATE notes SET title = ?, content = ?, pinned = ?, tags = ?, updated_at = ?
		WHERE user_id = ? AND id = ?
	`, note.Title, note.Content, boolToInt(note.Pinned), store.EncodeTags(note.Tags), formatTime(note.UpdatedAt), note.UserID, note.ID)
	if err != nil {
		return fmt.Errorf("sqlite update note: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// DeleteNote removes a note owned by userID.
func (db *DB) DeleteNote(ctx context.Context, userID, id string) error {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM notes WHERE user_id = ? AND id = ?`, userID, id)
	if err != nil {
		return fmt.Errorf("sqlite delete note: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func scanNote(row rowScanner) (store.Note, error) {
	var n store.Note
	var pinned int
	var tags, created, updated string
	if err := row.Scan(&n.ID, &n.UserID, &n.ClientID, &n.Title, &n.Content, &pinned, &tags, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return store.Note{}, err
		}
		return store.Note{}, fmt.Errorf("sqlite scan note: %w", err)
	}
	n.Pinned = pinned == 1
	n.Tags = store.DecodeTags(tags)
	var err error
	n.CreatedAt, err = parseTime(created)
	if err != nil {
		return store.Note{}, err
	}
	n.UpdatedAt, err = parseTime(updated)
	return n, err
}
