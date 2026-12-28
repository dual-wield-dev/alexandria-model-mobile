package auth

import "errors"

// Domain errors mapped by the HTTP layer to status codes.
var (
	ErrInvalidEmail   = errors.New("invalid email")
	ErrCooldown       = errors.New("resend cooldown active")
	ErrLocked         = errors.New("too many attempts")
	ErrInvalidCode    = errors.New("invalid or expired code")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrInvalidKeyName = errors.New("invalid api key name")
)
