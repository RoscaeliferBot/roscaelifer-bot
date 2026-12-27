// Package ratelimit complements disgo's rate limiter, which already handles
// per-route buckets and 429 responses. This package adds what it does not do:
//   - a proactive requests-per-second cap for each service (both services share
//     one token, so they share Discord's global limit of 50 req/s);
//   - a guard against piling up invalid requests (401/403/429), which makes
//     Cloudflare ban the IP after 10,000 in 10 minutes.
package ratelimit

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/rest"
)

const (
	invalidWindow = 10 * time.Minute
	invalidLimit  = 4000 // per service; two services stay below 10,000
)

// ErrTooManyInvalidRequests is returned while the guard is blocking requests.
var ErrTooManyInvalidRequests = errors.New("too many invalid requests; pausing calls to Discord")

type Transport struct {
	next   http.RoundTripper
	logger *slog.Logger

	mu       sync.Mutex
	rate     float64
	burst    float64
	tokens   float64
	last     time.Time
	invalid  []time.Time
	maxWrong int
}

func NewTransport(next http.RoundTripper, rps, burst int, logger *slog.Logger) *Transport {
	rps, burst = max(rps, 1), max(burst, 1)
	return &Transport{
		next:     next,
		logger:   logger,
		rate:     float64(rps),
		burst:    float64(burst),
		tokens:   float64(burst),
		last:     time.Now(),
		maxWrong: invalidLimit,
	}
}

// Option plugs the transport into a disgo client.
func Option(rps, burst int, logger *slog.Logger) bot.ConfigOpt {
	return bot.WithRestClientConfigOpts(rest.WithHTTPClient(&http.Client{
		Timeout:   20 * time.Second,
		Transport: NewTransport(http.DefaultTransport, rps, burst, logger),
	}))
}

func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Interaction responses must arrive within 3s and are outside the global
	// limit, so they are never delayed or blocked.
	path := req.URL.Path
	exempt := strings.Contains(path, "/interactions/") || strings.Contains(path, "/webhooks/")
	if !exempt {
		if err := t.wait(req.Context()); err != nil {
			if req.Body != nil {
				_ = req.Body.Close()
			}
			return nil, err
		}
	}

	res, err := t.next.RoundTrip(req)
	if err == nil && isInvalid(res) {
		t.recordInvalid()
	}
	return res, err
}

func isInvalid(res *http.Response) bool {
	switch res.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return true
	case http.StatusTooManyRequests:
		return res.Header.Get("X-RateLimit-Scope") != "shared"
	}
	return false
}

func (t *Transport) recordInvalid() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.prune(time.Now())
	t.invalid = append(t.invalid, time.Now())
	if len(t.invalid) == t.maxWrong/2 || len(t.invalid) == t.maxWrong {
		t.logger.Warn("many invalid requests to Discord; check bot permissions",
			slog.Int("count", len(t.invalid)))
	}
}

// prune drops entries older than the window. Callers hold t.mu.
func (t *Transport) prune(now time.Time) {
	i := 0
	for i < len(t.invalid) && now.Sub(t.invalid[i]) > invalidWindow {
		i++
	}
	t.invalid = t.invalid[i:]
}

// wait blocks until a token is available (token bucket).
func (t *Transport) wait(ctx context.Context) error {
	for {
		t.mu.Lock()
		now := time.Now()
		t.prune(now)
		if len(t.invalid) >= t.maxWrong {
			t.mu.Unlock()
			return ErrTooManyInvalidRequests
		}
		t.tokens = min(t.burst, t.tokens+now.Sub(t.last).Seconds()*t.rate)
		t.last = now
		if t.tokens >= 1 {
			t.tokens--
			t.mu.Unlock()
			return nil
		}
		delay := time.Duration((1 - t.tokens) / t.rate * float64(time.Second))
		t.mu.Unlock()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}
