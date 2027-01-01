// Package settings reads and saves the normalized per-server and per-user
// configuration. The bot and cards services cache reads, so changes made in the
// API take up to TTL to apply.
package settings

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/disgoorg/snowflake/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/model"
)

const (
	TTL        = 30 * time.Second
	errorTTL   = 5 * time.Second
	readExpiry = 2 * time.Second // interactions must be answered within 3s
)

// Reader is what the Discord services need.
type Reader interface {
	// Get never fails: see Store.Get.
	Get(guildID snowflake.ID) model.GuildConfig
	// GetUserProfile never fails: see Store.GetUserProfile.
	GetUserProfile(userID snowflake.ID) model.UserProfile
}

// Load reads a server's configuration from the normalized tables.
// A server without stored rows gets the safe defaults.
func Load(ctx context.Context, db *gorm.DB, guildID model.Snowflake) (model.GuildConfig, error) {
	var g model.Guild
	err := db.WithContext(ctx).
		Preload("Honeypot").
		Preload("Announcement").
		Preload("BoosterRole").
		Preload("DisabledModerationActions").
		Preload("Socials").
		Where("id = ?", guildID).
		Take(&g).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.DefaultGuildConfig(guildID), nil
	}
	if err != nil {
		return model.GuildConfig{}, err
	}

	cfg := model.DefaultGuildConfig(guildID)
	if g.Description != nil {
		cfg.Description = *g.Description
	}
	if g.Honeypot != nil {
		cfg.MousetrapEnabled = g.Honeypot.Enabled
		ch := g.Honeypot.ChannelID
		cfg.MousetrapChannelID = &ch
		cfg.LongMemberDays = g.Honeypot.LongMemberDays
	}
	if g.Announcement != nil {
		ch := g.Announcement.ChannelID
		cfg.AnnouncementChannelID = &ch
	}
	if g.BoosterRole != nil {
		r := g.BoosterRole.RoleID
		cfg.BoosterRoleID = &r
	}
	if len(g.DisabledModerationActions) > 0 {
		cfg.DisabledActions = make([]string, 0, len(g.DisabledModerationActions))
		for _, a := range g.DisabledModerationActions {
			cfg.DisabledActions = append(cfg.DisabledActions, a.Action)
		}
	}
	if len(g.Socials) > 0 {
		m := make(map[string]string, len(g.Socials))
		for _, s := range g.Socials {
			m[s.Platform] = s.URL
		}
		cfg.Socials = model.SocialsFromMap(m)
	}
	return cfg, nil
}

// LoadUserProfile reads a user's description and social links.
func LoadUserProfile(ctx context.Context, db *gorm.DB, userID model.Snowflake) (model.UserProfile, error) {
	var u model.User
	err := db.WithContext(ctx).
		Preload("Socials").
		Where("id = ?", userID).
		Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.UserProfile{UserID: userID}, nil
	}
	if err != nil {
		return model.UserProfile{}, err
	}

	profile := model.UserProfile{UserID: userID}
	if u.Description != nil {
		profile.Description = *u.Description
	}
	if len(u.Socials) > 0 {
		m := make(map[string]string, len(u.Socials))
		for _, s := range u.Socials {
			m[s.Platform] = s.URL
		}
		profile.Socials = model.SocialsFromMap(m)
	}
	return profile, nil
}

func ensureGuild(tx *gorm.DB, guildID model.Snowflake) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoNothing: true,
	}).Create(&model.Guild{ID: guildID}).Error
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// SaveGuildDescription updates the server description.
func SaveGuildDescription(ctx context.Context, db *gorm.DB, guildID model.Snowflake, description string) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureGuild(tx, guildID); err != nil {
			return err
		}
		return tx.Model(&model.Guild{}).
			Where("id = ?", guildID).
			Updates(map[string]any{
				"description": optionalString(description),
				"updated_at":  time.Now(),
			}).Error
	})
}

// SaveHoneypot upserts or deletes the server's honeypot configuration.
func SaveHoneypot(ctx context.Context, db *gorm.DB, guildID model.Snowflake, enabled bool, channelID *model.Snowflake, longMemberDays int, updatedBy model.Snowflake) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if channelID == nil {
			return tx.Where("guild_id = ?", guildID).Delete(&model.GuildHoneypot{}).Error
		}
		if err := ensureGuild(tx, guildID); err != nil {
			return err
		}
		row := model.GuildHoneypot{
			GuildID:        guildID,
			Enabled:        enabled,
			ChannelID:      *channelID,
			LongMemberDays: longMemberDays,
			UpdatedBy:      updatedBy,
			UpdatedAt:      time.Now(),
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "guild_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"enabled", "channel_id", "long_member_days", "updated_by", "updated_at"}),
		}).Create(&row).Error
	})
}

// SaveAnnouncement upserts or deletes the server's announcement channel.
func SaveAnnouncement(ctx context.Context, db *gorm.DB, guildID model.Snowflake, channelID *model.Snowflake, updatedBy model.Snowflake) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if channelID == nil {
			return tx.Where("guild_id = ?", guildID).Delete(&model.GuildAnnouncement{}).Error
		}
		if err := ensureGuild(tx, guildID); err != nil {
			return err
		}
		row := model.GuildAnnouncement{
			GuildID:   guildID,
			ChannelID: *channelID,
			UpdatedBy: updatedBy,
			UpdatedAt: time.Now(),
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "guild_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"channel_id", "updated_by", "updated_at"}),
		}).Create(&row).Error
	})
}

// SaveBoosterRole upserts or deletes the server's booster role.
func SaveBoosterRole(ctx context.Context, db *gorm.DB, guildID model.Snowflake, roleID *model.Snowflake, updatedBy model.Snowflake) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if roleID == nil {
			return tx.Where("guild_id = ?", guildID).Delete(&model.GuildBoosterRole{}).Error
		}
		if err := ensureGuild(tx, guildID); err != nil {
			return err
		}
		row := model.GuildBoosterRole{
			GuildID:   guildID,
			RoleID:    *roleID,
			UpdatedBy: updatedBy,
			UpdatedAt: time.Now(),
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "guild_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"role_id", "updated_by", "updated_at"}),
		}).Create(&row).Error
	})
}

// SaveDisabledActions replaces the server's disabled moderation actions.
func SaveDisabledActions(ctx context.Context, db *gorm.DB, guildID model.Snowflake, disabled []string, updatedBy model.Snowflake) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("guild_id = ?", guildID).Delete(&model.GuildDisabledModerationAction{}).Error; err != nil {
			return err
		}
		if len(disabled) == 0 {
			return nil
		}
		if err := ensureGuild(tx, guildID); err != nil {
			return err
		}
		now := time.Now()
		rows := make([]model.GuildDisabledModerationAction, 0, len(disabled))
		for _, action := range disabled {
			rows = append(rows, model.GuildDisabledModerationAction{
				GuildID:   guildID,
				Action:    action,
				UpdatedBy: updatedBy,
				UpdatedAt: now,
			})
		}
		return tx.Create(&rows).Error
	})
}

// SaveGuildSocials replaces the server's social links.
func SaveGuildSocials(ctx context.Context, db *gorm.DB, guildID model.Snowflake, socials model.Socials, updatedBy model.Snowflake) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("guild_id = ?", guildID).Delete(&model.GuildSocial{}).Error; err != nil {
			return err
		}
		links := socials.Map()
		if len(links) == 0 {
			return nil
		}
		if err := ensureGuild(tx, guildID); err != nil {
			return err
		}
		now := time.Now()
		rows := make([]model.GuildSocial, 0, len(links))
		for platform, link := range links {
			rows = append(rows, model.GuildSocial{
				GuildID:   guildID,
				Platform:  platform,
				URL:       link,
				UpdatedBy: updatedBy,
				UpdatedAt: now,
			})
		}
		return tx.Create(&rows).Error
	})
}

// SaveUserProfile updates a user's description and replaces their social links.
func SaveUserProfile(ctx context.Context, db *gorm.DB, userID model.Snowflake, description string, socials model.Socials) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.User{}).
			Where("id = ?", userID).
			Updates(map[string]any{
				"description": optionalString(description),
				"updated_at":  time.Now(),
			}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&model.UserSocial{}).Error; err != nil {
			return err
		}
		links := socials.Map()
		if len(links) == 0 {
			return nil
		}
		now := time.Now()
		rows := make([]model.UserSocial, 0, len(links))
		for platform, link := range links {
			rows = append(rows, model.UserSocial{
				UserID:    userID,
				Platform:  platform,
				URL:       link,
				UpdatedAt: now,
			})
		}
		return tx.Create(&rows).Error
	})
}

type guildEntry struct {
	value   model.GuildConfig
	expires time.Time
}

type userEntry struct {
	value   model.UserProfile
	expires time.Time
}

type Store struct {
	loadGuild func(context.Context, model.Snowflake) (model.GuildConfig, error)
	loadUser  func(context.Context, model.Snowflake) (model.UserProfile, error)
	logger    *slog.Logger

	mu         sync.Mutex
	guildCache map[snowflake.ID]guildEntry
	userCache  map[snowflake.ID]userEntry
}

func NewStore(db *gorm.DB, logger *slog.Logger) *Store {
	return &Store{
		loadGuild: func(ctx context.Context, id model.Snowflake) (model.GuildConfig, error) {
			return Load(ctx, db, id)
		},
		loadUser: func(ctx context.Context, id model.Snowflake) (model.UserProfile, error) {
			return LoadUserProfile(ctx, db, id)
		},
		logger:     logger,
		guildCache: map[snowflake.ID]guildEntry{},
		userCache:  map[snowflake.ID]userEntry{},
	}
}

// Get returns the cached server configuration. If the database fails it keeps
// the last known value, or the safe defaults when there is none.
func (s *Store) Get(guildID snowflake.ID) model.GuildConfig {
	s.mu.Lock()
	cached, ok := s.guildCache[guildID]
	s.mu.Unlock()
	if ok && time.Now().Before(cached.expires) {
		return cached.value
	}

	ctx, cancel := context.WithTimeout(context.Background(), readExpiry)
	defer cancel()
	value, err := s.loadGuild(ctx, model.Snowflake(guildID))
	ttl := TTL
	if err != nil {
		s.logger.Error("load guild config", slog.Uint64("guild_id", uint64(guildID)), slog.Any("error", err))
		ttl = errorTTL
		if ok {
			value = cached.value
		} else {
			value = model.DefaultGuildConfig(model.Snowflake(guildID))
		}
	}

	s.mu.Lock()
	s.guildCache[guildID] = guildEntry{value: value, expires: time.Now().Add(ttl)}
	s.mu.Unlock()
	return value
}

// GetUserProfile returns the cached user profile. If the database fails it keeps
// the last known value, or an empty profile when there is none.
func (s *Store) GetUserProfile(userID snowflake.ID) model.UserProfile {
	s.mu.Lock()
	cached, ok := s.userCache[userID]
	s.mu.Unlock()
	if ok && time.Now().Before(cached.expires) {
		return cached.value
	}

	ctx, cancel := context.WithTimeout(context.Background(), readExpiry)
	defer cancel()
	value, err := s.loadUser(ctx, model.Snowflake(userID))
	ttl := TTL
	if err != nil {
		s.logger.Error("load user profile", slog.Uint64("user_id", uint64(userID)), slog.Any("error", err))
		ttl = errorTTL
		if ok {
			value = cached.value
		} else {
			value = model.UserProfile{UserID: model.Snowflake(userID)}
		}
	}

	s.mu.Lock()
	s.userCache[userID] = userEntry{value: value, expires: time.Now().Add(ttl)}
	s.mu.Unlock()
	return value
}

// ID converts an optional database Snowflake; zero means not configured.
func ID(v *model.Snowflake) snowflake.ID {
	if v == nil {
		return 0
	}
	return snowflake.ID(*v)
}
