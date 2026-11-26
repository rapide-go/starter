package config

import "time"

// Cache holds cache driver and default TTL settings.
type Cache struct {
	Driver string        `env:"CACHE_DRIVER" default:"memory"`
	TTL    time.Duration `env:"CACHE_TTL" default:"5m"`
}
