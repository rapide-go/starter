package bootstrap

import (
	"github.com/rapide-go/rapide"
	"github.com/rapide-go/rapide/database/query"
	"github.com/rapide-go/rapide/http/inertia"
	"github.com/rapide-go/rapide/http/middleware"
	watch "github.com/rapide-go/watch"
	_ "modernc.org/sqlite"
	"starter/app/models"
	_ "starter/config"
	_ "starter/database/migrations"
	_ "starter/public"
	"starter/routes"
)

// Configure boots the Rapide application.
func Configure() (*rapide.App, error) {
	return rapide.New(
		rapide.WithMiddleware(middleware.WebDefaults(
			watch.Middleware(),
			inertia.MiddlewareFromConfig(inertia.ShareAuth(func(id any) (models.User, error) {
				return query.Query[models.User]().Find(id)
			})),
		)...),
		rapide.WithRoutes(routes.RegisterWeb, routes.RegisterAPI),
		rapide.WithHealth(),
		rapide.WithOpenAPI("Rapide Starter API", "1.0.0"),
		rapide.WithLiveInertia(),
		rapide.WithTypeGen(),
		rapide.WithProviders(Providers()...),
	)
}
