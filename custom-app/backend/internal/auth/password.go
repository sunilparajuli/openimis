// Package auth handles password verification against openIMIS's existing
// user table. openIMIS stores Django-style password hashes:
//   pbkdf2_sha256$<iterations>$<salt>$<base64-hash>
//
// We support that format so existing users can log in unchanged. For brand-new
// users created by this app we use bcrypt (prefix "bcrypt$").
package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/pbkdf2"
)

var ErrInvalidPassword = errors.New("invalid password")

// VerifyPassword checks a plaintext password against an openIMIS-style hash.
func VerifyPassword(stored, plain string) error {
	switch {
	case strings.HasPrefix(stored, "pbkdf2_sha256$"):
		return verifyDjangoPBKDF2(stored, plain)
	case strings.HasPrefix(stored, "bcrypt$") || strings.HasPrefix(stored, "$2"):
		hash := strings.TrimPrefix(stored, "bcrypt$")
		return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
	default:
		// Legacy plaintext fallback — openIMIS dev seeds sometimes ship this.
		if subtle.ConstantTimeCompare([]byte(stored), []byte(plain)) == 1 {
			return nil
		}
		return ErrInvalidPassword
	}
}

func verifyDjangoPBKDF2(stored, plain string) error {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 {
		return ErrInvalidPassword
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil {
		return ErrInvalidPassword
	}
	salt := parts[2]
	want, err := base64.StdEncoding.DecodeString(parts[3])
	if err != nil {
		return ErrInvalidPassword
	}
	got := pbkdf2.Key([]byte(plain), []byte(salt), iter, len(want), sha256.New)
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return ErrInvalidPassword
	}
	return nil
}

// HashPassword produces a bcrypt hash for newly-created users.
func HashPassword(plain string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return "bcrypt$" + string(h), nil
}
