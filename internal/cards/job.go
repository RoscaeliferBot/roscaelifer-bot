package cards

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/cards/render"
)

// run renders and sends one card. It is called by the queue worker.
func (a *App) run(job cardJob) func(context.Context) error {
	occurredAt := time.Now()
	// Same nonce on every attempt, so Discord does not post a card twice.
	nonce := strconv.FormatInt(occurredAt.UnixNano(), 36)

	return func(ctx context.Context) error {
		// A banned member gets the mod card instead of the leave card.
		if job.event == render.EventLeave {
			_, err := a.client.Rest.GetBan(job.guildID, job.user.ID, rest.WithCtx(ctx))
			if err == nil {
				return nil
			}
			if status(err) != http.StatusNotFound {
				a.logger.Warn("failed to check ban status on member leave", slog.Any("error", err))
			}
		}

		channelID := job.channelID
		if channelID == 0 {
			var err error
			if channelID, err = a.systemChannel(ctx, job.guildID); err != nil {
				return err
			}
			if channelID == 0 {
				a.logger.Warn("guild has no system channel; skipping member card",
					slog.Uint64("guild_id", uint64(job.guildID)))
				return nil
			}
		}

		png, err := a.renderer.GenerateCard(ctx, job.user, job.event)
		if err != nil {
			return fmt.Errorf("generate card: %w", err)
		}

		_, err = a.client.Rest.CreateMessage(channelID, discord.MessageCreate{
			Content:      fmt.Sprintf("<t:%d:F>", occurredAt.Unix()),
			Files:        []*discord.File{discord.NewFile("card.png", "", bytes.NewReader(png))},
			Nonce:        nonce,
			EnforceNonce: true,
		}, rest.WithCtx(ctx))
		return err
	}
}

// systemChannel returns zero if the guild has none configured.
func (a *App) systemChannel(ctx context.Context, guildID snowflake.ID) (snowflake.ID, error) {
	if guild, ok := a.client.Caches.Guild(guildID); ok {
		if guild.SystemChannelID == nil {
			return 0, nil
		}
		return *guild.SystemChannelID, nil
	}

	guild, err := a.client.Rest.GetGuild(guildID, false, rest.WithCtx(ctx))
	if err != nil {
		return 0, fmt.Errorf("fetch guild: %w", err)
	}
	if guild.SystemChannelID == nil {
		return 0, nil
	}
	return *guild.SystemChannelID, nil
}

// status returns the HTTP status of a Discord error, or zero.
func status(err error) int {
	var restErr *rest.Error
	if errors.As(err, &restErr) && restErr.Response != nil {
		return restErr.Response.StatusCode
	}
	return 0
}

// retryable is true for temporary failures only. Retrying 401/403/404 would
// just add invalid requests.
func retryable(err error) bool {
	if code := status(err); code != 0 {
		return code == http.StatusTooManyRequests || code >= 500
	}
	var netErr net.Error
	return errors.As(err, &netErr) || errors.Is(err, context.DeadlineExceeded)
}
