package cache

import (
	"context"
	"testing"
	"time"
)

func TestLinkTTL(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	short := now.Add(time.Minute)
	long := now.Add(time.Hour)
	past := now.Add(-time.Minute)

	cases := []struct {
		name      string
		expiresAt *time.Time
		want      time.Duration
	}{
		{name: "no expiry", want: MaxLinkTTL},
		{name: "future within cap", expiresAt: &short, want: time.Minute},
		{name: "future beyond cap", expiresAt: &long, want: MaxLinkTTL},
		{name: "already expired", expiresAt: &past, want: 0},
		{name: "exactly now", expiresAt: &now, want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := LinkTTL(tc.expiresAt, now); got != tc.want {
				t.Fatalf("LinkTTL() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSetRejectsZeroTTL(t *testing.T) {
	err := (&redisCache{}).Set(context.Background(), "abc", Snapshot{}, 0)
	if err == nil {
		t.Fatal("Set accepted a zero TTL")
	}
}

func TestRedisTimeoutOptions(t *testing.T) {
	opts := redisOptions(Options{Addr: "127.0.0.1:6379", DB: 2})
	if opts.DialTimeout != 100*time.Millisecond {
		t.Fatalf("DialTimeout = %v, want 100ms", opts.DialTimeout)
	}
	if opts.DialerRetries != 1 {
		t.Fatalf("DialerRetries = %d, want 1", opts.DialerRetries)
	}
	if opts.ReadTimeout != 50*time.Millisecond {
		t.Fatalf("ReadTimeout = %v, want 50ms", opts.ReadTimeout)
	}
	if opts.WriteTimeout != 50*time.Millisecond {
		t.Fatalf("WriteTimeout = %v, want 50ms", opts.WriteTimeout)
	}
	if opts.MaxRetries != -1 {
		t.Fatalf("MaxRetries = %d, want -1", opts.MaxRetries)
	}
	if !opts.ContextTimeoutEnabled {
		t.Fatal("ContextTimeoutEnabled = false, want true")
	}
	if queryTimeout != 100*time.Millisecond {
		t.Fatalf("queryTimeout = %v, want 100ms", queryTimeout)
	}
}

func TestBreakerOpensAfterThreeFailures(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	var b breaker
	for range breakerThreshold {
		if !b.allow(now) {
			t.Fatal("breaker rejected a read before reaching the threshold")
		}
		b.failure(now)
	}
	if b.allow(now) {
		t.Fatal("breaker did not open after three failures")
	}
	if b.allow(now.Add(breakerCooldown - time.Second)) {
		t.Fatal("breaker allowed a read before cooldown ended")
	}
	if !b.allow(now.Add(breakerCooldown)) {
		t.Fatal("breaker did not allow the cooldown probe")
	}
	if b.allow(now.Add(breakerCooldown)) {
		t.Fatal("breaker allowed a second read while probing")
	}
}

func TestBreakerProbeFailureReopens(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	var b breaker
	for range breakerThreshold {
		b.failure(now)
	}
	probeAt := now.Add(breakerCooldown)
	if !b.allow(probeAt) {
		t.Fatal("breaker did not allow the cooldown probe")
	}
	b.failure(probeAt)
	if b.allow(probeAt.Add(breakerCooldown - time.Second)) {
		t.Fatal("breaker allowed a read before the reopened cooldown ended")
	}
	if !b.allow(probeAt.Add(breakerCooldown)) {
		t.Fatal("breaker did not allow a probe after the reopened cooldown")
	}
}

func TestBreakerSuccessResetsFailures(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	var b breaker
	b.failure(now)
	b.failure(now)
	b.success()
	b.failure(now)
	b.failure(now)
	if !b.allow(now) {
		t.Fatal("success did not reset consecutive failures")
	}
}
