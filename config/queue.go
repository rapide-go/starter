package config

import "time"

// Queue holds background job queue driver and worker pool settings.
type Queue struct {
	Connection   string        `env:"QUEUE_CONNECTION" default:"sync"`
	Workers      int           `env:"QUEUE_WORKERS" default:"4"`
	Buffer       int           `env:"QUEUE_BUFFER" default:"256"`
	PollInterval time.Duration `env:"QUEUE_POLL_INTERVAL" default:"250ms"`
}
