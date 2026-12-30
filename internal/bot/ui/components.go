package ui

import (
	"fmt"

	"github.com/disgoorg/disgo/discord"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/apperr"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/data"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/model"
)

func FabComponents(appData *data.Data) ([]discord.LayoutComponent, error) {
	engine := appData.Fab["engine_user_setings"]
	ip := appData.Fab["internet_protocol"]

	if engine.ProductURL == "" || engine.DocURL == "" || engine.ProductDesc == "" {
		return nil, apperr.New("Fab configuration for 'engine_user_setings' is incomplete.")
	}
	if ip.ProductURL == "" || ip.DocURL == "" || ip.ProductDesc == "" {
		return nil, apperr.New("Fab configuration for 'internet_protocol' is incomplete.")
	}

	fEmoji, _ := appData.Emojis.Get("icons_f")
	dEmoji, _ := appData.Emojis.Get("icons_d")

	engineRow := discord.NewActionRow(
		discord.NewLinkButton("Engine User Settings", engine.ProductURL).WithEmoji(fEmoji.Component()),
		discord.NewLinkButton("Documentation", engine.DocURL).WithEmoji(dEmoji.Component()),
	)
	ipRow := discord.NewActionRow(
		discord.NewLinkButton("Internet Protocol", ip.ProductURL).WithEmoji(fEmoji.Component()),
		discord.NewLinkButton("Documentation", ip.DocURL).WithEmoji(dEmoji.Component()),
	)

	container := discord.NewContainer(
		discord.NewTextDisplay("### CHECK OUT MY FAB PRODUCTS"),
		discord.NewSmallSeparator(),
		engineRow,
		discord.NewTextDisplay(engine.ProductDesc),
		discord.NewSmallSeparator(),
		ipRow,
		discord.NewTextDisplay(ip.ProductDesc),
	).WithAccentColor(appData.Colors.Green)

	return []discord.LayoutComponent{container}, nil
}

// SocialComponents shows only the links the server has configured.
func SocialComponents(appData *data.Data, links model.Socials) ([]discord.LayoutComponent, error) {
	button := func(row []discord.ActionRowSubComponent, label, url, emojiName string) []discord.ActionRowSubComponent {
		if url == "" {
			return row
		}
		emoji, _ := appData.Emojis.Get(emojiName)
		return append(row, discord.NewLinkButton(label, url).WithEmoji(emoji.Component()))
	}

	var social, store []discord.ActionRowSubComponent
	social = button(social, "Portfolio", links.Portfolio, "icons_p")
	social = button(social, "Youtube", links.YouTube, "icons_youtube")
	social = button(social, "Instagram", links.Instagram, "icons_instagram")
	social = button(social, "Github", links.GitHub, "icons_github")
	social = button(social, "X/Twitter", links.X, "icons_x")
	store = button(store, "Fab", links.Fab, "icons_f")

	var parts []discord.ContainerSubComponent
	if len(social) > 0 {
		parts = append(parts,
			discord.NewTextDisplay("## FOLLOW ME ON SOCIAL MEDIA"),
			discord.NewSmallSeparator(),
			discord.NewActionRow(social...))
	}
	if len(store) > 0 {
		if len(parts) > 0 {
			parts = append(parts, discord.NewLargeSeparator().WithDivider(true))
		}
		parts = append(parts,
			discord.NewTextDisplay("## VISIT MY FAB STORE"),
			discord.NewActionRow(store...))
	}
	if len(parts) == 0 {
		return nil, apperr.New("No social links configured in this server.")
	}

	container := discord.NewContainer(parts...).WithAccentColor(appData.Colors.Success)
	return []discord.LayoutComponent{container}, nil
}

func AboutComponents(appData *data.Data) ([]discord.LayoutComponent, error) {
	emojiToStr := func(name string) string {
		e, _ := appData.Emojis.Get(name)
		return fmt.Sprintf("<:%s:%s>", e.Component().Name, e.Component().ID.String())
	}
	discord_emoji, _ := appData.Emojis.Get("icons_discord")
	github_emoji, _ := appData.Emojis.Get("icons_github")
	aboutContainer := discord.NewContainer(
		// Header with title and thumbnail on the right
		discord.NewSection(
			discord.NewTextDisplay("# ✦ Roscaelifer\n-# CELESTIAL NEXUS  •  NEW ERIDU"),
		).WithAccessory(
			discord.NewThumbnail("https://raw.githubusercontent.com/RoscaeliferBot/roscaelifer-bot/refs/heads/main/assets/avatar/Roscaelifer.png"),
		),

		// Lore quote and subtitle
		discord.NewTextDisplay("> *A secret floating city in the Minerva Storm Belt. Founded by **Lady Sunbringer** as a peaceful utopia of Bangboos, it is governed by five departments and exists to decipher the **Rosetta Data** of the Hollow Hive Lord.*"),
		discord.NewTextDisplay("-# Inspired by the Zenless Zone Zero universe"),

		discord.NewSmallSeparator(),

		// Features list
		discord.NewTextDisplay(
			fmt.Sprintf("### %s What the bot does\n", emojiToStr("eg_bot")) +
			fmt.Sprintf("%s **Member cards**\n", emojiToStr("eg_member")) +
			"Join, leave, boost, and ban alerts with custom images\n" +
			fmt.Sprintf("%s **Moderation**\n", emojiToStr("eg_modadmin")) +
			"`/moderate` with server-defined roles and actions\n" +
			fmt.Sprintf("%s **Automod**\n", emojiToStr("eg_video")) +
			"Honeypot channel against compromised accounts and spam\n" +
			fmt.Sprintf("%s **Community**\n", emojiToStr("eg_announcement")) +
			"`/social` with server links",
		),

		discord.NewSmallSeparator(),

		// Action buttons
		discord.NewActionRow(
			discord.NewLinkButton("Add to server", "https://discord.com?...").
				WithEmoji(discord_emoji.Component()),
			discord.NewLinkButton("Github", "https://github.com/RoscaeliferBot").
				WithEmoji(github_emoji.Component()),
		),
	).WithAccentColor(appData.Colors.Green)
	web_emoji, _ := appData.Emojis.Get("other_earth")
	sunbringerContainer := discord.NewContainer(
		// Header with creator info and thumbnail on the right
		discord.NewSection(
			discord.NewTextDisplay(fmt.Sprintf("-# %s WHO BUILT THE CITY\n## Sunbringer\nSoftware developer focused on efficient and scalable digital products.", emojiToStr("eg_star"))),
		).WithAccessory(
			discord.NewThumbnail("https://avatars.githubusercontent.com/u/29849613?s=400&u=cc33ce74a9010630b8e7128cc1e8439a9cf63379&v=4.png"),
		),

		discord.NewSmallSeparator(),

		// Specialties
		discord.NewTextDisplay(
			"**Specialties**\n" +
				"`Resilient APIs` `Data modeling` `High-performance graphics`",
		),

		discord.NewSmallSeparator(),

		// Creator links
		discord.NewActionRow(
			discord.NewLinkButton("Portfolio", "https://nathanmiguel.discloud.dev/").
				WithEmoji(web_emoji.Component()),
			discord.NewLinkButton("Discord", "https://discord.gg/DBNATxA6Jx").
				WithEmoji(discord_emoji.Component()),
		),
	).WithAccentColor(appData.Colors.Warning)

	return []discord.LayoutComponent{aboutContainer, sunbringerContainer}, nil
}

