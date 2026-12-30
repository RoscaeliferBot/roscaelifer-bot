// Package api is the HTTP API: routes, authentication and documentation.
package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/disgoorg/disgo/oauth2"
	"github.com/disgoorg/snowflake/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/config"
)

type server struct {
	cfg     *config.API
	db      *gorm.DB
	discord Discord
	oauth   *oauth2.Client
	logger  *slog.Logger
}

// New builds the HTTP handler. oauthOpts lets tests replace Discord.
func New(cfg *config.API, db *gorm.DB, discordRest Discord, logger *slog.Logger, oauthOpts ...oauth2.ConfigOpt) http.Handler {
	s := &server{
		cfg:     cfg,
		db:      db,
		discord: discordRest,
		logger:  logger,
		oauth: oauth2.New(snowflake.ID(cfg.DiscordClientID), cfg.DiscordClientSecret,
			append([]oauth2.ConfigOpt{oauth2.WithLogger(logger)}, oauthOpts...)...),
	}
	
	router := chi.NewRouter()
	router.Use(middleware.Recoverer)
	// Refuses state-changing requests coming from other sites (CSRF).
	router.Use(http.NewCrossOriginProtection().Handler)

	humaCfg := huma.DefaultConfig("Roscaelifer API", "1.0.0")
	if cfg.IsProduction() {
		humaCfg.OpenAPIPath = ""
		humaCfg.DocsPath = ""
		humaCfg.SchemasPath = ""
	} else {
		humaCfg.DocsRenderer = huma.DocsRendererScalar
		router.Get("/swagger", swaggerUI)
	}
	humaCfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		securityName: {Type: "apiKey", In: "cookie", Name: sessionCookie},
	}
	api := humachi.New(router, humaCfg)

	api.UseMiddleware(s.authenticate(api))

	s.registerPublic(api)
	s.registerAuth(api)
	s.registerUsers(api)
	s.registerNotes(api)
	s.registerSettings(api)
	return router
}

// private marks an operation as requiring a signed-in user.
var private = []map[string][]string{{securityName: {}}}

// internalError logs the cause and hides it from the client.
func (s *server) internalError(ctx context.Context, msg string, err error) error {
	s.logger.ErrorContext(ctx, msg, slog.Any("error", err))
	return huma.Error500InternalServerError(msg)
}
