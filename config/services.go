package config

// Services holds third-party OAuth2 (Socialite) and API credentials.
type Services struct {
	GitHubClientID     string `env:"GITHUB_CLIENT_ID" default:""`
	GitHubClientSecret string `env:"GITHUB_CLIENT_SECRET" default:""`
	GitHubRedirectURI  string `env:"GITHUB_REDIRECT_URI" default:""`

	GoogleClientID     string `env:"GOOGLE_CLIENT_ID" default:""`
	GoogleClientSecret string `env:"GOOGLE_CLIENT_SECRET" default:""`
	GoogleRedirectURI  string `env:"GOOGLE_REDIRECT_URI" default:""`

	DiscordClientID     string `env:"DISCORD_CLIENT_ID" default:""`
	DiscordClientSecret string `env:"DISCORD_CLIENT_SECRET" default:""`
	DiscordRedirectURI  string `env:"DISCORD_REDIRECT_URI" default:""`
}
