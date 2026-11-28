package server

import (
	"testing"
	"time"
)

func TestAuthRateLimiterBurstAndRefill(t *testing.T) {
	limiter := newAuthRateLimiter()
	now := time.Unix(1000, 0)

	for range authRateLimitBurst {
		allowed, _ := limiter.Allow("login|203.0.113.10", now)
		if !allowed {
			t.Fatal("request within burst was rejected")
		}
	}

	allowed, wait := limiter.Allow("login|203.0.113.10", now)
	if allowed {
		t.Fatal("request beyond burst was allowed")
	}
	if wait < 11*time.Second || wait > 13*time.Second {
		t.Fatalf("wait = %s, want about 12s", wait)
	}

	now = now.Add(12 * time.Second)
	allowed, _ = limiter.Allow("login|203.0.113.10", now)
	if !allowed {
		t.Fatal("request after refill was rejected")
	}
}

func TestAuthRateLimiterSeparatesKeys(t *testing.T) {
	limiter := newAuthRateLimiter()
	now := time.Unix(1000, 0)

	for range authRateLimitBurst {
		if allowed, _ := limiter.Allow("login|203.0.113.10", now); !allowed {
			t.Fatal("request within burst was rejected")
		}
	}
	if allowed, _ := limiter.Allow("login|203.0.113.10", now); allowed {
		t.Fatal("exhausted key was allowed")
	}
	if allowed, _ := limiter.Allow("login|203.0.113.11", now); !allowed {
		t.Fatal("second key should have its own bucket")
	}
}
