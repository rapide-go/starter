package models

import (
	"github.com/rapide-go/rapide/database/model"
	"github.com/rapide-go/rapide/database/relation"
)

// Post is a blog article persisted in SQLite.
type Post struct {
	model.Model
	model.SoftDeletes
	UserID    int64  `db:"user_id" json:"user_id"`
	Title     string `db:"title" json:"title"`
	Slug      string `db:"slug" json:"slug"`
	Body      string `db:"body" json:"body"`
	Published bool   `db:"published" json:"published"`
}

func (Post) TableName() string {
	return "posts"
}

// Author returns the BelongsTo[User] relation for this post.
func (p Post) Author() *relation.BelongsTo[User] {
	return relation.BelongsToOf[User](p.UserID)
}
