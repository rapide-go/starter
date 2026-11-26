package bootstrap

import (
	"fmt"

	"github.com/rapide-go/rapide/foundation"
	"github.com/rapide-go/rapide/http/inertia"
	applog "github.com/rapide-go/rapide/log"
	"github.com/rapide-go/rapide/queue"
	"starter/app/providers"
	"starter/public"
)

// Providers returns application service providers and any framework provider overrides
// .
// Any framework provider listed here replaces its built-in default by type.
func Providers() []foundation.Provider {
	return []foundation.Provider{
		// Override default queue provider with an extra "emails" pool & failure logger
		queue.Provider{
			Queues: map[string]queue.PoolConfig{
				"emails": {Workers: 2, Buffer: 128},
			},
			OnFailed: func(job queue.Job, err error) {
				applog.Error("queue: job moved to dead-letter", "job", fmt.Sprintf("%T", job), "error", err)
			},
		},

		// Application providers
		inertia.Provider{ManifestFS: public.BuildFS, Watch: true},
		providers.AppProvider{},
	}
}
