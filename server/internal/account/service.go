package account

import (
	"context"
	"errors"
	"fmt"
	"llm-auth-demo/server/internal/auth"
	"llm-auth-demo/server/internal/domain"
	"llm-auth-demo/server/internal/moderation"
	"llm-auth-demo/server/internal/store"
	"strings"
	"time"
)

var ErrInvalidInput = errors.New("invalid input")

type Service struct {
	Users     store.UserRepository
	Sessions  store.SessionRepository
	Moderator moderation.Moderator
	TTL       time.Duration
}

func (s Service) Register(c context.Context, name, pw string) (domain.User, error) {
	name = strings.TrimSpace(name)
	if len([]rune(name)) < 3 || len([]rune(name)) > 20 {
		return domain.User{}, ErrInvalidInput
	}
	if len([]byte(pw)) < 10 || len([]byte(pw)) > 128 {
		return domain.User{}, ErrInvalidInput
	}
	if _, e := s.Users.ByUsername(c, name); e == nil {
		return domain.User{}, store.ErrUsernameExists
	}
	d, e := s.Moderator.Moderate(c, name)
	if e != nil {
		return domain.User{}, e
	}
	if !d.Allowed {
		return domain.User{}, moderation.ErrRejected
	}
	h, e := auth.HashPassword(pw)
	if e != nil {
		return domain.User{}, e
	}
	return s.Users.Create(c, name, h, domain.RoleMember)
}
func (s Service) Login(c context.Context, name, pw string) (string, domain.User, error) {
	u, e := s.Users.ByUsername(c, name)
	if e != nil || !auth.CheckPassword(u.PasswordHash, pw) {
		return "", domain.User{}, fmt.Errorf("invalid credentials")
	}
	raw, d, e := auth.NewSessionToken()
	if e != nil {
		return "", u, e
	}
	e = s.Sessions.Create(c, d, u.ID, time.Now().Add(s.TTL))
	return raw, u, e
}
