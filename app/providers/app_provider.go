package providers

import (
	"github.com/rapide-go/rapide/auth/gate"
	"github.com/rapide-go/rapide/cache"
	"github.com/rapide-go/rapide/database/query"
	"github.com/rapide-go/rapide/events"
	"github.com/rapide-go/rapide/foundation"
	"github.com/rapide-go/rapide/queue"
	appevents "starter/app/events"
	"starter/app/jobs"
	"starter/app/models"
)

// AppProvider provides a clean, idiomatic Go API.
// Register container bindings in Register() and wire observers, listeners & gates in Boot().
type AppProvider struct {
	foundation.BaseProvider
}

func (AppProvider) Boot(app *foundation.App) error {
	// Register authorization gates
	gate.Define("delete-post", func(u models.User, p models.Post) bool {
		return u.ID == p.UserID
	})

	// Register model observers (automatic cache invalidation)
	query.Observe(query.Observer[models.Post]{
		Created: func(_ *models.Post) { cache.Forget("blog:posts:index") },
		Updated: func(_ int64) { cache.Forget("blog:posts:index") },
		Deleted: func(_ int64) { cache.Forget("blog:posts:index") },
	})

	// Register event listeners
	events.Listen(func(e appevents.UserRegistered) {
		_ = queue.Dispatch(jobs.SendWelcomeEmail{
			Email: e.User.Email,
			Name:  e.User.Name,
		})
	})
	return nil
}
