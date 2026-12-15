package room

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
)

const (
	// CodeLength is the exact number of digits in a room code.
	CodeLength = 9
	codeMax    = 1_000_000_000
)

var maxCodeBig = big.NewInt(codeMax)

// GenerateCode returns a cryptographically random 9-digit numeric string.
func GenerateCode() (string, error) {
	n, err := rand.Int(rand.Reader, maxCodeBig)
	if err != nil {
		return "", fmt.Errorf("generate room code: %w", err)
	}
	return fmt.Sprintf("%09d", n.Int64()), nil
}

// GenerateToken returns a cryptographically random URL-safe token.
func GenerateToken(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// NormalizeCode strips spaces and hyphens and validates that the result is
// exactly 9 ASCII digits.
func NormalizeCode(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", false
	}
	var b strings.Builder
	b.Grow(CodeLength)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' || c == '-' {
			continue
		}
		if c < '0' || c > '9' {
			return "", false
		}
		b.WriteByte(c)
		if b.Len() > CodeLength {
			return "", false
		}
	}
	if b.Len() != CodeLength {
		return "", false
	}
	return b.String(), true
}

// FormatCode formats a 9-digit code as "123 456 789".
func FormatCode(code string) string {
	if len(code) != CodeLength {
		return code
	}
	return code[0:3] + " " + code[3:6] + " " + code[6:9]
}
