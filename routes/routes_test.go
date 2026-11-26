package routes_test

import (
	"testing"

	"github.com/rapide-go/rapide/cache"
	"github.com/rapide-go/rapide/container"
	router "github.com/rapide-go/rapide/routing"
	testkit "github.com/rapide-go/rapide/testing"
	"starter/app/models"
	"starter/routes"
)

func TestAPIRoutesWithTestkit(t *testing.T) {
	container.Register[cache.Store](cache.NewMemory())
	r := router.New()
	routes.RegisterAPI(r)

	// Public GET /api/users -> 200
	testkit.New(t, r).Get("/api/users").AssertOk()

	// Validation failure on POST /api/users -> 422
	testkit.New(t, r).
		PostJSON("/api/users", map[string]any{"name": "A", "email": "not-an-email"}).
		AssertUnprocessable()

	// Protected GET /api/me without token -> 401
	testkit.New(t, r).Get("/api/me").AssertUnauthorized()

	// Protected GET /api/me with valid bearer token -> 200
	resp := testkit.New(t, r).
		WithBearerToken("secret-dev-token").
		Get("/api/me").
		AssertOk()

	u := resp.Decode[models.User]()
	if u.Email == "" {
		t.Fatalf("expected authenticated user, got %+v", u)
	}
}
