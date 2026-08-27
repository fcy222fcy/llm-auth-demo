package account

import (
	"context"
	"fmt"
	"llm-auth-demo/server/internal/auth"
	"llm-auth-demo/server/internal/domain"
	"llm-auth-demo/server/internal/store"
)

func EnsureAdmin(c context.Context, r store.UserRepository, name, pw string) error {
	if name == "" && pw == "" {
		return nil
	}
	if name == "" || pw == "" {
		return fmt.Errorf("admin credentials must be provided together")
	}
	if u, e := r.ByUsername(c, name); e == nil {
		if u.Role != domain.RoleAdmin {
			return fmt.Errorf("existing user is not admin")
		}
		return nil
	}
	h, e := auth.HashPassword(pw)
	if e != nil {
		return e
	}
	_, e = r.Create(c, name, h, domain.RoleAdmin)
	return e
}
