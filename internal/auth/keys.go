package auth

import (
	"context"
	"strings"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/ids"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

// CreatedKey is returned once at creation time. Secret is never stored.
type CreatedKey struct {
	Key    store.APIKey `json:"key"`
	Secret string       `json:"secret"`
}

// CreateAPIKey issues a new Bearer secret for the owning user.
func (s *Service) CreateAPIKey(ctx context.Context, userID, name string) (CreatedKey, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 80 {
		return CreatedKey{}, ErrInvalidKeyName
	}
	secret := apiKeyPrefix + ids.Token(24)
	prefix := secret
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	rec := store.APIKey{
		ID:        ids.New(),
		UserID:    userID,
		Name:      name,
		Prefix:    prefix,
		KeyHash:   HashSecret(s.Pepper, secret),
		CreatedAt: s.now(),
	}
	if err := s.Store.CreateAPIKey(ctx, rec); err != nil {
		s.Log.Error().Err(err).Str("user_id", userID).Msg("create api key")
		return CreatedKey{}, err
	}
	return CreatedKey{Key: rec, Secret: secret}, nil
}

// ListAPIKeys returns the caller's keys (hashes omitted by JSON tags).
func (s *Service) ListAPIKeys(ctx context.Context, userID string) ([]store.APIKey, error) {
	keys, err := s.Store.ListAPIKeys(ctx, userID)
	if err != nil {
		s.Log.Error().Err(err).Str("user_id", userID).Msg("list api keys")
		return nil, err
	}
	return keys, nil
}

// RevokeAPIKey disables a key owned by the user.
func (s *Service) RevokeAPIKey(ctx context.Context, userID, id string) error {
	if err := s.Store.RevokeAPIKey(ctx, userID, id); err != nil {
		s.Log.Warn().Err(err).Str("key_id", id).Msg("revoke api key")
		return err
	}
	return nil
}
