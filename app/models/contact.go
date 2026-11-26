package models

import "github.com/rapide-go/rapide/database/model"

// Contact stores an inbound message submitted via /contact.
type Contact struct {
	model.Model
	Name    string `db:"name" json:"name"`
	Email   string `db:"email" json:"email"`
	Subject string `db:"subject" json:"subject"`
	Message string `db:"message" json:"message"`
}

func (Contact) TableName() string {
	return "contacts"
}
