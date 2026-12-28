package storetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

func testMagicAndSessions(t *testing.T, s store.Store) {
	t.Helper()
	ctx := context.Background()
	u := mustUser(t, s, "magic@example.com")
	now := time.Now().UTC().Truncate(time.Millisecond)

	code := store.MagicCode{
		Email:      u.Email,
		CodeHash:   "hash-1",
		ExpiresAt:  now.Add(10 * time.Minute),
		Attempts:   0,
		LastSentAt: now,
	}
	if err := s.UpsertMagicCode(ctx, code); err != nil {
		t.Fatalf("upsert magic: %v", err)
	}
	got, err := s.GetMagicCode(ctx, u.Email)
	if err != nil {
		t.Fatalf("get magic: %v", err)
	}
	if got.CodeHash != "hash-1" {
		t.Fatalf("code hash = %s", got.CodeHash)
	}
	got.Attempts = 2
	if err := s.UpdateMagicCode(ctx, got); err != nil {
		t.Fatalf("update magic: %v", err)
	}
	if err := s.DeleteMagicCode(ctx, u.Email); err != nil {
		t.Fatalf("delete magic: %v", err)
	}
	_, err = s.GetMagicCode(ctx, u.Email)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("deleted magic err = %v", err)
	}

	sess := store.Session{
		ID:        "sess-1-" + u.ID,
		UserID:    u.ID,
		TokenHash: "token-hash-" + u.ID,
		ExpiresAt: now.Add(24 * time.Hour),
		CreatedAt: now,
	}
	if err := s.CreateSession(ctx, sess); err != nil {
		t.Fatalf("create session: %v", err)
	}
	loaded, err := s.GetSessionByTokenHash(ctx, sess.TokenHash)
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	if loaded.UserID != u.ID {
		t.Fatalf("session user = %s", loaded.UserID)
	}
	if err := s.DeleteSession(ctx, sess.ID); err != nil {
		t.Fatalf("delete session: %v", err)
	}
}

func testAPIKeys(t *testing.T, s store.Store) {
	t.Helper()
	ctx := context.Background()
	u := mustUser(t, s, "keys@example.com")
	now := time.Now().UTC().Truncate(time.Millisecond)
	key := store.APIKey{
		ID:        "key-1-" + u.ID,
		UserID:    u.ID,
		Name:      "ci",
		Prefix:    "amm_abcd",
		KeyHash:   "key-hash-" + u.ID,
		CreatedAt: now,
	}
	if err := s.CreateAPIKey(ctx, key); err != nil {
		t.Fatalf("create key: %v", err)
	}
	list, err := s.ListAPIKeys(ctx, u.ID)
	if err != nil {
		t.Fatalf("list keys: %v", err)
	}
	if len(list) != 1 || list[0].Name != "ci" {
		t.Fatalf("list = %+v", list)
	}
	got, err := s.GetAPIKeyByHash(ctx, key.KeyHash)
	if err != nil {
		t.Fatalf("get key: %v", err)
	}
	if got.ID != key.ID {
		t.Fatalf("key id = %s", got.ID)
	}
	if err := s.TouchAPIKey(ctx, key.ID); err != nil {
		t.Fatalf("touch: %v", err)
	}
	if err := s.RevokeAPIKey(ctx, u.ID, key.ID); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	got, err = s.GetAPIKeyByHash(ctx, key.KeyHash)
	if err != nil {
		t.Fatalf("get revoked: %v", err)
	}
	if got.RevokedAt == nil {
		t.Fatal("expected revoked_at")
	}
}
