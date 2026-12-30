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
	s.load = func(_ context.Context, id int64) (model.GuildSettings, error) {
		calls++
		if fail {
			return model.GuildSettings{}, errors.New("down")
		}
		v := model.DefaultGuildSettings(id)
		v.MousetrapEnabled = true
		return v, nil
	}
	expire := func() {
		e := s.cache[1]
		e.expires = time.Now().Add(-time.Second)
		s.cache[1] = e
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
