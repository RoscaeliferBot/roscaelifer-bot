package ratelimit

import (
	"errors"
	"log/slog"
	"net/http"
	"testing"
	"time"
)

type fake int

func (f fake) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: int(f), Header: http.Header{}}, nil
}

func do(t *Transport, path string) error {
	req, _ := http.NewRequest(http.MethodGet, "https://discord.com/api/v10"+path, nil)
	_, err := t.RoundTrip(req)
	return err
}

func TestPacingAndInteractionExemption(t *testing.T) {
	tr := NewTransport(fake(200), 20, 1, slog.New(slog.DiscardHandler))
	start := time.Now()
	for range 5 {
		_ = do(tr, "/channels/1/messages")
	}
	if d := time.Since(start); d < 180*time.Millisecond {
		t.Fatalf("not paced: %v", d)
	}
	start = time.Now()
	for range 50 {
		_ = do(tr, "/interactions/1/token/callback")
	}
	if d := time.Since(start); d > 50*time.Millisecond {
		t.Fatalf("interactions delayed: %v", d)
	}
}

func TestInvalidRequestGuard(t *testing.T) {
	tr := NewTransport(fake(403), 1000, 1000, slog.New(slog.DiscardHandler))
	tr.maxWrong = 3
	for range 3 {
		if err := do(tr, "/guilds/1"); err != nil {
			t.Fatal(err)
		}
	}
	if err := do(tr, "/guilds/1"); !errors.Is(err, ErrTooManyInvalidRequests) {
		t.Fatalf("want block, got %v", err)
	}
}
