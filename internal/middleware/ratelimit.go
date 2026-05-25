package middleware

import (
	"net/http"
	"sync"
	"time"
)

type rateLimitEntry struct {
	count    int
	windowAt time.Time
}

type RateLimiter struct {
	mu       sync.Mutex
	entries  map[string]*rateLimitEntry
	maxRPS   int
	window   time.Duration
	cleanup  time.Duration
}

func NewRateLimiter(maxRPS int) *RateLimiter {
	rl := &RateLimiter{
		entries: make(map[string]*rateLimitEntry),
		maxRPS:  maxRPS,
		window:  time.Second,
		cleanup: time.Minute,
	}
	go rl.cleanupLoop()
	return rl
}

func (rl *RateLimiter) cleanupLoop() {
	for {
		time.Sleep(rl.cleanup)
		rl.mu.Lock()
		now := time.Now()
		for k, v := range rl.entries {
			if now.Sub(v.windowAt) > rl.window*2 {
				delete(rl.entries, k)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	entry, ok := rl.entries[ip]
	if !ok || now.Sub(entry.windowAt) >= rl.window {
		rl.entries[ip] = &rateLimitEntry{
			count:    1,
			windowAt: now,
		}
		return true
	}

	entry.count++
	return entry.count <= rl.maxRPS
}

func RateLimit(rl *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr
			if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
				ip = fwd
			}

			if !rl.Allow(ip) {
				w.Header().Set("Retry-After", "1")
				http.Error(w, `{"success":false,"message":"Demasiadas solicitudes"}`, http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
