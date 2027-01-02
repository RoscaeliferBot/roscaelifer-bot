package api

import (
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

func TestFilterManageableGuildsAndBotPresence(t *testing.T) {
	icon := "abc123"
	guilds := []discord.OAuth2Guild{
		{ID: snowflake.ID(20), Name: "Admin Guild", Owner: false, Permissions: discord.PermissionAdministrator},
		{ID: snowflake.ID(10), Name: "Owner Guild", Icon: &icon, Owner: true, Permissions: 0},
		{ID: snowflake.ID(30), Name: "Mod Guild", Owner: false, Permissions: discord.PermissionBanMembers},
		{ID: snowflake.ID(40), Name: "Member Guild", Owner: false, Permissions: discord.PermissionSendMessages},
	}

	manageable := filterManageableGuilds(guilds)
	if len(manageable) != 2 {
		t.Fatalf("expected 2 manageable guilds, got %d", len(manageable))
	}

	minID, maxID := minMaxGuildID(manageable)
	if minID != snowflake.ID(10) || maxID != snowflake.ID(20) {
		t.Fatalf("got min=%d max=%d, want min=10 max=20", minID, maxID)
	}

	botIDs := map[snowflake.ID]struct{}{
		snowflake.ID(10): {},
	}
	got := toUserGuilds(manageable, botIDs)
	if got[0].ID != "20" || got[0].BotInGuild {
		t.Fatalf("expected guild 20 without bot, got %+v", got[0])
	}
	if got[1].ID != "10" || !got[1].BotInGuild || !got[1].Owner || got[1].Icon == nil || *got[1].Icon != icon {
		t.Fatalf("expected guild 10 with bot, got %+v", got[1])
	}
}

func TestBuildInviteURL(t *testing.T) {
	u := buildInviteURL(123456789, "")
	if !strings.Contains(u, "client_id=123456789") || !strings.Contains(u, "scope=bot+applications.commands") {
		t.Fatalf("unexpected invite url: %s", u)
	}
	if strings.Contains(u, "guild_id=") {
		t.Fatalf("did not expect guild_id in url: %s", u)
	}

	withGuild := buildInviteURL(123456789, "98765432109876543")
	if !strings.Contains(withGuild, "guild_id=98765432109876543") || !strings.Contains(withGuild, "disable_guild_select=true") {
		t.Fatalf("expected guild_id and disable_guild_select in url: %s", withGuild)
	}
}
