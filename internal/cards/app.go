// Package cards is the service that handles the member events which produce
// cards. It has its own gateway connection and only queues work in listeners.
package cards

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/gateway"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/cards/queue"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/cards/render"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/config"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/ratelimit"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/settings"
)

type App struct {
	client   *bot.Client
	renderer *render.Service
	queue    *queue.Queue
	settings settings.Reader
	logger   *slog.Logger
}

func New(cfg *config.Config, store settings.Reader, logger *slog.Logger) (*App, error) {
	renderer, err := render.NewService("assets", logger)
	if err != nil {
		return nil, fmt.Errorf("initialize card renderer: %w", err)
	}

	a := &App{renderer: renderer, settings: store, logger: logger}

	a.client, err = disgo.New(cfg.BotToken,
		bot.WithLogger(logger),
		ratelimit.Option(cfg.CardsRESTRPS, 4, logger),
		bot.WithGatewayConfigOpts(
			gateway.WithIntents(
				gateway.IntentGuilds,
				gateway.IntentGuildMembers,
				gateway.IntentGuildModeration,
			),
		),
		bot.WithCacheConfigOpts(cache.WithCaches(cache.FlagGuilds)),
		bot.WithEventListeners(a.listener()),
	)
	if err != nil {
		return nil, fmt.Errorf("create discord client: %w", err)
	}

	a.queue = queue.New(queue.Config{
		Size:      cfg.CardsQueueSize,
		Interval:  cfg.CardsInterval,
		MaxAge:    cfg.CardsMaxAge,
		DedupTTL:  30 * time.Second,
		Timeout:   30 * time.Second,
		Attempts:  3,
		Backoff:   2 * time.Second,
		Retryable: retryable,
	}, logger)

	return a, nil
}

func (a *App) Start(ctx context.Context) error {
	if err := a.client.OpenGateway(ctx); err != nil {
		return fmt.Errorf("open gateway: %w", err)
	}
	a.logger.Info("cards service started")
	return nil
}

// Close stops receiving events, drains the queue and then closes REST.
func (a *App) Close(ctx context.Context) {
	a.client.Gateway.Close(ctx)
	a.queue.Shutdown(ctx)
	a.client.Close(ctx)
	a.logger.Info("cards service stopped")
}
