package ui

import (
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
