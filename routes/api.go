package routes

import (
	"time"

	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/http/ctx"
	"github.com/rapide-go/rapide/http/middleware"
	"github.com/rapide-go/rapide/routing"
	"starter/app/http/controllers"
	appmw "starter/app/http/middleware"
	"starter/app/models"
)

// RegisterAPI mounts JSON API routes under /api.
func RegisterAPI(r *router.Router) {
	r.Group("/api", func(api *router.Router) {
		api.Use(middleware.Throttle(60, time.Minute))

		// Typed public endpoints with route names & preserved In/Out metadata for OpenAPI
		api.GetTyped("/users", controllers.Users.Index).SetName("users.index")
		api.PostTyped("/users", controllers.Users.Store).SetName("users.store")

		// Protected endpoints using Bearer auth middleware
		api.Group("/me", func(authed *router.Router) {
			authed.GetTyped("", func(c *ctx.Ctx) (models.User, error) {
				return auth.MustUser[models.User](c)
			}).SetName("auth.me")
		}, appmw.Auth())
	})
}
