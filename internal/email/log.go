package email

import (
	"context"

	"github.com/rs/zerolog"
)

// LogSender writes login codes to the process log. It is the default adapter
// for local development and automated tests.
type LogSender struct {
	Log zerolog.Logger
	// LastCode is recorded for tests; production code should ignore it.
	LastTo   string
	LastCode string
}

// SendLoginCode logs the destination and code. Do not use this adapter in production.
func (s *LogSender) SendLoginCode(_ context.Context, to, code string) error {
	s.LastTo = to
	s.LastCode = code
	s.Log.Warn().Str("to", to).Str("code", code).Msg("dev email sender: login code (not for production)")
	return nil
}
