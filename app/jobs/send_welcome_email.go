package jobs

import (
	"context"

	"github.com/rapide-go/rapide/mail"
)

// SendWelcomeEmail runs in Rapide's in-process goroutine worker pool.
type SendWelcomeEmail struct {
	Email string
	Name  string
}

func (j SendWelcomeEmail) Handle(ctx context.Context) error {
	return mail.Send(ctx, *mail.NewMessage().
		SetFrom("noreply@rapide.dev").
		AddTo(j.Email).
		SetSubject("Welcome to Rapide, " + j.Name + "!").
		SetText("Hi " + j.Name + ",\n\nYour Rapide account is ready. Head to /dashboard to get started."))
}
