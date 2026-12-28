package storetest

import (
	"context"
	"testing"
	"time"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

// Run executes the shared Store contract against any backend.
// SQLite tests call this by default; Postgres tests call it when TEST_POSTGRES_DSN is set.
func Run(t *testing.T, s store.Store) {
	t.Helper()
	ctx := context.Background()
	if err := s.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
	testUsers(t, s)
	testMagicAndSessions(t, s)
	testAPIKeys(t, s)
	testTasks(t, s)
	testNotes(t, s)
}

func mustUser(t *testing.T, s store.Store, email string) store.User {
	t.Helper()
	u := store.User{
		ID:        "user-" + email,
		Email:     email,
		Role:      store.RoleUser,
		CreatedAt: time.Now().UTC().Truncate(time.Millisecond),
	}
	if err := s.CreateUser(context.Background(), u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	return u
}
