// Package model holds the database tables shared by the services. The schema
// itself is defined by the SQL files in /migrations.
package model

import "time"

// User is someone who signed in with Discord. ID is the Discord user ID.
type User struct {
	ID         int64 `gorm:"primaryKey;autoIncrement:false"`
	Username   string
	GlobalName *string
	Avatar     *string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Sessions   []Session `gorm:"constraint:OnDelete:CASCADE;"`
	Notes      []Note    `gorm:"constraint:OnDelete:CASCADE;"`
}

// Session is a login. Only the hash of the cookie token is stored.
type Session struct {
	TokenHash []byte `gorm:"type:bytea;primaryKey"`
	UserID    int64
	User      User
	ExpiresAt time.Time
	CreatedAt time.Time
}

// Note is the example table: each user only sees their own notes.
type Note struct {
	ID        int64 `gorm:"primaryKey"`
	UserID    int64
	Title     string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Session is a login. Only the hash of the cookie token is stored.
type Guild struct {
	TokenHash []byte `gorm:"type:bytea;primaryKey"`
	UserID    int64
	User      User
	ExpiresAt time.Time
	CreatedAt time.Time
}

// Socials are the links shown by /social.
type Socials struct {
	Portfolio string `json:"portfolio,omitempty"`
	YouTube   string `json:"youtube,omitempty"`
	Instagram string `json:"instagram,omitempty"`
	GitHub    string `json:"github,omitempty"`
	X         string `json:"x,omitempty"`
	Fab       string `json:"fab,omitempty"`
}

// Moderation actions of /moderate.
var ModerationActions = []string{"delete_message", "timeout", "kick", "ban", "unban"}

// GuildSettings is the configuration of one server, edited through the API.
type GuildSettings struct {
	GuildID int64 `gorm:"primaryKey;autoIncrement:false"`

	ModeratorRoleIDs []string `gorm:"serializer:json"`
	DisabledActions  []string `gorm:"serializer:json"`

	MousetrapEnabled   bool
	MousetrapChannelID *int64
	LongMemberDays     int

	AnnouncementChannelID *int64
	BoosterRoleID         *int64

	Socials Socials `gorm:"serializer:json"`

	UpdatedBy int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// DefaultGuildSettings applies to servers that were never configured: only the
// owner moderates and the mousetrap is off.
func DefaultGuildSettings(guildID int64) GuildSettings {
	return GuildSettings{
		GuildID:          guildID,
		ModeratorRoleIDs: []string{},
		DisabledActions:  []string{},
		LongMemberDays:   7,
	}
}
