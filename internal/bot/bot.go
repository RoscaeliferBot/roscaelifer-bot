package bot

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/disgo/handler"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/commands"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/events"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/middleware"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/services/automod"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/ui"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/config"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/data"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/ratelimit"
	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/settings"
)

type Bot struct {
	client   *bot.Client
	cfg      *config.Config
	data     *data.Data
	logger   *slog.Logger
	commands []discord.ApplicationCommandCreate
}

func New(cfg *config.Config, appData *data.Data, store settings.Reader, logger *slog.Logger) (*Bot, error) {
	automodSvc := automod.NewService(appData, store, logger)
	mod := commands.NewModeration(appData, store)

	r := handler.New()
	r.Use(middleware.InteractionError(appData, logger))

	// Slash commands
	r.SlashCommand("/profile", commands.Profile(appData))
	r.SlashCommand("/fab", commands.Fab(appData))
	r.SlashCommand("/social", commands.Social(appData, store))
	r.SlashCommand("/about/guild", commands.AboutGuild(appData, store))
	r.SlashCommand("/about/user", commands.AboutUser(appData, store))
	r.SlashCommand("/sunbringer", commands.Sunbringer(appData))
	r.SlashCommand("/moderate", mod.HandleCommand)

	// Modal submissions
	r.Modal(ui.ModalDeleteMessageID, mod.HandleDeleteMessageModal)
	r.Modal(ui.ModalTimeoutID, mod.HandleTimeoutModal)
	r.Modal(ui.ModalKickID, mod.HandleKickModal)
	r.Modal(ui.ModalBanID, mod.HandleBanModal)
	r.Modal(ui.ModalUnbanID, mod.HandleUnbanModal)

	cmds := []discord.ApplicationCommandCreate{
		commands.ProfileDefinition,
		commands.FabDefinition,
		commands.SocialDefinition,
		commands.AboutDefinition,
		commands.SunBringerDefinition,
		commands.ModerateDefinition,
	}

	eventListener := events.NewListener(store, automodSvc, logger)

	client, err := disgo.New(cfg.BotToken,
		bot.WithLogger(logger),
		ratelimit.Option(cfg.BotRESTRPS, 8, logger),
		bot.WithGatewayConfigOpts(
			gateway.WithIntents(
				gateway.IntentGuilds,
				gateway.IntentGuildMembers,
				gateway.IntentGuildMessages,
				gateway.IntentMessageContent,
			),
		),
		bot.WithCacheConfigOpts(
			cache.WithCaches(cache.FlagGuilds|cache.FlagMembers),
		),
		bot.WithEventListeners(r, eventListener),
	)
	if err != nil {
		return nil, fmt.Errorf("create discord client: %w", err)
	}

	return &Bot{
		client:   client,
		cfg:      cfg,
		data:     appData,
		logger:   logger,
		commands: cmds,
	}, nil
}

func (b *Bot) Start(ctx context.Context) error {
	if err := b.client.OpenGateway(ctx); err != nil {
		return fmt.Errorf("open gateway: %w", err)
	}

	if _, err := b.client.Rest.SetGlobalCommands(b.client.ApplicationID, b.commands); err != nil {
		return fmt.Errorf("register global commands: %w", err)
	}

	b.logger.Info("bot started successfully", slog.Int("commands", len(b.commands)))
	return nil
}

func (b *Bot) Close(ctx context.Context) {
	b.client.Close(ctx)
	b.logger.Info("bot stopped")
}
