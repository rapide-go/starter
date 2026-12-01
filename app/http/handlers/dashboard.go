package handlers

import (
	"net/http"

	igo "github.com/rapide-go/inertia-go"
	"github.com/rapide-go/rapide"
	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/database"
	"github.com/rapide-go/rapide/http/inertia"
	"starter/app/models"
)

// Dashboard renders the authenticated user's dashboard.
type Dashboard struct {
	DB *database.DB
}

func (h *Dashboard) Index(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	user, ok := auth.FromContext[models.User](ctx)
	if !ok {
		return rapide.ErrUnauthorized
	}

	posts, err := h.DB.All[models.Post](ctx, `SELECT id, user_id, title, slug, body, published, created_at, updated_at FROM posts WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at DESC`, user.ID)
	if err != nil {
		return err
	}
	if posts == nil {
		posts = []models.Post{}
	}

	return inertia.Render(w, r, "Dashboard", igo.Props{
		"posts": posts,
		"stats": map[string]any{
			"total_posts": len(posts),
		},
	})
}
