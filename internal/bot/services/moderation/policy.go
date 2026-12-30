package moderation

import (
	"slices"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/bot/apperr"
)

// CanModerate is true for the server owner or for someone holding one of the
// roles configured through the API. Administrator alone is not enough.
func CanModerate(isOwner bool, memberRoleIDs []snowflake.ID, allowedRoleIDs []string) bool {
	if isOwner {
		return true
	}
	return slices.ContainsFunc(memberRoleIDs, func(id snowflake.ID) bool {
		return slices.Contains(allowedRoleIDs, id.String())
	})
}

// EnsureCanModerate validates that the interacting member can execute moderation commands.
func EnsureCanModerate(guildOwnerID snowflake.ID, member *discord.ResolvedMember, allowedRoleIDs []string) error {
	if member == nil {
		return apperr.New("This command can only be used in a server.")
	}
	if !CanModerate(guildOwnerID == member.User.ID, member.RoleIDs, allowedRoleIDs) {
		return apperr.New("You don't have a moderator role in this server.")
	}
	return nil
}
