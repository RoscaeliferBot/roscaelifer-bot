package api

import (
	"context"
	"net/http"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/model"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/settings"
)

type meOutput struct {
	Body struct {
		// A string, because JavaScript loses precision on Discord IDs.
		ID          string  `json:"id"`
		Username    string  `json:"username"`
		GlobalName  *string `json:"global_name,omitempty"`
		Avatar      *string `json:"avatar,omitempty"`
		Description *string `json:"description,omitempty"`
	}
}

type userProfileBody struct {
	Description string         `json:"description,omitempty" maxLength:"2000" doc:"Short description shown by /about user"`
	Socials     socialSettings `json:"socials"`
}

type userProfileOutput struct {
	Body userProfileBody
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
		out.Body.ID = strconv.FormatUint(uint64(user.ID), 10)
		out.Body.Username = user.Username
		out.Body.GlobalName = user.GlobalName
		out.Body.Avatar = user.Avatar
		out.Body.Description = user.Description
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-my-profile",
		Method:      http.MethodGet,
		Path:        "/me/profile",
		Summary:     "Signed-in user description and social links",
		Tags:        []string{"users"},
		Security:    private,
	}, func(ctx context.Context, _ *struct{}) (*userProfileOutput, error) {
		profile, err := settings.LoadUserProfile(ctx, s.db, currentUser(ctx).ID)
		if err != nil {
			return nil, s.internalError(ctx, "failed to load profile", err)
		}
		return &userProfileOutput{Body: userProfileBody{
			Description: profile.Description,
			Socials:     socialSettings(profile.Socials),
		}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "set-my-profile",
		Method:      http.MethodPut,
		Path:        "/me/profile",
		Summary:     "Update your description and social links shown by /about user",
		Tags:        []string{"users"},
		Security:    private,
	}, func(ctx context.Context, in *struct{ Body userProfileBody }) (*userProfileOutput, error) {
		if err := validateSocialLinks(in.Body.Socials); err != nil {
			return nil, err
		}
		userID := currentUser(ctx).ID
		if err := settings.SaveUserProfile(ctx, s.db, userID, in.Body.Description, model.Socials(in.Body.Socials)); err != nil {
			return nil, s.internalError(ctx, "failed to save profile", err)
		}
		profile, err := settings.LoadUserProfile(ctx, s.db, userID)
		if err != nil {
			return nil, s.internalError(ctx, "failed to load profile", err)
		}
		return &userProfileOutput{Body: userProfileBody{
			Description: profile.Description,
			Socials:     socialSettings(profile.Socials),
		}}, nil
	})
}
