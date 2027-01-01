package api

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/config"
)

// These routes do not touch the database.
func TestRoutesWithoutDatabase(t *testing.T) {
	h := New(&config.API{DiscordClientID: 1, DiscordClientSecret: "x"}, nil, nil, slog.New(slog.DiscardHandler))

	for path, want := range map[string]int{
		"/hello/ana?lang=en&times=2":         http.StatusOK,
		"/hello/a":                           http.StatusUnprocessableEntity,
		"/hello/ana?times=9":                 http.StatusUnprocessableEntity,
		"/me":                                  http.StatusUnauthorized,
		"/me/profile":                          http.StatusUnauthorized,
		"/guilds/12345678901234567/essentials": http.StatusUnauthorized,
		"/docs":                              http.StatusOK,
		"/swagger":                           http.StatusOK,
		"/openapi.json":                      http.StatusOK,
		"/openapi.yaml":                      http.StatusOK,
		"/auth/discord/login":                http.StatusFound,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("%s: got %d, want %d (%s)", path, rec.Code, want, strings.TrimSpace(rec.Body.String()))
		}
	}
}

func TestDocsDisabledInProduction(t *testing.T) {
	h := New(&config.API{
		Environment:         "production",
		DiscordClientID:     1,
		DiscordClientSecret: "x",
	}, nil, nil, slog.New(slog.DiscardHandler))

	for _, path := range []string{
		"/docs",
		"/swagger",
		"/openapi.json",
		"/openapi.yaml",
		"/schemas",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: got %d, want %d", path, rec.Code, http.StatusNotFound)
		}
	}
}
