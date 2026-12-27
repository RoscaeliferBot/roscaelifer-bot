package queue

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
)

func newQueue(size int) *Queue {
	return New(Config{
		Size: size, MaxAge: time.Minute, DedupTTL: time.Minute, Timeout: time.Second,
		Attempts: 3, Backoff: time.Millisecond, Retryable: func(error) bool { return true },
	}, slog.New(slog.DiscardHandler))
}

func TestOrderRetryDedupAndFull(t *testing.T) {
	q := newQueue(2)
	release, started := make(chan struct{}), make(chan struct{})
	var order []string
	tries := 0

	add := func(key string, run func(context.Context) error) error {
		return q.Enqueue(Job{Key: key, Run: run})
	}
	ok := func(context.Context) error { order = append(order, "b"); return nil }

	if err := add("a", func(context.Context) error {
		if tries++; tries == 1 {
			close(started)
			<-release
			return errors.New("temporary")
		}
		order = append(order, "a")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	_ = add("b", ok)
	if err := add("b", ok); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("want duplicate, got %v", err)
	}
	_ = add("c", func(context.Context) error { panic("boom") })
	if err := add("d", ok); !errors.Is(err, ErrFull) {
		t.Fatalf("want full, got %v", err)
	}
	close(release)
	q.Shutdown(context.Background())

	if tries != 2 || len(order) != 2 || order[0] != "a" || order[1] != "b" {
		t.Fatalf("tries=%d order=%v", tries, order)
	}
	if err := add("e", ok); !errors.Is(err, ErrClosed) {
		t.Fatalf("want closed, got %v", err)
	}
}

func TestShutdownDeadlineCancelsRunningJob(t *testing.T) {
	q := newQueue(5)
	for _, key := range []string{"a", "b"} {
		_ = q.Enqueue(Job{Key: key, Run: func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	q.Shutdown(ctx)
	if time.Since(start) > 500*time.Millisecond {
		t.Fatal("shutdown took too long")
	}
}
