package http

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	count   int
	resetAt time.Time
}

func RateLimitMiddleware(requests int, window time.Duration) gin.HandlerFunc {
	if requests <= 0 {
		requests = 60
	}
	if window <= 0 {
		window = time.Minute
	}

	var mu sync.Mutex
	entries := make(map[string]*rateLimitEntry)

	return func(c *gin.Context) {
		key := c.ClientIP()
		if publicID, exists := c.Get("userPublicID"); exists {
			key = fmt.Sprint(publicID)
		}

		now := time.Now()
		mu.Lock()
		entry := entries[key]
		if entry == nil || !now.Before(entry.resetAt) {
			entry = &rateLimitEntry{
				count:   0,
				resetAt: now.Add(window),
			}
			entries[key] = entry
		}
		entry.count++
		remaining := requests - entry.count
		if remaining < 0 {
			remaining = 0
		}
		resetSeconds := int(time.Until(entry.resetAt).Seconds())
		if resetSeconds < 0 {
			resetSeconds = 0
		}
		blocked := entry.count > requests
		mu.Unlock()

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", requests))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		c.Header("Retry-After", fmt.Sprintf("%d", resetSeconds))

		if blocked {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Too many requests",
			})
			return
		}
		c.Next()
	}
}

func AuthMiddleware(ss *services.SessionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, err := c.Cookie(accessCookieName)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		publicID, err := ss.ValidateAccessToken(accessToken)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			return
		}

		c.Set("userPublicID", publicID)
		c.Next()
	}
}
