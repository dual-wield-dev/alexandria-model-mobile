package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

// AuthenticateCookie resolves an HTTP-only session cookie into a Principal.
func (s *Service) AuthenticateCookie(ctx context.Context, token string) (Principal, error) {
	if token == "" {
		return Principal{}, ErrUnauthorized
	}
	sess, err := s.Store.GetSessionByTokenHash(ctx, HashSecret(s.Pepper, token))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Principal{}, ErrUnauthorized
		}
		s.Log.Error().Err(err).Msg("lookup session")
		return Principal{}, err
	}
	if s.now().After(sess.ExpiresAt) {
		_ = s.Store.DeleteSession(ctx, sess.ID)
		return Principal{}, ErrUnauthorized
	}
	user, err := s.Store.GetUserByID(ctx, sess.UserID)
	if err != nil {
		s.Log.Error().Err(err).Str("user_id", sess.UserID).Msg("lookup session user")
		return Principal{}, ErrUnauthorized
	}
	return Principal{User: user, Role: user.Role, SessionID: sess.ID}, nil
}

// AuthenticateBearer resolves a SHA-256 hashed API key. Successful Bearer
// authentication always reports role=agent, even when the owning account is a human user.
func (s *Service) AuthenticateBearer(ctx context.Context, header string) (Principal, error) {
	raw := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if raw == "" || raw == header {
		return Principal{}, ErrUnauthorized
	}
	key, err := s.Store.GetAPIKeyByHash(ctx, HashSecret(s.Pepper, raw))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Principal{}, ErrUnauthorized
		}
		s.Log.Error().Err(err).Msg("lookup api key")
		return Principal{}, err
	}
	if key.RevokedAt != nil {
		return Principal{}, ErrUnauthorized
	}
	user, err := s.Store.GetUserByID(ctx, key.UserID)
	if err != nil {
		s.Log.Error().Err(err).Str("user_id", key.UserID).Msg("lookup api key user")
		return Principal{}, ErrUnauthorized
	}
	if err := s.Store.TouchAPIKey(ctx, key.ID); err != nil {
		s.Log.Warn().Err(err).Str("key_id", key.ID).Msg("touch api key")
	}
	return Principal{User: user, Role: store.RoleAgent, APIKeyID: key.ID}, nil
}
