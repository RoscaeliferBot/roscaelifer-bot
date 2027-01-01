package moderation

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/apperr"
)

// CanModerate is true for the server owner or members with Discord moderation/admin permissions.
func CanModerate(isOwner bool, perms discord.Permissions) bool {
	if isOwner {
		return true
	}
	return perms.Has(discord.PermissionAdministrator) ||
		perms.Has(discord.PermissionModerateMembers) ||
		perms.Has(discord.PermissionKickMembers) ||
		perms.Has(discord.PermissionBanMembers) ||
		perms.Has(discord.PermissionManageMessages)
}

// EnsureCanModerate validates that the interacting member can execute moderation commands.
func EnsureCanModerate(guildOwnerID snowflake.ID, member *discord.ResolvedMember) error {
	if member == nil {
		return apperr.New("This command can only be used in a server.")
	}
	if !CanModerate(guildOwnerID == member.User.ID, member.Permissions) {
		return apperr.New("You don't have permission to moderate in this server.")
	}
	return nil
}
