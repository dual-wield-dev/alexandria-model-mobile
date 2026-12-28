package store

import "context"

// UserStore persists accounts.
type UserStore interface {
	CreateUser(ctx context.Context, user User) error
	GetUserByID(ctx context.Context, id string) (User, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
}

// MagicCodeStore persists hashed email login challenges.
type MagicCodeStore interface {
	UpsertMagicCode(ctx context.Context, code MagicCode) error
	GetMagicCode(ctx context.Context, email string) (MagicCode, error)
	UpdateMagicCode(ctx context.Context, code MagicCode) error
	DeleteMagicCode(ctx context.Context, email string) error
}

// SessionStore persists hashed cookie sessions.
type SessionStore interface {
	CreateSession(ctx context.Context, session Session) error
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (Session, error)
	DeleteSession(ctx context.Context, id string) error
	DeleteSessionsByUser(ctx context.Context, userID string) error
}

// APIKeyStore persists hashed Bearer keys.
type APIKeyStore interface {
	CreateAPIKey(ctx context.Context, key APIKey) error
	ListAPIKeys(ctx context.Context, userID string) ([]APIKey, error)
	GetAPIKeyByHash(ctx context.Context, keyHash string) (APIKey, error)
	RevokeAPIKey(ctx context.Context, userID, id string) error
	TouchAPIKey(ctx context.Context, id string) error
}

// TaskStore persists tasks scoped to a user.
type TaskStore interface {
	ListTasks(ctx context.Context, userID string) ([]Task, error)
	GetTask(ctx context.Context, userID, id string) (Task, error)
	GetTaskByClientID(ctx context.Context, userID, clientID string) (Task, error)
	CreateTask(ctx context.Context, task Task) error
	UpdateTask(ctx context.Context, task Task) error
	DeleteTask(ctx context.Context, userID, id string) error
}

// NoteStore persists notes scoped to a user.
type NoteStore interface {
	ListNotes(ctx context.Context, userID string) ([]Note, error)
	GetNote(ctx context.Context, userID, id string) (Note, error)
	GetNoteByClientID(ctx context.Context, userID, clientID string) (Note, error)
	CreateNote(ctx context.Context, note Note) error
	UpdateNote(ctx context.Context, note Note) error
	DeleteNote(ctx context.Context, userID, id string) error
}

// Store is the DB-agnostic persistence contract used by Layers 1 and 2.
// SQLite and Postgres adapters must implement this exact interface.
type Store interface {
	UserStore
	MagicCodeStore
	SessionStore
	APIKeyStore
	TaskStore
	NoteStore

	// Ping verifies the backend is reachable.
	Ping(ctx context.Context) error
	// Close releases backend resources.
	Close() error
}
