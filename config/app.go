package config

// App holds core application settings.
type App struct {
	Name           string `env:"APP_NAME" default:"Rapide"`
	Env            string `env:"APP_ENV" default:"local"`
	URL            string `env:"APP_URL" default:"http://localhost:8080"`
	Port           int    `env:"APP_PORT" default:"8080"`
	Debug          bool   `env:"APP_DEBUG" default:"true"`
	Key            string `env:"APP_KEY" default:""`
	Locale         string `env:"APP_LOCALE" default:"en"`
	FallbackLocale string `env:"APP_FALLBACK_LOCALE" default:"en"`
}
