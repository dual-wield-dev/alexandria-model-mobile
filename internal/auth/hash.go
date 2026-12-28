package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// HashSecret returns a hex SHA-256 of pepper + secret.
// Codes, session tokens, and API keys are stored only as hashes.
func HashSecret(pepper, secret string) string {
	sum := sha256.Sum256([]byte(pepper + ":" + secret))
	return hex.EncodeToString(sum[:])
}

// EqualHash compares two hex hashes in constant time.
func EqualHash(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
