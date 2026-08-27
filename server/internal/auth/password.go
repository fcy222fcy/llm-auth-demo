package auth

import "golang.org/x/crypto/bcrypt"

func HashPassword(p string) (string, error) {
	b, e := bcrypt.GenerateFromPassword([]byte(p), 12)
	return string(b), e
}
func CheckPassword(h, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(h), []byte(p)) == nil
}
