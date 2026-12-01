package config

import (
	"github.com/rapide-go/rapide"
	"github.com/rapide-go/rapide/database"
	applog "github.com/rapide-go/rapide/log"
	"github.com/rapide-go/rapide/session"
)

// AppConfig holds all starter application configuration, loaded once at startup via config.Load[AppConfig].
type AppConfig struct {
	Name     string `env:"APP_NAME" default:"Rapide"`
	Env      string `env:"APP_ENV" default:"local"`
	Debug    bool   `env:"APP_DEBUG" default:"true"`
	APIToken string `env:"API_TOKEN" default:"secret-dev-token"`
	Server   rapide.ServerConfig
	DB       database.Config
	Log      applog.Config
	Session  session.Config
}
