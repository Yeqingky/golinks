package geoip

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCountryFromIPinfoRecord(t *testing.T) {
	got := countryFromRecord(ipinfoRecord{
		CountryCode: " us ",
		Country:     "United States",
	})
	if got.Code != "US" || got.Name != "United States" {
		t.Fatalf("countryFromRecord() = %+v, want US/United States", got)
	}
}

func TestCountryFromIPinfoRecordMissingCode(t *testing.T) {
	if got := countryFromRecord(ipinfoRecord{Country: "Unknown"}); got.Code != "" {
		t.Fatalf("countryFromRecord() code = %q, want empty", got.Code)
	}
}

func TestInitialRetryDelay(t *testing.T) {
	tests := []struct {
		attempt int
		want    time.Duration
	}{
		{0, time.Minute},
		{1, 5 * time.Minute},
		{2, 15 * time.Minute},
		{3, time.Hour},
		{8, time.Hour},
	}
	for _, test := range tests {
		if got := initialRetryDelay(test.attempt); got != test.want {
			t.Fatalf("initialRetryDelay(%d) = %s, want %s", test.attempt, got, test.want)
		}
	}
}

func TestCleanupTempFiles(t *testing.T) {
	dir := t.TempDir()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	updater := NewUpdater(dir, New(logger), logger, nil)

	stale := filepath.Join(dir, "."+assetName+"-123.tmp")
	if err := os.WriteFile(stale, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	updater.cleanupTempFiles()

	if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stale temp file still exists or stat failed: %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("unrelated file was removed: %v", err)
	}
}
