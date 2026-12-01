package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/rapide-go/rapide"
	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/cache"
	"github.com/rapide-go/rapide/database"
	"github.com/rapide-go/rapide/http/middleware"
	"github.com/rapide-go/rapide/mail"
	"github.com/rapide-go/rapide/queue"
	"starter/app/http/handlers"
	"starter/app/models"
)

// Deps holds the explicit dependencies wired into HTTP routes.
type Deps struct {
	DB       *database.DB
	Cache    *cache.Cache
	Queue    *queue.Pool
	Mailer   mail.Mailer
	APIToken string
}

// Register mounts all web and API routes on r.
func Register(r *rapide.Router, d Deps) {
	blog := &handlers.Blog{DB: d.DB, Cache: d.Cache}
	authH := &handlers.Auth{DB: d.DB, Queue: d.Queue, Mailer: d.Mailer}
	contact := &handlers.Contact{DB: d.DB}
	dash := &handlers.Dashboard{DB: d.DB}
	users := &handlers.Users{DB: d.DB, Cache: d.Cache}

	webAuth := auth.SessionRedirect("/login", func(ctx context.Context, userID any) (models.User, error) {
		return d.DB.One[models.User](ctx, `SELECT id, name, email, role, created_at, updated_at FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`, userID)
	})
	authThrottle := middleware.Throttle(10, time.Minute)
	contactThrottle := middleware.Throttle(5, time.Minute)

	// Web routes
	r.Get("/{$}", blog.Index).Name("blog.index")
	r.Get("/posts/{slug}", blog.Show).Name("blog.show")
	r.Get("/posts/new", blog.Create, webAuth).Name("blog.create")
	r.Post("/posts", blog.Store, webAuth, auth.RequirePermission("posts.create")).Name("blog.store")
	r.Post("/posts/{id}/delete", blog.Destroy, webAuth).Name("blog.destroy")

	r.Get("/contact", contact.Show).Name("contact.show")
	r.Post("/contact", contact.Store, contactThrottle).Name("contact.store")

	r.Get("/dashboard", dash.Index, webAuth).Name("dashboard")

	r.Get("/login", authH.ShowLogin).Name("login")
	r.Post("/login", authH.Login, authThrottle).Name("login.submit")
	r.Get("/register", authH.ShowRegister).Name("register")
	r.Post("/register", authH.Register, authThrottle).Name("register.submit")
	r.Post("/logout", authH.Logout).Name("logout")

	// JSON API routes
	r.Group("/api", func(api *rapide.Router) {
		api.Get("/users", users.Index).Name("api.users.index")
		rapide.RegisterJSON(api, http.MethodPost, "/users", users.Store).Name("api.users.store")

		apiToken := d.APIToken
		bearerAuth := auth.Bearer(func(_ context.Context, token string) (models.User, error) {
			if apiToken == "" || token != apiToken {
				return models.User{}, rapide.ErrUnauthorized
			}
			return models.User{ID: 1, Name: "Ada Lovelace", Email: "ada@rapide.dev", Role: models.RoleAdmin}, nil
		})
		api.Get("/me", users.Me, bearerAuth).Name("api.me")
		api.Get("/admin/stats", func(w http.ResponseWriter, _ *http.Request) error {
			return rapide.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
		}, bearerAuth, auth.Require(func(_ context.Context, u models.User) bool {
			return u.Role == models.RoleAdmin
		})).Name("api.admin.stats")
	})
}
