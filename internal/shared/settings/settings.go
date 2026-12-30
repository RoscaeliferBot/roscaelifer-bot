// Package settings reads and saves the per-server configuration. The bot and
// cards services cache it, so changes made in the API take up to TTL to apply.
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
	Get(guildID snowflake.ID) model.GuildSettings
}

// Load reads from the database. A server without a row gets the defaults.
func Load(ctx context.Context, db *gorm.DB, guildID int64) (model.GuildSettings, error) {
	var s model.GuildSettings
	err := db.WithContext(ctx).Where("guild_id = ?", guildID).Take(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.DefaultGuildSettings(guildID), nil
	}
	return s, err
}

// Save inserts the row or, if it exists, updates only the given columns, so
// that sections saved at the same time do not overwrite each other.
func Save(ctx context.Context, db *gorm.DB, s model.GuildSettings, columns ...string) error {
	return db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "guild_id"}},
		DoUpdates: clause.AssignmentColumns(append(columns, "updated_by", "updated_at")),
	}).Create(&s).Error
}

type entry struct {
	value   model.GuildSettings
	expires time.Time
}

type Store struct {
	load   func(context.Context, int64) (model.GuildSettings, error)
	logger *slog.Logger

	mu    sync.Mutex
	cache map[snowflake.ID]entry
}

func NewStore(db *gorm.DB, logger *slog.Logger) *Store {
	return &Store{
		load: func(ctx context.Context, id int64) (model.GuildSettings, error) {
			return Load(ctx, db, id)
		},
		logger: logger,
		cache:  map[snowflake.ID]entry{},
	}
}

// Get returns the cached settings. If the database fails it keeps the last known
// value, or the safe defaults when there is none.
func (s *Store) Get(guildID snowflake.ID) model.GuildSettings {
	s.mu.Lock()
	cached, ok := s.cache[guildID]
	s.mu.Unlock()
	if ok && time.Now().Before(cached.expires) {
		return cached.value
	}

	ctx, cancel := context.WithTimeout(context.Background(), readExpiry)
	defer cancel()
	value, err := s.load(ctx, int64(guildID))
	ttl := TTL
	if err != nil {
		s.logger.Error("load guild settings", slog.Uint64("guild_id", uint64(guildID)), slog.Any("error", err))
		ttl = errorTTL
		if ok {
			value = cached.value
		} else {
			value = model.DefaultGuildSettings(int64(guildID))
		}
	}

	s.mu.Lock()
	s.cache[guildID] = entry{value: value, expires: time.Now().Add(ttl)}
	s.mu.Unlock()
	return value
}

// ID converts an optional database ID; zero means not configured.
func ID(v *int64) snowflake.ID {
	if v == nil {
		return 0
	}
	return snowflake.ID(*v)
}
