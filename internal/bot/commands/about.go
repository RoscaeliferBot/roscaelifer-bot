package commands

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/apperr"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/ui"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/data"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/settings"
)

var AboutDefinition = discord.SlashCommandCreate{
	Name:        "about",
	Description: "Get information about the server or a user",
	DescriptionLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "Obter informações do servidor ou usuário",
	},
	Contexts: []discord.InteractionContextType{
		discord.InteractionContextTypeGuild,
	},
	Options: []discord.ApplicationCommandOption{
		discord.ApplicationCommandOptionSubCommand{
			Name:        "guild",
			Description: "Get information about this server",
			NameLocalizations: map[discord.Locale]string{
				discord.LocalePortugueseBR: "servidor",
			},
			DescriptionLocalizations: map[discord.Locale]string{
				discord.LocalePortugueseBR: "Obter informações do servidor",
			},
		},
		discord.ApplicationCommandOptionSubCommand{
			Name:        "user",
			Description: "Get information about a user",
			NameLocalizations: map[discord.Locale]string{
				discord.LocalePortugueseBR: "usuario",
			},
			DescriptionLocalizations: map[discord.Locale]string{
				discord.LocalePortugueseBR: "Obter informações do usuário",
			},
			Options: []discord.ApplicationCommandOption{
				discord.ApplicationCommandOptionUser{
					Name:        "target",
					Description: "Select the user",
					NameLocalizations: map[discord.Locale]string{
						discord.LocalePortugueseBR: "alvo",
					},
					DescriptionLocalizations: map[discord.Locale]string{
						discord.LocalePortugueseBR: "Selecione o usuário",
					},
					Required: true,
				},
			},
		},
	},
}

// AboutGuild handles /about guild.
func AboutGuild(appData *data.Data, store settings.Reader) handler.SlashCommandHandler {
	return func(_ discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		guildID := e.GuildID()
		if guildID == nil {
			return apperr.New("This command can only be used in a server.")
		}
		guild, ok := e.Client().Caches.Guild(*guildID)
		if !ok {
			return apperr.New("Could not retrieve guild information.")
		}

		cfg := store.Get(*guildID)
		components := ui.AboutGuildComponents(appData, guild.Guild, cfg.Description, cfg.Socials)

		return e.CreateMessage(discord.MessageCreate{
			Flags:      discord.MessageFlagIsComponentsV2 | discord.MessageFlagEphemeral,
			Components: components,
		})
	}
}

// AboutUser handles /about user <target>.
func AboutUser(appData *data.Data, store settings.Reader) handler.SlashCommandHandler {
	return func(cmdData discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		if e.GuildID() == nil {
			return apperr.New("This command can only be used in a server.")
		}

		targetUser := cmdData.User("target")
		profile := store.GetUserProfile(targetUser.ID)
		components := ui.AboutUserComponents(appData, targetUser, profile.Description, profile.Socials)

		return e.CreateMessage(discord.MessageCreate{
			Flags:      discord.MessageFlagIsComponentsV2 | discord.MessageFlagEphemeral,
			Components: components,
		})
	}
}
