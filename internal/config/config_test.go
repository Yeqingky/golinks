package config

import (
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	for _, key := range []string{"DATABASE_URL", "LISTEN_HOST", "PORT", "TIMEZONE", "REDIS_ENABLED", "REDIS_ADDR", "REDIS_DB"} {
		t.Setenv(key, "")
	}

	cfg, err := Load(nil)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DatabaseURL != DefaultDatabaseURL {
		t.Fatalf("DatabaseURL = %q, want default", cfg.DatabaseURL)
	}
	if cfg.ListenHost != "127.0.0.1" {
		t.Fatalf("ListenHost = %q, want 127.0.0.1", cfg.ListenHost)
	}
	if cfg.Port != 8080 {
		t.Fatalf("Port = %d, want 8080", cfg.Port)
	}
	if cfg.Timezone.String() != "Asia/Singapore" {
		t.Fatalf("Timezone = %q, want Asia/Singapore", cfg.Timezone)
	}
	if cfg.RedisEnabled {
		t.Fatal("RedisEnabled = true, want false")
	}
}

func TestFlagsOverrideEnvironment(t *testing.T) {
	t.Setenv("LISTEN_HOST", "127.0.0.1")
	t.Setenv("PORT", "8080")
	t.Setenv("TIMEZONE", "Asia/Singapore")
	t.Setenv("REDIS_ENABLED", "false")

	cfg, err := Load([]string{
		"--host", "0.0.0.0",
		"--port", "9090",
		"--timezone", "UTC",
		"--redis-enabled",
	})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ListenHost != "0.0.0.0" || cfg.Port != 9090 {
		t.Fatalf("listen = %s:%d, want 0.0.0.0:9090", cfg.ListenHost, cfg.Port)
	}
	if cfg.Timezone.String() != "UTC" {
		t.Fatalf("Timezone = %q, want UTC", cfg.Timezone)
	}
	if !cfg.RedisEnabled {
		t.Fatal("RedisEnabled = false, want true")
	}
}

func TestInvalidTimezone(t *testing.T) {
	t.Setenv("TIMEZONE", "")
	if _, err := Load([]string{"--timezone", "Not/AZone"}); err == nil {
		t.Fatal("Load() accepted an invalid timezone")
	}
}
