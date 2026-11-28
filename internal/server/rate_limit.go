package server

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/Yeqingky/golinks/internal/clientip"
	"github.com/gin-gonic/gin"
)

const (
	authRateLimitBurst     = 5
	authRateLimitPerMinute = 5
	authRateLimitIdle      = 10 * time.Minute
	authRateLimitSweep     = 10 * time.Minute
)

type authBucket struct {
	tokens float64
	last   time.Time
}

type authRateLimiter struct {
	mu          sync.Mutex
	buckets     map[string]*authBucket
	burst       float64
	refill      float64
	lastCleanup time.Time
}

func newAuthRateLimiter() *authRateLimiter {
	return &authRateLimiter{
		buckets: make(map[string]*authBucket),
		burst:   authRateLimitBurst,
		refill:  float64(authRateLimitPerMinute) / 60,
	}
}

// Allow consumes one token for key. It returns false and the time until the
// next token is available when the bucket is exhausted.
func (l *authRateLimiter) Allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.lastCleanup.IsZero() || now.Sub(l.lastCleanup) >= authRateLimitSweep {
		for candidate, bucket := range l.buckets {
			if now.Sub(bucket.last) >= authRateLimitIdle {
				delete(l.buckets, candidate)
			}
		}
		l.lastCleanup = now
	}

	bucket := l.buckets[key]
	if bucket == nil {
		bucket = &authBucket{tokens: l.burst, last: now}
		l.buckets[key] = bucket
	} else {
		elapsed := now.Sub(bucket.last).Seconds()
		if elapsed > 0 {
			bucket.tokens = math.Min(l.burst, bucket.tokens+elapsed*l.refill)
		}
		bucket.last = now
	}

	if bucket.tokens < 1 {
		wait := time.Duration((1 - bucket.tokens) / l.refill * float64(time.Second))
		return false, wait
	}
	bucket.tokens--
	return true, 0
}

func (s *Server) rateLimitAuth(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := clientip.Resolve(c.Request, s.currentSettings().IPSource)
		if ip == "" {
			ip = "unknown"
		}
		allowed, wait := s.authLimiter.Allow(action+"|"+ip, time.Now())
		if !allowed {
			seconds := int(math.Ceil(wait.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			jsonError(c, http.StatusTooManyRequests, "请求过于频繁, 请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}
