package config

// Mail holds transactional mailer settings.
type Mail struct {
	Mailer       string `env:"MAIL_MAILER" default:"log"`
	Host         string `env:"MAIL_HOST" default:"127.0.0.1"`
	Port         int    `env:"MAIL_PORT" default:"1025"`
	Username     string `env:"MAIL_USERNAME" default:""`
	Password     string `env:"MAIL_PASSWORD" default:""`
	FromAddress  string `env:"MAIL_FROM_ADDRESS" default:"hello@rapide.test"`
	FromName     string `env:"MAIL_FROM_NAME" default:"Rapide"`
	ResendAPIKey string `env:"RESEND_API_KEY" default:""`
}
