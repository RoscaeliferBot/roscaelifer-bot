package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/danielgtaylor/huma/v2"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/model"
)

// Discord is the part of the bot's REST client the API uses, to check
// permissions live and to validate IDs.
type Discord interface {
	GetGuild(guildID snowflake.ID, withCounts bool, opts ...rest.RequestOpt) (*discord.RestGuild, error)
	GetMember(guildID, userID snowflake.ID, opts ...rest.RequestOpt) (*discord.Member, error)
	GetChannel(channelID snowflake.ID, opts ...rest.RequestOpt) (discord.Channel, error)
	GetCurrentApplication(opts ...rest.RequestOpt) (*discord.Application, error)
	GetGlobalCommands(applicationID snowflake.ID, withLocalizations bool, opts ...rest.RequestOpt) ([]discord.ApplicationCommand, error)
	GetCurrentUserGuilds(bearerToken string, before, after snowflake.ID, limit, shard int, withCounts bool, opts ...rest.RequestOpt) ([]discord.OAuth2Guild, error)
}

type GuildPath struct {
	GuildID string `path:"guild_id" pattern:"^[0-9]{17,20}$" doc:"Discord server ID"`
}

// requireManager allows only the server owner and administrators.
func (s *server) requireManager(ctx context.Context, rawID string) (*discord.RestGuild, error) {
	guildID, err := snowflake.Parse(rawID)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("invalid guild ID")
	}

	guild, err := s.discord.GetGuild(guildID, false, rest.WithCtx(ctx))
	if err != nil {
		if isMissing(err) {
			return nil, huma.Error404NotFound("server not found, or the bot is not in it")
		}
		return nil, s.internalError(ctx, "failed to reach Discord", err)
	}

	userID := snowflake.ID(currentUser(ctx).ID)
	if guild.OwnerID == userID {
		return guild, nil
	}
	member, err := s.discord.GetMember(guildID, userID, rest.WithCtx(ctx))
	if err != nil {
		if isMissing(err) {
			return nil, huma.Error403Forbidden("you are not a member of this server")
		}
		return nil, s.internalError(ctx, "failed to reach Discord", err)
	}
	for _, role := range guild.Roles {
		// The @everyone role has the same ID as the server.
		if (role.ID == guildID || slices.Contains(member.RoleIDs, role.ID)) &&
			role.Permissions.Has(discord.PermissionAdministrator) {
			return guild, nil
		}
	}
	return nil, huma.Error403Forbidden("only the owner and administrators can configure the bot")
}

func isMissing(err error) bool {
	var restErr *rest.Error
	if !errors.As(err, &restErr) || restErr.Response == nil {
		return false
	}
	code := restErr.Response.StatusCode
	return code == http.StatusNotFound || code == http.StatusForbidden
}

// role returns a role of the server that can be given to people.
func role(guild *discord.RestGuild, rawID string) (discord.Role, error) {
	for _, r := range guild.Roles {
		if r.ID.String() != rawID {
			continue
		}
		if r.ID == guild.ID || r.Managed {
			return r, huma.Error422UnprocessableEntity("role " + rawID + " is @everyone or managed by Discord")
		}
		return r, nil
	}
	return discord.Role{}, huma.Error422UnprocessableEntity("role " + rawID + " does not exist in this server")
}

// textChannel checks that the channel is a text channel of this server.
func (s *server) textChannel(ctx context.Context, guild *discord.RestGuild, rawID string) (model.Snowflake, error) {
	invalid := huma.Error422UnprocessableEntity("channel " + rawID + " is not a text channel of this server")
	id, err := snowflake.Parse(rawID)
	if err != nil {
		return 0, invalid
	}
	channel, err := s.discord.GetChannel(id, rest.WithCtx(ctx))
	if err != nil {
		if isMissing(err) {
			return 0, invalid
		}
		return 0, s.internalError(ctx, "failed to reach Discord", err)
	}
	gc, ok := channel.(discord.GuildMessageChannel)
	if !ok || gc.GuildID() != guild.ID ||
		(gc.Type() != discord.ChannelTypeGuildText && gc.Type() != discord.ChannelTypeGuildNews) {
		return 0, invalid
	}
	parsed, err := strconv.ParseUint(rawID, 10, 64)
	if err != nil {
		return 0, invalid
	}
	return model.Snowflake(parsed), nil
}
