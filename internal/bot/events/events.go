// Package events holds the bot service's gateway listeners: only the ones that
// do not render cards. Member cards live in internal/cards.
package events

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/events"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/services/automod"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/safe"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/settings"
)

func NewListener(store settings.Reader, automodSvc *automod.Service, logger *slog.Logger) bot.EventListener {
	return &events.ListenerAdapter{
		OnReady: safe.EventHandler(logger, "ready", func(e *events.Ready) error {
			logger.Info(fmt.Sprintf("● %s online ✓", e.User.Username))
			return nil
		}),

		OnMessageCreate: safe.EventHandler(logger, "message_create", func(e *events.MessageCreate) error {
			automodSvc.Mousetrap(e)
			return nil
		}),

		// Removes the booster role when the boost ends. Granting it (which
		// comes with a card) is handled by the cards service.
		OnGuildMemberUpdate: safe.EventHandler(logger, "guild_member_update", func(e *events.GuildMemberUpdate) error {
			boosterRole := settings.ID(store.Get(e.GuildID).BoosterRoleID)
			if boosterRole == 0 || e.Member.User.Bot || e.Member.PremiumSince != nil || !slices.Contains(e.Member.RoleIDs, boosterRole) {
				return nil
			}
			return e.Client().Rest.RemoveMemberRole(e.GuildID, e.Member.User.ID, boosterRole)
		}),
	}
}
