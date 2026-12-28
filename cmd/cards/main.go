package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/cards"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/config"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/data"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	appData, err := data.Load("data")
	if err != nil {
		logger.Error("failed to load data files", slog.Any("error", err))
		os.Exit(1)
	}

	app, err := cards.New(cfg, appData, logger)
	if err != nil {
		logger.Error("failed to initialize cards service", slog.Any("error", err))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.Start(ctx); err != nil {
		logger.Error("failed to start cards service", slog.Any("error", err))
		os.Exit(1)
	}

	logger.Info("press CTRL-C to exit")
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	app.Close(shutdownCtx)
}
