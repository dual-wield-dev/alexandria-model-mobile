package ids

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// New returns a random 128-bit hex identifier.
func New() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("ids: %v", err))
	}
	return hex.EncodeToString(b[:])
}

// Token returns n random bytes encoded as hex.
func Token(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("ids: %v", err))
	}
	return hex.EncodeToString(b)
}

// DigitCode returns a zero-padded numeric code of the given width.
func DigitCode(width int) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("ids: %v", err))
	}
	// Use 32 bits of entropy and reduce into the decimal range.
	n := int(b[0])<<24 | int(b[1])<<16 | int(b[2])<<8 | int(b[3])
	if n < 0 {
		n = -n
	}
	mod := 1
	for i := 0; i < width; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", width, n%mod)
}
