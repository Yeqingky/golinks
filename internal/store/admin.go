package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	// ErrNoAdmin means no administrator has been configured yet.
	ErrNoAdmin = errors.New("admin account not initialized")
	// ErrAdminExists means the single administrator row already exists.
	ErrAdminExists = errors.New("admin account already initialized")
)

// Admin is the single administrator account stored in PostgreSQL.
type Admin struct {
	Username      string
	PasswordHash  string
	SessionSecret string
}

// GetAdmin returns the administrator account.
func (s *Store) GetAdmin(ctx context.Context) (Admin, error) {
	var admin Admin
	err := s.pool.QueryRow(ctx, `
		SELECT username, account_password_hash, session_secret
		FROM admin_account WHERE id = 1`,
	).Scan(&admin.Username, &admin.PasswordHash, &admin.SessionSecret)
	if errors.Is(err, pgx.ErrNoRows) {
		return Admin{}, ErrNoAdmin
	}
	if err != nil {
		return Admin{}, fmt.Errorf("get admin: %w", err)
	}
	return admin, nil
}

// CreateAdmin inserts the administrator account. It returns ErrAdminExists
// when the account is already present.
func (s *Store) CreateAdmin(ctx context.Context, username, passwordHash, sessionSecret string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO admin_account (id, username, account_password_hash, session_secret)
		VALUES (1, $1, $2, $3)`, username, passwordHash, sessionSecret)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAdminExists
		}
		return fmt.Errorf("create admin: %w", err)
	}
	return nil
}

// UpdateAdmin replaces the administrator's credentials and session secret.
func (s *Store) UpdateAdmin(ctx context.Context, username, passwordHash, sessionSecret string) (Admin, error) {
	var admin Admin
	err := s.pool.QueryRow(ctx, `
		UPDATE admin_account
		SET username = $1, account_password_hash = $2, session_secret = $3, updated_at = now()
		WHERE id = 1
		RETURNING username, account_password_hash, session_secret`,
		username, passwordHash, sessionSecret,
	).Scan(&admin.Username, &admin.PasswordHash, &admin.SessionSecret)
	if errors.Is(err, pgx.ErrNoRows) {
		return Admin{}, ErrNoAdmin
	}
	if err != nil {
		return Admin{}, fmt.Errorf("update admin: %w", err)
	}
	return admin, nil
}
