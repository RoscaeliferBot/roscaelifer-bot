package commands

import (
	"net/url"
	"strconv"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"

	"github.com/VesperaBot/vespera-bot/internal/bot/ui"
	"github.com/VesperaBot/vespera-bot/internal/shared/data"
)

var StarBringerDefinition = discord.SlashCommandCreate{
	Name: "starbringer",
	NameLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "estelar",
	},
	Description: "Displays infos about the bot",
	DescriptionLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "Mostra informações sobre o bot",
	},
	Contexts: []discord.InteractionContextType{
		discord.InteractionContextTypeGuild,
	},
}

func Starbringer(appData *data.Data) handler.SlashCommandHandler {
	return func(cmdData discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		if err := e.DeferCreateMessage(true); err != nil {
			return err
		}

		q := url.Values{}
		q.Set("client_id", e.ApplicationID().String())
		q.Set("permissions", strconv.FormatInt(int64(discord.PermissionAdministrator), 10))
		q.Set("integration_type", "0")
		q.Set("scope", "bot applications.commands")
		inviteURL := "https://discord.com/oauth2/authorize?" + q.Encode()

		components, err := ui.AboutComponents(appData, inviteURL)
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
