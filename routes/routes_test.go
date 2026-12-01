package routes_test

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rapide-go/rapide/database"
	testkit "github.com/rapide-go/rapide/testing"
	"starter/app/models"
	"starter/bootstrap"
	"starter/config"
)

func newTestConfig() config.AppConfig {
	return config.AppConfig{
		Name:     "RapideTest",
		Env:      "test",
		APIToken: "secret-dev-token",
		DB: database.Config{
			Driver: "sqlite",
			DSN:    ":memory:",
		},
	}
}

func TestAPIRoutesWithIsolatedApp(t *testing.T) {
	t.Parallel()

	_, r, err := bootstrap.NewApp(t.Context(), newTestConfig())
	if err != nil {
		t.Fatalf("bootstrap.NewApp failed: %v", err)
	}

	// Health check -> 200
	testkit.New(t, r).Get("/up").AssertOk()

	// Public GET /api/users -> 200
	testkit.New(t, r).Get("/api/users").AssertOk()

	// Validation failure on POST /api/users -> 422
	testkit.New(t, r).
		PostJSON("/api/users", map[string]any{"name": "A", "email": "not-an-email"}).
		AssertUnprocessable()

	// Valid POST /api/users -> 200 + persisted in SQLite
	testkit.New(t, r).
		PostJSON("/api/users", map[string]any{"name": "Ada Lovelace", "email": "ada@rapide.dev"}).
		AssertOk()

	// Protected GET /api/me without token -> 401
	testkit.New(t, r).Get("/api/me").AssertUnauthorized()

	// Protected GET /api/me with valid bearer token -> 200
	resp := testkit.New(t, r).
		WithBearerToken("secret-dev-token").
		Get("/api/me").
		AssertOk()

	u := resp.Decode[models.User]()
	if u.Email != "ada@rapide.dev" || u.Role != models.RoleAdmin {
		t.Fatalf("expected authenticated admin user, got %+v", u)
	}

	// Admin-only route via auth.Require -> 200 with admin token, 401 without
	testkit.New(t, r).Get("/api/admin/stats").AssertUnauthorized()
	testkit.New(t, r).WithBearerToken("secret-dev-token").Get("/api/admin/stats").AssertOk()

	// Role enum UnmarshalText validation
	var role models.Role
	if err := json.Unmarshal([]byte(`"editor"`), &role); err != nil || role != models.RoleEditor {
		t.Fatalf("expected RoleEditor, got %q (err=%v)", role, err)
	}
	if err := json.Unmarshal([]byte(`"superuser"`), &role); err == nil {
		t.Fatal("expected invalid role error")
	}
}

func TestWebAuthAndBlogFlow(t *testing.T) {
	t.Parallel()

	_, r, err := bootstrap.NewApp(t.Context(), newTestConfig())
	if err != nil {
		t.Fatalf("bootstrap.NewApp failed: %v", err)
	}

	// 1. Register a new user
	regBody, _ := json.Marshal(map[string]string{
		"name":     "Grace Hopper",
		"email":    "grace@rapide.dev",
		"password": "password123",
	})
	regReq := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	regRec := httptest.NewRecorder()
	r.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 on register, got %d: %s", regRec.Code, regRec.Body.String())
	}

	var sessionCookie *http.Cookie
	for _, ck := range regRec.Result().Cookies() {
		if ck.Name == "rapide_session" {
			sessionCookie = ck
		}
	}
	if sessionCookie == nil {
		t.Fatal("expected session cookie after register")
	}

	// 2. Create a blog post while authenticated
	postBody, _ := json.Marshal(map[string]string{
		"title": "Idiomatic Go 1.27",
		"body":  "Explicit dependencies and context everywhere.",
	})
	postReq := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewReader(postBody))
	postReq.Header.Set("Content-Type", "application/json")
	postReq.AddCookie(sessionCookie)
	postRec := httptest.NewRecorder()
	r.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 on create post, got %d: %s", postRec.Code, postRec.Body.String())
	}

	// 3. Submit contact form
	contactBody, _ := json.Marshal(map[string]string{
		"name":    "Grace",
		"email":   "grace@rapide.dev",
		"message": "Love the idiomatic Go refactor!",
	})
	cReq := httptest.NewRequest(http.MethodPost, "/contact", bytes.NewReader(contactBody))
	cReq.Header.Set("Content-Type", "application/json")
	cRec := httptest.NewRecorder()
	r.ServeHTTP(cRec, cReq)
	if cRec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 on contact store, got %d: %s", cRec.Code, cRec.Body.String())
	}
}
