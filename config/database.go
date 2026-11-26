package config

// Database holds database connection settings.
type Database struct {
	Driver string `env:"DB_DRIVER" default:"sqlite"`
	DSN    string `env:"DB_DSN" default:"storage/database.sqlite"`
}
