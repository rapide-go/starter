package routes

import (
	"time"

	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/database/query"
	"github.com/rapide-go/rapide/http/middleware"
	"github.com/rapide-go/rapide/routing"
	"starter/app/http/controllers"
	"starter/app/models"
)

// RegisterWeb mounts shadcn/ui blog, contact, dashboard, and stateful auth routes
// .
func RegisterWeb(r *router.Router) {
	webAuth := auth.SessionRedirect("/login", func(userID any) (models.User, error) {
		return query.Query[models.User]().Find(userID)
	})
	authThrottle := middleware.Throttle(10, time.Minute)
	contactThrottle := middleware.Throttle(5, time.Minute)

	// Blog routes
	r.Get("/", controllers.Blog.Index).SetName("blog.index")
	r.Get("/posts/new", controllers.Blog.Create, webAuth).SetName("blog.create")
	r.Post("/posts", controllers.Blog.Store, webAuth).SetName("blog.store")
	r.Get("/posts/{slug}", controllers.Blog.Show).SetName("blog.show")
	r.Post("/posts/{id}/delete", controllers.Blog.Destroy, webAuth).SetName("blog.destroy")

	// Contact routes
	r.Get("/contact", controllers.Contact.Show).SetName("contact.show")
	r.Post("/contact", controllers.Contact.Store, contactThrottle).SetName("contact.store")

	// Authenticated Dashboard
	r.Get("/dashboard", controllers.Dashboard.Index, webAuth).SetName("dashboard")

	// Auth & Password Reset routes (rate-limited against brute-force)
	r.Get("/login", controllers.Auth.ShowLogin).SetName("login")
	r.Post("/login", controllers.Auth.Login, authThrottle).SetName("login.submit")
	r.Get("/register", controllers.Auth.ShowRegister).SetName("register")
	r.Post("/register", controllers.Auth.Register, authThrottle).SetName("register.submit")
	r.Get("/forgot-password", controllers.Auth.ShowForgotPassword).SetName("password.request")
	r.Post("/forgot-password", controllers.Auth.SendResetLink, authThrottle).SetName("password.email")
	r.Get("/reset-password", controllers.Auth.ShowResetPassword).SetName("password.reset")
	r.Post("/reset-password", controllers.Auth.ResetPassword, authThrottle).SetName("password.update")
	r.Post("/logout", controllers.Auth.Logout).SetName("logout")
}
