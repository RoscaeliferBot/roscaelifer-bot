// Package queue is a small in-memory job queue: one worker, bounded size,
// deduplication, pacing, expiry and retries.
package queue

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"
)

var (
	ErrFull      = errors.New("queue is full")
	ErrDuplicate = errors.New("job already queued or recently done")
	ErrClosed    = errors.New("queue is closed")
)

type Job struct {
	Key string // identifies duplicates
	Run func(ctx context.Context) error
}

type Config struct {
	Size      int           // maximum waiting jobs
	Interval  time.Duration // minimum time between job starts
	MaxAge    time.Duration // older jobs are discarded
	DedupTTL  time.Duration // how long a finished key is still refused
	Timeout   time.Duration // per attempt
	Attempts  int
	Backoff   time.Duration // doubles after each failed attempt
	Retryable func(error) bool
}

type item struct {
	job Job
	at  time.Time
}

type Queue struct {
	cfg    Config
	logger *slog.Logger
	items  chan item
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}

	mu     sync.Mutex
	keys   map[string]time.Time // zero = pending, otherwise refused until then
	closed bool
}

func New(cfg Config, logger *slog.Logger) *Queue {
	ctx, cancel := context.WithCancel(context.Background())
	q := &Queue{
		cfg:    cfg,
		logger: logger,
		items:  make(chan item, max(cfg.Size, 1)),
		ctx:    ctx,
		cancel: cancel,
		done:   make(chan struct{}),
		keys:   map[string]time.Time{},
	}
	go q.work()
	return q
}

// Enqueue never blocks, so it is safe to call from a gateway listener.
func (q *Queue) Enqueue(job Job) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return ErrClosed
	}

	now := time.Now()
	for key, until := range q.keys {
		if !until.IsZero() && now.After(until) {
			delete(q.keys, key)
		}
	}
	if _, ok := q.keys[job.Key]; ok {
		return ErrDuplicate
	}

	select {
	case q.items <- item{job: job, at: now}:
		q.keys[job.Key] = time.Time{}
		return nil
	default:
		return ErrFull
	}
}

// Shutdown refuses new jobs and drains the queue until ctx expires.
func (q *Queue) Shutdown(ctx context.Context) {
	q.mu.Lock()
	if !q.closed {
		q.closed = true
		close(q.items)
	}
	q.mu.Unlock()

	select {
	case <-q.done:
	case <-ctx.Done():
		q.cancel()
		<-q.done
	}
}

func (q *Queue) work() {
	defer close(q.done)
	dropped := 0
	for it := range q.items {
		if q.ctx.Err() != nil {
			dropped++
			continue
		}
		if age := time.Since(it.at); age > q.cfg.MaxAge {
			q.logger.Warn("job expired", slog.String("job", it.job.Key), slog.Duration("age", age))
			q.release(it.job.Key, false)
			continue
		}

		start := time.Now()
		err := q.execute(it.job)
		if err != nil {
			q.logger.Error("job failed", slog.String("job", it.job.Key), slog.Any("error", err))
		}
		q.release(it.job.Key, err == nil)
		q.sleep(q.cfg.Interval - time.Since(start))
	}
	if dropped > 0 {
		q.logger.Warn("jobs discarded on shutdown", slog.Int("count", dropped))
	}
}

func (q *Queue) execute(job Job) error {
	backoff := q.cfg.Backoff
	for attempt := 1; ; attempt++ {
		err := q.attempt(job)
		if err == nil || attempt >= q.cfg.Attempts || q.cfg.Retryable == nil || !q.cfg.Retryable(err) {
			return err
		}
		q.logger.Warn("job will be retried", slog.String("job", job.Key), slog.Int("attempt", attempt), slog.Any("error", err))
		if !q.sleep(backoff) {
			return err
		}
		backoff *= 2
	}
}

func (q *Queue) attempt(job Job) (err error) {
	defer func() {
		if r := recover(); r != nil {
			q.logger.Error("job panicked", slog.String("job", job.Key), slog.String("stack", string(debug.Stack())))
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	ctx, cancel := context.WithTimeout(q.ctx, q.cfg.Timeout)
	defer cancel()
	return job.Run(ctx)
}

func (q *Queue) release(key string, succeeded bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if succeeded {
		q.keys[key] = time.Now().Add(q.cfg.DedupTTL)
		return
	}
	delete(q.keys, key)
}

// sleep returns false if the queue was cancelled while waiting.
func (q *Queue) sleep(d time.Duration) bool {
	select {
	case <-q.ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
