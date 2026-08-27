package auth

import "testing"

func TestPasswordAndSessionSecurity(t *testing.T) {
	h, e := HashPassword("strong-password")
	if e != nil || h == "strong-password" || !CheckPassword(h, "strong-password") || CheckPassword(h, "wrong") {
		t.Fatal("password security failed")
	}
	raw, d, e := NewSessionToken()
	if e != nil || len(raw) != 64 || d == raw || DigestSessionToken(raw) != d {
		t.Fatal("session token failed")
	}
}
