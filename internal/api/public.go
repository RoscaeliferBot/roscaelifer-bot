package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/danielgtaylor/huma/v2"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
)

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

type globalCommandsInput struct {
	Locale string `query:"locale" enum:"en-US,pt-BR" default:"en-US" doc:"Locale for localized command names, descriptions, options, and choices"`
}

type commandChoice struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}

type commandOption struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Type        string          `json:"type"`
	Required    bool            `json:"required,omitempty"`
	Choices     []commandChoice `json:"choices,omitempty"`
	Options     []commandOption `json:"options,omitempty"`
}

type commandSummary struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Options     []commandOption `json:"options,omitempty"`
}

type globalCommandsOutput struct {
	Body []commandSummary
}

type inviteInput struct {
	GuildID string `query:"guild_id" pattern:"^[0-9]{17,20}$" doc:"Optional Discord server ID to pre-select"`
}

type inviteOutput struct {
	Body struct {
		URL string `json:"url"`
	}
}

func buildInviteURL(clientID uint64, guildID string) string {
	q := url.Values{}
	q.Set("client_id", strconv.FormatUint(clientID, 10))
	q.Set("permissions", strconv.FormatInt(int64(discord.PermissionAdministrator), 10))
	q.Set("integration_type", "0")
	q.Set("scope", "bot applications.commands")
	if guildID != "" {
		q.Set("guild_id", guildID)
		q.Set("disable_guild_select", "true")
	}
	return "https://discord.com/oauth2/authorize?" + q.Encode()
}

func (s *server) discordRESTError(ctx context.Context, err error) error {
	var restErr *rest.Error
	if errors.As(err, &restErr) && restErr.Response != nil {
		msg := restErr.Message
		if msg == "" {
			msg = restErr.Error()
		}
		return huma.NewError(restErr.Response.StatusCode, msg)
	}
	return s.internalError(ctx, "failed to reach Discord", err)
}

func localized(fallback string, localizations map[discord.Locale]string, locale discord.Locale) string {
	if value, ok := localizations[locale]; ok && value != "" {
		return value
	}
	return fallback
}

func mapCommandOptions(opts []discord.ApplicationCommandOption, locale discord.Locale) []commandOption {
	if len(opts) == 0 {
		return nil
	}
	out := make([]commandOption, 0, len(opts))
	for _, opt := range opts {
		out = append(out, mapCommandOption(opt, locale))
	}
	return out
}

func mapCommandOption(opt discord.ApplicationCommandOption, locale discord.Locale) commandOption {
	switch o := opt.(type) {
	case discord.ApplicationCommandOptionSubCommand:
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "sub_command",
			Options:     mapCommandOptions(o.Options, locale),
		}
	case discord.ApplicationCommandOptionSubCommandGroup:
		subOpts := make([]commandOption, 0, len(o.Options))
		for _, sub := range o.Options {
			subOpts = append(subOpts, mapCommandOption(sub, locale))
		}
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "sub_command_group",
			Options:     subOpts,
		}
	case discord.ApplicationCommandOptionString:
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "string",
			Required:    o.Required,
			Choices:     mapStringChoices(o.Choices, locale),
		}
	case discord.ApplicationCommandOptionInt:
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "integer",
			Required:    o.Required,
			Choices:     mapIntChoices(o.Choices, locale),
		}
	case discord.ApplicationCommandOptionFloat:
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "number",
			Required:    o.Required,
			Choices:     mapFloatChoices(o.Choices, locale),
		}
	case discord.ApplicationCommandOptionBool:
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "boolean",
			Required:    o.Required,
		}
	case discord.ApplicationCommandOptionUser:
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "user",
			Required:    o.Required,
		}
	case discord.ApplicationCommandOptionChannel:
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "channel",
			Required:    o.Required,
		}
	case discord.ApplicationCommandOptionRole:
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "role",
			Required:    o.Required,
		}
	case discord.ApplicationCommandOptionMentionable:
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "mentionable",
			Required:    o.Required,
		}
	case discord.ApplicationCommandOptionAttachment:
		return commandOption{
			Name:        localized(o.Name, o.NameLocalizations, locale),
			Description: localized(o.Description, o.DescriptionLocalizations, locale),
			Type:        "attachment",
			Required:    o.Required,
		}
	default:
		return commandOption{
			Name:        opt.OptionName(),
			Description: opt.OptionDescription(),
			Type:        "unknown",
		}
	}
}

func mapStringChoices(choices []discord.ApplicationCommandOptionChoiceString, locale discord.Locale) []commandChoice {
	if len(choices) == 0 {
		return nil
	}
	out := make([]commandChoice, 0, len(choices))
	for _, c := range choices {
		out = append(out, commandChoice{Name: localized(c.Name, c.NameLocalizations, locale), Value: c.Value})
	}
	return out
}

func mapIntChoices(choices []discord.ApplicationCommandOptionChoiceInt, locale discord.Locale) []commandChoice {
	if len(choices) == 0 {
		return nil
	}
	out := make([]commandChoice, 0, len(choices))
	for _, c := range choices {
		out = append(out, commandChoice{Name: localized(c.Name, c.NameLocalizations, locale), Value: c.Value})
	}
	return out
}

func mapFloatChoices(choices []discord.ApplicationCommandOptionChoiceFloat, locale discord.Locale) []commandChoice {
	if len(choices) == 0 {
		return nil
	}
	out := make([]commandChoice, 0, len(choices))
	for _, c := range choices {
		out = append(out, commandChoice{Name: localized(c.Name, c.NameLocalizations, locale), Value: c.Value})
	}
	return out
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
	}, func(ctx context.Context, _ *struct{}) (*infoOutput, error) {
		app, err := s.discord.GetCurrentApplication(rest.WithCtx(ctx))
		if err != nil {
			return nil, s.discordRESTError(ctx, err)
		}
		globalCmds, err := s.discord.GetGlobalCommands(app.ID, false, rest.WithCtx(ctx))
		if err != nil {
			return nil, s.discordRESTError(ctx, err)
		}
		guildLen := 0
		if app.ApproximateGuildCount != nil {
			guildLen = *app.ApproximateGuildCount
		}

		out := &infoOutput{}
		out.Body.GuildsCount = guildLen
		out.Body.GlobalCmdsCount = len(globalCmds)
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "global-commands",
		Method:      http.MethodGet,
		Path:        "/global-commands",
		Summary:     "List bot global slash commands with localization",
		Tags:        []string{"public"},
		Errors:      []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusMethodNotAllowed, http.StatusTooManyRequests, http.StatusBadGateway, http.StatusInternalServerError},
	}, func(ctx context.Context, in *globalCommandsInput) (*globalCommandsOutput, error) {
		app, err := s.discord.GetCurrentApplication(rest.WithCtx(ctx))
		if err != nil {
			return nil, s.discordRESTError(ctx, err)
		}
		globalCmds, err := s.discord.GetGlobalCommands(app.ID, true, rest.WithCtx(ctx))
		if err != nil {
			return nil, s.discordRESTError(ctx, err)
		}

		locale := discord.Locale(in.Locale)
		commands := make([]commandSummary, 0, len(globalCmds))
		for _, cmd := range globalCmds {
			slash, ok := cmd.(discord.SlashCommand)
			if !ok {
				continue
			}
			commands = append(commands, commandSummary{
				Name:        localized(slash.Name(), slash.NameLocalizations(), locale),
				Description: localized(slash.Description, slash.DescriptionLocalizations, locale),
				Options:     mapCommandOptions(slash.Options, locale),
			})
		}

		return &globalCommandsOutput{Body: commands}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "bot-invite",
		Method:      http.MethodGet,
		Path:        "/invite",
		Summary:     "Bot OAuth2 invite URL",
		Tags:        []string{"public"},
	}, func(_ context.Context, in *inviteInput) (*inviteOutput, error) {
		out := &inviteOutput{}
		out.Body.URL = buildInviteURL(s.cfg.DiscordClientID, in.GuildID)
		return out, nil
	})
}
