package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	BotToken    string `env:"BOT_TOKEN,notEmpty"`
	DatabaseURL string `env:"DATABASE_URL,notEmpty"`

	// Requests per second for each service. Discord allows 50 per bot.
	BotRESTRPS   int `env:"BOT_REST_RPS" envDefault:"30"`
	CardsRESTRPS int `env:"CARDS_REST_RPS" envDefault:"8"`

	CardsQueueSize int           `env:"CARDS_QUEUE_SIZE" envDefault:"200"`
	CardsInterval  time.Duration `env:"CARDS_INTERVAL" envDefault:"1200ms"`
	CardsMaxAge    time.Duration `env:"CARDS_MAX_AGE" envDefault:"10m"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env file: %w", err)
	}

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return nil, fmt.Errorf("parse environment variables: %w", err)
	}

	return &cfg, nil
}
