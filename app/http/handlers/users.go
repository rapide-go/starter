package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/rapide-go/rapide"
	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/cache"
	"github.com/rapide-go/rapide/database"
	"github.com/rapide-go/rapide/validation"
	"starter/app/models"
)

// CreateUserRequest is the validated JSON input for POST /api/users.
type CreateUserRequest struct {
	Name  string `json:"name" validate:"required,min=2,max=80"`
	Email string `json:"email" validate:"required,email"`
}

// Users handles JSON API endpoints under /api.
type Users struct {
	DB    *database.DB
	Cache *cache.Cache
}

func (h *Users) Index(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	users, err := h.Cache.Remember[[]models.User](ctx, "api:users:index", 30*time.Second, func(ctx context.Context) ([]models.User, error) {
		return h.DB.All[models.User](ctx, `SELECT id, name, email, role, created_at, updated_at FROM users WHERE deleted_at IS NULL ORDER BY id ASC`)
	})
	if err != nil {
		return err
	}
	if users == nil {
		users = []models.User{}
	}
	return rapide.JSON(w, http.StatusOK, map[string]any{"data": users})
}

func (h *Users) Store(ctx context.Context, req CreateUserRequest) (models.User, error) {
	if err := validation.Validate(&req); err != nil {
		if verrs, ok := err.(validation.Errors); ok {
			flat := make(map[string]string, len(verrs))
			for k, v := range verrs {
				if len(v) > 0 {
					flat[k] = v[0]
				}
			}
			return models.User{}, rapide.ValidationError(flat)
		}
		return models.User{}, err
	}

	now := time.Now().UTC()
	res, err := h.DB.Exec(ctx,
		`INSERT INTO users (name, email, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		req.Name, req.Email, "", now, now,
	)
	if err != nil {
		return models.User{}, err
	}
	id, _ := res.LastInsertId()
	_ = h.Cache.Delete(ctx, "api:users:index")
	return models.User{
		ID:        id,
		Name:      req.Name,
		Email:     req.Email,
		Role:      models.RoleMember,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (h *Users) Me(w http.ResponseWriter, r *http.Request) error {
	user, ok := auth.FromContext[models.User](r.Context())
	if !ok {
		return rapide.ErrUnauthorized
	}
	return rapide.JSON(w, http.StatusOK, user)
}
