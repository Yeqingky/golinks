package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Settings are the web-editable application settings.
type Settings struct {
	IPSource              string `json:"ip_source"`
	CodeMinLength         int    `json:"code_min_length"`
	CodeMaxLength         int    `json:"code_max_length"`
	CodeDigits            bool   `json:"code_digits"`
	CodeUppercase         bool   `json:"code_uppercase"`
	CodeLowercase         bool   `json:"code_lowercase"`
	CodeFilter            string `json:"code_filter"`
	RecordOrphans         bool   `json:"record_orphans"`
	OrphanRetentionDays   int    `json:"orphan_retention_days"`
	DefaultRedirectStatus int    `json:"default_redirect_status"`
	RedisMaxMemoryMB      int    `json:"redis_max_memory_mb"`
}

// DefaultSettings returns the initial settings used before the database row is
// loaded.
func DefaultSettings() Settings {
	return Settings{
		IPSource:              "HTTP_X_FORWARDED_FOR",
		CodeMinLength:         6,
		CodeMaxLength:         6,
		CodeDigits:            true,
		CodeUppercase:         false,
		CodeLowercase:         true,
		CodeFilter:            "",
		RecordOrphans:         true,
		OrphanRetentionDays:   14,
		DefaultRedirectStatus: 302,
		RedisMaxMemoryMB:      200,
	}
}

const settingsColumns = `
	ip_source, code_min_length, code_max_length, code_digits,
	code_uppercase, code_lowercase, code_filter, record_orphans,
	orphan_retention_days, default_redirect_status, redis_max_memory_mb`

// GetSettings returns the singleton settings row.
func (s *Store) GetSettings(ctx context.Context) (Settings, error) {
	row := s.pool.QueryRow(ctx, "SELECT "+settingsColumns+" FROM app_settings WHERE id = 1")
	settings, err := scanSettings(row)
	if err != nil {
		return Settings{}, fmt.Errorf("get settings: %w", err)
	}
	return settings, nil
}

// UpdateSettings replaces all web-editable settings.
func (s *Store) UpdateSettings(ctx context.Context, settings Settings) (Settings, error) {
	row := s.pool.QueryRow(ctx, `
		UPDATE app_settings
		SET ip_source = $1, code_min_length = $2, code_max_length = $3,
			code_digits = $4, code_uppercase = $5, code_lowercase = $6,
			code_filter = $7, record_orphans = $8, orphan_retention_days = $9,
			default_redirect_status = $10, redis_max_memory_mb = $11,
			updated_at = now()
		WHERE id = 1
		RETURNING `+settingsColumns,
		settings.IPSource, settings.CodeMinLength, settings.CodeMaxLength,
		settings.CodeDigits, settings.CodeUppercase, settings.CodeLowercase,
		settings.CodeFilter, settings.RecordOrphans, settings.OrphanRetentionDays,
		settings.DefaultRedirectStatus, settings.RedisMaxMemoryMB,
	)
	updated, err := scanSettings(row)
	if err != nil {
		return Settings{}, fmt.Errorf("update settings: %w", err)
	}
	return updated, nil
}

func scanSettings(row pgx.Row) (Settings, error) {
	var settings Settings
	err := row.Scan(
		&settings.IPSource, &settings.CodeMinLength, &settings.CodeMaxLength,
		&settings.CodeDigits, &settings.CodeUppercase, &settings.CodeLowercase,
		&settings.CodeFilter, &settings.RecordOrphans, &settings.OrphanRetentionDays,
		&settings.DefaultRedirectStatus, &settings.RedisMaxMemoryMB,
	)
	return settings, err
}
