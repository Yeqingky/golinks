package cache

import (
	"sync"
	"time"
)

const (
	breakerThreshold = 3
	breakerCooldown  = time.Minute
)

// breaker stops redirect cache reads after repeated Redis failures. While open,
// reads report a miss and the server falls back to PostgreSQL. After the
// cooldown one probe is allowed; a successful probe closes the circuit and a
// failed probe reopens it for another minute.
type breaker struct {
	mu        sync.Mutex
	failures  int
	openUntil time.Time
	probing   bool
}

func (b *breaker) allow(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.openUntil.IsZero() {
		return true
	}
	if now.Before(b.openUntil) || b.probing {
		return false
	}
	b.probing = true
	return true
}

func (b *breaker) success() {
	b.mu.Lock()
	defer b.mu.Unlock()
	// A success from a request that started before the circuit opened must not
	// shorten the cooldown. Only the single probe may close it.
	if !b.openUntil.IsZero() && !b.probing {
		return
	}
	b.failures = 0
	b.openUntil = time.Time{}
	b.probing = false
}

func (b *breaker) failure(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.probing {
		b.probing = false
		b.openUntil = now.Add(breakerCooldown)
		return
	}
	if !b.openUntil.IsZero() {
		return
	}
	b.failures++
	if b.failures >= breakerThreshold {
		b.failures = 0
		b.openUntil = now.Add(breakerCooldown)
	}
}
