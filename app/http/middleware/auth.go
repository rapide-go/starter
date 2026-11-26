package middleware

import (
	"errors"

	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/routing"
	"starter/app/models"
)

// Auth protects routes by resolving a Bearer token into a typed models.User.
// Replace the token lookup below with your database/JWT check.
func Auth() router.Middleware {
	return auth.Bearer(func(token string) (models.User, error) {
		if token != "secret-dev-token" {
			return models.User{}, errors.New("invalid token")
		}
		return models.User{Name: "Admin", Email: "admin@rapide.dev"}, nil
	})
}
