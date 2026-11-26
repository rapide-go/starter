package controllers

import (
	"net/http"
	"sync"
	"time"

	"github.com/rapide-go/rapide/cache"
	"github.com/rapide-go/rapide/events"
	"github.com/rapide-go/rapide/http/ctx"
	appevents "starter/app/events"
	"starter/app/http/requests"
	"starter/app/models"
)

// UserController handles user CRUD endpoints.
// Uses an in-memory slice out of the box so the starter works with zero DB setup;
// swap with orm.Query[models.User]() once you attach a SQL driver.
type UserController struct {
	mu     sync.RWMutex
	users  []models.User
	nextID int64
}

// Users is the default UserController instance for route registration.
var Users = NewUserController()

func NewUserController() *UserController {
	return &UserController{nextID: 1}
}

func (ctrl *UserController) Index(c *ctx.Ctx) ([]models.User, error) {
	return cache.Remember("users:all", time.Minute, func() ([]models.User, error) {
		ctrl.mu.RLock()
		defer ctrl.mu.RUnlock()
		return append([]models.User(nil), ctrl.users...), nil
	})
}

func (ctrl *UserController) Store(c *ctx.Ctx, in requests.CreateUserRequest) (models.User, error) {
	ctrl.mu.Lock()
	user := models.User{
		ID:        ctrl.nextID,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      in.Name,
		Email:     in.Email,
	}
	ctrl.nextID++
	ctrl.users = append(ctrl.users, user)
	ctrl.mu.Unlock()

	cache.Forget("users:all")
	events.Dispatch(appevents.UserRegistered{User: user})

	c.Status(http.StatusCreated)
	return user, nil
}
