package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/disgoorg/disgo/rest"
)

// helloInput shows Huma validation: the tags are both the rules and the docs.
// Invalid requests get a 422 before the handler runs.
type helloInput struct {
	Name  string `path:"name" minLength:"2" maxLength:"32" pattern:"^[a-zA-Z0-9_]+$" doc:"Letters, numbers and _" example:"roscaelifer"`
	Lang  string `query:"lang" enum:"pt-BR,en" default:"pt-BR"`
	Times int    `query:"times" minimum:"1" maximum:"5" default:"1"`
}

type helthOutput struct {
	Body struct {
		Message string `json:"message"`
	}
}

type infoOutput struct {
	Body struct {
		GuildsCount     int `json:"guilds_count"`
		GlobalCmdsCount int `json:"global_commands_count"`
	}
}

func (s *server) registerPublic(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "health",
		Method:      http.MethodGet,
		Path:        "/health",
		Summary:     "API and database status",
		Tags:        []string{"public"},
	}, func(ctx context.Context, _ *struct{}) (*helthOutput, error) {
		pool, err := s.db.DB()
		if err == nil {
			err = pool.PingContext(ctx)
		}
		if err != nil {
			return nil, huma.Error503ServiceUnavailable("database unavailable")
		}
		out := &helthOutput{}
		out.Body.Message = "ok"
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "info",
		Method:      http.MethodGet,
		Path:        "/bot-info",
		Summary:     "Bot information",
		Tags:        []string{"public"},
		Errors:      []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusMethodNotAllowed, http.StatusTooManyRequests, http.StatusBadGateway, http.StatusInternalServerError},
	}, func(_ context.Context, _ *struct{}) (*infoOutput, error) {
		var restErr *rest.Error
		app, err := s.discord.GetCurrentApplication()
		if errors.As(err, &restErr) {
			status := restErr.Response.StatusCode
			msg := restErr.Message
			if msg == "" {
				msg = restErr.Error()
			}

			return nil, huma.NewError(status, msg)
		}
		globalCmds, err := s.discord.GetGlobalCommands(app.ID, false)
		if errors.As(err, &restErr) {
			status := restErr.Response.StatusCode
			msg := restErr.Message
			if msg == "" {
				msg = restErr.Error()
			}

			return nil, huma.NewError(status, msg)
		}
		cmdLen := len(globalCmds)
		guildLen := 0
		if app.ApproximateGuildCount != nil {
			guildLen = *app.ApproximateGuildCount
		}

		out := &infoOutput{}
		out.Body.GuildsCount = guildLen
		out.Body.GlobalCmdsCount = cmdLen
		return out, nil
	})
}
