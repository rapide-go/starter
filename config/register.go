package config

import (
	"github.com/rapide-go/rapide"
	"github.com/rapide-go/rapide/config"
)

func init() {
	rapide.RegisterConfig(All()...)
}

// All returns the full list of typed configuration sections to bind at boot.
func All() []config.Binder {
	return []config.Binder{
		config.Section[App]("app"),
		config.Section[Auth]("auth"),
		config.Section[Cache]("cache"),
		config.Section[Database]("database"),
		config.Section[Filesystems]("filesystems"),
		config.Section[Logging]("logging"),
		config.Section[Mail]("mail"),
		config.Section[Queue]("queue"),
		config.Section[Services]("services"),
		config.Section[Session]("session"),
	}
}
