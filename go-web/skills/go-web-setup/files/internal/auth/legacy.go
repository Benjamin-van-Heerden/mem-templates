package auth

import (
	"crypto/subtle"
	"encoding/hex"
	"regexp"
	"strings"

	"golang.org/x/crypto/scrypt"
	"golang.org/x/text/unicode/norm"
)

// legacyFormat verifies password hashes imported from another system, so people keep their passwords when users
// move here. A match is rehashed to Argon2id at once (VerifyPassword), so legacy hashes disappear as people sign in.
// Add a format here when importing from a new system, with a test built from a hash that system produced.
type legacyFormat struct {
	name    string
	matches func(hash string) bool
	verify  func(password, hash string) (bool, error)
}

var legacyFormats = []legacyFormat{betterAuthScrypt}

// betterAuthScrypt is better-auth's default (the nextjs-web template's auth): scrypt N=16384, r=16, p=1, 64-byte key,
// stored as "<32 hex salt>:<128 hex key>". better-auth passes the salt to scrypt as its hex text, not the decoded
// bytes, and normalises the password to NFKC first. The hash is in better-auth's account table (providerId
// "credential", column password), not in its user table.
var betterAuthScrypt = legacyFormat{
	name:    "better-auth scrypt",
	matches: regexp.MustCompile(`^[0-9a-f]{32}:[0-9a-f]{128}$`).MatchString,
	verify: func(password, hash string) (bool, error) {
		salt, keyHex, _ := strings.Cut(hash, ":")
		want, err := hex.DecodeString(keyHex)
		if err != nil {
			return false, err
		}
		got, err := scrypt.Key([]byte(norm.NFKC.String(password)), []byte(salt), 16384, 16, 1, 64)
		if err != nil {
			return false, err
		}
		return subtle.ConstantTimeCompare(got, want) == 1, nil
	},
}
