package store

import (
	"context"
	"database/sql"
	_ "modernc.org/sqlite"
)

var ErrNotFound = sql.ErrNoRows

func Open(ctx context.Context, path string) (*sql.DB, error) {
	db, e := sql.Open("sqlite", path)
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	_, e = db.ExecContext(ctx, `PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000; CREATE TABLE IF NOT EXISTS users(id INTEGER PRIMARY KEY,username TEXT NOT NULL UNIQUE,password_hash TEXT NOT NULL,role TEXT NOT NULL CHECK(role IN ('member','admin')),created_at TEXT NOT NULL); CREATE TABLE IF NOT EXISTS sessions(token_digest TEXT PRIMARY KEY,user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,created_at TEXT NOT NULL,expires_at TEXT NOT NULL);`)
	if e != nil {
		db.Close()
	}
	return db, e
}
