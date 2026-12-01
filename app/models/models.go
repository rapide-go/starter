package models

import (
	"context"
	"fmt"
	"time"
)

// Role is an idiomatic Go string enum for user authorization roles.
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleEditor Role = "editor"
	RoleMember Role = "member"
)

// IsValid reports whether r is a recognized Role.
func (r Role) IsValid() bool {
	switch r {
	case RoleAdmin, RoleEditor, RoleMember:
		return true
	default:
		return false
	}
}

// UnmarshalText validates Role when decoded from JSON or text.
func (r *Role) UnmarshalText(b []byte) error {
	val := Role(b)
	if !val.IsValid() {
		return fmt.Errorf("invalid role %q", string(b))
	}
	*r = val
	return nil
}

// User is a registered user persisted in SQLite.
type User struct {
	ID           int64      `db:"id" json:"id"`
	Name         string     `db:"name" json:"name"`
	Email        string     `db:"email" json:"email"`
	Role         Role       `db:"role" json:"role"`
	PasswordHash string     `db:"password_hash" json:"-"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time `db:"deleted_at" json:"-"`
}

// Can implements auth.Authorizer for role-based permission checks.
func (u User) Can(_ context.Context, permission string) bool {
	if u.Role == RoleAdmin {
		return true
	}
	switch permission {
	case "posts.create":
		return u.Role == RoleEditor || u.Role == RoleMember
	case "posts.publish":
		return u.Role == RoleEditor
	default:
		return false
	}
}

// Post is a blog article persisted in SQLite.
type Post struct {
	ID        int64      `db:"id" json:"id"`
	UserID    int64      `db:"user_id" json:"user_id"`
	Title     string     `db:"title" json:"title"`
	Slug      string     `db:"slug" json:"slug"`
	Body      string     `db:"body" json:"body"`
	Published bool       `db:"published" json:"published"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at" json:"-"`
}

// CanDelete reports whether u is allowed to delete this post.
func (p Post) CanDelete(u User) bool {
	return u.Role == RoleAdmin || (u.ID > 0 && p.UserID == u.ID)
}

// Contact is a contact-form submission persisted in SQLite.
type Contact struct {
	ID        int64     `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	Email     string    `db:"email" json:"email"`
	Message   string    `db:"message" json:"message"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}
