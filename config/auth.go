package config

import "time"

// Auth holds authentication, Sanctum token, and email verification settings.
type Auth struct {
	Guard           string        `env:"AUTH_GUARD" default:"web"`
	SanctumTokenTTL time.Duration `env:"SANCTUM_TOKEN_TTL" default:"720h"`
	VerifyLinkTTL   time.Duration `env:"AUTH_VERIFY_TTL" default:"1h"`
}
