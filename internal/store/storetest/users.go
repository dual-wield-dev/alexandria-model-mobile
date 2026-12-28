package storetest

import (
	"context"
	"errors"
	"testing"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

func testUsers(t *testing.T, s store.Store) {
	t.Helper()
	ctx := context.Background()
	u := mustUser(t, s, "alice@example.com")

	got, err := s.GetUserByID(ctx, u.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if got.Email != u.Email || got.Role != store.RoleUser {
		t.Fatalf("unexpected user: %+v", got)
	}

	got, err = s.GetUserByEmail(ctx, u.Email)
	if err != nil {
		t.Fatalf("get by email: %v", err)
	}
	if got.ID != u.ID {
		t.Fatalf("email lookup id = %s", got.ID)
	}

	_, err = s.GetUserByEmail(ctx, "missing@example.com")
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("missing user err = %v", err)
	}
}
