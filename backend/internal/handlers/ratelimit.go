package handlers

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type ipBucket struct {
	count   int
	resetAt time.Time
}

// rateLimiter carries the state behind RateLimit. The `now` clock is
// injectable so tests can drive window expiry and eviction deterministically.
type rateLimiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	now       func() time.Time
	buckets   map[string]*ipBucket
	lastSweep time.Time
}

func newRateLimiter(limit, windowSec int, clock func() time.Time) *rateLimiter {
	return &rateLimiter{
		limit:     limit,
		window:    time.Duration(windowSec) * time.Second,
		now:       clock,
		buckets:   make(map[string]*ipBucket),
		lastSweep: clock(),
	}
}

// allow records a hit for the IP and reports whether it stays inside the
// quota. Expired buckets are swept at most once per window, so distinct
// client IPs that never return do not accumulate in the map forever — the
// original inline implementation leaked a bucket per unique IP.
func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	if now.Sub(rl.lastSweep) >= rl.window {
		for k, b := range rl.buckets {
			if !now.Before(b.resetAt) {
				delete(rl.buckets, k)
			}
		}
		rl.lastSweep = now
	}

	b := rl.buckets[ip]
	if b == nil || now.After(b.resetAt) {
		b = &ipBucket{count: 0, resetAt: now.Add(rl.window)}
		rl.buckets[ip] = b
	}
	b.count++
	return b.count <= rl.limit
}

// bucketCount reports the number of live buckets. Test-only observability for
// the eviction behavior; not part of the middleware's public surface.
func (rl *rateLimiter) bucketCount() int {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return len(rl.buckets)
}

// RateLimit is a simple in-memory fixed-window limiter keyed by client IP.
// When limit <= 0 the middleware is disabled. Suitable for a single-process,
// single-instance deployment; multi-replica setups need a shared store.
func RateLimit(limit int, windowSec int) gin.HandlerFunc {
	if limit <= 0 {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	rl := newRateLimiter(limit, windowSec, time.Now)
	return func(c *gin.Context) {
		if !rl.allow(c.ClientIP()) {
			SendError(c, http.StatusTooManyRequests, "too many requests, try again later", "RATE_LIMITED")
			c.Abort()
			return
		}
		c.Next()
	}
}
