package commands

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/ui"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/data"
)

var SunBringerDefinition = discord.SlashCommandCreate{
	Name:        "sunbringer",
	NameLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "alvorada",
	},
	Description: "Displays infos about the bot",
	DescriptionLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "Mostra informações sobre o bot",
	},
	Contexts: []discord.InteractionContextType{
		discord.InteractionContextTypeGuild,
	},
}

func Sunbringer(appData *data.Data) handler.SlashCommandHandler {
	return func(cmdData discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		if err := e.DeferCreateMessage(true); err != nil {
			return err
		}

		components, err := ui.AboutComponents(appData)
		if err != nil {
			return err
		}

		_, err = e.UpdateInteractionResponse(
			discord.MessageUpdate{}.
				WithComponents(components...).
				WithFlags(discord.MessageFlagIsComponentsV2),
		)
		return err
	}
}
