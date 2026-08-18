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

// RateLimit is a simple in-memory fixed-window limiter keyed by client IP.
// When limit <= 0 the middleware is disabled. Suitable for a single-process,
// single-instance deployment; multi-replica setups need a shared store.
func RateLimit(limit int, windowSec int) gin.HandlerFunc {
	if limit <= 0 {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	window := time.Duration(windowSec) * time.Second
	var mu sync.Mutex
	buckets := make(map[string]*ipBucket)

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		defer mu.Unlock()

		now := time.Now()
		b := buckets[ip]
		if b == nil || now.After(b.resetAt) {
			b = &ipBucket{count: 0, resetAt: now.Add(window)}
			buckets[ip] = b
		}

		b.count++
		if b.count > limit {
			SendError(c, http.StatusTooManyRequests, "too many requests, try again later", "RATE_LIMITED")
			c.Abort()
			return
		}

		c.Next()
	}
}
