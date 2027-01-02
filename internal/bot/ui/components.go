package ui

import (
	"fmt"
	"strings"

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

	fEmoji := appData.Emojis.Static.IconsF
	dEmoji := appData.Emojis.Static.IconsD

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

func socialButtons(appData *data.Data, links model.Socials) (social, store []discord.ActionRowSubComponent) {
	button := func(row []discord.ActionRowSubComponent, label, url, emojiName string) []discord.ActionRowSubComponent {
		if url == "" {
			return row
		}
		emoji, _ := appData.Emojis.Get(emojiName)
		return append(row, discord.NewLinkButton(label, url).WithEmoji(emoji.Component()))
	}

	social = button(social, "Website", links.Website, "icons_p")
	social = button(social, "Discord", links.Discord, "icons_discord")
	social = button(social, "Youtube", links.YouTube, "icons_youtube")
	social = button(social, "Instagram", links.Instagram, "icons_instagram")
	social = button(social, "Github", links.GitHub, "icons_github")
	social = button(social, "X/Twitter", links.X, "icons_x")
	store = button(store, "Fab", links.Fab, "icons_f")
	return social, store
}

// appendActionRows splits buttons into Discord ActionRows of at most 5 items each.
func appendActionRows(parts []discord.ContainerSubComponent, buttons []discord.ActionRowSubComponent) []discord.ContainerSubComponent {
	for i := 0; i < len(buttons); i += 5 {
		end := min(i+5, len(buttons))
		parts = append(parts, discord.NewActionRow(buttons[i:end]...))
	}
	return parts
}

// SocialComponents shows only the links the server has configured.
func SocialComponents(appData *data.Data, links model.Socials) ([]discord.LayoutComponent, error) {
	social, store := socialButtons(appData, links)

	var parts []discord.ContainerSubComponent
	if len(social) > 0 {
		parts = append(parts,
			discord.NewTextDisplay("## FOLLOW ME ON SOCIAL MEDIA"),
			discord.NewSmallSeparator(),
		)
		parts = appendActionRows(parts, social)
	}
	if len(store) > 0 {
		if len(parts) > 0 {
			parts = append(parts, discord.NewLargeSeparator().WithDivider(true))
		}
		parts = append(parts, discord.NewTextDisplay("## VISIT MY FAB STORE"))
		parts = appendActionRows(parts, store)
	}
	if len(parts) == 0 {
		return nil, apperr.New("No social links configured in this server.")
	}

	container := discord.NewContainer(parts...).WithAccentColor(appData.Colors.Success)
	return []discord.LayoutComponent{container}, nil
}

// appendAboutBody appends description and social/store buttons to a Component V2 container.
func appendAboutBody(parts []discord.ContainerSubComponent, appData *data.Data, description string, links model.Socials, emptyMessage string) []discord.ContainerSubComponent {
	if description != "" {
		parts = append(parts,
			discord.NewSmallSeparator(),
			discord.NewTextDisplay(description),
		)
	}

	social, store := socialButtons(appData, links)
	if len(social) > 0 {
		parts = append(parts,
			discord.NewSmallSeparator(),
			discord.NewTextDisplay("### Social media"),
		)
		parts = appendActionRows(parts, social)
	}
	if len(store) > 0 {
		parts = append(parts,
			discord.NewSmallSeparator(),
			discord.NewTextDisplay("### Store"),
		)
		parts = appendActionRows(parts, store)
	}
	if description == "" && len(social) == 0 && len(store) == 0 {
		parts = append(parts,
			discord.NewSmallSeparator(),
			discord.NewTextDisplay("-# "+emptyMessage),
		)
	}
	return parts
}

// AboutGuildComponents builds a Component V2 card for /about guild.
func AboutGuildComponents(appData *data.Data, guild discord.Guild, description string, links model.Socials) []discord.LayoutComponent {
	headerText := fmt.Sprintf("# %s", guild.Name)
	var header discord.ContainerSubComponent
	if iconURL := guild.IconURL(); iconURL != nil {
		header = discord.NewSection(
			discord.NewTextDisplay(headerText),
		).WithAccessory(
			discord.NewThumbnail(*iconURL),
		)
	} else {
		header = discord.NewTextDisplay(headerText)
	}

	parts := []discord.ContainerSubComponent{header}
	parts = appendAboutBody(parts, appData, description, links, "No description or social links configured for this server.")

	container := discord.NewContainer(parts...).WithAccentColor(appData.Colors.Success)
	return []discord.LayoutComponent{container}
}

// AboutUserComponents builds a Component V2 card for /about user.
func AboutUserComponents(appData *data.Data, user discord.User, member *discord.ResolvedMember, description string, links model.Socials, locale discord.Locale) []discord.LayoutComponent {
	isPT := locale == discord.LocalePortugueseBR

	badge := ""
	if user.Bot {
		badge = " • 🤖 Bot"
	}
	headerText := fmt.Sprintf("# %s\n-# @%s • ID: `%s`%s", user.EffectiveName(), user.Username, user.ID.String(), badge)
	header := discord.NewSection(
		discord.NewTextDisplay(headerText),
	).WithAccessory(
		discord.NewThumbnail(user.EffectiveAvatarURL()),
	)

	var infoLines []string
	createdUnix := user.CreatedAt().Unix()
	if isPT {
		infoLines = append(infoLines, fmt.Sprintf("**Conta criada:** <t:%d:F> (<t:%d:R>)", createdUnix, createdUnix))
	} else {
		infoLines = append(infoLines, fmt.Sprintf("**Account created:** <t:%d:F> (<t:%d:R>)", createdUnix, createdUnix))
	}

	if member != nil {
		if member.Nick != nil && *member.Nick != "" && *member.Nick != user.EffectiveName() {
			if isPT {
				infoLines = append(infoLines, fmt.Sprintf("**Apelido no servidor:** %s", *member.Nick))
			} else {
				infoLines = append(infoLines, fmt.Sprintf("**Server nickname:** %s", *member.Nick))
			}
		}
		if member.JoinedAt != nil {
			joinedUnix := member.JoinedAt.Unix()
			if isPT {
				infoLines = append(infoLines, fmt.Sprintf("**Entrou no servidor:** <t:%d:F> (<t:%d:R>)", joinedUnix, joinedUnix))
			} else {
				infoLines = append(infoLines, fmt.Sprintf("**Joined server:** <t:%d:F> (<t:%d:R>)", joinedUnix, joinedUnix))
			}
		}
		if member.PremiumSince != nil {
			boostUnix := member.PremiumSince.Unix()
			if isPT {
				infoLines = append(infoLines, fmt.Sprintf("**Impulsionando desde:** <t:%d:F> (<t:%d:R>)", boostUnix, boostUnix))
			} else {
				infoLines = append(infoLines, fmt.Sprintf("**Boosting since:** <t:%d:F> (<t:%d:R>)", boostUnix, boostUnix))
			}
		}
		if len(member.RoleIDs) > 0 {
			const maxRolesShown = 10
			limit := min(len(member.RoleIDs), maxRolesShown)
			mentions := make([]string, 0, limit)
			for _, roleID := range member.RoleIDs[:limit] {
				mentions = append(mentions, fmt.Sprintf("<@&%s>", roleID.String()))
			}
			rolesText := strings.Join(mentions, " ")
			if extra := len(member.RoleIDs) - limit; extra > 0 {
				rolesText += fmt.Sprintf(" +%d", extra)
			}
			if isPT {
				infoLines = append(infoLines, fmt.Sprintf("**Cargos (%d):** %s", len(member.RoleIDs), rolesText))
			} else {
				infoLines = append(infoLines, fmt.Sprintf("**Roles (%d):** %s", len(member.RoleIDs), rolesText))
			}
		}
	}

	emptyMsg := "No description or social links configured for this user."
	if isPT {
		emptyMsg = "Nenhuma descrição ou rede social configurada para este usuário."
	}

	parts := []discord.ContainerSubComponent{
		header,
		discord.NewSmallSeparator(),
		discord.NewTextDisplay(strings.Join(infoLines, "\n")),
	}
	parts = appendAboutBody(parts, appData, description, links, emptyMsg)

	container := discord.NewContainer(parts...).WithAccentColor(appData.Colors.Green)
	return []discord.LayoutComponent{container}
}

func AboutComponents(appData *data.Data) ([]discord.LayoutComponent, error) {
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
			fmt.Sprintf("### %s What the bot does\n", appData.Emojis.Static.EgBot.String())+
				fmt.Sprintf("%s **Member cards**\n", appData.Emojis.Static.EgMember.String())+
				"Join, leave, boost, and ban alerts with custom images\n"+
				fmt.Sprintf("%s **Moderation**\n", appData.Emojis.Static.EgModadmin.String())+
				"`/moderate` with server-defined actions\n"+
				fmt.Sprintf("%s **Automod**\n", appData.Emojis.Static.EgVideo.String())+
				"Honeypot channel against compromised accounts and spam\n"+
				fmt.Sprintf("%s **Community**\n", appData.Emojis.Static.EgAnnouncement.String())+
				"`/social` with server links",
		),

		discord.NewSmallSeparator(),

		// Action buttons
		discord.NewActionRow(
			discord.NewLinkButton("Add to server", "https://discord.com?...").
				WithEmoji(appData.Emojis.Static.IconsDiscord.Component()),
			discord.NewLinkButton("Github", "https://github.com/RoscaeliferBot").
				WithEmoji(appData.Emojis.Static.IconsGithub.Component()),
		),
	).WithAccentColor(appData.Colors.Green)

	sunbringerContainer := discord.NewContainer(
		// Header with creator info and thumbnail on the right
		discord.NewSection(
			discord.NewTextDisplay(fmt.Sprintf("-# %s WHO BUILT THE CITY\n## Sunbringer\nSoftware developer focused on efficient and scalable digital products.", appData.Emojis.Static.EgStar.String())),
		).WithAccessory(
			discord.NewThumbnail("https://avatars.githubusercontent.com/u/29849613?s=400&u=cc33ce74a9010630b8e7128cc1e8439a9cf63379&v=4.png"),
		),

		discord.NewSmallSeparator(),

		// Specialties
		discord.NewTextDisplay(
			"**Specialties**\n"+
				"`Resilient APIs` `Data modeling` `High-performance graphics`",
		),

		discord.NewSmallSeparator(),

		// Creator links
		discord.NewActionRow(
			discord.NewLinkButton("Portfolio", "https://nathanmiguel.discloud.dev/").
				WithEmoji(appData.Emojis.Static.OtherEarth.Component()),
			discord.NewLinkButton("Discord", "https://discord.gg/DBNATxA6Jx").
				WithEmoji(appData.Emojis.Static.IconsDiscord.Component()),
		),
	).WithAccentColor(appData.Colors.Warning)

	return []discord.LayoutComponent{aboutContainer, sunbringerContainer}, nil
}
