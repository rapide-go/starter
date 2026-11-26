package controllers

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	igo "github.com/rapide-go/inertia-go"
	"github.com/rapide-go/rapide/config"
	"github.com/rapide-go/rapide/database/query"
	crypt "github.com/rapide-go/rapide/encryption"
	hash "github.com/rapide-go/rapide/hashing"
	"github.com/rapide-go/rapide/http/ctx"
	"github.com/rapide-go/rapide/http/inertia"
	"github.com/rapide-go/rapide/mail"
	"starter/app/models"
)

func (ctrl *AuthController) ShowForgotPassword(c *ctx.Ctx) error {
	return inertia.Render(c, "Auth/ForgotPassword", igo.Props{})
}

func (ctrl *AuthController) SendResetLink(c *ctx.Ctx) error {
	var in struct {
		Email string `json:"email"`
	}
	readInput(c, &in)
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if !strings.Contains(email, "@") {
		return inertia.BackWithErrors(c, map[string]string{
			"email": "Please enter a valid email address.",
		})
	}

	devLink := ""
	if user, err := query.Query[models.User]().Where("email", email).First(); err == nil {
		secret := resetSecret()
		if secret != "" {
			raw := fmt.Sprintf("%s/reset-password?email=%s", requestBaseURL(c.Request), url.QueryEscape(user.Email))
			if signed, err := crypt.SignURL(raw, secret, 30*time.Minute); err == nil {
				_ = mail.Queue(*mail.NewMessage().
					SetFrom(config.Get("mail.from_address", "noreply@rapide.test")).
					AddTo(user.Email).
					SetSubject("Reset your Rapide password").
					SetText("Reset your password within 30 minutes:\n\n" + signed))

				if config.Get("app.debug", false) {
					if parsed, err := url.Parse(signed); err == nil {
						devLink = parsed.RequestURI()
					}
				}
			}
		}
	}

	return inertia.Render(c, "Auth/ForgotPassword", igo.Props{
		"sent":    "If an account exists for that email, a password reset link has been sent.",
		"devLink": devLink,
	})
}

func (ctrl *AuthController) ShowResetPassword(c *ctx.Ctx) error {
	fullURL := requestFullURL(c.Request)
	email := strings.TrimSpace(strings.ToLower(c.Request.URL.Query().Get("email")))

	if email == "" || resetSecret() == "" || crypt.VerifyURL(fullURL, resetSecret()) != nil {
		return inertia.Render(c, "Auth/ForgotPassword", igo.Props{
			"error": "This password reset link is invalid or has expired. Please request a new one.",
		})
	}

	return inertia.Render(c, "Auth/ResetPassword", igo.Props{
		"email":     email,
		"signedURL": fullURL,
	})
}

func (ctrl *AuthController) ResetPassword(c *ctx.Ctx) error {
	var in struct {
		SignedURL            string `json:"signed_url"`
		Password             string `json:"password"`
		PasswordConfirmation string `json:"password_confirmation"`
	}
	readInput(c, &in)
	signedURL := strings.TrimSpace(in.SignedURL)

	if resetSecret() == "" || crypt.VerifyURL(signedURL, resetSecret()) != nil {
		return inertia.Render(c, "Auth/ForgotPassword", igo.Props{
			"error": "This password reset link is invalid or has expired. Please request a new one.",
		})
	}

	parsed, err := url.Parse(signedURL)
	email := ""
	if err == nil {
		email = strings.TrimSpace(strings.ToLower(parsed.Query().Get("email")))
	}
	if email == "" {
		return inertia.BackWithErrors(c, map[string]string{
			"password": "Invalid password reset link.",
		})
	}
	if len(in.Password) < 8 {
		return inertia.BackWithErrors(c, map[string]string{
			"password": "Password must be at least 8 characters.",
		})
	}
	if in.Password != in.PasswordConfirmation {
		return inertia.BackWithErrors(c, map[string]string{
			"password": "Passwords do not match.",
		})
	}

	hashed, err := hash.Make(in.Password)
	if err != nil {
		return err
	}
	if _, err := query.Query[models.User]().Where("email", email).Update(map[string]any{
		"password_hash": hashed,
	}); err != nil {
		return err
	}

	inertia.FlashSession(c, "status", "Your password has been reset. You can now sign in.")
	return inertia.Redirect(c, "/login")
}

func resetSecret() string {
	if key := config.Get("app.key", ""); key != "" {
		return key
	}
	if config.Get("app.env", "local") == "production" {
		return ""
	}
	return "dev-rapide-secret-key"
}

func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if host == "" {
		host = "localhost:8080"
	}
	return scheme + "://" + host
}

func requestFullURL(r *http.Request) string {
	return requestBaseURL(r) + r.URL.RequestURI()
}
