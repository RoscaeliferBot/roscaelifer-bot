package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/disgoorg/disgo/rest"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/api"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/config"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/database"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/ratelimit"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.LoadAPI()
	if err != nil {
		logger.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to open database", slog.Any("error", err))
		os.Exit(1)
	}

	// Bot token used only over REST, to check permissions and validate IDs.
	discordClient := rest.New(rest.NewClient(cfg.BotToken,
		rest.WithHTTPClient(&http.Client{
			Timeout:   10 * time.Second,
			Transport: ratelimit.NewTransport(http.DefaultTransport, cfg.APIRESTRPS, 3, logger),
		})))
	
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.New(cfg, db, discordClient, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("API listening", slog.String("addr", cfg.Addr))
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown", slog.Any("error", err))
	}
}
