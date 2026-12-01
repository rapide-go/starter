package handlers

import (
	"net/http"
	"strings"
	"time"

	igo "github.com/rapide-go/inertia-go"
	"github.com/rapide-go/rapide/database"
	"github.com/rapide-go/rapide/http/inertia"
)

// Contact handles the contact form page and submissions.
type Contact struct {
	DB *database.DB
}

func (h *Contact) Show(w http.ResponseWriter, r *http.Request) error {
	return inertia.Render(w, r, "Contact", igo.Props{})
}

func (h *Contact) Store(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var in struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Message string `json:"message"`
	}
	if err := decodeInput(r, &in); err != nil {
		return err
	}
	if in.Name == "" && r.FormValue("name") != "" {
		in.Name = r.FormValue("name")
		in.Email = r.FormValue("email")
		in.Message = r.FormValue("message")
	}

	name := strings.TrimSpace(in.Name)
	email := strings.TrimSpace(in.Email)
	msg := strings.TrimSpace(in.Message)
	if len(name) < 2 || !strings.Contains(email, "@") || len(msg) < 5 {
		return inertia.BackWithErrors(w, r, map[string]string{
			"general": "Please provide your name, valid email, and a message (5+ chars).",
		})
	}

	now := time.Now().UTC()
	if _, err := h.DB.Exec(ctx,
		`INSERT INTO contacts (name, email, subject, message, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		name, email, "Contact Form", msg, now, now,
	); err != nil {
		return err
	}

	inertia.FlashSession(ctx, "status", "Thanks "+name+" — we received your message!")
	return inertia.Redirect(w, r, "/contact")
}
