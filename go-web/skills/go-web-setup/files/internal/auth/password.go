package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters for new hashes: OWASP's recommended minimum is m=19 MiB, t=2, p=1; these are above it and take
// tens of milliseconds on a small server. Raising them later is safe: Verify reports older hashes for rehashing.
const (
	argonTime    = 2
	argonMemory  = 64 * 1024 // KiB
	argonThreads = 1
	argonKeyLen  = 32
	argonSaltLen = 16
)

// MinPasswordLength applies to every password a person chooses.
const MinPasswordLength = 12

// HashPassword returns an Argon2id hash in the PHC string format ($argon2id$v=19$m=…,t=…,p=…$salt$hash).
func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// VerifyPassword checks password against a stored hash: Argon2id, or one of the legacy formats imported from other
// systems (legacy.go). rehash is true when the password matched but the hash should be replaced with HashPassword's,
// which callers do at once, while they hold the plain password.
func VerifyPassword(password, hash string) (ok, rehash bool, err error) {
	if strings.HasPrefix(hash, "$argon2id$") {
		ok, current, err := verifyArgon2id(password, hash)
		return ok, ok && !current, err
	}
	for _, legacy := range legacyFormats {
		if legacy.matches(hash) {
			ok, err := legacy.verify(password, hash)
			return ok, ok, err
		}
	}
	return false, false, errors.New("unknown password hash format")
}

func verifyArgon2id(password, hash string) (ok, current bool, err error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 {
		return false, false, errors.New("malformed argon2id hash")
	}
	var version int
	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return false, false, err
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, false, err
	}
	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, false, err
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil {
		return false, false, err
	}
	got := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(want)))
	ok = subtle.ConstantTimeCompare(got, want) == 1
	current = version == argon2.Version && memory == argonMemory && time == argonTime && threads == argonThreads && len(want) == argonKeyLen
	return ok, current, nil
}
