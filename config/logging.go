package config

// Logging holds structured log channel and level settings.
type Logging struct {
	Channel string `env:"LOG_CHANNEL" default:"text"`
	Level   string `env:"LOG_LEVEL" default:"info"`
	Path    string `env:"LOG_PATH" default:"storage/logs/rapide.log"`
}
