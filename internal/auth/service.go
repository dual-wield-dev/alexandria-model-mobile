package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/email"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/ids"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
	"github.com/rs/zerolog"
)

const (
	codeWidth       = 6
	maxAttempts     = 5
	resendCooldown  = 30 * time.Second
	lockoutDuration = 15 * time.Minute
	apiKeyPrefix    = "amm_"
	sessionCookie   = "amm_session"
)

// CookieName is the HTTP-only session cookie name.
const CookieName = sessionCookie

// Principal is the authenticated caller attached to a request.
type Principal struct {
	User      store.User
	Role      string
	SessionID string
	APIKeyID  string
}

// Service implements magic-code login, sessions, and API keys.
type Service struct {
	Store      store.Store
	Mail       email.Sender
	Pepper     string
	SessionTTL time.Duration
	CodeTTL    time.Duration
	Log        zerolog.Logger
	Now        func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// NormalizeEmail lowercases and validates an email address.
func NormalizeEmail(raw string) (string, error) {
	emailAddr := strings.ToLower(strings.TrimSpace(raw))
	if _, err := mail.ParseAddress(emailAddr); err != nil || !strings.Contains(emailAddr, "@") {
		return "", ErrInvalidEmail
	}
	return emailAddr, nil
}

// RequestCode issues a login code unless cooldown or lockout applies.
func (s *Service) RequestCode(ctx context.Context, rawEmail string) error {
	emailAddr, err := NormalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	now := s.now()
	existing, err := s.Store.GetMagicCode(ctx, emailAddr)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.Log.Error().Err(err).Str("email", emailAddr).Msg("load magic code")
		return err
	}
	if err == nil {
		if !existing.LockedUntil.IsZero() && now.Before(existing.LockedUntil) {
			return ErrLocked
		}
		if now.Sub(existing.LastSentAt) < resendCooldown {
			return ErrCooldown
		}
	}
	plain := ids.DigitCode(codeWidth)
	rec := store.MagicCode{
		Email:      emailAddr,
		CodeHash:   HashSecret(s.Pepper, plain),
		ExpiresAt:  now.Add(s.CodeTTL),
		Attempts:   0,
		LastSentAt: now,
	}
	if err := s.Store.UpsertMagicCode(ctx, rec); err != nil {
		s.Log.Error().Err(err).Str("email", emailAddr).Msg("store magic code")
		return err
	}
	if err := s.Mail.SendLoginCode(ctx, emailAddr, plain); err != nil {
		s.Log.Error().Err(err).Str("email", emailAddr).Msg("send login code")
		return fmt.Errorf("send login code: %w", err)
	}
	return nil
}
