package models

import (
	"github.com/rapide-go/rapide/database/model"
	"github.com/rapide-go/rapide/database/relation"
)

// User is the starter application's User domain model persisted in SQLite.
type User struct {
	model.Model
	model.SoftDeletes
	Name         string `db:"name" json:"name"`
	Email        string `db:"email" json:"email"`
	PasswordHash string `db:"password_hash" json:"-"`
}

func (User) TableName() string {
	return "users"
}

// Posts returns all blog posts authored by this user.
func (u User) Posts() *relation.HasMany[Post] {
	return relation.HasManyOf[Post]("user_id", u.ID)
}
