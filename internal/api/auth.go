package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/oauth2"
	"github.com/disgoorg/disgo/rest"
	"gorm.io/gorm/clause"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/model"
)

const stateCookie = "oauth_state"

type redirectOutput struct {
	Location  string        `header:"Location"`
	SetCookie []http.Cookie `header:"Set-Cookie"`
}

type callbackInput struct {
	Code        string `query:"code" doc:"Authorization code sent by Discord"`
	State       string `query:"state"`
	Error       string `query:"error" doc:"Set when the user cancels"`
	StateCookie string `cookie:"oauth_state"`
}

type logoutInput struct {
	Session string `cookie:"session"`
}

type logoutOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
}

func (s *server) registerAuth(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID:   "discord-login",
		Method:        http.MethodGet,
		Path:          "/auth/discord/login",
		Summary:       "Sign in with Discord (open in the browser)",
		Tags:          []string{"auth"},
		DefaultStatus: http.StatusFound,
	}, func(ctx context.Context, _ *struct{}) (*redirectOutput, error) {
		url, state := s.oauth.GenerateAuthorizationURLState(oauth2.AuthorizationURLParams{
			RedirectURI: s.cfg.DiscordRedirectURL,
			Scopes:      []discord.OAuth2Scope{discord.OAuth2ScopeIdentify, discord.OAuth2ScopeGuilds},
		})
		// Ties the state to this browser.
		return &redirectOutput{Location: url, SetCookie: []http.Cookie{s.cookie(stateCookie, state, 600)}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "discord-callback",
		Method:        http.MethodGet,
		Path:          "/auth/discord/callback",
		Summary:       "OAuth2 callback used by Discord",
		Tags:          []string{"auth"},
		DefaultStatus: http.StatusFound,
	}, s.discordCallback)

	huma.Register(api, huma.Operation{
		OperationID:   "logout",
		Method:        http.MethodPost,
		Path:          "/auth/logout",
		Summary:       "End the current session",
		Tags:          []string{"auth"},
		Security:      private,
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *logoutInput) (*logoutOutput, error) {
		if err := s.db.WithContext(ctx).Where("token_hash = ?", hashToken(in.Session)).Delete(&model.Session{}).Error; err != nil {
			return nil, s.internalError(ctx, "failed to sign out", err)
		}
		return &logoutOutput{SetCookie: s.cookie(sessionCookie, "", -1)}, nil
	})
}

func (s *server) discordCallback(ctx context.Context, in *callbackInput) (*redirectOutput, error) {
	if in.Error != "" {
		return nil, huma.Error400BadRequest("login cancelled")
	}
	if in.Code == "" || in.State == "" || in.State != in.StateCookie {
		return nil, huma.Error400BadRequest("invalid login request; start again at /auth/discord/login")
	}

	discordSession, _, err := s.oauth.StartSession(in.Code, in.State, rest.WithCtx(ctx))
	if err != nil {
		return nil, huma.Error400BadRequest("Discord refused the login; start again")
	}
	discordUser, err := s.oauth.GetUser(discordSession, rest.WithCtx(ctx))
	if err != nil {
		return nil, s.internalError(ctx, "failed to fetch Discord user", err)
	}

	user := model.User{
		ID:         model.Snowflake(discordUser.ID),
		Username:   discordUser.Username,
		GlobalName: discordUser.GlobalName,
		Avatar:     discordUser.Avatar,
	}
	err = s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"username", "global_name", "avatar", "updated_at"}),
	}).Create(&user).Error
	if err != nil {
		return nil, s.internalError(ctx, "failed to save user", err)
	}

	token, err := s.createSession(ctx, user.ID, discordSession)
	if err != nil {
		return nil, s.internalError(ctx, "failed to create session", err)
	}

	return &redirectOutput{
		Location: s.cfg.LoginRedirect,
		SetCookie: []http.Cookie{
			s.cookie(sessionCookie, token, int(s.cfg.SessionTTL.Seconds())),
			s.cookie(stateCookie, "", -1),
		},
	}, nil
}
