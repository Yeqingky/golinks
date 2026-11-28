package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/Yeqingky/golinks/internal/session"
	"github.com/Yeqingky/golinks/internal/store"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("用户名或密码错误")
	ErrInvalidUsername    = errors.New("用户名需为 3-32 位字母、数字、下划线或连字符")
	ErrInvalidPassword    = errors.New("密码长度需为 8-72 个字符")
	ErrSetupComplete      = errors.New("管理员账号已初始化")
	ErrInvalidSession     = errors.New("登录状态已失效")
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,32}$`)

// Session is an issued administrator session.
type Session struct {
	Username string
	Token    string
}

// adminStore is the authentication subset of PostgreSQL access.
type adminStore interface {
	GetAdmin(ctx context.Context) (store.Admin, error)
	CreateAdmin(ctx context.Context, username, passwordHash, sessionSecret string) error
	UpdateAdmin(ctx context.Context, username, passwordHash, sessionSecret string) (store.Admin, error)
}

// Service owns administrator authentication using PostgreSQL as the source of
// truth.
type Service struct {
	store adminStore
}

// New creates an authentication service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// SetupRequired reports whether the first-run setup is still needed.
func (s *Service) SetupRequired(ctx context.Context) (bool, error) {
	_, err := s.store.GetAdmin(ctx)
	if errors.Is(err, store.ErrNoAdmin) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, nil
}

// Setup creates the administrator account.
func (s *Service) Setup(ctx context.Context, username, accountPassword string) (Session, error) {
	username = strings.TrimSpace(username)
	if err := validateUsername(username); err != nil {
		return Session{}, err
	}
	if err := validatePassword(accountPassword); err != nil {
		return Session{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(accountPassword), bcrypt.DefaultCost)
	if err != nil {
		return Session{}, fmt.Errorf("hash account password: %w", err)
	}
	secret, err := newSecret()
	if err != nil {
		return Session{}, err
	}
	if err := s.store.CreateAdmin(ctx, username, string(hash), secret); err != nil {
		if errors.Is(err, store.ErrAdminExists) {
			return Session{}, ErrSetupComplete
		}
		return Session{}, err
	}
	token, err := session.Sign([]byte(secret), username)
	if err != nil {
		return Session{}, err
	}
	return Session{Username: username, Token: token}, nil
}

// Login verifies credentials and returns a session.
func (s *Service) Login(ctx context.Context, username, accountPassword string) (Session, error) {
	admin, err := s.store.GetAdmin(ctx)
	if errors.Is(err, store.ErrNoAdmin) {
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(accountPassword)) != nil {
		return Session{}, ErrInvalidCredentials
	}
	if strings.TrimSpace(username) != admin.Username {
		return Session{}, ErrInvalidCredentials
	}
	token, err := session.Sign([]byte(admin.SessionSecret), admin.Username)
	if err != nil {
		return Session{}, err
	}
	return Session{Username: admin.Username, Token: token}, nil
}

// Verify returns the username behind a session token.
func (s *Service) Verify(ctx context.Context, token string) (string, error) {
	admin, err := s.store.GetAdmin(ctx)
	if errors.Is(err, store.ErrNoAdmin) {
		return "", ErrInvalidSession
	}
	if err != nil {
		return "", err
	}
	username, err := session.Verify([]byte(admin.SessionSecret), token)
	if err != nil || username != admin.Username {
		return "", ErrInvalidSession
	}
	return username, nil
}

// Logout rotates the session secret so every issued token is rejected, even
// if a copied cookie outlives the browser-side deletion.
func (s *Service) Logout(ctx context.Context) error {
	admin, err := s.store.GetAdmin(ctx)
	if errors.Is(err, store.ErrNoAdmin) {
		return nil
	}
	if err != nil {
		return err
	}
	secret, err := newSecret()
	if err != nil {
		return err
	}
	if _, err := s.store.UpdateAdmin(ctx, admin.Username, admin.PasswordHash, secret); err != nil {
		return err
	}
	return nil
}

// UpdateAccount changes the administrator username and optionally the account
// password. The session secret is rotated, invalidating all previous sessions,
// and a new session is returned.
func (s *Service) UpdateAccount(ctx context.Context, username string, newPassword *string) (Session, error) {
	username = strings.TrimSpace(username)
	if err := validateUsername(username); err != nil {
		return Session{}, err
	}

	admin, err := s.store.GetAdmin(ctx)
	if errors.Is(err, store.ErrNoAdmin) {
		return Session{}, ErrInvalidSession
	}
	if err != nil {
		return Session{}, err
	}

	hash := admin.PasswordHash
	if newPassword != nil && *newPassword != "" {
		if err := validatePassword(*newPassword); err != nil {
			return Session{}, err
		}
		newHash, err := bcrypt.GenerateFromPassword([]byte(*newPassword), bcrypt.DefaultCost)
		if err != nil {
			return Session{}, fmt.Errorf("hash account password: %w", err)
		}
		hash = string(newHash)
	}

	secret, err := newSecret()
	if err != nil {
		return Session{}, err
	}
	updated, err := s.store.UpdateAdmin(ctx, username, hash, secret)
	if err != nil {
		return Session{}, err
	}
	token, err := session.Sign([]byte(updated.SessionSecret), updated.Username)
	if err != nil {
		return Session{}, err
	}
	return Session{Username: updated.Username, Token: token}, nil
}

func validateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return ErrInvalidUsername
	}
	return nil
}

func validatePassword(accountPassword string) error {
	length := len([]byte(accountPassword))
	if length < 8 || length > 72 {
		return ErrInvalidPassword
	}
	return nil
}

func newSecret() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate session secret: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
