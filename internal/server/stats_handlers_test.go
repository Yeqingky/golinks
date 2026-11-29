package server

import (
	"testing"
	"time"

	"github.com/Yeqingky/golinks/internal/store"
)

func TestStatsSince(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 29, 15, 30, 0, 0, loc)

	if since, err := statsSince("all", now, loc); err != nil || since != nil {
		t.Fatalf("statsSince(all) = %v, %v, want nil, nil", since, err)
	}

	startOfDay := time.Date(2026, 11, 29, 0, 0, 0, 0, loc)
	cases := map[string]time.Time{
		"1y":  startOfDay.AddDate(-1, 0, 0),
		"30d": startOfDay.AddDate(0, 0, -29),
		"7d":  startOfDay.AddDate(0, 0, -6),
		"24h": now.Add(-24 * time.Hour),
	}
	for name, want := range cases {
		since, err := statsSince(name, now, loc)
		if err != nil {
			t.Fatalf("statsSince(%q) error = %v", name, err)
		}
		if since == nil || !since.Equal(want) {
			t.Fatalf("statsSince(%q) = %v, want %v", name, since, want)
		}
	}

	if _, err := statsSince("invalid", now, loc); err == nil {
		t.Fatal("statsSince accepted an invalid range")
	}
}

func TestPresentRefCountry(t *testing.T) {
	ref := store.RefRecord{CountryCode: "TW", CountryName: "Taiwan"}
	presentRefCountry(&ref)
	if ref.CountryName != "中国台湾" || ref.FlagCode != "CN" {
		t.Fatalf("TW presented as %q flag %q", ref.CountryName, ref.FlagCode)
	}

	ref = store.RefRecord{CountryCode: "JP", CountryName: "Japan"}
	presentRefCountry(&ref)
	if ref.CountryName != "Japan" || ref.FlagCode != "JP" {
		t.Fatalf("JP presented as %q flag %q", ref.CountryName, ref.FlagCode)
	}
}
