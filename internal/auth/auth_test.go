package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/Yeqingky/golinks/internal/session"
	"github.com/Yeqingky/golinks/internal/store"
)

type fakeAdminStore struct {
	admin store.Admin
}

func (f *fakeAdminStore) GetAdmin(context.Context) (store.Admin, error) {
	return f.admin, nil
}

func (f *fakeAdminStore) CreateAdmin(context.Context, string, string, string) error {
	return nil
}

func (f *fakeAdminStore) UpdateAdmin(_ context.Context, username, passwordHash, sessionSecret string) (store.Admin, error) {
	f.admin.Username = username
	f.admin.PasswordHash = passwordHash
	f.admin.SessionSecret = sessionSecret
	return f.admin, nil
}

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

func TestLogoutInvalidatesIssuedSessions(t *testing.T) {
	const oldSecret = "old-session-secret"
	fake := &fakeAdminStore{admin: store.Admin{
		Username:      "admin",
		PasswordHash:  "hash",
		SessionSecret: oldSecret,
	}}
	service := &Service{store: fake}
	token, err := session.Sign([]byte(oldSecret), fake.admin.Username)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	if _, err := service.Verify(context.Background(), token); err != nil {
		t.Fatalf("Verify() before logout error = %v", err)
	}

	if err := service.Logout(context.Background()); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	if fake.admin.SessionSecret == oldSecret {
		t.Fatal("Logout() did not rotate the session secret")
	}
	if _, err := service.Verify(context.Background(), token); !errors.Is(err, ErrInvalidSession) {
		t.Fatalf("Verify() after logout error = %v, want ErrInvalidSession", err)
	}
}
