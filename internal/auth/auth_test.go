package auth

import (
	"errors"
	"testing"
)

func TestValidateUsername(t *testing.T) {
	valid := []string{"admin", "a-b_c", "user123"}
	for _, username := range valid {
		if err := validateUsername(username); err != nil {
			t.Fatalf("validateUsername(%q) = %v, want nil", username, err)
		}
	}

	invalid := []string{"", "ab", "with space", "user.name", string(make([]byte, 40))}
	for _, username := range invalid {
		if err := validateUsername(username); !errors.Is(err, ErrInvalidUsername) {
			t.Fatalf("validateUsername(%q) = %v, want ErrInvalidUsername", username, err)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	valid := []string{"12345678", "a-long-password"}
	for _, password := range valid {
		if err := validatePassword(password); err != nil {
			t.Fatalf("validatePassword(%q) = %v, want nil", password, err)
		}
	}

	invalid := []string{"short", string(make([]byte, 73))}
	for _, password := range invalid {
		if err := validatePassword(password); !errors.Is(err, ErrInvalidPassword) {
			t.Fatalf("validatePassword(%q) = %v, want ErrInvalidPassword", password, err)
		}
	}
}
