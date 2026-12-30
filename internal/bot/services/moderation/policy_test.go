package moderation

import (
	"testing"

	"github.com/disgoorg/snowflake/v2"
)

func TestCanModerate(t *testing.T) {
	roles := []snowflake.ID{10, 20}
	if !CanModerate(true, nil, nil) {
		t.Error("owner must be allowed")
	}
	if CanModerate(false, roles, nil) {
		t.Error("nobody else is allowed by default")
	}
	if !CanModerate(false, roles, []string{"20"}) {
		t.Error("configured role must be allowed")
	}
}
