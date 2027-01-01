package api

import (
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

func TestFilterManageableGuilds(t *testing.T) {
	icon := "abc123"
	guilds := []discord.OAuth2Guild{
		{ID: snowflake.ID(1), Name: "Owner Guild", Icon: &icon, Owner: true, Permissions: 0},
		{ID: snowflake.ID(2), Name: "Admin Guild", Owner: false, Permissions: discord.PermissionAdministrator},
		{ID: snowflake.ID(3), Name: "Mod Guild", Owner: false, Permissions: discord.PermissionBanMembers},
		{ID: snowflake.ID(4), Name: "Member Guild", Owner: false, Permissions: discord.PermissionSendMessages},
	}

	got := filterManageableGuilds(guilds)
	if len(got) != 2 {
		t.Fatalf("expected 2 guilds, got %d: %+v", len(got), got)
	}
	if got[0].ID != "1" || !got[0].Owner || got[0].Icon == nil || *got[0].Icon != icon {
		t.Fatalf("unexpected first guild: %+v", got[0])
	}
	if got[1].ID != "2" || got[1].Owner || got[1].Name != "Admin Guild" {
		t.Fatalf("unexpected second guild: %+v", got[1])
	}
}
