package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	igo "github.com/rapide-go/inertia-go"
	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/database"
	hashing "github.com/rapide-go/rapide/hashing"
	"github.com/rapide-go/rapide/http/inertia"
	"github.com/rapide-go/rapide/mail"
	"github.com/rapide-go/rapide/queue"
	"starter/app/models"
)

// Auth handles stateful session authentication (login, register, logout).
type Auth struct {
	DB     *database.DB
	Queue  *queue.Pool
	Mailer mail.Mailer
	Logger *slog.Logger
}

func (h *Auth) ShowLogin(w http.ResponseWriter, r *http.Request) error {
	return inertia.Render(w, r, "Auth/Login", igo.Props{})
}

func (h *Auth) Login(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeInput(r, &in); err != nil {
		return err
	}
	if in.Email == "" && r.FormValue("email") != "" {
		in.Email = r.FormValue("email")
		in.Password = r.FormValue("password")
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	user, err := h.DB.One[models.User](ctx, `SELECT id, name, email, password_hash FROM users WHERE email = ? AND deleted_at IS NULL LIMIT 1`, email)
	if err != nil || !hashing.Check(in.Password, user.PasswordHash) {
		return inertia.BackWithErrors(w, r, map[string]string{
			"email": "Invalid email or password.",
		})
	}

	if err := auth.Login(ctx, user.ID); err != nil {
		return err
	}
	inertia.FlashSession(ctx, "status", "Welcome back, "+user.Name+"!")
	return inertia.Redirect(w, r, "/dashboard")
}

func (h *Auth) ShowRegister(w http.ResponseWriter, r *http.Request) error {
	return inertia.Render(w, r, "Auth/Register", igo.Props{})
}

func (h *Auth) Register(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var in struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeInput(r, &in); err != nil {
		return err
	}
	if in.Name == "" && r.FormValue("name") != "" {
		in.Name = r.FormValue("name")
		in.Email = r.FormValue("email")
		in.Password = r.FormValue("password")
	}

	name := strings.TrimSpace(in.Name)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if len(name) < 2 || !strings.Contains(email, "@") || len(in.Password) < 6 {
		return inertia.BackWithErrors(w, r, map[string]string{
			"general": "Name (2+ chars), valid email, and password (6+ chars) are required.",
		})
	}

	_, err := h.DB.One[int64](ctx, `SELECT id FROM users WHERE email = ? LIMIT 1`, email)
	if err == nil {
		return inertia.BackWithErrors(w, r, map[string]string{
			"email": "An account with that email already exists.",
		})
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	hash, err := hashing.Make(in.Password)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	res, err := h.DB.Exec(ctx,
		`INSERT INTO users (name, email, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, email, hash, now, now,
	)
	if err != nil {
		return err
	}
	userID, _ := res.LastInsertId()

	if err := auth.Login(ctx, userID); err != nil {
		return err
	}

	if h.Queue != nil && h.Mailer != nil {
		_ = h.Queue.Push(queue.JobFunc(func(jobCtx context.Context) error {
			return h.Mailer.Send(jobCtx, mail.Message{
				To:      []string{email},
				Subject: "Welcome to Rapide, " + name + "!",
				Text:    "Thanks for signing up.",
			})
		}))
	}

	inertia.FlashSession(ctx, "status", "Account created — welcome, "+name+"!")
	return inertia.Redirect(w, r, "/dashboard")
}

func (h *Auth) Logout(w http.ResponseWriter, r *http.Request) error {
	auth.Logout(r.Context())
	inertia.FlashSession(r.Context(), "status", "You have been signed out.")
	return inertia.Redirect(w, r, "/")
}
