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
