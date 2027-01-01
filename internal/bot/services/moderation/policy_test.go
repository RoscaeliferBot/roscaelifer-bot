package moderation

import (
	"testing"

	"github.com/disgoorg/disgo/discord"
)

func TestCanModerate(t *testing.T) {
	if !CanModerate(true, 0) {
		t.Error("owner must be allowed")
	}
	if CanModerate(false, 0) {
		t.Error("regular member without moderation permissions must not be allowed")
	}
	if !CanModerate(false, discord.PermissionAdministrator) {
		t.Error("administrator must be allowed")
	}
	if !CanModerate(false, discord.PermissionBanMembers) {
		t.Error("member with ban permission must be allowed")
	}
	if !CanModerate(false, discord.PermissionModerateMembers) {
		t.Error("member with moderate members permission must be allowed")
	}
}
