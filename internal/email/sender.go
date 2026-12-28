package email

import "context"

// Sender delivers a login code to an email address.
// Production deployments plug in SMTP or an API provider; local/dev uses LogSender.
type Sender interface {
	SendLoginCode(ctx context.Context, to, code string) error
}
