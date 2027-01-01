package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// API is the configuration of cmd/api.
type API struct {
	Addr        string `env:"API_ADDR" envDefault:":8080"`
	Environment string `env:"APP_ENV" envDefault:"development"`
	DatabaseURL string `env:"DATABASE_URL,notEmpty"`
	BotToken    string `env:"BOT_TOKEN,notEmpty"`
	APIRESTRPS  int    `env:"API_REST_RPS" envDefault:"5"`

	DiscordClientID     uint64 `env:"DISCORD_CLIENT_ID,required"`
	DiscordClientSecret string `env:"DISCORD_CLIENT_SECRET,notEmpty"`
	DiscordRedirectURL  string `env:"DISCORD_REDIRECT_URL" envDefault:"http://localhost:8080/auth/discord/callback"`

	LoginRedirect  string        `env:"LOGIN_REDIRECT"`
	AllowedOrigins []string      `env:"CORS_ALLOWED_ORIGINS" envSeparator:","`
	SessionTTL     time.Duration `env:"SESSION_TTL" envDefault:"168h"`
}

func (c API) IsProduction() bool {
	env := strings.ToLower(strings.TrimSpace(c.Environment))
	return env == "production" || env == "prod"
}

// SecureCookies is true when the API is served over HTTPS.
func (c API) SecureCookies() bool {
	return strings.HasPrefix(c.DiscordRedirectURL, "https://")
}

func LoadAPI() (*API, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env file: %w", err)
	}
	cfg, err := env.ParseAs[API]()
	if err != nil {
		return nil, fmt.Errorf("parse environment variables: %w", err)
	}
	if cfg.LoginRedirect == "" {
		if cfg.IsProduction() {
			return nil, errors.New("LOGIN_REDIRECT is required in production")
		}
		cfg.LoginRedirect = "/docs"
	}
	if len(cfg.AllowedOrigins) == 0 && !cfg.IsProduction() {
		cfg.AllowedOrigins = []string{"http://localhost:3000"}
	}
	for i, origin := range cfg.AllowedOrigins {
		cfg.AllowedOrigins[i] = strings.TrimRight(strings.TrimSpace(origin), "/")
	}
	return &cfg, nil
}
