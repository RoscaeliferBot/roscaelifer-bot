package cards

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/snowflake/v2"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/cards/queue"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/cards/render"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/safe"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/settings"
)

func (a *App) listener() bot.EventListener {
	return &events.ListenerAdapter{
		OnReady: safe.EventHandler(a.logger, "ready", func(e *events.Ready) error {
			a.logger.Info(fmt.Sprintf("● %s cards online ✓", e.User.Username))
			return nil
		}),

		OnGuildMemberJoin: safe.EventHandler(a.logger, "guild_member_join", func(e *events.GuildMemberJoin) error {
			return a.enqueue(cardJob{guildID: e.GuildID, user: e.Member.User, event: render.EventJoin})
		}),

		OnGuildMemberLeave: safe.EventHandler(a.logger, "guild_member_leave", func(e *events.GuildMemberLeave) error {
			return a.enqueue(cardJob{guildID: e.GuildID, user: e.User, event: render.EventLeave})
		}),

		OnGuildBan: safe.EventHandler(a.logger, "guild_ban", func(e *events.GuildBan) error {
			return a.enqueue(cardJob{guildID: e.GuildID, user: e.User, event: render.EventMod})
		}),

		OnGuildMemberUpdate: safe.EventHandler(a.logger, "guild_member_update", func(e *events.GuildMemberUpdate) error {
			config := a.settings.Get(e.GuildID)
			boosterRole := settings.ID(config.BoosterRoleID)
			if boosterRole == 0 || e.Member.User.Bot || e.Member.PremiumSince == nil || slices.Contains(e.Member.RoleIDs, boosterRole) {
				return nil
			}
			// The role is granted right away: it must not be lost if the card is dropped.
			if err := e.Client().Rest.AddMemberRole(e.GuildID, e.Member.User.ID, boosterRole); err != nil {
				return fmt.Errorf("add booster role: %w", err)
			}
			return a.enqueue(cardJob{
				guildID:   e.GuildID,
				channelID: settings.ID(config.AnnouncementChannelID),
				user:      e.Member.User,
				event:     render.EventBoost,
			})
		}),
	}
}

func (a *App) enqueue(job cardJob) error {
	if job.user.Bot {
		return nil
	}
	err := a.queue.Enqueue(queue.Job{Key: job.key(), Run: a.run(job)})
	if errors.Is(err, queue.ErrDuplicate) {
		a.logger.Debug("duplicate card ignored", slog.String("job", job.key()))
		return nil
	}
	return err
}

type cardJob struct {
	guildID   snowflake.ID
	channelID snowflake.ID // zero = the guild's system channel
	user      discord.User
	event     render.MemberEvent
}

func (j cardJob) key() string {
	return fmt.Sprintf("%d:%d:%d", j.guildID, j.user.ID, j.event)
}
