package config

// Filesystems holds storage disk and S3-compatible bucket settings.
type Filesystems struct {
	Disk       string `env:"FILESYSTEM_DISK" default:"local"`
	Root       string `env:"FILESYSTEM_ROOT" default:"storage/app"`
	S3Bucket   string `env:"S3_BUCKET" default:""`
	S3Region   string `env:"S3_REGION" default:"us-east-1"`
	S3Endpoint string `env:"S3_ENDPOINT" default:""`
}
