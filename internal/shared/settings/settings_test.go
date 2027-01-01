package settings

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/model"
)

func TestStoreCacheAndFailures(t *testing.T) {
	calls, fail := 0, true
	s := NewStore(nil, slog.New(slog.DiscardHandler))
	s.loadGuild = func(_ context.Context, id model.Snowflake) (model.GuildConfig, error) {
		calls++
		if fail {
			return model.GuildConfig{}, errors.New("down")
		}
		v := model.DefaultGuildConfig(id)
		v.MousetrapEnabled = true
		return v, nil
	}
	expire := func() {
		e := s.guildCache[1]
		e.expires = time.Now().Add(-time.Second)
		s.guildCache[1] = e
	}

	if v := s.Get(1); v.MousetrapEnabled || v.LongMemberDays != 7 {
		t.Fatalf("want safe defaults, got %+v", v)
	}
	fail = false
	expire()
	s.Get(1)
	s.Get(1)
	if calls != 2 {
		t.Fatalf("cache not used: %d calls", calls)
	}
	fail = true
	expire()
	if !s.Get(1).MousetrapEnabled {
		t.Fatal("want last known value while the database is down")
	}
}
