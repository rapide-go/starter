package events

import "starter/app/models"

// UserRegistered is dispatched whenever a new user is created.
type UserRegistered struct {
	User models.User
}
