package render

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/disgoorg/disgo/discord"
)

// Replaces the old /cardtest command. To save the PNGs and look at them:
//
//	CARD_PREVIEW=/tmp go test ./internal/cards/render
func TestGenerateCard(t *testing.T) {
	s, err := NewService("../../../assets", slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	// An ID with no avatar hash uses Discord's default avatar URL or the local fallback.
	user := discord.User{ID: 1, Username: "roscalifer"}
	for name, event := range map[string]MemberEvent{"join": EventJoin, "boost": EventBoost, "leave": EventLeave, "mod": EventMod} {
		png, err := s.GenerateCard(context.Background(), user, event)
		if err != nil || len(png) == 0 {
			t.Fatalf("%s: %v", name, err)
		}
		if dir := os.Getenv("CARD_PREVIEW"); dir != "" {
			if err := os.WriteFile(filepath.Join(dir, "card-"+name+".png"), png, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}
