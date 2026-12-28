package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

// helloInput shows Huma validation: the tags are both the rules and the docs.
// Invalid requests get a 422 before the handler runs.
type helloInput struct {
	Name  string `path:"name" minLength:"2" maxLength:"32" pattern:"^[a-zA-Z0-9_]+$" doc:"Letters, numbers and _" example:"roscaelifer"`
	Lang  string `query:"lang" enum:"pt-BR,en" default:"pt-BR"`
	Times int    `query:"times" minimum:"1" maximum:"5" default:"1"`
}

type messageOutput struct {
	Body struct {
		Message string `json:"message"`
	}
}

func (s *server) registerPublic(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "health",
		Method:      http.MethodGet,
		Path:        "/health",
		Summary:     "API and database status",
		Tags:        []string{"public"},
	}, func(ctx context.Context, _ *struct{}) (*messageOutput, error) {
		pool, err := s.db.DB()
		if err == nil {
			err = pool.PingContext(ctx)
		}
		if err != nil {
			return nil, huma.Error503ServiceUnavailable("database unavailable")
		}
		out := &messageOutput{}
		out.Body.Message = "ok"
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "hello",
		Method:      http.MethodGet,
		Path:        "/hello/{name}",
		Summary:     "Validation example",
		Tags:        []string{"public"},
	}, func(_ context.Context, in *helloInput) (*messageOutput, error) {
		greeting := "Olá"
		if in.Lang == "en" {
			greeting = "Hello"
		}
		out := &messageOutput{}
		out.Body.Message = strings.TrimSpace(strings.Repeat(greeting+", "+in.Name+"! ", in.Times))
		return out, nil
	})
}
