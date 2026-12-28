package store

import "errors"

// Sentinel errors returned by every Store implementation.
// Callers in Layers 1 and 2 should compare with errors.Is.
var (
	// ErrNotFound is returned when a lookup matches no row.
	ErrNotFound = errors.New("store: not found")
	// ErrConflict is returned when a unique constraint would be violated
	// and the caller did not request idempotent reuse.
	ErrConflict = errors.New("store: conflict")
)
