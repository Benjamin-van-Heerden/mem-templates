package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"math/big"
	"strings"
)

// NewID returns a random 128-bit id for a new user, as 26 lowercase base32 characters.
func NewID() string {
	b := make([]byte, 16)
	rand.Read(b) //nolint:errcheck // crypto/rand.Read never fails
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b))
}

// newToken returns a session token for the cookie and the id the database stores: the token's SHA-256.
func newToken() (token, id string) {
	token = rand.Text()
	return token, sessionID(token)
}

func sessionID(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// temporaryAlphabet leaves out characters that are easy to misread (0/o, 1/l/i).
const temporaryAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

// NewTemporaryPassword returns a password an admin can read out or paste: three groups of five, about 74 bits.
func NewTemporaryPassword() string {
	var s strings.Builder
	for i := range 15 {
		if i > 0 && i%5 == 0 {
			s.WriteByte('-')
		}
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(temporaryAlphabet))))
		s.WriteByte(temporaryAlphabet[n.Int64()])
	}
	return s.String()
}
