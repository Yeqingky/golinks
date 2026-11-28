package server

import (
	"testing"
	"time"
)

func TestStatsSince(t *testing.T) {
	if since, err := statsSince("all"); err != nil || since != nil {
		t.Fatalf("statsSince(all) = %v, %v, want nil, nil", since, err)
	}

	cases := map[string]time.Duration{
		"24h": 24 * time.Hour,
		"7d":  7 * 24 * time.Hour,
		"30d": 30 * 24 * time.Hour,
	}
	for name, duration := range cases {
		before := time.Now()
		since, err := statsSince(name)
		after := time.Now()
		if err != nil {
			t.Fatalf("statsSince(%q) error = %v", name, err)
		}
		if since == nil {
			t.Fatalf("statsSince(%q) = nil", name)
		}
		lower := before.Add(-duration - time.Second)
		upper := after.Add(-duration + time.Second)
		if since.Before(lower) || since.After(upper) {
			t.Fatalf("statsSince(%q) = %v, outside expected window", name, since)
		}
	}

	if _, err := statsSince("invalid"); err == nil {
		t.Fatal("statsSince accepted an invalid range")
	}
}
