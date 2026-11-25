package auth

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
)

func TestHashAndVerify(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=2,p=1$") {
		t.Fatalf("unexpected hash format %q", hash)
	}
	if ok, rehash, err := VerifyPassword("correct horse battery staple", hash); !ok || rehash || err != nil {
		t.Errorf("right password: ok=%v rehash=%v err=%v", ok, rehash, err)
	}
	if ok, _, _ := VerifyPassword("wrong", hash); ok {
		t.Error("wrong password accepted")
	}
}

func TestOlderArgon2ParametersAskForRehash(t *testing.T) {
	// OWASP's minimum parameters (m=19456,t=2,p=1), weaker than ours.
	salt := []byte("0123456789abcdef")
	key := argon2.IDKey([]byte("password"), salt, 2, 19456, 1, 32)
	b64 := base64.RawStdEncoding
	hash := fmt.Sprintf("$argon2id$v=19$m=19456,t=2,p=1$%s$%s", b64.EncodeToString(salt), b64.EncodeToString(key))
	ok, rehash, err := VerifyPassword("password", hash)
	if err != nil || !ok || !rehash {
		t.Errorf("ok=%v rehash=%v err=%v", ok, rehash, err)
	}
}

// Produced by better-auth 1.7.11's hashPassword (better-auth/crypto) for "better-auth-password".
const betterAuthHash = "050703a4a46c5c96fcce30c9a6d6b322:5189ce4709f12b7b5d784e093ec8b42a165cac850349a9d5a74dd97ba2bf1f5b5914bd0daa4cb45c863b5d84ffd95614f92eee8976c7f80c2e5ae32f15f6e78b"

func TestBetterAuthScrypt(t *testing.T) {
	const hash = betterAuthHash
	ok, rehash, err := VerifyPassword("better-auth-password", hash)
	if err != nil || !ok || !rehash {
		t.Fatalf("ok=%v rehash=%v err=%v", ok, rehash, err)
	}
	if ok, _, _ := VerifyPassword("Better-auth-password", hash); ok {
		t.Error("wrong password accepted")
	}
}
