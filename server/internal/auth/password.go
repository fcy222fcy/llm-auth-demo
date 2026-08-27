package auth

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidPassword = errors.New("password must be 10-128 bytes")

func HashPassword(p string) (string, error) {
	if len([]byte(p)) < 10 || len([]byte(p)) > 128 {
		return "", ErrInvalidPassword
	}
	b, e := bcrypt.GenerateFromPassword([]byte(p), 12)
	return string(b), e
}
func CheckPassword(h, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(h), []byte(p)) == nil
}
