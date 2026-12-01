package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	igo "github.com/rapide-go/inertia-go"
	"github.com/rapide-go/rapide"
	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/cache"
	"github.com/rapide-go/rapide/database"
	"github.com/rapide-go/rapide/http/inertia"
	"github.com/rapide-go/rapide/support/str"
	"starter/app/models"
)

// Blog handles SQLite-backed blog pages rendered with Inertia + Svelte 5.
type Blog struct {
	DB    *database.DB
	Cache *cache.Cache
}

func (h *Blog) Index(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	posts, err := h.Cache.Remember[[]models.Post](ctx, "blog:posts:index", 30*time.Second, func(ctx context.Context) ([]models.Post, error) {
		return h.DB.All[models.Post](ctx, `SELECT id, user_id, title, slug, body, published, created_at, updated_at FROM posts WHERE deleted_at IS NULL ORDER BY created_at DESC`)
	})
	if err != nil {
		return err
	}
	if posts == nil {
		posts = []models.Post{}
	}
	return inertia.Render(w, r, "Blog/Index", igo.Props{
		"posts": posts,
	})
}

func (h *Blog) Show(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	slug := rapide.Param(r, "slug")
	post, err := h.DB.One[models.Post](ctx, `SELECT id, user_id, title, slug, body, published, created_at, updated_at FROM posts WHERE slug = ? AND deleted_at IS NULL LIMIT 1`, slug)
	if errors.Is(err, sql.ErrNoRows) {
		return rapide.ErrNotFound
	}
	if err != nil {
		return err
	}

	authorName := "Unknown Author"
	if author, err := h.DB.One[models.User](ctx, `SELECT id, name, email FROM users WHERE id = ? LIMIT 1`, post.UserID); err == nil {
		authorName = author.Name
	}

	u, ok := auth.FromContext[models.User](ctx)
	canDelete := ok && post.CanDelete(u)
	return inertia.Render(w, r, "Blog/Show", igo.Props{
		"post":       post,
		"authorName": authorName,
		"canDelete":  canDelete,
	})
}

func (h *Blog) Create(w http.ResponseWriter, r *http.Request) error {
	return inertia.Render(w, r, "Blog/Create", igo.Props{})
}

func (h *Blog) Store(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	user, ok := auth.FromContext[models.User](ctx)
	if !ok {
		return rapide.ErrUnauthorized
	}

	var in struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := decodeInput(r, &in); err != nil {
		return err
	}
	if in.Title == "" && r.FormValue("title") != "" {
		in.Title = r.FormValue("title")
		in.Body = r.FormValue("body")
	}

	title := strings.TrimSpace(in.Title)
	body := strings.TrimSpace(in.Body)
	if len(title) < 3 || len(body) < 10 {
		return inertia.BackWithErrors(w, r, map[string]string{
			"general": "Title (3+ chars) and body (10+ chars) are required.",
		})
	}

	slug := str.Slug(title)
	if slug == "" {
		slug = "post"
	}
	slug = fmt.Sprintf("%s-%d", slug, time.Now().Unix()%10000)

	now := time.Now().UTC()
	_, err := h.DB.Exec(ctx,
		`INSERT INTO posts (user_id, title, slug, body, published, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		user.ID, title, slug, body, true, now, now,
	)
	if err != nil {
		return err
	}

	_ = h.Cache.Delete(ctx, "blog:posts:index")
	inertia.FlashSession(ctx, "status", "Published \""+title+"\"!")
	return inertia.Redirect(w, r, "/posts/"+slug)
}

func (h *Blog) Destroy(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	user, ok := auth.FromContext[models.User](ctx)
	if !ok {
		return rapide.ErrUnauthorized
	}
	id, err := rapide.ParamInt64(r, "id")
	if err != nil {
		return err
	}
	post, err := h.DB.One[models.Post](ctx, `SELECT id, user_id, title, slug FROM posts WHERE id = ? AND deleted_at IS NULL LIMIT 1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return rapide.ErrNotFound
	}
	if err != nil {
		return err
	}
	if !post.CanDelete(user) {
		return rapide.ErrForbidden
	}

	if _, err := h.DB.Exec(ctx, `UPDATE posts SET deleted_at = ? WHERE id = ?`, time.Now().UTC(), post.ID); err != nil {
		return err
	}
	_ = h.Cache.Delete(ctx, "blog:posts:index")
	inertia.FlashSession(ctx, "status", "Deleted \""+post.Title+"\".")
	return inertia.Redirect(w, r, "/")
}

func decodeInput[T any](r *http.Request, out *T) error {
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		v, err := rapide.DecodeJSON[T](r)
		if err != nil {
			return err
		}
		*out = v
		return nil
	}
	return r.ParseForm()
}
