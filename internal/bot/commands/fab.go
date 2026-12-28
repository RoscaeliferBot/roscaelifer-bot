package commands

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/ui"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/data"
)

var FabDefinition = discord.SlashCommandCreate{
	Name:        "fab",
	Description: "Products on fab marketplace",
	DescriptionLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "Produtos no marketplace da Fab",
	},
}

func Fab(appData *data.Data) handler.SlashCommandHandler {
	return func(_ discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		components, err := ui.FabComponents(appData)
		if err != nil {
			return err
		}

		return e.CreateMessage(discord.MessageCreate{
			Flags:      discord.MessageFlagIsComponentsV2 | discord.MessageFlagEphemeral,
			Components: components,
		})
	}
}
