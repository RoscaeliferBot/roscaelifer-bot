package commands

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/apperr"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/ui"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/data"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/settings"
)

var SocialDefinition = discord.SlashCommandCreate{
	Name:        "social",
	Description: "Social media",
	DescriptionLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "Redes sociais",
	},
	Contexts: []discord.InteractionContextType{
		discord.InteractionContextTypeGuild,
	},
}

func Social(appData *data.Data, store settings.Reader) handler.SlashCommandHandler {
	return func(_ discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		if e.GuildID() == nil {
			return apperr.New("This command can only be used in a server.")
		}
		components, err := ui.SocialComponents(appData, store.Get(*e.GuildID()).Socials)
		if err != nil {
			return err
		}

		return e.CreateMessage(discord.MessageCreate{
			Flags:      discord.MessageFlagIsComponentsV2 | discord.MessageFlagEphemeral,
			Components: components,
		})
	}
}
