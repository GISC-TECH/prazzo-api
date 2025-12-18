package middleware

import (
	"net/http"
	"sync"
	"time"

	"prazzo-api/pkg/config"

	"github.com/gin-gonic/gin"
)

// RateLimiter stores request counts per IP
type RateLimiter struct {
	mu       sync.RWMutex
	requests map[string]*requestInfo
	config   config.RateLimitConfig
}

type requestInfo struct {
	count     int
	resetTime time.Time
}

// NewRateLimiter creates a new rate limiter instance
func NewRateLimiter(cfg config.RateLimitConfig) *RateLimiter {
	rl := &RateLimiter{
		requests: make(map[string]*requestInfo),
		config:   cfg,
	}
	// Start cleanup goroutine
	go rl.cleanup()
	return rl
}

// cleanup removes expired entries every minute
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, info := range rl.requests {
			if now.After(info.resetTime) {
				delete(rl.requests, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// getClientIP extracts client IP from request
func getClientIP(c *gin.Context) string {
	// Check X-Forwarded-For header first (for proxied requests)
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		return xff
	}
	// Check X-Real-IP header
	if xri := c.GetHeader("X-Real-IP"); xri != "" {
		return xri
	}
	// Fallback to remote address
	return c.ClientIP()
}

// RateLimitMiddleware creates a general rate limiting middleware
func (rl *RateLimiter) RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !rl.config.Enabled {
			c.Next()
			return
		}

		ip := getClientIP(c)
		key := "general:" + ip

		rl.mu.Lock()
		info, exists := rl.requests[key]
		now := time.Now()

		if !exists || now.After(info.resetTime) {
			rl.requests[key] = &requestInfo{
				count:     1,
				resetTime: now.Add(1 * time.Minute),
			}
			rl.mu.Unlock()
			c.Next()
			return
		}

		info.count++
		if info.count > rl.config.RequestsPerMin {
			rl.mu.Unlock()
			c.Header("X-RateLimit-Limit", string(rune(rl.config.RequestsPerMin)))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("Retry-After", "60")
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Too many requests. Please try again later.",
				"error":   "rate_limit_exceeded",
			})
			c.Abort()
			return
		}

		rl.mu.Unlock()
		c.Next()
	}
}

// AuthRateLimitMiddleware creates a stricter rate limiting for auth endpoints
func (rl *RateLimiter) AuthRateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !rl.config.Enabled {
			c.Next()
			return
		}

		ip := getClientIP(c)
		key := "auth:" + ip

		rl.mu.Lock()
		info, exists := rl.requests[key]
		now := time.Now()

		if !exists || now.After(info.resetTime) {
			rl.requests[key] = &requestInfo{
				count:     1,
				resetTime: now.Add(5 * time.Minute),
			}
			rl.mu.Unlock()
			c.Next()
			return
		}

		info.count++
		if info.count > rl.config.AuthRequestsPer5Min {
			rl.mu.Unlock()
			retryAfter := int(info.resetTime.Sub(now).Seconds())
			c.Header("X-RateLimit-Limit", string(rune(rl.config.AuthRequestsPer5Min)))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("Retry-After", string(rune(retryAfter)))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Too many authentication attempts. Please try again in a few minutes.",
				"error":   "auth_rate_limit_exceeded",
			})
			c.Abort()
			return
		}

		rl.mu.Unlock()
		c.Next()
	}
}
