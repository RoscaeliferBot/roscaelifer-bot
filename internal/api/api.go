// Package api is the HTTP API: routes, authentication and documentation.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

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
	router.Use(corsMiddleware(cfg.AllowedOrigins))
	// Refuses state-changing requests coming from untrusted sites (CSRF).
	cop := http.NewCrossOriginProtection()
	for _, origin := range cfg.AllowedOrigins {
		if origin == "" {
			continue
		}
		if err := cop.AddTrustedOrigin(origin); err != nil {
			logger.Warn("invalid CORS allowed origin for CSRF protection", slog.String("origin", origin), slog.Any("error", err))
		}
	}
	router.Use(cop.Handler)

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
	s.registerEssentials(api)
	return router
}

// corsMiddleware allows cross-origin requests (with credentials) from the configured origins.
func corsMiddleware(origins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(origins))
	for _, o := range origins {
		if trimmed := strings.TrimRight(strings.TrimSpace(o), "/"); trimmed != "" {
			allowed[trimmed] = struct{}{}
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := strings.TrimRight(r.Header.Get("Origin"), "/")
			if origin != "" {
				if _, ok := allowed[origin]; ok {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Set("Access-Control-Allow-Credentials", "true")
					w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
					w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept")
					w.Header().Add("Vary", "Origin")
				}
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// private marks an operation as requiring a signed-in user.
var private = []map[string][]string{{securityName: {}}}

// internalError logs the cause and hides it from the client.
func (s *server) internalError(ctx context.Context, msg string, err error) error {
	s.logger.ErrorContext(ctx, msg, slog.Any("error", err))
	return huma.Error500InternalServerError(msg)
}
