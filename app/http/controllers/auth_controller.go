package controllers

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"

	igo "github.com/rapide-go/inertia-go"
	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/database/query"
	"github.com/rapide-go/rapide/events"
	hash "github.com/rapide-go/rapide/hashing"
	"github.com/rapide-go/rapide/http/ctx"
	"github.com/rapide-go/rapide/http/inertia"
	appevents "starter/app/events"
	"starter/app/models"
)

// Auth is the default AuthController instance for route registration.
var Auth = &AuthController{}

// AuthController handles stateful web registration, login, and logout.
type AuthController struct{}

func NewAuthController() *AuthController { return &AuthController{} }

func (ctrl *AuthController) ShowLogin(c *ctx.Ctx) error {
	return inertia.Render(c, "Auth/Login", igo.Props{})
}

func (ctrl *AuthController) Login(c *ctx.Ctx) error {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	readInput(c, &in)
	email := strings.TrimSpace(strings.ToLower(in.Email))

	user, err := query.Query[models.User]().Where("email", email).First()
	if err != nil || !hash.Check(in.Password, user.PasswordHash) {
		return inertia.BackWithErrors(c, map[string]string{
			"email": "Invalid email or password.",
		})
	}

	// Transparently upgrade password hashes if PBKDF2 cost has increased.
	if hash.NeedsRehash(user.PasswordHash) {
		if upgraded, err := hash.Make(in.Password); err == nil {
			_, _ = query.Query[models.User]().Where("id", user.ID).Update(map[string]any{
				"password_hash": upgraded,
			})
		}
	}

	if err := auth.Login(c, user.ID); err != nil {
		return err
	}
	inertia.FlashSession(c, "status", "Welcome back, "+user.Name+"!")
	return inertia.Redirect(c, "/dashboard")
}

func (ctrl *AuthController) ShowRegister(c *ctx.Ctx) error {
	return inertia.Render(c, "Auth/Register", igo.Props{})
}

func (ctrl *AuthController) Register(c *ctx.Ctx) error {
	var in struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	readInput(c, &in)
	name := strings.TrimSpace(in.Name)
	email := strings.TrimSpace(strings.ToLower(in.Email))

	if len(name) < 2 || !strings.Contains(email, "@") || len(in.Password) < 8 {
		return inertia.BackWithErrors(c, map[string]string{
			"email": "Please provide a valid name, email, and password (8+ chars).",
		})
	}

	if exists, _ := query.Query[models.User]().Where("email", email).Exists(); exists {
		return inertia.BackWithErrors(c, map[string]string{
			"email": "An account with that email already exists.",
		})
	}

	hashed, err := hash.Make(in.Password)
	if err != nil {
		return err
	}

	user, err := query.Query[models.User]().Create(models.User{
		Name:         name,
		Email:        email,
		PasswordHash: hashed,
	})
	if err != nil {
		return err
	}

	events.Dispatch(appevents.UserRegistered{User: user})
	_ = auth.Login(c, user.ID)
	inertia.FlashSession(c, "status", "Account created — welcome to Rapide!")
	return inertia.Redirect(c, "/dashboard")
}

func (ctrl *AuthController) Logout(c *ctx.Ctx) error {
	auth.Logout(c)
	return inertia.Redirect(c, "/")
}

// readInput decodes bounded application/json (Inertia useForm) or falls back to form fields.
func readInput(c *ctx.Ctx, dst any) {
	ct := c.Request.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		body := http.MaxBytesReader(c.Writer, c.Request.Body, ctx.MaxBodyBytes)
		_ = json.NewDecoder(body).Decode(dst)
		return
	}
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return
	}
	s := v.Elem()
	t := s.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Type.Kind() != reflect.String {
			continue
		}
		key := f.Tag.Get("json")
		if key == "" {
			key = strings.ToLower(f.Name)
		}
		s.Field(i).SetString(c.Request.FormValue(key))
	}
}
