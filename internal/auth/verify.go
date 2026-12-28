package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/ids"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

// VerifyCode checks a login code, creating the user on first success, and
// returns a new session plus the plaintext cookie token.
func (s *Service) VerifyCode(ctx context.Context, rawEmail, code string) (store.User, store.Session, string, error) {
	emailAddr, err := NormalizeEmail(rawEmail)
	if err != nil {
		return store.User{}, store.Session{}, "", err
	}
	now := s.now()
	rec, err := s.Store.GetMagicCode(ctx, emailAddr)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return store.User{}, store.Session{}, "", ErrInvalidCode
		}
		s.Log.Error().Err(err).Str("email", emailAddr).Msg("load magic code for verify")
		return store.User{}, store.Session{}, "", err
	}
	if !rec.LockedUntil.IsZero() && now.Before(rec.LockedUntil) {
		return store.User{}, store.Session{}, "", ErrLocked
	}
	if now.After(rec.ExpiresAt) {
		return store.User{}, store.Session{}, "", ErrInvalidCode
	}
	if !EqualHash(rec.CodeHash, HashSecret(s.Pepper, code)) {
		rec.Attempts++
		if rec.Attempts >= maxAttempts {
			rec.LockedUntil = now.Add(lockoutDuration)
			s.Log.Warn().Str("email", emailAddr).Int("attempts", rec.Attempts).Msg("magic code lockout")
		}
		if err := s.Store.UpdateMagicCode(ctx, rec); err != nil {
			s.Log.Error().Err(err).Msg("update magic code attempts")
		}
		if rec.Attempts >= maxAttempts {
			return store.User{}, store.Session{}, "", ErrLocked
		}
		return store.User{}, store.Session{}, "", ErrInvalidCode
	}

	user, err := s.Store.GetUserByEmail(ctx, emailAddr)
	if errors.Is(err, store.ErrNotFound) {
		user = store.User{
			ID:        ids.New(),
			Email:     emailAddr,
			Role:      store.RoleUser,
			CreatedAt: now,
		}
		if err := s.Store.CreateUser(ctx, user); err != nil {
			s.Log.Error().Err(err).Str("email", emailAddr).Msg("create user")
			return store.User{}, store.Session{}, "", err
		}
	} else if err != nil {
		s.Log.Error().Err(err).Str("email", emailAddr).Msg("lookup user")
		return store.User{}, store.Session{}, "", err
	}

	token := ids.Token(32)
	sess := store.Session{
		ID:        ids.New(),
		UserID:    user.ID,
		TokenHash: HashSecret(s.Pepper, token),
		ExpiresAt: now.Add(s.SessionTTL),
		CreatedAt: now,
	}
	if err := s.Store.CreateSession(ctx, sess); err != nil {
		s.Log.Error().Err(err).Msg("create session")
		return store.User{}, store.Session{}, "", err
	}
	if err := s.Store.DeleteMagicCode(ctx, emailAddr); err != nil {
		s.Log.Warn().Err(err).Msg("delete used magic code")
	}
	return user, sess, token, nil
}

// Logout deletes the session identified by id.
func (s *Service) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	if err := s.Store.DeleteSession(ctx, sessionID); err != nil {
		s.Log.Error().Err(err).Str("session_id", sessionID).Msg("logout")
		return fmt.Errorf("logout: %w", err)
	}
	return nil
}
