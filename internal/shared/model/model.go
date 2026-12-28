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
