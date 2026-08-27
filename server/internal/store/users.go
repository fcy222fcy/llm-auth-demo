package store

import (
	"context"
	"database/sql"
	"errors"
	"llm-auth-demo/server/internal/domain"
	"strings"
	"time"
)

var ErrUsernameExists = errors.New("username exists")

type UserRepository struct{ DB *sql.DB }

func (r UserRepository) Create(c context.Context, u, h string, role domain.Role) (domain.User, error) {
	u = strings.TrimSpace(u)
	now := time.Now().UTC()
	res, e := r.DB.ExecContext(c, "INSERT INTO users(username,password_hash,role,created_at) VALUES(?,?,?,?)", u, h, role, now.Format(time.RFC3339Nano))
	if e != nil {
		return domain.User{}, ErrUsernameExists
	}
	id, _ := res.LastInsertId()
	return domain.User{ID: id, Username: u, PasswordHash: h, Role: role, CreatedAt: now}, nil
}
func (r UserRepository) ByUsername(c context.Context, u string) (domain.User, error) {
	return r.one(r.DB.QueryRowContext(c, "SELECT id,username,password_hash,role,created_at FROM users WHERE username=?", strings.TrimSpace(u)))
}
func (r UserRepository) ByID(c context.Context, id int64) (domain.User, error) {
	return r.one(r.DB.QueryRowContext(c, "SELECT id,username,password_hash,role,created_at FROM users WHERE id=?", id))
}
func (r UserRepository) one(q *sql.Row) (domain.User, error) {
	var u domain.User
	var ts string
	e := q.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &ts)
	if e != nil {
		return u, ErrNotFound
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339Nano, ts)
	return u, nil
}
