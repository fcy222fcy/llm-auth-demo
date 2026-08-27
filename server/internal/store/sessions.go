package store

import (
	"context"
	"database/sql"
	"llm-auth-demo/server/internal/domain"
	"time"
)

type SessionRepository struct{ DB *sql.DB }

func (r SessionRepository) Create(c context.Context, d string, id int64, x time.Time) error {
	_, e := r.DB.ExecContext(c, "INSERT INTO sessions(token_digest,user_id,created_at,expires_at) VALUES(?,?,?,?)", d, id, time.Now().UTC().Format(time.RFC3339Nano), x.UTC().Format(time.RFC3339Nano))
	return e
}
func (r SessionRepository) UserByDigest(c context.Context, d string, n time.Time) (domain.User, error) {
	var id int64
	var ex string
	e := r.DB.QueryRowContext(c, "SELECT user_id,expires_at FROM sessions WHERE token_digest=?", d).Scan(&id, &ex)
	if e != nil {
		return domain.User{}, ErrNotFound
	}
	t, _ := time.Parse(time.RFC3339Nano, ex)
	if !t.After(n) {
		return domain.User{}, ErrNotFound
	}
	return (UserRepository{r.DB}).ByID(c, id)
}
func (r SessionRepository) Delete(c context.Context, d string) error {
	_, e := r.DB.ExecContext(c, "DELETE FROM sessions WHERE token_digest=?", d)
	return e
}
