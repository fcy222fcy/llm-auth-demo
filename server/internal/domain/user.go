package domain

import "time"

type Role string

const (
	RoleMember Role = "member"
	RoleAdmin  Role = "admin"
)

type User struct {
	ID                     int64
	Username, PasswordHash string
	Role                   Role
	CreatedAt              time.Time
}
