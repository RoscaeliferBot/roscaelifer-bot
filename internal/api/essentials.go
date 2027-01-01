package api

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/danielgtaylor/huma/v2"
	"github.com/disgoorg/disgo/discord"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/model"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/settings"
)

type profileSettings struct {
	Description string `json:"description,omitempty" maxLength:"2000" doc:"Short description shown by /about"`
}

type moderationSettings struct {
	Actions []string `json:"actions" uniqueItems:"true" enum:"delete_message,timeout,kick,ban,unban" doc:"Enabled /moderate actions"`
}

type honeypotSettings struct {
	Enabled        bool   `json:"enabled"`
	ChannelID      string `json:"channel_id,omitempty" pattern:"^[0-9]{17,20}$" doc:"Anyone who posts here is banned"`
	LongMemberDays int    `json:"long_member_days" minimum:"1" maximum:"365" doc:"Members older than this are unbanned right away (likely hacked)"`
}

type announcementSettings struct {
	ChannelID string `json:"channel_id,omitempty" pattern:"^[0-9]{17,20}$" doc:"Boost/announcement cards; empty = system channel"`
}

type boosterSettings struct {
	RoleID string `json:"role_id,omitempty" pattern:"^[0-9]{17,20}$" doc:"Role given to boosters; empty = no boost role or card"`
}

type socialSettings struct {
	Website   string `json:"website,omitempty" maxLength:"512"`
	Discord   string `json:"discord,omitempty" maxLength:"512"`
	YouTube   string `json:"youtube,omitempty" maxLength:"512"`
	Instagram string `json:"instagram,omitempty" maxLength:"512"`
	GitHub    string `json:"github,omitempty" maxLength:"512"`
	X         string `json:"x,omitempty" maxLength:"512"`
	Fab       string `json:"fab,omitempty" maxLength:"512"`
}

type essentialsOutput struct {
	Body struct {
		Profile      profileSettings      `json:"profile"`
		Moderation   moderationSettings   `json:"moderation"`
		Honeypot     honeypotSettings     `json:"honeypot"`
		Announcement announcementSettings `json:"announcement"`
		Booster      boosterSettings      `json:"booster"`
		Socials      socialSettings       `json:"socials"`
	}
}

func optionalID(v *model.Snowflake) string {
	if v == nil {
		return ""
	}
	return strconv.FormatUint(uint64(*v), 10)
}

func toEssentialsOutput(s model.GuildConfig) *essentialsOutput {
	out := &essentialsOutput{}
	out.Body.Profile = profileSettings{Description: s.Description}
	out.Body.Moderation = moderationSettings{Actions: []string{}}
	for _, action := range model.ModerationActions {
		if !slices.Contains(s.DisabledActions, action) {
			out.Body.Moderation.Actions = append(out.Body.Moderation.Actions, action)
		}
	}
	out.Body.Honeypot = honeypotSettings{
		Enabled:        s.MousetrapEnabled,
		ChannelID:      optionalID(s.MousetrapChannelID),
		LongMemberDays: s.LongMemberDays,
	}
	out.Body.Announcement = announcementSettings{ChannelID: optionalID(s.AnnouncementChannelID)}
	out.Body.Booster = boosterSettings{RoleID: optionalID(s.BoosterRoleID)}
	out.Body.Socials = socialSettings(s.Socials)
	return out
}

func validateSocialLinks(s socialSettings) error {
	for _, link := range []string{s.Website, s.Discord, s.YouTube, s.Instagram, s.GitHub, s.X, s.Fab} {
		if link == "" {
			continue
		}
		if u, err := url.Parse(link); err != nil || u.Scheme != "https" || u.Host == "" {
			return huma.Error422UnprocessableEntity("links must be https URLs: " + link)
		}
	}
	return nil
}

func (s *server) loadEssentialsOutput(ctx context.Context, guildID model.Snowflake) (*essentialsOutput, error) {
	stored, err := settings.Load(ctx, s.db, guildID)
	if err != nil {
		return nil, s.internalError(ctx, "failed to load guild essentials", err)
	}
	return toEssentialsOutput(stored), nil
}

func essentialsOperation(id, method, feature, summary string) huma.Operation {
	path := "/guilds/{guild_id}/essentials"
	if feature != "" {
		path += "/" + feature
	}
	return huma.Operation{
		OperationID: id,
		Method:      method,
		Path:        path,
		Summary:     summary,
		Tags:        []string{"essentials"},
		Security:    private,
		Errors:      []int{http.StatusForbidden, http.StatusNotFound},
	}
}

func (s *server) registerEssentials(api huma.API) {
	huma.Register(api, essentialsOperation("get-essentials", http.MethodGet, "", "Server essentials configuration"),
		func(ctx context.Context, in *GuildPath) (*essentialsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			return s.loadEssentialsOutput(ctx, model.Snowflake(guild.ID))
		})

	huma.Register(api, essentialsOperation("set-essential-profile", http.MethodPut, "profile", "Server description shown by /about"),
		func(ctx context.Context, in *struct {
			GuildPath
			Body profileSettings
		}) (*essentialsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			guildID := model.Snowflake(guild.ID)
			if err := settings.SaveGuildDescription(ctx, s.db, guildID, in.Body.Description); err != nil {
				return nil, s.internalError(ctx, "failed to save guild description", err)
			}
			return s.loadEssentialsOutput(ctx, guildID)
		})

	huma.Register(api, essentialsOperation("set-essential-moderation", http.MethodPut, "moderation", "Which /moderate actions are enabled"),
		func(ctx context.Context, in *struct {
			GuildPath
			Body moderationSettings
		}) (*essentialsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			guildID := model.Snowflake(guild.ID)
			var disabled []string
			for _, action := range model.ModerationActions {
				if !slices.Contains(in.Body.Actions, action) {
					disabled = append(disabled, action)
				}
			}
			if err := settings.SaveDisabledActions(ctx, s.db, guildID, disabled, currentUser(ctx).ID); err != nil {
				return nil, s.internalError(ctx, "failed to save moderation actions", err)
			}
			return s.loadEssentialsOutput(ctx, guildID)
		})

	huma.Register(api, essentialsOperation("set-essential-honeypot", http.MethodPut, "honeypot", "Honeypot (mousetrap) channel"),
		func(ctx context.Context, in *struct {
			GuildPath
			Body honeypotSettings
		}) (*essentialsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			guildID := model.Snowflake(guild.ID)
			var channelID *model.Snowflake
			if raw := in.Body.ChannelID; raw != "" {
				id, err := s.textChannel(ctx, guild, raw)
				if err != nil {
					return nil, err
				}
				// A mistake here would ban regular members.
				current, err := settings.Load(ctx, s.db, guildID)
				if err != nil {
					return nil, s.internalError(ctx, "failed to load guild essentials", err)
				}
				if raw == optionalID(current.AnnouncementChannelID) ||
					(guild.SystemChannelID != nil && raw == guild.SystemChannelID.String()) {
					return nil, huma.Error422UnprocessableEntity("the honeypot cannot be the system or announcement channel")
				}
				channelID = &id
			} else if in.Body.Enabled {
				return nil, huma.Error422UnprocessableEntity("choose a channel to enable the honeypot")
			}
			if err := settings.SaveHoneypot(ctx, s.db, guildID, in.Body.Enabled, channelID, in.Body.LongMemberDays, currentUser(ctx).ID); err != nil {
				return nil, s.internalError(ctx, "failed to save honeypot settings", err)
			}
			return s.loadEssentialsOutput(ctx, guildID)
		})

	huma.Register(api, essentialsOperation("set-essential-announcement", http.MethodPut, "announcement", "Announcement/boost card channel"),
		func(ctx context.Context, in *struct {
			GuildPath
			Body announcementSettings
		}) (*essentialsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			guildID := model.Snowflake(guild.ID)
			var channelID *model.Snowflake
			if raw := in.Body.ChannelID; raw != "" {
				id, err := s.textChannel(ctx, guild, raw)
				if err != nil {
					return nil, err
				}
				current, err := settings.Load(ctx, s.db, guildID)
				if err != nil {
					return nil, s.internalError(ctx, "failed to load guild essentials", err)
				}
				if raw == optionalID(current.MousetrapChannelID) {
					return nil, huma.Error422UnprocessableEntity("this channel is the honeypot")
				}
				channelID = &id
			}
			if err := settings.SaveAnnouncement(ctx, s.db, guildID, channelID, currentUser(ctx).ID); err != nil {
				return nil, s.internalError(ctx, "failed to save announcement channel", err)
			}
			return s.loadEssentialsOutput(ctx, guildID)
		})

	huma.Register(api, essentialsOperation("set-essential-booster", http.MethodPut, "booster", "Role given to server boosters"),
		func(ctx context.Context, in *struct {
			GuildPath
			Body boosterSettings
		}) (*essentialsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			guildID := model.Snowflake(guild.ID)
			var roleID *model.Snowflake
			if raw := in.Body.RoleID; raw != "" {
				r, err := role(guild, raw)
				if err != nil {
					return nil, err
				}
				// The role is granted automatically to anyone who boosts.
				dangerous := []discord.Permissions{
					discord.PermissionAdministrator, discord.PermissionManageGuild, discord.PermissionManageRoles,
					discord.PermissionManageChannels, discord.PermissionBanMembers, discord.PermissionKickMembers,
					discord.PermissionModerateMembers, discord.PermissionManageMessages,
				}
				if slices.ContainsFunc(dangerous, func(p discord.Permissions) bool { return r.Permissions.Has(p) }) {
					return nil, huma.Error422UnprocessableEntity("the booster role cannot have staff permissions")
				}
				id := model.Snowflake(r.ID)
				roleID = &id
			}
			if err := settings.SaveBoosterRole(ctx, s.db, guildID, roleID, currentUser(ctx).ID); err != nil {
				return nil, s.internalError(ctx, "failed to save booster role", err)
			}
			return s.loadEssentialsOutput(ctx, guildID)
		})

	huma.Register(api, essentialsOperation("set-essential-socials", http.MethodPut, "socials", "Links shown by /social and /about"),
		func(ctx context.Context, in *struct {
			GuildPath
			Body socialSettings
		}) (*essentialsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			if err := validateSocialLinks(in.Body); err != nil {
				return nil, err
			}
			guildID := model.Snowflake(guild.ID)
			if err := settings.SaveGuildSocials(ctx, s.db, guildID, model.Socials(in.Body), currentUser(ctx).ID); err != nil {
				return nil, s.internalError(ctx, "failed to save guild socials", err)
			}
			return s.loadEssentialsOutput(ctx, guildID)
		})
}
