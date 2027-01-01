package api

import (
	"testing"

	"github.com/disgoorg/disgo/discord"
)

func TestMapCommandOptionsLocalization(t *testing.T) {
	opts := []discord.ApplicationCommandOption{
		discord.ApplicationCommandOptionSubCommand{
			Name:        "user",
			Description: "Get user info",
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
		discord.ApplicationCommandOptionString{
			Name:        "action",
			Description: "Action",
			Required:    true,
			Choices: []discord.ApplicationCommandOptionChoiceString{
				{
					Name:  "kick",
					Value: "kick",
					NameLocalizations: map[discord.Locale]string{
						discord.LocalePortugueseBR: "expulsar",
					},
				},
			},
		},
	}

	pt := mapCommandOptions(opts, discord.LocalePortugueseBR)
	if len(pt) != 2 {
		t.Fatalf("expected 2 options, got %d", len(pt))
	}
	if pt[0].Name != "usuario" || pt[0].Type != "sub_command" {
		t.Fatalf("unexpected subcommand: %+v", pt[0])
	}
	if len(pt[0].Options) != 1 || pt[0].Options[0].Name != "alvo" || !pt[0].Options[0].Required {
		t.Fatalf("unexpected nested option: %+v", pt[0].Options)
	}
	if len(pt[1].Choices) != 1 || pt[1].Choices[0].Name != "expulsar" || pt[1].Choices[0].Value != "kick" {
		t.Fatalf("unexpected choice: %+v", pt[1].Choices)
	}

	en := mapCommandOptions(opts, discord.LocaleEnglishUS)
	if en[0].Name != "user" || en[0].Options[0].Name != "target" || en[1].Choices[0].Name != "kick" {
		t.Fatalf("unexpected fallback localization: %+v", en)
	}
}
