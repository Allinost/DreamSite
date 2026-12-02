package ratelimit

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"

	"dreamsite/backend/internal/httpx"
)

type entry struct {
	windowStart time.Time
	count       int
}

type Limiter struct {
	mu       sync.Mutex
	entries  map[string]entry
	limit    int
	window   time.Duration
	now      func() time.Time
	provider func(ctx context.Context) (int, time.Duration)
}

func New(limit int, window time.Duration) *Limiter {
	return &Limiter{
		entries: make(map[string]entry),
		limit:   limit,
		window:  window,
		now:     time.Now,
	}
}

func NewWithProvider(
	provider func(ctx context.Context) (int, time.Duration),
	limit int,
	window time.Duration,
) *Limiter {
	limiter := New(limit, window)
	limiter.provider = provider

	return limiter
}

func (l *Limiter) Allow(key string) bool {
	return l.allow(key, l.limit, l.window)
}

func (l *Limiter) allow(key string, limit int, window time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()

	if len(l.entries) > 10_000 {
		for existingKey, existing := range l.entries {
			if now.Sub(existing.windowStart) > window {
				delete(l.entries, existingKey)
			}
		}
	}

	current, found := l.entries[key]

	if !found || now.Sub(current.windowStart) >= window {
		l.entries[key] = entry{windowStart: now, count: 1}
		return true
	}

	if current.count >= limit {
		return false
	}

	current.count++
	l.entries[key] = current

	return true
}

func (l *Limiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)

		if err != nil {
			host = r.RemoteAddr
		}

		if host == "" {
			host = "unknown"
		}

		limit := l.limit
		window := l.window

		if l.provider != nil {
			if nextLimit, nextWindow := l.provider(r.Context()); nextLimit > 0 && nextWindow > 0 {
				limit = nextLimit
				window = nextWindow
			}
		}

		if !l.allow(host, limit, window) {
			httpx.Error(w, http.StatusTooManyRequests, "RATE_LIMITED", "请求太频繁，请稍后再试。")
			return
		}

		next.ServeHTTP(w, r)
	})
}
