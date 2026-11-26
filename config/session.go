package config

import "time"

// Session holds HTTP session driver and cookie settings.
type Session struct {
	Driver   string        `env:"SESSION_DRIVER" default:"memory"`
	Cookie   string        `env:"SESSION_COOKIE" default:"rapide_session"`
	Lifetime time.Duration `env:"SESSION_LIFETIME" default:"2h"`
	Table    string        `env:"SESSION_TABLE" default:"sessions"`
}
