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

type moderationSettings struct {
	RoleIDs []string `json:"role_ids" maxItems:"25" uniqueItems:"true" doc:"Roles allowed to use /moderate, besides the owner"`
	Actions []string `json:"actions" uniqueItems:"true" enum:"delete_message,timeout,kick,ban,unban" doc:"Enabled /moderate actions"`
}

type automodSettings struct {
	MousetrapEnabled   bool   `json:"mousetrap_enabled"`
	MousetrapChannelID string `json:"mousetrap_channel_id,omitempty" pattern:"^[0-9]{17,20}$" doc:"Anyone who posts here is banned"`
	LongMemberDays     int    `json:"long_member_days" minimum:"1" maximum:"365" doc:"Members older than this are unbanned right away (likely hacked)"`
}

type generalSettings struct {
	AnnouncementChannelID string `json:"announcement_channel_id,omitempty" pattern:"^[0-9]{17,20}$" doc:"Boost cards; empty = system channel"`
	BoosterRoleID         string `json:"booster_role_id,omitempty" pattern:"^[0-9]{17,20}$" doc:"Role given to boosters; empty = no boost role or card"`
}

type socialSettings struct {
	Portfolio string `json:"portfolio,omitempty" maxLength:"512"`
	YouTube   string `json:"youtube,omitempty" maxLength:"512"`
	Instagram string `json:"instagram,omitempty" maxLength:"512"`
	GitHub    string `json:"github,omitempty" maxLength:"512"`
	X         string `json:"x,omitempty" maxLength:"512"`
	Fab       string `json:"fab,omitempty" maxLength:"512"`
}

type settingsOutput struct {
	Body struct {
		Moderation moderationSettings `json:"moderation"`
		Automod    automodSettings    `json:"automod"`
		General    generalSettings    `json:"general"`
		Socials    socialSettings     `json:"socials"`
	}
}

func optionalID(v *int64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatInt(*v, 10)
}

func toSettingsOutput(s model.GuildSettings) *settingsOutput {
	out := &settingsOutput{}
	out.Body.Moderation = moderationSettings{RoleIDs: append([]string{}, s.ModeratorRoleIDs...), Actions: []string{}}
	for _, action := range model.ModerationActions {
		if !slices.Contains(s.DisabledActions, action) {
			out.Body.Moderation.Actions = append(out.Body.Moderation.Actions, action)
		}
	}
	out.Body.Automod = automodSettings{s.MousetrapEnabled, optionalID(s.MousetrapChannelID), s.LongMemberDays}
	out.Body.General = generalSettings{optionalID(s.AnnouncementChannelID), optionalID(s.BoosterRoleID)}
	out.Body.Socials = socialSettings(s.Socials)
	return out
}

// save writes one section and returns the settings as stored.
func (s *server) save(ctx context.Context, value model.GuildSettings, columns ...string) (*settingsOutput, error) {
	value.UpdatedBy = currentUser(ctx).ID
	if err := settings.Save(ctx, s.db, value, columns...); err != nil {
		return nil, s.internalError(ctx, "failed to save settings", err)
	}
	stored, err := settings.Load(ctx, s.db, value.GuildID)
	if err != nil {
		return nil, s.internalError(ctx, "failed to load settings", err)
	}
	return toSettingsOutput(stored), nil
}

func settingsOperation(id, method, path, summary string) huma.Operation {
	return huma.Operation{
		OperationID: id, Method: method, Path: "/guilds/{guild_id}/settings" + path,
		Summary: summary, Tags: []string{"settings"}, Security: private,
		Errors: []int{http.StatusForbidden, http.StatusNotFound},
	}
}

func (s *server) registerSettings(api huma.API) {
	huma.Register(api, settingsOperation("get-settings", http.MethodGet, "", "Server configuration"),
		func(ctx context.Context, in *GuildPath) (*settingsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			stored, err := settings.Load(ctx, s.db, int64(guild.ID))
			if err != nil {
				return nil, s.internalError(ctx, "failed to load settings", err)
			}
			return toSettingsOutput(stored), nil
		})

	huma.Register(api, settingsOperation("set-moderation", http.MethodPut, "/moderation", "Who can use /moderate, and which actions"),
		func(ctx context.Context, in *struct {
			GuildPath
			Body moderationSettings
		}) (*settingsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			for _, id := range in.Body.RoleIDs {
				if _, err := role(guild, id); err != nil {
					return nil, err
				}
			}
			value := model.DefaultGuildSettings(int64(guild.ID))
			value.ModeratorRoleIDs = append(value.ModeratorRoleIDs, in.Body.RoleIDs...)
			for _, action := range model.ModerationActions {
				if !slices.Contains(in.Body.Actions, action) {
					value.DisabledActions = append(value.DisabledActions, action)
				}
			}
			return s.save(ctx, value, "moderator_role_ids", "disabled_actions")
		})

	huma.Register(api, settingsOperation("set-automod", http.MethodPut, "/automod", "Mousetrap channel"),
		func(ctx context.Context, in *struct {
			GuildPath
			Body automodSettings
		}) (*settingsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			value := model.DefaultGuildSettings(int64(guild.ID))
			value.MousetrapEnabled = in.Body.MousetrapEnabled
			value.LongMemberDays = in.Body.LongMemberDays
			if raw := in.Body.MousetrapChannelID; raw != "" {
				id, err := s.textChannel(ctx, guild, raw)
				if err != nil {
					return nil, err
				}
				// A mistake here would ban regular members.
				current, err := settings.Load(ctx, s.db, value.GuildID)
				if err != nil {
					return nil, s.internalError(ctx, "failed to load settings", err)
				}
				if raw == optionalID(current.AnnouncementChannelID) ||
					(guild.SystemChannelID != nil && raw == guild.SystemChannelID.String()) {
					return nil, huma.Error422UnprocessableEntity("the mousetrap cannot be the system or announcement channel")
				}
				value.MousetrapChannelID = &id
			} else if in.Body.MousetrapEnabled {
				return nil, huma.Error422UnprocessableEntity("choose a channel to enable the mousetrap")
			}
			return s.save(ctx, value, "mousetrap_enabled", "mousetrap_channel_id", "long_member_days")
		})

	huma.Register(api, settingsOperation("set-general", http.MethodPut, "/general", "Announcement channel and booster role"),
		func(ctx context.Context, in *struct {
			GuildPath
			Body generalSettings
		}) (*settingsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			value := model.DefaultGuildSettings(int64(guild.ID))
			if raw := in.Body.AnnouncementChannelID; raw != "" {
				id, err := s.textChannel(ctx, guild, raw)
				if err != nil {
					return nil, err
				}
				current, err := settings.Load(ctx, s.db, value.GuildID)
				if err != nil {
					return nil, s.internalError(ctx, "failed to load settings", err)
				}
				if raw == optionalID(current.MousetrapChannelID) {
					return nil, huma.Error422UnprocessableEntity("this channel is the mousetrap")
				}
				value.AnnouncementChannelID = &id
			}
			if raw := in.Body.BoosterRoleID; raw != "" {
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
				id := int64(r.ID)
				value.BoosterRoleID = &id
			}
			return s.save(ctx, value, "announcement_channel_id", "booster_role_id")
		})

	huma.Register(api, settingsOperation("set-socials", http.MethodPut, "/socials", "Links shown by /social"),
		func(ctx context.Context, in *struct {
			GuildPath
			Body socialSettings
		}) (*settingsOutput, error) {
			guild, err := s.requireManager(ctx, in.GuildID)
			if err != nil {
				return nil, err
			}
			b := in.Body
			for _, link := range []string{b.Portfolio, b.YouTube, b.Instagram, b.GitHub, b.X, b.Fab} {
				if link == "" {
					continue
				}
				if u, err := url.Parse(link); err != nil || u.Scheme != "https" || u.Host == "" {
					return nil, huma.Error422UnprocessableEntity("links must be https URLs: " + link)
				}
			}
			value := model.DefaultGuildSettings(int64(guild.ID))
			value.Socials = model.Socials(b)
			return s.save(ctx, value, "socials")
		})
}
