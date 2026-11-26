package controllers

import (
	"strings"

	igo "github.com/rapide-go/inertia-go"
	"github.com/rapide-go/rapide/database/query"
	"github.com/rapide-go/rapide/http/ctx"
	"github.com/rapide-go/rapide/http/inertia"
	"starter/app/models"
)

// Contact is the default ContactController instance for route registration.
var Contact = &ContactController{}

// ContactController handles the public /contact inquiry form backed by SQLite.
type ContactController struct{}

func NewContactController() *ContactController { return &ContactController{} }

func (ctrl *ContactController) Show(c *ctx.Ctx) error {
	return inertia.Render(c, "Contact", igo.Props{})
}

func (ctrl *ContactController) Store(c *ctx.Ctx) error {
	var in struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Subject string `json:"subject"`
		Message string `json:"message"`
	}
	readInput(c, &in)
	name := strings.TrimSpace(in.Name)
	email := strings.TrimSpace(strings.ToLower(in.Email))
	subject := strings.TrimSpace(in.Subject)
	message := strings.TrimSpace(in.Message)

	if len(name) < 2 || !strings.Contains(email, "@") || len(subject) < 3 || len(message) < 10 {
		return inertia.BackWithErrors(c, map[string]string{
			"message": "Please fill in your name, a valid email, a subject (3+ chars), and a message (10+ chars).",
		})
	}

	if _, err := query.Query[models.Contact]().Create(models.Contact{
		Name:    name,
		Email:   email,
		Subject: subject,
		Message: message,
	}); err != nil {
		return err
	}

	inertia.FlashSession(c, "status", "Thanks for reaching out! Your message has been saved.")
	return inertia.Redirect(c, "/contact")
}
