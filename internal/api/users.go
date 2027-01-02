package api

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/oauth2"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"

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

type userGuild struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Icon       *string `json:"icon,omitempty"`
	Owner      bool    `json:"owner"`
	BotInGuild bool    `json:"bot_in_guild"`
}

type userGuildsOutput struct {
	Body []userGuild
}

func filterManageableGuilds(guilds []discord.OAuth2Guild) []discord.OAuth2Guild {
	out := make([]discord.OAuth2Guild, 0, len(guilds))
	for _, g := range guilds {
		if !g.Owner && !g.Permissions.Has(discord.PermissionAdministrator) {
			continue
		}
		out = append(out, g)
	}
	return out
}

func minMaxGuildID(guilds []discord.OAuth2Guild) (minID, maxID snowflake.ID) {
	minID = guilds[0].ID
	maxID = guilds[0].ID
	for _, g := range guilds[1:] {
		if g.ID < minID {
			minID = g.ID
		}
		if g.ID > maxID {
			maxID = g.ID
		}
	}
	return minID, maxID
}

// botGuildIDsInRange fetches only the bot's guilds between minID and maxID (inclusive).
func (s *server) botGuildIDsInRange(ctx context.Context, minID, maxID snowflake.ID) (map[snowflake.ID]struct{}, error) {
	const pageLimit = 200
	after := snowflake.ID(0)
	if minID > 0 {
		after = minID - 1
	}

	botIDs := make(map[snowflake.ID]struct{})
	for {
		page, err := s.discord.GetCurrentUserGuilds("", 0, after, pageLimit, 0, false, rest.WithCtx(ctx))
		if err != nil {
			return nil, err
		}
		if len(page) == 0 {
			break
		}

		lastID := after
		for _, g := range page {
			if g.ID > lastID {
				lastID = g.ID
			}
			if g.ID >= minID && g.ID <= maxID {
				botIDs[g.ID] = struct{}{}
			}
		}

		if len(page) < pageLimit || lastID >= maxID || lastID == after {
			break
		}
		after = lastID
	}
	return botIDs, nil
}

func toUserGuilds(guilds []discord.OAuth2Guild, botGuildIDs map[snowflake.ID]struct{}) []userGuild {
	out := make([]userGuild, 0, len(guilds))
	for _, g := range guilds {
		_, inGuild := botGuildIDs[g.ID]
		out = append(out, userGuild{
			ID:         strconv.FormatUint(uint64(g.ID), 10),
			Name:       g.Name,
			Icon:       g.Icon,
			Owner:      g.Owner,
			BotInGuild: inGuild,
		})
	}
	return out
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

	huma.Register(api, huma.Operation{
		OperationID: "get-my-guilds",
		Method:      http.MethodGet,
		Path:        "/me/guilds",
		Summary:     "Servers where the signed-in user is owner or administrator",
		Tags:        []string{"users"},
		Security:    private,
		Errors:      []int{http.StatusUnauthorized},
	}, func(ctx context.Context, _ *struct{}) (*userGuildsOutput, error) {
		sess := currentSession(ctx)
		if sess.DiscordAccessToken == "" || (sess.DiscordTokenExpiresAt != nil && time.Now().After(*sess.DiscordTokenExpiresAt)) {
			return nil, huma.Error401Unauthorized("Discord session expired; sign in again at /auth/discord/login")
		}

		oauthSess := oauth2.Session{
			AccessToken:  sess.DiscordAccessToken,
			RefreshToken: sess.DiscordRefreshToken,
			Scopes:       []discord.OAuth2Scope{discord.OAuth2ScopeIdentify, discord.OAuth2ScopeGuilds},
			TokenType:    discord.TokenTypeBearer,
		}
		if sess.DiscordTokenExpiresAt != nil {
			oauthSess.Expiration = *sess.DiscordTokenExpiresAt
		}

		guilds, err := s.oauth.GetGuilds(oauthSess, rest.WithCtx(ctx))
		if err != nil {
			return nil, s.discordRESTError(ctx, err)
		}

		manageable := filterManageableGuilds(guilds)
		if len(manageable) == 0 {
			return &userGuildsOutput{Body: []userGuild{}}, nil
		}

		minID, maxID := minMaxGuildID(manageable)
		botGuildIDs, err := s.botGuildIDsInRange(ctx, minID, maxID)
		if err != nil {
			return nil, s.discordRESTError(ctx, err)
		}

		return &userGuildsOutput{Body: toUserGuilds(manageable, botGuildIDs)}, nil
	})
}
