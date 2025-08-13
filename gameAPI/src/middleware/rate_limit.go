package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type window struct {
	Timestamps []int64
}

var (
	rateLimit      = 500 // requests
	windowSeconds  = 60  // per 120 seconds
	userWindows    = make(map[string]*window)
	userWindowsMux sync.Mutex
)

// getKey returns userID if present, else client IP
func getKey(c *gin.Context) string {
	if userID, ok := c.Get("userID"); ok {
		if s, ok := userID.(string); ok {
			return s
		}
	}
	return c.ClientIP()
}

// SlidingWindowRateLimit is a Gin middleware for sliding window rate limiting
func SlidingWindowRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := getKey(c)
		now := time.Now().Unix()
		userWindowsMux.Lock()
		w, ok := userWindows[key]
		if !ok {
			w = &window{}
			userWindows[key] = w
		}
		// Remove timestamps outside the window
		cutoff := now - int64(windowSeconds)
		newTimestamps := w.Timestamps[:0]
		for _, ts := range w.Timestamps {
			if ts > cutoff {
				newTimestamps = append(newTimestamps, ts)
			}
		}
		w.Timestamps = newTimestamps
		if len(w.Timestamps) >= rateLimit {
			userWindowsMux.Unlock()
			c.AbortWithStatusJSON(429, gin.H{"error": "rate limit exceeded"})
			return
		}
		w.Timestamps = append(w.Timestamps, now)
		userWindowsMux.Unlock()
		c.Next()
	}
}
