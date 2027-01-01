// Package model holds the 5NF database tables shared by the services. The schema
// itself is defined by the SQL files in /migrations.
package model

import "time"

// SocialPlatforms lists the supported social platform codes (mirrored in social_platforms).
var SocialPlatforms = []string{"website", "discord", "youtube", "instagram", "github", "x", "fab"}

// ModerationActions lists the supported /moderate action codes (mirrored in moderation_actions).
var ModerationActions = []string{"delete_message", "timeout", "kick", "ban", "unban"}

// User is someone who signed in with Discord or configured a profile.
// ID is the Discord user ID.
type User struct {
	ID          Snowflake `gorm:"primaryKey;autoIncrement:false"`
	Username    string
	GlobalName  *string
	Avatar      *string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   time.Time

	Sessions []Session    `gorm:"constraint:OnDelete:CASCADE;"`
	Socials  []UserSocial `gorm:"constraint:OnDelete:CASCADE;"`
}

// Session is a login. Only the SHA-256 hash of the cookie token is stored.
type Session struct {
	TokenHash             []byte `gorm:"type:bytea;primaryKey"`
	UserID                Snowflake
	User                  User
	DiscordAccessToken    string
	DiscordRefreshToken   string
	DiscordTokenExpiresAt *time.Time
	ExpiresAt             time.Time
	CreatedAt             time.Time
}

// Guild is a Discord server with bot configuration or profile data.
// ID is the Discord guild ID.
type Guild struct {
	ID          Snowflake `gorm:"primaryKey;autoIncrement:false"`
	Description *string
	CreatedAt   time.Time
	UpdatedAt   time.Time

	Honeypot                  *GuildHoneypot                  `gorm:"constraint:OnDelete:CASCADE;"`
	Announcement              *GuildAnnouncement              `gorm:"constraint:OnDelete:CASCADE;"`
	BoosterRole               *GuildBoosterRole               `gorm:"constraint:OnDelete:CASCADE;"`
	DisabledModerationActions []GuildDisabledModerationAction `gorm:"constraint:OnDelete:CASCADE;"`
	Socials                   []GuildSocial                   `gorm:"constraint:OnDelete:CASCADE;"`
}

// SocialPlatform is the lookup table of supported social media platforms.
type SocialPlatform struct {
	Code string `gorm:"primaryKey"`
}

// UserSocial stores one social link for a user (1 row per platform).
type UserSocial struct {
	UserID    Snowflake      `gorm:"primaryKey;autoIncrement:false"`
	Platform  string         `gorm:"primaryKey"`
	Ref       SocialPlatform `gorm:"foreignKey:Platform;references:Code;constraint:OnDelete:RESTRICT;"`
	URL       string
	UpdatedAt time.Time
}

// GuildSocial stores one social link for a server (1 row per platform).
type GuildSocial struct {
	GuildID   Snowflake      `gorm:"primaryKey;autoIncrement:false"`
	Platform  string         `gorm:"primaryKey"`
	Ref       SocialPlatform `gorm:"foreignKey:Platform;references:Code;constraint:OnDelete:RESTRICT;"`
	URL       string
	UpdatedBy Snowflake
	UpdatedAt time.Time
}

// GuildHoneypot configures the automod mousetrap channel for a server.
type GuildHoneypot struct {
	GuildID        Snowflake `gorm:"primaryKey;autoIncrement:false"`
	Enabled        bool
	ChannelID      Snowflake
	LongMemberDays int
	UpdatedBy      Snowflake
	UpdatedAt      time.Time
}

// GuildAnnouncement configures the channel used for announcement/boost cards.
type GuildAnnouncement struct {
	GuildID   Snowflake `gorm:"primaryKey;autoIncrement:false"`
	ChannelID Snowflake
	UpdatedBy Snowflake
	UpdatedAt time.Time
}

// GuildBoosterRole configures the role automatically granted to server boosters.
type GuildBoosterRole struct {
	GuildID   Snowflake `gorm:"primaryKey;autoIncrement:false"`
	RoleID    Snowflake
	UpdatedBy Snowflake
	UpdatedAt time.Time
}

// ModerationAction is the lookup table of supported /moderate actions.
type ModerationAction struct {
	Code string `gorm:"primaryKey"`
}

// GuildDisabledModerationAction records one disabled /moderate action for a server.
type GuildDisabledModerationAction struct {
	GuildID   Snowflake        `gorm:"primaryKey;autoIncrement:false"`
	Action    string           `gorm:"primaryKey"`
	Ref       ModerationAction `gorm:"foreignKey:Action;references:Code;constraint:OnDelete:RESTRICT;"`
	UpdatedBy Snowflake
	UpdatedAt time.Time
}

// Socials is a value object (not a database table) aggregating social links for UI and API responses.
type Socials struct {
	Website   string `json:"website,omitempty"`
	Discord   string `json:"discord,omitempty"`
	YouTube   string `json:"youtube,omitempty"`
	Instagram string `json:"instagram,omitempty"`
	GitHub    string `json:"github,omitempty"`
	X         string `json:"x,omitempty"`
	Fab       string `json:"fab,omitempty"`
}

// IsEmpty reports whether no social link is configured.
func (s Socials) IsEmpty() bool {
	return s.Website == "" && s.Discord == "" && s.YouTube == "" &&
		s.Instagram == "" && s.GitHub == "" && s.X == "" && s.Fab == ""
}

// Map returns non-empty social links keyed by platform code.
func (s Socials) Map() map[string]string {
	entries := map[string]string{
		"website":   s.Website,
		"discord":   s.Discord,
		"youtube":   s.YouTube,
		"instagram": s.Instagram,
		"github":    s.GitHub,
		"x":         s.X,
		"fab":       s.Fab,
	}
	out := make(map[string]string, len(entries))
	for k, v := range entries {
		if v != "" {
			out[k] = v
		}
	}
	return out
}

// SocialsFromMap builds a Socials value object from platform -> URL pairs.
func SocialsFromMap(m map[string]string) Socials {
	return Socials{
		Website:   m["website"],
		Discord:   m["discord"],
		YouTube:   m["youtube"],
		Instagram: m["instagram"],
		GitHub:    m["github"],
		X:         m["x"],
		Fab:       m["fab"],
	}
}

// GuildConfig is an in-memory aggregate of a server's normalized essential tables.
type GuildConfig struct {
	GuildID     Snowflake
	Description string

	DisabledActions []string

	MousetrapEnabled   bool
	MousetrapChannelID *Snowflake
	LongMemberDays     int

	AnnouncementChannelID *Snowflake
	BoosterRoleID         *Snowflake

	Socials Socials
}

// DefaultGuildConfig returns safe defaults for servers without stored configuration.
func DefaultGuildConfig(guildID Snowflake) GuildConfig {
	return GuildConfig{
		GuildID:         guildID,
		DisabledActions: []string{},
		LongMemberDays:  7,
	}
}

// UserProfile is an in-memory aggregate of a user's description and social links.
type UserProfile struct {
	UserID      Snowflake
	Description string
	Socials     Socials
}
