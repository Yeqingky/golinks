package shortcode

import (
	"strings"
	"testing"
)

func TestGenerateHonorsRules(t *testing.T) {
	const allowed = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	rules := Rules{MinLength: 5, MaxLength: 8, Digits: true, Uppercase: true, Lowercase: true, Filter: "i,l,L,I,0"}
	for range 200 {
		code, err := Generate(rules)
		if err != nil {
			t.Fatalf("Generate() error = %v", err)
		}
		if len(code) < 5 || len(code) > 8 {
			t.Fatalf("len(code) = %d, want 5-8", len(code))
		}
		for _, char := range code {
			if strings.ContainsRune("ilLI0", char) {
				t.Fatalf("code %q contains filtered character %q", code, char)
			}
			if !strings.ContainsRune(allowed, char) {
				t.Fatalf("code %q contains unexpected character %q", code, char)
			}
		}
	}
}

func TestExportAlphabetRules(t *testing.T) {
	// The generated strings can be exported as configuration defaults.
	if err := ValidateRules(Rules{MinLength: 1, MaxLength: 64, Lowercase: true}); err != nil {
		t.Fatalf("ValidateRules() error = %v", err)
	}
	if err := ValidateRules(Rules{MinLength: 6, MaxLength: 6, Digits: true, Lowercase: true, Filter: "0,1,2,3,4,5,6,7,8,9"}); err != nil {
		t.Fatalf("filter keeping lowercase should be valid, got %v", err)
	}
}

func TestValidateRules(t *testing.T) {
	bad := []Rules{
		{},
		{MinLength: 0, MaxLength: 6},
		{MinLength: 5, MaxLength: 4},
		{MinLength: 6, MaxLength: 65},
	}
	for _, rules := range bad {
		if err := ValidateRules(rules); err == nil {
			t.Fatalf("ValidateRules(%+v) accepted invalid rules", rules)
		}
	}
}
