package api

import (
	"context"
	"net/http"
	"strconv"

	"github.com/danielgtaylor/huma/v2"
)

type meOutput struct {
	Body struct {
		// A string, because JavaScript loses precision on Discord IDs.
		ID         string  `json:"id"`
		Username   string  `json:"username"`
		GlobalName *string `json:"global_name,omitempty"`
		Avatar     *string `json:"avatar,omitempty"`
	}
}

func (s *server) registerUsers(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "me",
		Method:      http.MethodGet,
		Path:        "/me",
		Summary:     "Signed-in user",
		Tags:        []string{"users"},
		Security:    private,
	}, func(ctx context.Context, _ *struct{}) (*meOutput, error) {
		user := currentUser(ctx)
		out := &meOutput{}
		out.Body.ID = strconv.FormatInt(user.ID, 10)
		out.Body.Username = user.Username
		out.Body.GlobalName = user.GlobalName
		out.Body.Avatar = user.Avatar
		return out, nil
	})
}
