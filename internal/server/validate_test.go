package server

import (
	"testing"
	"time"

	"github.com/Yeqingky/golinks/internal/store"
)

func TestValidateTargetURL(t *testing.T) {
	valid := []string{"https://example.com/path?q=1", "http://localhost:8080", "HTTPS://Example.com"}
	for _, raw := range valid {
		if _, err := validateTargetURL(raw); err != nil {
			t.Fatalf("validateTargetURL(%q) = %v, want nil", raw, err)
		}
	}

	invalid := []string{"", "example.com", "javascript:alert(1)", "ftp://example.com", "http://", "https://exa mple.com"}
	for _, raw := range invalid {
		if _, err := validateTargetURL(raw); err == nil {
			t.Fatalf("validateTargetURL(%q) accepted invalid input", raw)
		}
	}
}

func TestValidateCustomCode(t *testing.T) {
	valid := []string{"abc", "my-link_2", "a1b2c3", "ABC"}
	for _, code := range valid {
		if got, err := validateCustomCode(code); err != nil || got != code {
			t.Fatalf("validateCustomCode(%q) = %q, %v", code, got, err)
		}
	}

	invalid := []string{"", "my.code", "API", "admin", "assets", "healthz", "with space", "a/b"}
	for _, code := range invalid {
		if _, err := validateCustomCode(code); err == nil {
			t.Fatalf("validateCustomCode(%q) accepted invalid input", code)
		}
	}
}

func TestValidateExpiry(t *testing.T) {
	past := time.Now().Add(-time.Minute)
	if err := validateExpiry(&past); err == nil {
		t.Fatal("validateExpiry accepted a past time")
	}

	future := time.Now().Add(time.Hour)
	if err := validateExpiry(&future); err != nil {
		t.Fatalf("validateExpiry() error = %v", err)
	}
	if err := validateExpiry(nil); err != nil {
		t.Fatalf("validateExpiry(nil) error = %v", err)
	}
}

func TestValidateTimeWindow(t *testing.T) {
	start := time.Now()
	end := start.Add(-time.Minute)
	if err := validateTimeWindow(&start, &end); err == nil {
		t.Fatal("validateTimeWindow accepted reversed bounds")
	}
	after := start.Add(time.Minute)
	if err := validateTimeWindow(&start, &after); err != nil {
		t.Fatalf("validateTimeWindow() error = %v", err)
	}
}

func TestValidateTitle(t *testing.T) {
	if _, err := validateTitle("  hello  "); err != nil {
		t.Fatalf("validateTitle() error = %v", err)
	}
	if _, err := validateTitle("   "); err == nil {
		t.Fatal("validateTitle accepted a blank title")
	}
	if _, err := validateTitle(string(make([]rune, 257))); err == nil {
		t.Fatal("validateTitle accepted 257 characters")
	}
}

func TestValidateDomainHost(t *testing.T) {
	valid := []string{"Example.COM", "localhost", "s.example.com", "127.0.0.1"}
	for _, host := range valid {
		if got, err := normalizeDomainHost(host); err != nil || got == "" {
			t.Fatalf("normalizeDomainHost(%q) = %q, %v", host, got, err)
		}
	}
	invalid := []string{"", "https://example.com", "example.com/path", "exa mple.com", "example.com:8080"}
	for _, host := range invalid {
		if _, err := normalizeDomainHost(host); err == nil {
			t.Fatalf("normalizeDomainHost(%q) accepted invalid host", host)
		}
	}
}

func TestValidateSettings(t *testing.T) {
	valid := store.DefaultSettings()
	if _, err := validateSettings(valid); err != nil {
		t.Fatalf("validateSettings(defaults) error = %v", err)
	}

	invalid := valid
	invalid.CodeMinLength = 0
	if _, err := validateSettings(invalid); err == nil {
		t.Fatal("validateSettings accepted invalid lengths")
	}
	invalid = valid
	invalid.DefaultRedirectStatus = 306
	if _, err := validateSettings(invalid); err == nil {
		t.Fatal("validateSettings accepted an unsupported redirect status")
	}
	invalid = valid
	invalid.CodeDigits = false
	invalid.CodeLowercase = false
	if _, err := validateSettings(invalid); err == nil {
		t.Fatal("validateSettings accepted an empty alphabet")
	}
	invalid = valid
	invalid.OrphanRetentionDays = 0
	if _, err := validateSettings(invalid); err == nil {
		t.Fatal("validateSettings accepted zero orphan retention")
	}
	invalid = valid
	invalid.OrphanRetentionDays = maxOrphanRetentionDays + 1
	if _, err := validateSettings(invalid); err == nil {
		t.Fatal("validateSettings accepted excessive orphan retention")
	}
}
